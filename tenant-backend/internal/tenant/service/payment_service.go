package service

import (
	"bytes"
	"context"
	"crypto"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/config"
	tenantModels "live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/payment"

	"github.com/google/uuid"
)

// PaymentService handles payment operations
// Requirements 3.1, 3.2, 7.3, 7.4: Multi-merchant payment integration with risk control
type PaymentService struct {
	db                   *database.PostgresPool
	orderRepo            *repository.OrderRepository
	paymentRepo          *repository.PaymentRepository
	paymentConfigService *PaymentConfigService
	log                  *logger.Logger
	// Multi-merchant services
	merchantService     *MerchantAccountService
	routerService       *PaymentRouterService
	randomAmountService *RandomAmountService
	riskControlService  *RiskControlService
	monitorService      *MerchantMonitorService
	// Callback for sales update push and order broadcast
	mu               sync.RWMutex
	onPaymentSuccess func(tenantID, roomID string, salesAmount float64, orderCount int, order *models.Order, nickname, avatar string)
}

// NewPaymentService creates a new PaymentService
func NewPaymentService(db *database.PostgresPool, log *logger.Logger, cfg *config.Config) *PaymentService {
	return &PaymentService{
		db:                   db,
		orderRepo:            repository.NewOrderRepository(db),
		paymentRepo:          repository.NewPaymentRepository(db),
		paymentConfigService: NewPaymentConfigService(db, log, cfg),
		log:                  log,
	}
}

// SetMultiMerchantServices sets the multi-merchant related services
// Requirements 3.1, 3.2: Integrate multi-merchant payment services
func (s *PaymentService) SetMultiMerchantServices(
	merchantService *MerchantAccountService,
	routerService *PaymentRouterService,
	randomAmountService *RandomAmountService,
	riskControlService *RiskControlService,
	monitorService *MerchantMonitorService,
) {
	s.merchantService = merchantService
	s.routerService = routerService
	s.randomAmountService = randomAmountService
	s.riskControlService = riskControlService
	s.monitorService = monitorService
}

// SetPaymentSuccessCallback sets the callback for payment success events
// Requirements 2.2: Push sales data update via WebSocket after payment
func (s *PaymentService) SetPaymentSuccessCallback(callback func(tenantID, roomID string, salesAmount float64, orderCount int, order *models.Order, nickname, avatar string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onPaymentSuccess = callback
}

// callPaymentSuccessCallback safely invokes the payment success callback
// This method is thread-safe and can be called from multiple goroutines
func (s *PaymentService) callPaymentSuccessCallback(tenantID, roomID string, salesAmount float64, orderCount int, order *models.Order, nickname, avatar string) {
	s.mu.RLock()
	callback := s.onPaymentSuccess
	s.mu.RUnlock()

	if callback != nil && roomID != "" {
		go callback(tenantID, roomID, salesAmount, orderCount, order, nickname, avatar)
	}
}

// Common errors
var (
	ErrPaymentNotFound      = errors.New("payment not found")
	ErrOrderAlreadyPaid     = errors.New("order already paid")
	ErrPaymentFailed        = errors.New("payment failed")
	ErrRefundFailed         = errors.New("refund failed")
	ErrInvalidPaymentState  = errors.New("invalid payment state")
	ErrPaymentNotEnabled    = errors.New("payment not enabled")
	ErrPaymentNotConfigured = errors.New("payment not configured")
	ErrInvalidSchemaName    = errors.New("invalid schema name")
)

// Schema name validation regex - must match tenant_[hexadecimal]
var schemaNameRegex = regexp.MustCompile(`^tenant_[a-f0-9]+$`)

// validateSchemaName validates that a schema name is safe to use in SQL queries
// SECURITY: Prevents SQL injection by ensuring schema names match expected pattern
func validateSchemaName(schemaName string) error {
	if !schemaNameRegex.MatchString(schemaName) {
		return fmt.Errorf("%w: %s", ErrInvalidSchemaName, schemaName)
	}
	return nil
}

// getWechatConfig 获取微信支付配置
func (s *PaymentService) getWechatConfig(ctx context.Context, tenantID string) (*WechatPayConfig, error) {
	tenantSchema := "tenant_" + tenantID
	config, err := s.paymentConfigService.GetConfigWithSecrets(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	if config.Wechat == nil || !config.Wechat.Enabled {
		return nil, ErrPaymentNotEnabled
	}
	if config.Wechat.AppID == "" || config.Wechat.MchID == "" || config.Wechat.APIKey == "" {
		return nil, ErrPaymentNotConfigured
	}
	return config.Wechat, nil
}

// getHuifuConfig 获取汇付天下支付配置
func (s *PaymentService) getHuifuConfig(ctx context.Context, tenantID string) (*HuifuPayConfig, error) {
	tenantSchema := "tenant_" + tenantID
	s.log.Info("getHuifuConfig called", "tenant_id", tenantID, "tenant_schema", tenantSchema)

	config, err := s.paymentConfigService.GetConfigWithSecrets(ctx, tenantSchema)
	if err != nil {
		s.log.Error("GetConfig failed", "error", err, "tenant_schema", tenantSchema)
		return nil, err
	}

	s.log.Info("GetConfig result", "huifu_nil", config.Huifu == nil, "tenant_schema", tenantSchema)

	if config.Huifu == nil {
		s.log.Warn("Huifu config is nil", "tenant_schema", tenantSchema)
		return nil, ErrPaymentNotEnabled
	}

	if !config.Huifu.Enabled {
		s.log.Warn("Huifu config is disabled", "tenant_schema", tenantSchema)
		return nil, ErrPaymentNotEnabled
	}

	if config.Huifu.SysID == "" || config.Huifu.HuifuID == "" || config.Huifu.PrivateKey == "" {
		s.log.Warn("Huifu config incomplete", "sys_id_empty", config.Huifu.SysID == "", "huifu_id_empty", config.Huifu.HuifuID == "", "private_key_empty", config.Huifu.PrivateKey == "")
		return nil, ErrPaymentNotConfigured
	}

	s.log.Info("Huifu config valid", "sys_id", config.Huifu.SysID, "huifu_id", config.Huifu.HuifuID, "sub_appid", config.Huifu.SubAppID)
	return config.Huifu, nil
}

// CreatePayment creates a payment for an order
// Requirements 32.4: Initiate WeChat JSAPI payment
func (s *PaymentService) CreatePayment(ctx context.Context, tenantID string, req *models.CreatePaymentRequest) (*models.WechatJSAPIPaymentResponse, error) {
	s.log.Info("CreatePayment called", "tenant_id", tenantID, "order_id", req.OrderID, "open_id", req.OpenID)

	// 获取所有支付配置
	tenantSchema := "tenant_" + tenantID
	config, err := s.paymentConfigService.GetConfigWithSecrets(ctx, tenantSchema)
	if err != nil {
		s.log.Error("Failed to get payment config", "error", err, "tenant_id", tenantID)
		return nil, fmt.Errorf("获取支付配置失败: %w", err)
	}

	// 检查微信支付是否启用
	wechatEnabled := config.Wechat != nil && config.Wechat.Enabled
	huifuEnabled := config.Huifu != nil && config.Huifu.Enabled

	s.log.Info("Payment channels status",
		"tenant_id", tenantID,
		"wechat_enabled", wechatEnabled,
		"huifu_enabled", huifuEnabled,
	)

	// 根据启用状态选择支付通道
	if wechatEnabled {
		// 微信支付已启用，使用微信支付
		wechatConfig, wechatErr := s.getWechatConfig(ctx, tenantID)
		if wechatErr != nil || wechatConfig == nil {
			s.log.Error("WeChat enabled but config invalid", "error", wechatErr, "tenant_id", tenantID)
			return nil, fmt.Errorf("微信支付配置无效: %w", wechatErr)
		}

		s.log.Info("Using WeChat payment (enabled)", "tenant_id", tenantID)

		// Get order
		order, err := s.orderRepo.GetByID(ctx, tenantID, req.OrderID)
		if err != nil {
			return nil, ErrOrderNotFound
		}

		// Check order status
		if order.Status != models.OrderStatusPending {
			return nil, ErrOrderAlreadyPaid
		}

		// Create payment record
		payment := &models.PaymentRecord{
			ID:            uuid.New().String(),
			OrderID:       order.ID,
			OrderNo:       order.OrderNo,
			Amount:        order.PaidAmount,
			PaymentMethod: models.PaymentMethodWechat,
			Status:        models.PaymentStatusPending,
			OpenID:        req.OpenID,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		if err := s.paymentRepo.Create(ctx, tenantID, payment); err != nil {
			return nil, err
		}

		// Generate WeChat JSAPI payment parameters
		jsapiParams, err := s.generateJSAPIParams(wechatConfig, order.OrderNo, order.PaidAmount, req.OpenID)
		if err != nil {
			return nil, err
		}

		// Update payment with prepay_id
		if err := s.paymentRepo.UpdatePrepayID(ctx, tenantID, payment.ID, jsapiParams.Package); err != nil {
			s.log.Error("Failed to update prepay_id", "error", err)
		}

		s.log.Info("Payment created", "tenant_id", tenantID, "order_id", order.ID, "payment_id", payment.ID)

		return jsapiParams, nil

	} else if huifuEnabled {
		// 汇付支付已启用，使用汇付支付
		huifuConfig, huifuErr := s.getHuifuConfig(ctx, tenantID)
		if huifuErr != nil || huifuConfig == nil {
			s.log.Error("Huifu enabled but config invalid", "error", huifuErr, "tenant_id", tenantID)
			return nil, fmt.Errorf("汇付支付配置无效: %w", huifuErr)
		}

		s.log.Info("Using Huifu payment (enabled)", "tenant_id", tenantID)
		return s.createHuifuPayment(ctx, tenantID, req, huifuConfig)

	} else {
		// 没有启用任何支付通道
		s.log.Error("No payment channel enabled", "tenant_id", tenantID)
		return nil, fmt.Errorf("未启用任何支付通道，请在后台配置中启用微信支付或汇付支付")
	}
}

// CreatePaymentWithMultiMerchant creates a payment using multi-merchant routing
// Requirements 3.1, 3.2, 7.3, 7.4: Multi-merchant payment with risk control and random amount
func (s *PaymentService) CreatePaymentWithMultiMerchant(ctx context.Context, tenantID string, req *models.CreatePaymentRequest, clientIP string) (*models.WechatJSAPIPaymentResponse, error) {
	s.log.Info("CreatePaymentWithMultiMerchant called", "tenant_id", tenantID, "order_id", req.OrderID, "open_id", req.OpenID)

	// Check if multi-merchant services are configured
	if s.routerService == nil || s.merchantService == nil {
		s.log.Info("Multi-merchant services not configured, falling back to standard payment")
		return s.CreatePayment(ctx, tenantID, req)
	}

	// Get order
	order, err := s.orderRepo.GetByID(ctx, tenantID, req.OrderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	// Check order status
	if order.Status != models.OrderStatusPending {
		return nil, ErrOrderAlreadyPaid
	}

	// Requirements 3.1: Perform risk control checks
	if s.riskControlService != nil {
		riskReq := &tenantModels.PaymentRiskCheckRequest{
			UserID:       req.OpenID,
			OpenID:       req.OpenID,
			ClientIP:     clientIP,
			Amount:       order.PaidAmount,
			ProductName:  s.getOrderProductName(order),
			ProductCount: len(order.Items),
			PageViewTime: 10, // Default page view time
		}

		riskResult, err := s.riskControlService.PrePaymentCheck(ctx, tenantID, riskReq)
		if err != nil {
			s.log.Warn("Risk control check failed", "error", err)
			// Continue with payment even if risk check fails
		} else if !riskResult.Allowed {
			s.log.Warn("Payment blocked by risk control", "reasons", riskResult.Reasons)
			return nil, fmt.Errorf("支付风控限制: %s", strings.Join(riskResult.Reasons, "; "))
		}
	}

	// Requirements 7.3, 7.4: Calculate random amount if enabled
	originalAmount := order.PaidAmount
	actualAmount := originalAmount
	randomCents := 0

	if s.randomAmountService != nil {
		result, err := s.randomAmountService.CalculateRandomAmount(ctx, tenantID, order.ID, originalAmount)
		if err != nil {
			s.log.Warn("Failed to calculate random amount", "error", err)
			// Continue with original amount
		} else if result != nil && result.RandomCents != 0 {
			actualAmount = result.ActualAmount
			randomCents = result.RandomCents
			s.log.Info("Random amount applied", "original", originalAmount, "actual", actualAmount, "random_cents", randomCents)
		}
	}

	// Requirements 3.1: Select merchant account using router
	merchant, err := s.routerService.SelectMerchant(ctx, tenantID)
	if err != nil {
		s.log.Error("Failed to select merchant", "error", err)
		// Fall back to standard payment if no merchant available
		return s.CreatePayment(ctx, tenantID, req)
	}

	s.log.Info("Merchant selected", "merchant_id", merchant.ID, "mch_id", merchant.MchID)

	// Create payment record with merchant info
	// Requirements 3.2: Record which merchant account was used
	paymentRecord := &models.PaymentRecord{
		ID:             uuid.New().String(),
		OrderID:        order.ID,
		OrderNo:        order.OrderNo,
		Amount:         order.PaidAmount,
		OriginalAmount: originalAmount,
		ActualAmount:   actualAmount,
		RandomCents:    randomCents,
		PaymentMethod:  models.PaymentMethodWechat,
		Status:         models.PaymentStatusPending,
		OpenID:         req.OpenID,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.paymentRepo.Create(ctx, tenantID, paymentRecord); err != nil {
		return nil, err
	}

	// Update payment record with merchant account ID
	if err := s.paymentRepo.UpdateMerchantAccountID(ctx, tenantID, paymentRecord.ID, merchant.ID); err != nil {
		s.log.Warn("Failed to update merchant account ID", "error", err)
	}

	// Create payment using selected merchant
	jsapiParams, err := s.createPaymentWithMerchant(ctx, tenantID, order, paymentRecord, merchant, actualAmount, req.OpenID)
	if err != nil {
		// Record failure
		if s.monitorService != nil {
			s.monitorService.RecordPaymentResult(ctx, tenantID, merchant.ID, false, err.Error(), actualAmount)
		}
		return nil, err
	}

	// Requirements 3.2: Record user payment behavior
	if s.riskControlService != nil {
		s.riskControlService.RecordUserBehavior(ctx, tenantID, req.OpenID, clientIP, actualAmount)
	}

	s.log.Info("Multi-merchant payment created", "tenant_id", tenantID, "order_id", order.ID, "payment_id", paymentRecord.ID, "merchant_id", merchant.ID)

	return jsapiParams, nil
}

// createPaymentWithMerchant creates a payment using a specific merchant account
func (s *PaymentService) createPaymentWithMerchant(ctx context.Context, tenantID string, order *models.Order, paymentRecord *models.PaymentRecord, merchant *tenantModels.WechatMerchantAccount, amount float64, openID string) (*models.WechatJSAPIPaymentResponse, error) {
	// Build WeChat payment config from merchant account
	wechatConfig := &WechatPayConfig{
		AppID:       merchant.AppID,
		MchID:       merchant.MchID,
		APIKey:      merchant.APIKey,
		APIKeyV3:    merchant.APIKeyV3,
		SerialNo:    merchant.SerialNo,
		PrivateKey:  merchant.PrivateKey,
		Certificate: merchant.Certificate,
		NotifyURL:   merchant.NotifyURL,
	}

	// Generate WeChat JSAPI payment parameters
	jsapiParams, err := s.generateJSAPIParams(wechatConfig, order.OrderNo, amount, openID)
	if err != nil {
		return nil, err
	}

	// Update payment with prepay_id
	if err := s.paymentRepo.UpdatePrepayID(ctx, tenantID, paymentRecord.ID, jsapiParams.Package); err != nil {
		s.log.Error("Failed to update prepay_id", "error", err)
	}

	return jsapiParams, nil
}

// getOrderProductName gets the product name from order for risk control
func (s *PaymentService) getOrderProductName(order *models.Order) string {
	if len(order.Items) > 0 && order.Items[0].ProductName != "" {
		return order.Items[0].ProductName
	}
	return "商品"
}

// PaymentRetryResult represents the result of a payment retry attempt
type PaymentRetryResult struct {
	Success       bool                               `json:"success"`
	JSAPIParams   *models.WechatJSAPIPaymentResponse `json:"jsapi_params,omitempty"`
	MerchantID    string                             `json:"merchant_id"`
	AttemptNumber int                                `json:"attempt_number"`
	Error         string                             `json:"error,omitempty"`
}

// CreatePaymentWithRetry creates a payment with automatic retry on failure
// Requirements 3.3, 3.4, 3.5: Implement payment retry mechanism with merchant switching
func (s *PaymentService) CreatePaymentWithRetry(ctx context.Context, tenantID string, req *models.CreatePaymentRequest, clientIP string) (*models.WechatJSAPIPaymentResponse, error) {
	s.log.Info("CreatePaymentWithRetry called", "tenant_id", tenantID, "order_id", req.OrderID, "open_id", req.OpenID)

	// Check if multi-merchant services are configured
	if s.routerService == nil || s.merchantService == nil {
		s.log.Info("Multi-merchant services not configured, falling back to standard payment")
		return s.CreatePayment(ctx, tenantID, req)
	}

	// Get router configuration for max retry count
	maxRetries := 3 // Default max retries
	config, err := s.routerService.GetConfig(ctx, tenantID)
	if err == nil && config != nil && config.MaxRetryCount > 0 {
		maxRetries = config.MaxRetryCount
	}

	// Get order
	order, err := s.orderRepo.GetByID(ctx, tenantID, req.OrderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	// Check order status
	if order.Status != models.OrderStatusPending {
		return nil, ErrOrderAlreadyPaid
	}

	// Requirements 3.1: Perform risk control checks
	if s.riskControlService != nil {
		riskReq := &tenantModels.PaymentRiskCheckRequest{
			UserID:       req.OpenID,
			OpenID:       req.OpenID,
			ClientIP:     clientIP,
			Amount:       order.PaidAmount,
			ProductName:  s.getOrderProductName(order),
			ProductCount: len(order.Items),
			PageViewTime: 10,
		}

		riskResult, err := s.riskControlService.PrePaymentCheck(ctx, tenantID, riskReq)
		if err != nil {
			s.log.Warn("Risk control check failed", "error", err)
		} else if !riskResult.Allowed {
			s.log.Warn("Payment blocked by risk control", "reasons", riskResult.Reasons)
			return nil, fmt.Errorf("支付风控限制: %s", strings.Join(riskResult.Reasons, "; "))
		}
	}

	// Requirements 7.3, 7.4: Calculate random amount if enabled
	originalAmount := order.PaidAmount
	actualAmount := originalAmount
	randomCents := 0

	if s.randomAmountService != nil {
		result, err := s.randomAmountService.CalculateRandomAmount(ctx, tenantID, order.ID, originalAmount)
		if err != nil {
			s.log.Warn("Failed to calculate random amount", "error", err)
		} else if result != nil && result.RandomCents != 0 {
			actualAmount = result.ActualAmount
			randomCents = result.RandomCents
			s.log.Info("Random amount applied", "original", originalAmount, "actual", actualAmount, "random_cents", randomCents)

			// Requirements 7.3: Update order actual pay amount immediately to keep frontend consistent
			if err := s.orderRepo.UpdateOrderAmount(ctx, tenantID, order.ID, actualAmount); err != nil {
				s.log.Error("Failed to update order amount", "error", err)
				// Continue payment process even if update fails, but log error
			}
		}
	}

	// Track excluded merchants for retry
	var excludedMerchantIDs []string
	var lastError error
	var retryResults []PaymentRetryResult

	// Requirements 3.3, 3.4: Retry with different merchants up to max_retry_count
	for attempt := 1; attempt <= maxRetries; attempt++ {
		s.log.Info("Payment attempt", "attempt", attempt, "max_retries", maxRetries, "excluded_merchants", len(excludedMerchantIDs))

		// Select best merchant across all enabled channels (Priority: Huifu > Wechat)
		merchantInfo, err := s.routerService.SelectBestMerchant(ctx, tenantID, excludedMerchantIDs)
		if err != nil {
			s.log.Warn("Failed to select any available merchant", "attempt", attempt, "error", err)
			lastError = err
			retryResults = append(retryResults, PaymentRetryResult{
				Success:       false,
				AttemptNumber: attempt,
				Error:         err.Error(),
			})
			break // No more merchants available in any pool
		}

		// Channel type and specific account
		channelType := merchantInfo.Type
		var merchantID string
		var merchantMchID string
		var merchantAppID string

		if channelType == "huifu" {
			merchantID = merchantInfo.HuifuAccount.ID
			merchantMchID = merchantInfo.HuifuAccount.HuifuID
			merchantAppID = merchantInfo.HuifuAccount.SubAppID
		} else {
			merchantID = merchantInfo.WechatAccount.ID
			merchantMchID = merchantInfo.WechatAccount.MchID
			merchantAppID = merchantInfo.WechatAccount.AppID
		}

		s.log.Info("Merchant selected for attempt", "attempt", attempt, "channel", channelType, "merchant_id", merchantID, "mch_id", merchantMchID, "app_id", merchantAppID)

		// Create payment record
		paymentRecord := &models.PaymentRecord{
			ID:             uuid.New().String(),
			OrderID:        order.ID,
			OrderNo:        order.OrderNo,
			Amount:         order.PaidAmount,
			OriginalAmount: originalAmount,
			ActualAmount:   actualAmount,
			RandomCents:    randomCents,
			PaymentMethod:  models.PaymentMethodWechat, // Both Huifu and Wechat-Multi show as Wechat in MiniApp
			Status:         models.PaymentStatusPending,
			OpenID:         req.OpenID,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}

		if err := s.paymentRepo.Create(ctx, tenantID, paymentRecord); err != nil {
			s.log.Error("Failed to create payment record", "error", err)
			lastError = err
			continue
		}

		// Update payment record with merchant account ID and channel
		if err := s.paymentRepo.UpdateMerchantAccountID(ctx, tenantID, paymentRecord.ID, merchantID); err != nil {
			s.log.Warn("Failed to update merchant account ID", "error", err)
		}

		// Attempt payment with selected merchant
		var jsapiParams *models.WechatJSAPIPaymentResponse
		if channelType == "huifu" {
			// Convert HuifuMerchantAccount to HuifuPayConfig for existing method
			hConfig := &HuifuPayConfig{
				SysID:      merchantInfo.HuifuAccount.SysID,
				ProductID:  merchantInfo.HuifuAccount.ProductID,
				HuifuID:    merchantInfo.HuifuAccount.HuifuID,
				PrivateKey: merchantInfo.HuifuAccount.PrivateKey,
				PublicKey:  merchantInfo.HuifuAccount.PublicKey,
				NotifyURL:  merchantInfo.HuifuAccount.NotifyURL,
				SubAppID:   merchantInfo.HuifuAccount.SubAppID,
			}
			jsapiParams, err = s.createHuifuPayment(ctx, tenantID, req, hConfig)
		} else {
			jsapiParams, err = s.createPaymentWithMerchant(ctx, tenantID, order, paymentRecord, merchantInfo.WechatAccount, actualAmount, req.OpenID)
		}

		if err != nil {
			s.log.Warn("Payment attempt failed", "attempt", attempt, "channel", channelType, "merchant_id", merchantID, "error", err)

			// Record failure
			if s.monitorService != nil {
				s.monitorService.RecordPaymentResult(ctx, tenantID, merchantID, false, err.Error(), actualAmount)
			}

			// Update payment record as failed
			s.paymentRepo.UpdatePaymentFailed(ctx, tenantID, paymentRecord.ID, err.Error())

			// Add to excluded list for next retry
			excludedMerchantIDs = append(excludedMerchantIDs, merchantID)
			lastError = err

			retryResults = append(retryResults, PaymentRetryResult{
				Success:       false,
				MerchantID:    merchantID,
				AttemptNumber: attempt,
				Error:         err.Error(),
			})

			continue // Try next merchant
		}

		// Success!
		s.log.Info("Payment succeeded", "attempt", attempt, "merchant_id", merchantID, "payment_id", paymentRecord.ID)

		// Record success
		if s.monitorService != nil {
			s.monitorService.RecordPaymentResult(ctx, tenantID, merchantID, true, "", actualAmount)
		}

		// Record user payment behavior
		if s.riskControlService != nil {
			s.riskControlService.RecordUserBehavior(ctx, tenantID, req.OpenID, clientIP, actualAmount)
		}

		retryResults = append(retryResults, PaymentRetryResult{
			Success:       true,
			JSAPIParams:   jsapiParams,
			MerchantID:    merchantID,
			AttemptNumber: attempt,
		})

		// Log retry summary
		s.logRetrySummary(tenantID, order.ID, retryResults)

		return jsapiParams, nil
	}

	// All retries failed
	// Requirements 3.5: Return payment failure with appropriate error message
	s.log.Error("All payment attempts failed", "tenant_id", tenantID, "order_id", order.ID, "attempts", len(retryResults))
	s.logRetrySummary(tenantID, order.ID, retryResults)

	if lastError != nil {
		return nil, fmt.Errorf("支付失败，已尝试 %d 个商户号: %w", len(retryResults), lastError)
	}
	return nil, ErrPaymentFailed
}

// logRetrySummary logs a summary of retry attempts
// Requirements 3.6: Log all merchant selection and retry events for audit purposes
func (s *PaymentService) logRetrySummary(tenantID, orderID string, results []PaymentRetryResult) {
	successCount := 0
	failureCount := 0
	var merchantIDs []string

	for _, r := range results {
		if r.Success {
			successCount++
		} else {
			failureCount++
		}
		if r.MerchantID != "" {
			merchantIDs = append(merchantIDs, r.MerchantID)
		}
	}

	s.log.Info("Payment retry summary",
		"tenant_id", tenantID,
		"order_id", orderID,
		"total_attempts", len(results),
		"success_count", successCount,
		"failure_count", failureCount,
		"merchants_tried", merchantIDs,
	)
}

// GetMaxRetryCount returns the configured max retry count for a tenant
// Requirements 3.4: Limit retry attempts to configured maximum
func (s *PaymentService) GetMaxRetryCount(ctx context.Context, tenantID string) int {
	if s.routerService == nil {
		return 3 // Default
	}

	config, err := s.routerService.GetConfig(ctx, tenantID)
	if err != nil || config == nil {
		return 3 // Default
	}

	if config.MaxRetryCount <= 0 {
		return 3 // Default
	}

	return config.MaxRetryCount
}

// createHuifuPayment 使用汇付天下创建支付
func (s *PaymentService) createHuifuPayment(ctx context.Context, tenantID string, req *models.CreatePaymentRequest, huifuConfig *HuifuPayConfig) (*models.WechatJSAPIPaymentResponse, error) {
	s.log.Info("createHuifuPayment started", "tenant_id", tenantID, "order_id", req.OrderID, "open_id", req.OpenID)

	// Get order
	order, err := s.orderRepo.GetByID(ctx, tenantID, req.OrderID)
	if err != nil {
		s.log.Error("Failed to get order", "error", err, "order_id", req.OrderID)
		return nil, ErrOrderNotFound
	}
	s.log.Info("Order found", "order_no", order.OrderNo, "status", order.Status, "amount", order.PaidAmount)

	// Check order status
	if order.Status != models.OrderStatusPending {
		s.log.Warn("Order not pending", "status", order.Status)
		return nil, ErrOrderAlreadyPaid
	}

	// 生成随机零头（风控优化 Requirements 1.1, 5.1）
	originalAmount := order.PaidAmount
	actualAmount, randomCents := payment.ApplyRandomCents(originalAmount)
	s.log.Info("Random cents applied", "original_amount", originalAmount, "actual_amount", actualAmount, "random_cents", randomCents)

	// 获取商品名称用于生成差异化商品描述
	productName := "商品"
	if len(order.Items) > 0 && order.Items[0].ProductName != "" {
		productName = order.Items[0].ProductName
	}
	// 生成差异化商品描述（风控优化 Requirements 2.1, 2.2, 2.3）
	goodsDesc := payment.BuildGoodsDesc(productName)
	s.log.Info("Goods description built", "product_name", productName, "goods_desc", goodsDesc)

	// Create payment record with original and actual amounts (Requirements 1.2)
	paymentRecord := &models.PaymentRecord{
		ID:             uuid.New().String(),
		OrderID:        order.ID,
		OrderNo:        order.OrderNo,
		Amount:         order.PaidAmount,
		OriginalAmount: originalAmount,
		ActualAmount:   actualAmount,
		RandomCents:    randomCents,
		PaymentMethod:  models.PaymentMethodWechat, // 汇付走微信小程序支付
		Status:         models.PaymentStatusPending,
		OpenID:         req.OpenID,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.paymentRepo.Create(ctx, tenantID, paymentRecord); err != nil {
		s.log.Error("Failed to create payment record", "error", err)
		return nil, err
	}
	s.log.Info("Payment record created", "payment_id", paymentRecord.ID, "original_amount", originalAmount, "actual_amount", actualAmount, "random_cents", randomCents)

	// 创建汇付客户端
	s.log.Info("Creating Huifu client", "sys_id", huifuConfig.SysID, "huifu_id", huifuConfig.HuifuID, "sub_appid", huifuConfig.SubAppID)
	huifuClient := payment.NewHuifuClient(&payment.HuifuConfig{
		SysID:      huifuConfig.SysID,
		ProductID:  huifuConfig.ProductID,
		HuifuID:    huifuConfig.HuifuID,
		PrivateKey: huifuConfig.PrivateKey,
		PublicKey:  huifuConfig.PublicKey,
		NotifyURL:  huifuConfig.NotifyURL,
	})

	// 构建请求 - 使用 actualAmount（含随机零头）作为 trans_amt
	wxData := payment.BuildWxData(huifuConfig.SubAppID, req.OpenID)
	s.log.Info("Building JsPay request", "wx_data", wxData, "trans_amt", fmt.Sprintf("%.2f", actualAmount), "goods_desc", goodsDesc, "notify_url", huifuConfig.NotifyURL)

	jsPayReq := &payment.JsPayRequest{
		ReqDate:   payment.GetReqDate(),
		ReqSeqID:  payment.GenerateReqSeqID(),
		HuifuID:   huifuConfig.HuifuID,
		GoodsDesc: goodsDesc, // 使用差异化商品描述
		TradeType: "T_MINIAPP",
		TransAmt:  fmt.Sprintf("%.2f", actualAmount), // 使用实际支付金额（含随机零头）
		WxData:    wxData,
		NotifyURL: huifuConfig.NotifyURL,
		Remark:    order.OrderNo,
	}
	s.log.Info("JsPay request built", "req_date", jsPayReq.ReqDate, "req_seq_id", jsPayReq.ReqSeqID, "trade_type", jsPayReq.TradeType, "trans_amt", jsPayReq.TransAmt)

	// 调用汇付接口
	s.log.Info("Calling Huifu JsPay API...")
	respData, payInfo, err := huifuClient.JsPay(ctx, jsPayReq)
	if err != nil {
		s.log.Error("Huifu JsPay failed", "error", err, "order_no", order.OrderNo, "resp_data", respData)
		return nil, fmt.Errorf("汇付支付失败: %w", err)
	}
	s.log.Info("Huifu JsPay response", "resp_code", respData.RespCode, "resp_desc", respData.RespDesc, "hf_seq_id", respData.HfSeqID, "trans_stat", respData.TransStat)

	// 更新支付记录
	if respData != nil {
		if err := s.paymentRepo.UpdatePrepayID(ctx, tenantID, paymentRecord.ID, respData.HfSeqID); err != nil {
			s.log.Error("Failed to update prepay_id", "error", err)
		}
	}

	s.log.Info("Huifu payment created", "tenant_id", tenantID, "order_id", order.ID, "payment_id", paymentRecord.ID, "hf_seq_id", respData.HfSeqID, "original_amount", originalAmount, "actual_amount", actualAmount)

	// 返回小程序支付参数
	if payInfo != nil {
		s.log.Info("Returning pay info", "app_id", payInfo.AppID, "package", payInfo.Package)
		return &models.WechatJSAPIPaymentResponse{
			AppID:     payInfo.AppID,
			TimeStamp: payInfo.TimeStamp,
			NonceStr:  payInfo.NonceStr,
			Package:   payInfo.Package,
			SignType:  payInfo.SignType,
			PaySign:   payInfo.PaySign,
		}, nil
	}

	s.log.Error("Huifu JsPay returned nil payInfo", "resp_data", respData)
	return nil, fmt.Errorf("汇付支付返回数据异常")
}

// generateJSAPIParams generates WeChat JSAPI payment parameters
func (s *PaymentService) generateJSAPIParams(config *WechatPayConfig, orderNo string, amount float64, openID string) (*models.WechatJSAPIPaymentResponse, error) {
	// 调用微信 JSAPI 下单接口获取 prepay_id
	prepayID, err := s.createWechatJSAPIOrder(config, orderNo, amount, openID)
	if err != nil {
		s.log.Error("Failed to create WeChat JSAPI order", "error", err, "order_no", orderNo)
		return nil, fmt.Errorf("微信下单失败: %w", err)
	}

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonceStr := generateNonceStr()
	packageStr := fmt.Sprintf("prepay_id=%s", prepayID)

	// 使用 RSA 签名 (API v3)
	if config.PrivateKey != "" {
		signStr := fmt.Sprintf("%s\n%s\n%s\n%s\n", config.AppID, timestamp, nonceStr, packageStr)
		paySign, err := s.signWithRSA(config.PrivateKey, signStr)
		if err != nil {
			s.log.Error("Failed to sign with RSA", "error", err)
			return nil, fmt.Errorf("签名失败: %w", err)
		}

		return &models.WechatJSAPIPaymentResponse{
			AppID:     config.AppID,
			TimeStamp: timestamp,
			NonceStr:  nonceStr,
			Package:   packageStr,
			SignType:  "RSA",
			PaySign:   paySign,
		}, nil
	}

	// 回退到 MD5 签名 (API v2)
	params := map[string]string{
		"appId":     config.AppID,
		"timeStamp": timestamp,
		"nonceStr":  nonceStr,
		"package":   packageStr,
		"signType":  "MD5",
	}
	paySign := s.generateSign(params, config.APIKey)

	return &models.WechatJSAPIPaymentResponse{
		AppID:     config.AppID,
		TimeStamp: timestamp,
		NonceStr:  nonceStr,
		Package:   packageStr,
		SignType:  "MD5",
		PaySign:   paySign,
	}, nil
}

// createWechatJSAPIOrder 调用微信 JSAPI 下单接口
func (s *PaymentService) createWechatJSAPIOrder(config *WechatPayConfig, orderNo string, amount float64, openID string) (string, error) {
	url := "https://api.mch.weixin.qq.com/v3/pay/transactions/jsapi"

	// 构建请求体
	reqBody := map[string]interface{}{
		"appid":        config.AppID,
		"mchid":        config.MchID,
		"description":  fmt.Sprintf("订单%s", orderNo),
		"out_trade_no": orderNo,
		"notify_url":   config.NotifyURL,
		"amount": map[string]interface{}{
			"total":    int(math.Round(amount * 100)), // 转换为分
			"currency": "CNY",
		},
		"payer": map[string]string{
			"openid": openID,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request failed: %w", err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// 生成 Authorization 头
	auth, err := s.generateWechatAuth(config, "POST", "/v3/pay/transactions/jsapi", string(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("generate auth failed: %w", err)
	}
	req.Header.Set("Authorization", auth)

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		s.log.Error("WeChat JSAPI request failed", "error", err, "order_no", orderNo)
		return "", fmt.Errorf("send request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		s.log.Error("Failed to read WeChat JSAPI response", "error", err, "order_no", orderNo)
		return "", fmt.Errorf("read response failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		s.log.Error("WeChat API error response",
			"status", resp.StatusCode,
			"body", string(respBody),
			"order_no", orderNo,
			"mchid", config.MchID,
			"appid", config.AppID,
		)
		return "", fmt.Errorf("WeChat API error: %s", string(respBody))
	}

	// 解析响应
	var result struct {
		PrepayID string `json:"prepay_id"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("unmarshal response failed: %w", err)
	}

	if result.PrepayID == "" {
		return "", errors.New("prepay_id is empty")
	}

	return result.PrepayID, nil
}

// generateWechatAuth 生成微信支付 API v3 Authorization 头
func (s *PaymentService) generateWechatAuth(config *WechatPayConfig, method, urlPath, body string) (string, error) {
	timestamp := time.Now().Unix()
	nonceStr := generateNonceStr()

	// 构建签名串
	signStr := fmt.Sprintf("%s\n%s\n%d\n%s\n%s\n", method, urlPath, timestamp, nonceStr, body)

	// 使用私钥签名
	signature, err := s.signWithRSA(config.PrivateKey, signStr)
	if err != nil {
		return "", err
	}

	// 构建 Authorization 头
	auth := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%d",serial_no="%s"`,
		config.MchID, nonceStr, signature, timestamp, config.SerialNo)

	return auth, nil
}

// signWithRSA 使用 RSA 私钥签名
func (s *PaymentService) signWithRSA(privateKeyPEM, message string) (string, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		s.log.Error("Failed to decode PEM block from private key", "key_len", len(privateKeyPEM))
		return "", errors.New("failed to decode PEM block, please check private key format")
	}

	var privateKey *rsa.PrivateKey
	var err error

	// 尝试 PKCS8 格式
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		s.log.Debug("Parsing as PKCS8 failed, trying PKCS1", "error", err)
		// 尝试 PKCS1 格式
		privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			s.log.Error("Failed to parse private key as PKCS1 or PKCS8", "error", err)
			return "", fmt.Errorf("failed to parse private key: %w", err)
		}
	} else {
		var ok bool
		privateKey, ok = key.(*rsa.PrivateKey)
		if !ok {
			return "", errors.New("private key is not RSA key")
		}
	}

	// SHA256 哈希
	hash := sha256.Sum256([]byte(message))

	// RSA 签名
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", fmt.Errorf("sign failed: %w", err)
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// generateSign generates MD5 signature for WeChat payment
func (s *PaymentService) generateSign(params map[string]string, apiKey string) string {
	// Sort keys
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build string
	var builder strings.Builder
	for _, k := range keys {
		if params[k] != "" {
			builder.WriteString(k)
			builder.WriteString("=")
			builder.WriteString(params[k])
			builder.WriteString("&")
		}
	}
	builder.WriteString("key=")
	builder.WriteString(apiKey)

	// MD5 hash
	hash := md5.Sum([]byte(builder.String()))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// generateNonceStr generates a random string
func generateNonceStr() string {
	return uuid.New().String()[:32]
}

// HandlePaymentNotify handles WeChat payment callback
// Requirements 32.5: Handle payment callback and update order status
func (s *PaymentService) HandlePaymentNotify(ctx context.Context, tenantID string, notify *models.WechatPaymentNotify) error {
	// Verify notification (in production, verify signature)
	if notify.ReturnCode != "SUCCESS" || notify.ResultCode != "SUCCESS" {
		return ErrPaymentFailed
	}

	// Get order by order number
	order, err := s.orderRepo.GetByOrderNo(ctx, tenantID, notify.OutTradeNo)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check if already paid
	if order.Status != models.OrderStatusPending {
		s.log.Info("Order already processed", "order_no", notify.OutTradeNo)
		return nil
	}

	// Get payment record
	payment, err := s.paymentRepo.GetByOrderID(ctx, tenantID, order.ID)
	if err != nil {
		return ErrPaymentNotFound
	}

	// Update payment record
	now := time.Now()
	payment.TransactionID = notify.TransactionID
	payment.Status = models.PaymentStatusSuccess
	payment.PaidAt = &now
	payment.UpdatedAt = now

	if err := s.paymentRepo.UpdatePaymentSuccess(ctx, tenantID, payment.ID, notify.TransactionID); err != nil {
		return err
	}

	// Update order status
	paidAmount := float64(notify.TotalFee) / 100 // Convert from cents
	if err := s.orderRepo.UpdatePayment(ctx, tenantID, order.ID, string(models.PaymentMethodWechat), notify.TransactionID, paidAmount); err != nil {
		return err
	}

	// Consume stock locks
	if err := s.orderRepo.ConsumeStockLocks(ctx, tenantID, order.ID); err != nil {
		s.log.Error("Failed to consume stock locks", "error", err)
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    order.ID,
		FromStatus: models.OrderStatusPending,
		ToStatus:   models.OrderStatusPaid,
		Remark:     fmt.Sprintf("Payment received, transaction: %s", notify.TransactionID),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Calculate and distribute commission if order has promoter
	// Use paidAmount from callback (not stale order.PaidAmount) for accurate commission
	if order.PromoterID != "" {
		distributionSvc := NewDistributionService(s.db, s.log)
		if _, err := distributionSvc.CalculateOrderBrokerage(ctx, tenantID, order.ID, paidAmount, order.PromoterID); err != nil {
			s.log.Error("Failed to calculate commission", "error", err, "order_id", order.ID, "promoter_id", order.PromoterID)
		}
	}

	// 上报订单信息到微信（满足小程序发货信息管理要求）
	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.log.Error("panic in uploadOrderToWechat goroutine", "recover", r)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s.uploadOrderToWechat(ctx, tenantID, order, payment.OpenID)
	}()

	// Requirements 2.2: Push sales data update via WebSocket after payment
	s.triggerPaymentSuccess(ctx, tenantID, order, paidAmount)

	s.log.Info("Payment successful", "tenant_id", tenantID, "order_id", order.ID, "transaction_id", notify.TransactionID)

	return nil
}

// GetPaymentByOrderID gets payment record by order ID
func (s *PaymentService) GetPaymentByOrderID(ctx context.Context, tenantID, orderID string) (*models.PaymentRecord, error) {
	return s.paymentRepo.GetByOrderID(ctx, tenantID, orderID)
}

// HandleHuifuNotifyPublic handles Huifu payment callback for public endpoint
// It finds the tenant by querying all tenant schemas for the order
func (s *PaymentService) HandleHuifuNotifyPublic(ctx context.Context, tenantID string, body []byte) error {
	s.log.Info("HandleHuifuNotifyPublic called", "body_length", len(body), "tenant_id", tenantID)

	// 解析通知数据 - 支持 JSON 和 form-urlencoded 两种格式
	var respCode, transStat, remark, reqSeqID, hfSeqID, payAmt string

	bodyStr := string(body)

	// 检查是否是 form-urlencoded 格式 (包含 & 和 =)
	if strings.Contains(bodyStr, "&") && strings.Contains(bodyStr, "=") {
		s.log.Info("Parsing as form-urlencoded")
		// 解析 form-urlencoded
		values, err := url.ParseQuery(bodyStr)
		if err != nil {
			s.log.Error("Failed to parse form data", "error", err)
			return fmt.Errorf("parse form data failed: %w", err)
		}

		respCode = values.Get("resp_code")

		// resp_data 是 JSON 字符串
		respDataStr := values.Get("resp_data")
		if respDataStr != "" {
			var respData struct {
				Remark    string `json:"remark"`
				ReqSeqID  string `json:"req_seq_id"`
				TransStat string `json:"trans_stat"`
				HfSeqID   string `json:"hf_seq_id"`
				PayAmt    string `json:"pay_amt"`
			}
			if err := json.Unmarshal([]byte(respDataStr), &respData); err != nil {
				s.log.Error("Failed to parse resp_data JSON", "error", err, "resp_data", respDataStr)
				return fmt.Errorf("parse resp_data failed: %w", err)
			}
			transStat = respData.TransStat
			remark = respData.Remark
			reqSeqID = respData.ReqSeqID
			hfSeqID = respData.HfSeqID
			payAmt = respData.PayAmt
		}
	} else {
		s.log.Info("Parsing as JSON")
		// 尝试 JSON 解析
		var notifyData struct {
			RespCode string `json:"resp_code"`
			RespData struct {
				Remark    string `json:"remark"`
				ReqSeqID  string `json:"req_seq_id"`
				TransStat string `json:"trans_stat"`
				HfSeqID   string `json:"hf_seq_id"`
				PayAmt    string `json:"pay_amt"`
			} `json:"resp_data"`
		}
		if err := json.Unmarshal(body, &notifyData); err != nil {
			s.log.Error("Failed to parse notify JSON", "error", err)
			return fmt.Errorf("parse notify failed: %w", err)
		}
		respCode = notifyData.RespCode
		transStat = notifyData.RespData.TransStat
		remark = notifyData.RespData.Remark
		reqSeqID = notifyData.RespData.ReqSeqID
		hfSeqID = notifyData.RespData.HfSeqID
		payAmt = notifyData.RespData.PayAmt
	}

	s.log.Info("Huifu notify parsed", "resp_code", respCode, "trans_stat", transStat, "remark", remark, "hf_seq_id", hfSeqID)

	// 检查交易状态
	if transStat != "S" {
		s.log.Info("Huifu payment not success", "trans_stat", transStat)
		return nil
	}

	// 从 remark 获取订单号
	orderNo := remark
	if orderNo == "" {
		orderNo = reqSeqID
	}
	s.log.Info("Looking for order", "order_no", orderNo, "hf_seq_id", hfSeqID, "req_seq_id", reqSeqID)

	// 如果没有 tenantID，需要查询所有租户 schema 找到订单
	if tenantID == "" {
		// 1. 尝试通过 order_no 查找
		schemas, err := s.db.Pool().Query(ctx, `
			SELECT schema_name FROM information_schema.schemata
			WHERE schema_name LIKE 'tenant_%'
		`)
		if err != nil {
			s.log.Error("Failed to list schemas", "error", err)
			return fmt.Errorf("list schemas failed: %w", err)
		}
		defer schemas.Close()

		// 缓存 schema 列表以供 fallback 使用
		var schemaList []string

		for schemas.Next() {
			var schemaName string
			if err := schemas.Scan(&schemaName); err != nil {
				continue
			}

			// SECURITY: Validate schema name to prevent SQL injection
			if err := validateSchemaName(schemaName); err != nil {
				s.log.Warn("Invalid schema name detected, skipping", "schema", schemaName, "error", err)
				continue
			}

			schemaList = append(schemaList, schemaName)

			// 尝试在这个 schema 中查找订单 (By OrderNo)
			var orderID string
			err := s.db.Pool().QueryRow(ctx, fmt.Sprintf(`
				SELECT id FROM %s.orders WHERE order_no = $1
			`, schemaName), orderNo).Scan(&orderID)
			if err == nil {
				// 找到订单，提取 tenantID
				tenantID = schemaName[7:] // 去掉 "tenant_" 前缀
				s.log.Info("Found order in schema by order_no", "schema", schemaName, "tenant_id", tenantID, "order_id", orderID)
				break
			}
		}

		// 2. Fallback: 如果通过 order_no 找不到，尝试通过 prepay_id (hf_seq_id) 查找
		// 当 remark 丢失或者 order_no 与 req_seq_id 不一致时，这种方式很有效
		if tenantID == "" && hfSeqID != "" {
			s.log.Info("Order not found by order_no, trying fallback with hf_seq_id", "hf_seq_id", hfSeqID)

			for _, schemaName := range schemaList {
				// 这是一个简化的查找，实际上我们需要调用 repository 的方法
				// 但由于我们不知道 tenant_id，无法直接实例化 repo，所以这里直接用 SQL 或者由 repo 提供跨租户查找能力
				// 为了保持架构整洁，我们暂时在这里手动查询 payment_records

				var paymentID, orderID, pTenantID string
				// 这里假设每个租户的表结构一致
				err := s.db.Pool().QueryRow(ctx, fmt.Sprintf(`
					SELECT id, order_id FROM %s.payment_records WHERE prepay_id = $1
				`, schemaName), hfSeqID).Scan(&paymentID, &orderID)

				if err == nil {
					pTenantID = schemaName[7:]
					s.log.Info("Found payment record by hf_seq_id", "schema", schemaName, "payment_id", paymentID, "order_id", orderID)

					// 既然通过 prepay_id 找到了，我们需要反查 order_no 来修正后续流程
					var correctOrderNo string
					err = s.db.Pool().QueryRow(ctx, fmt.Sprintf(`
						SELECT order_no FROM %s.orders WHERE id = $1
					`, schemaName), orderID).Scan(&correctOrderNo)

					if err == nil {
						tenantID = pTenantID
						orderNo = correctOrderNo
						s.log.Info("Resolved correct order_no from fallback", "original_order_no", remark, "req_seq_id", reqSeqID, "correct_order_no", orderNo)
						break
					}
				}
			}
		}
	}

	if tenantID == "" {
		s.log.Error("Could not find tenant for order", "order_no", orderNo, "hf_seq_id", hfSeqID)
		return fmt.Errorf("tenant not found for order: %s", orderNo)
	}

	// 直接在这里处理支付成功逻辑，避免再次解析
	return s.processHuifuPaymentSuccess(ctx, tenantID, orderNo, hfSeqID, payAmt)
}

// Helper to fetch user info and trigger callback after success
func (s *PaymentService) triggerPaymentSuccess(ctx context.Context, tenantID string, order *models.Order, paidAmount float64) {
	schema := database.GetSchemaName(tenantID)
	var nickname, avatar string
	err := s.db.Pool().QueryRow(ctx, fmt.Sprintf(`SELECT COALESCE(NULLIF(TRIM(nickname), ''), '某用户'), COALESCE(avatar, '') FROM %s.members WHERE id = $1`, schema), order.MemberID).Scan(&nickname, &avatar)
	if err != nil {
		s.log.Warn("Failed to fetch user info for broadcast", "error", err, "user_id", order.MemberID)
		nickname = "某用户"
	}
	s.callPaymentSuccessCallback(tenantID, order.RoomID, paidAmount, 1, order, nickname, avatar)
}

// HandlePaymentNotifyPublic handles WeChat payment callback for public endpoint
// It finds the tenant by querying all tenant schemas for the order
func (s *PaymentService) HandlePaymentNotifyPublic(ctx context.Context, tenantID string, notify *models.WechatPaymentNotify) error {
	s.log.Info("HandlePaymentNotifyPublic called", "tenant_id", tenantID, "out_trade_no", notify.OutTradeNo)

	// 如果没有 tenantID，需要查询所有租户 schema 找到订单
	if tenantID == "" {
		// 1. 尝试通过 out_trade_no 查找
		schemas, err := s.db.Pool().Query(ctx, `
			SELECT schema_name FROM information_schema.schemata
			WHERE schema_name LIKE 'tenant_%'
		`)
		if err != nil {
			s.log.Error("Failed to list schemas", "error", err)
			return fmt.Errorf("list schemas failed: %w", err)
		}
		defer schemas.Close()

		for schemas.Next() {
			var schemaName string
			if err := schemas.Scan(&schemaName); err != nil {
				continue
			}

			// SECURITY: Validate schema name to prevent SQL injection
			if err := validateSchemaName(schemaName); err != nil {
				s.log.Warn("Invalid schema name detected, skipping", "schema", schemaName, "error", err)
				continue
			}

			// 尝试在这个 schema 中查找订单
			var orderID string
			err := s.db.Pool().QueryRow(ctx, fmt.Sprintf(`
				SELECT id FROM %s.orders WHERE order_no = $1
			`, schemaName), notify.OutTradeNo).Scan(&orderID)
			if err == nil {
				// 找到订单，提取 tenantID
				tenantID = schemaName[7:] // 去掉 "tenant_" 前缀
				s.log.Info("Found order in schema", "schema", schemaName, "tenant_id", tenantID, "order_id", orderID)
				break
			}
		}
	}

	if tenantID == "" {
		s.log.Error("Could not find tenant for order", "out_trade_no", notify.OutTradeNo)
		// 为了防止微信一直重试，这里也许应该返回 nil? 但为了让运维知道有错，还是返回 error 吧
		return fmt.Errorf("tenant not found for order: %s", notify.OutTradeNo)
	}

	// 找到 tenantID 后，调用标准的处理流程
	return s.HandlePaymentNotify(ctx, tenantID, notify)
}

// HandleHuifuNotify handles Huifu payment callback
func (s *PaymentService) HandleHuifuNotify(ctx context.Context, tenantID string, body []byte) error {
	// 获取汇付配置
	huifuConfig, err := s.getHuifuConfig(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("get huifu config failed: %w", err)
	}

	// 创建汇付客户端
	huifuClient := payment.NewHuifuClient(&payment.HuifuConfig{
		SysID:      huifuConfig.SysID,
		ProductID:  huifuConfig.ProductID,
		HuifuID:    huifuConfig.HuifuID,
		PrivateKey: huifuConfig.PrivateKey,
		PublicKey:  huifuConfig.PublicKey,
		NotifyURL:  huifuConfig.NotifyURL,
	})

	// 解析通知
	notifyData, err := huifuClient.ParseNotify(body)
	if err != nil {
		return fmt.Errorf("parse notify failed: %w", err)
	}

	// 检查交易状态
	if notifyData.TransStat != "S" {
		s.log.Info("Huifu payment not success", "trans_stat", notifyData.TransStat, "req_seq_id", notifyData.ReqSeqID)
		return nil
	}

	// 从 remark 获取订单号
	orderNo := notifyData.Remark
	if orderNo == "" {
		orderNo = notifyData.ReqSeqID
	}

	// Get order by order number
	order, err := s.orderRepo.GetByOrderNo(ctx, tenantID, orderNo)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check if already paid
	if order.Status != models.OrderStatusPending {
		s.log.Info("Order already processed", "order_no", orderNo)
		return nil
	}

	// Get payment record
	paymentRecord, err := s.paymentRepo.GetByOrderID(ctx, tenantID, order.ID)
	if err != nil {
		return ErrPaymentNotFound
	}

	// Update payment record
	now := time.Now()
	paymentRecord.TransactionID = notifyData.HfSeqID
	paymentRecord.Status = models.PaymentStatusSuccess
	paymentRecord.PaidAt = &now
	paymentRecord.UpdatedAt = now

	if err := s.paymentRepo.UpdatePaymentSuccess(ctx, tenantID, paymentRecord.ID, notifyData.HfSeqID); err != nil {
		return err
	}

	// 使用原始订单金额更新订单状态（Requirements 1.3）
	// 如果支付记录中有 OriginalAmount，使用它；否则使用订单的 PaidAmount
	paidAmount := order.PaidAmount
	if paymentRecord.OriginalAmount > 0 {
		paidAmount = paymentRecord.OriginalAmount
		s.log.Info("Using original amount for order update", "original_amount", paidAmount, "actual_amount", paymentRecord.ActualAmount)
	}

	// Update order status
	if err := s.orderRepo.UpdatePayment(ctx, tenantID, order.ID, string(models.PaymentMethodWechat), notifyData.HfSeqID, paidAmount); err != nil {
		return err
	}

	// Consume stock locks
	if err := s.orderRepo.ConsumeStockLocks(ctx, tenantID, order.ID); err != nil {
		s.log.Error("Failed to consume stock locks", "error", err)
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    order.ID,
		FromStatus: models.OrderStatusPending,
		ToStatus:   models.OrderStatusPaid,
		Remark:     fmt.Sprintf("Huifu payment received, transaction: %s", notifyData.HfSeqID),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Calculate and distribute commission if order has promoter
	// Use paidAmount (not stale order.PaidAmount) for accurate commission
	if order.PromoterID != "" {
		distributionSvc := NewDistributionService(s.db, s.log)
		if _, err := distributionSvc.CalculateOrderBrokerage(ctx, tenantID, order.ID, paidAmount, order.PromoterID); err != nil {
			s.log.Error("Failed to calculate commission", "error", err, "order_id", order.ID, "promoter_id", order.PromoterID)
		}
	}

	// 上报订单信息到微信（满足小程序发货信息管理要求）
	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.log.Error("panic in uploadOrderToWechat goroutine", "recover", r)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s.uploadOrderToWechat(ctx, tenantID, order, paymentRecord.OpenID)
	}()

	// Requirements 2.2: Push sales data update via WebSocket after payment
	s.triggerPaymentSuccess(ctx, tenantID, order, paidAmount)

	s.log.Info("Huifu payment successful", "tenant_id", tenantID, "order_id", order.ID, "transaction_id", notifyData.HfSeqID)

	return nil
}

// processHuifuPaymentSuccess 处理汇付支付成功（已解析好的数据）
func (s *PaymentService) processHuifuPaymentSuccess(ctx context.Context, tenantID, orderNo, hfSeqID, payAmtStr string) error {
	s.log.Info("Processing Huifu payment success", "tenant_id", tenantID, "order_no", orderNo, "hf_seq_id", hfSeqID)

	// Get order by order number
	order, err := s.orderRepo.GetByOrderNo(ctx, tenantID, orderNo)
	if err != nil {
		s.log.Error("Order not found", "order_no", orderNo, "error", err)
		return ErrOrderNotFound
	}

	// Check if already paid
	if order.Status != models.OrderStatusPending {
		s.log.Info("Order already processed", "order_no", orderNo, "status", order.Status)
		return nil
	}

	// Get payment record
	paymentRecord, err := s.paymentRepo.GetByOrderID(ctx, tenantID, order.ID)
	if err != nil {
		s.log.Error("Payment record not found", "order_id", order.ID, "error", err)
		return ErrPaymentNotFound
	}

	// Update payment record
	now := time.Now()
	paymentRecord.TransactionID = hfSeqID
	paymentRecord.Status = models.PaymentStatusSuccess
	paymentRecord.PaidAt = &now
	paymentRecord.UpdatedAt = now

	if err := s.paymentRepo.UpdatePaymentSuccess(ctx, tenantID, paymentRecord.ID, hfSeqID); err != nil {
		s.log.Error("Failed to update payment record", "error", err)
		return err
	}

	// 使用原始订单金额更新订单状态（Requirements 1.3）
	// 如果支付记录中有 OriginalAmount，使用它；否则使用订单的 PaidAmount
	paidAmount := order.PaidAmount
	if paymentRecord.OriginalAmount > 0 {
		paidAmount = paymentRecord.OriginalAmount
		s.log.Info("Using original amount for order update", "original_amount", paidAmount, "actual_amount", paymentRecord.ActualAmount)
	}

	// Update order status
	if err := s.orderRepo.UpdatePayment(ctx, tenantID, order.ID, string(models.PaymentMethodWechat), hfSeqID, paidAmount); err != nil {
		s.log.Error("Failed to update order", "error", err)
		return err
	}

	// Consume stock locks
	if err := s.orderRepo.ConsumeStockLocks(ctx, tenantID, order.ID); err != nil {
		s.log.Error("Failed to consume stock locks", "error", err)
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    order.ID,
		FromStatus: models.OrderStatusPending,
		ToStatus:   models.OrderStatusPaid,
		Remark:     fmt.Sprintf("Huifu payment received, transaction: %s", hfSeqID),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Calculate and distribute commission if order has promoter
	// Use paidAmount (not stale order.PaidAmount) for accurate commission
	if order.PromoterID != "" {
		distributionSvc := NewDistributionService(s.db, s.log)
		if _, err := distributionSvc.CalculateOrderBrokerage(ctx, tenantID, order.ID, paidAmount, order.PromoterID); err != nil {
			s.log.Error("Failed to calculate commission", "error", err, "order_id", order.ID, "promoter_id", order.PromoterID)
		}
	}

	// 上报订单信息到微信（满足小程序发货信息管理要求）
	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.log.Error("panic in uploadOrderToWechat goroutine", "recover", r)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s.uploadOrderToWechat(ctx, tenantID, order, paymentRecord.OpenID)
	}()

	// Requirements 2.2: Push sales data update via WebSocket after payment
	s.triggerPaymentSuccess(ctx, tenantID, order, paidAmount)

	s.log.Info("Huifu payment processed successfully", "tenant_id", tenantID, "order_id", order.ID, "transaction_id", hfSeqID)

	return nil
}

// uploadOrderToWechat 异步上报订单信息到微信
func (s *PaymentService) uploadOrderToWechat(ctx context.Context, tenantID string, order *models.Order, openID string) {
	tenantSchema := "tenant_" + tenantID
	wechatOrderSvc := NewWechatOrderService(s.db, s.log)

	// 获取订单商品描述
	itemDesc := "商品"
	if len(order.Items) > 0 {
		itemDesc = order.Items[0].ProductName
		if len(order.Items) > 1 {
			itemDesc += fmt.Sprintf(" 等%d件商品", len(order.Items))
		}
	}

	// 构建发货信息请求（虚拟发货，表示订单已确认）
	req := &WechatShippingRequest{
		OrderKey: OrderKey{
			OrderNumberType: 2, // 使用商户订单号
			OutTradeNo:      order.OrderNo,
			Mchid:           "", // 汇付模式下不需要
		},
		LogisticsType: 3, // 先标记为虚拟商品（待发货时再更新为实体物流）
		DeliveryMode:  1, // 统一发货
		ShippingList: []ShippingItem{
			{
				ItemDesc: itemDesc,
			},
		},
		UploadTime: time.Now().Format(time.RFC3339),
		Payer: Payer{
			OpenID: openID,
		},
	}

	if err := wechatOrderSvc.UploadShippingInfo(ctx, tenantSchema, req); err != nil {
		s.log.Error("上报订单信息到微信失败", "error", err, "order_id", order.ID)
	} else {
		s.log.Info("上报订单信息到微信成功", "order_id", order.ID)
	}
}

// GetUserOpenID 根据用户ID获取openid
func (s *PaymentService) GetUserOpenID(ctx context.Context, tenantID, userID string) (string, error) {
	tenantSchema := "tenant_" + tenantID
	query := fmt.Sprintf(`SELECT COALESCE(openid, '') FROM %s.members WHERE id = $1`, tenantSchema)

	var openID string
	err := s.db.Pool().QueryRow(ctx, query, userID).Scan(&openID)
	if err != nil {
		s.log.Warn("Failed to get user openid", "error", err, "user_id", userID)
		return "", err
	}

	return openID, nil
}
