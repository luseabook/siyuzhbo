package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	tenantModels "live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// PaymentCallbackService handles payment callback processing with multi-merchant support
// Requirements 4.1-4.5: Handle payment callbacks from multiple merchant accounts
type PaymentCallbackService struct {
	db              *database.PostgresPool
	paymentRepo     *repository.PaymentRepository
	orderRepo       *repository.OrderRepository
	merchantService *MerchantAccountService
	monitorService  *MerchantMonitorService
	log             *logger.Logger
	// Callback for sales update push
	onPaymentSuccess func(tenantID, roomID string, salesAmount float64, orderCount int)
}

// Callback errors
var (
	ErrCallbackVerifyFailed   = errors.New("callback signature verification failed")
	ErrCallbackMerchantNotFound = errors.New("merchant account not found for callback")
	ErrCallbackInvalidMchID   = errors.New("invalid mch_id in callback")
)

// NewPaymentCallbackService creates a new PaymentCallbackService
func NewPaymentCallbackService(
	db *database.PostgresPool,
	merchantService *MerchantAccountService,
	monitorService *MerchantMonitorService,
	log *logger.Logger,
) *PaymentCallbackService {
	return &PaymentCallbackService{
		db:              db,
		paymentRepo:     repository.NewPaymentRepository(db),
		orderRepo:       repository.NewOrderRepository(db),
		merchantService: merchantService,
		monitorService:  monitorService,
		log:             log,
	}
}

// SetPaymentSuccessCallback sets the callback for payment success events
func (s *PaymentCallbackService) SetPaymentSuccessCallback(callback func(tenantID, roomID string, salesAmount float64, orderCount int)) {
	s.onPaymentSuccess = callback
}


// HandleMultiMerchantNotify handles WeChat payment callback with multi-merchant support
// Requirements 4.1: Identify merchant account by mch_id in callback
// Requirements 4.2: Verify signature using correct merchant's API key
// Requirements 4.3: Reject callback if signature verification fails
// Requirements 4.4: Update payment record with merchant account used
// Requirements 4.5: Support callbacks from all configured merchant accounts
func (s *PaymentCallbackService) HandleMultiMerchantNotify(ctx context.Context, tenantID string, notify *models.WechatPaymentNotify, rawParams map[string]string) error {
	s.log.Info("HandleMultiMerchantNotify called",
		"tenant_id", tenantID,
		"mch_id", notify.MchID,
		"out_trade_no", notify.OutTradeNo,
		"transaction_id", notify.TransactionID,
	)

	// Requirements 4.1: Identify merchant account by mch_id
	if notify.MchID == "" {
		s.log.Error("Missing mch_id in callback", "out_trade_no", notify.OutTradeNo)
		return ErrCallbackInvalidMchID
	}

	// Get merchant account by mch_id
	merchant, err := s.merchantService.GetByMchID(ctx, tenantID, notify.MchID)
	if err != nil {
		s.log.Error("Failed to find merchant account",
			"mch_id", notify.MchID,
			"error", err,
		)
		// Log the event for audit
		s.logCallbackEvent(ctx, tenantID, notify, "merchant_not_found", err.Error())
		return ErrCallbackMerchantNotFound
	}

	s.log.Info("Merchant account identified",
		"merchant_id", merchant.ID,
		"merchant_name", merchant.Name,
		"mch_id", merchant.MchID,
	)

	// Requirements 4.2: Verify signature using correct merchant's API key
	if rawParams != nil && len(rawParams) > 0 {
		if err := s.verifySignature(rawParams, merchant.APIKey, notify.SignType); err != nil {
			s.log.Error("Signature verification failed",
				"mch_id", notify.MchID,
				"merchant_id", merchant.ID,
				"error", err,
			)
			// Requirements 4.3: Reject callback and log event
			s.logCallbackEvent(ctx, tenantID, notify, "signature_failed", err.Error())
			return ErrCallbackVerifyFailed
		}
		s.log.Info("Signature verified successfully", "mch_id", notify.MchID)
	}

	// Verify notification result
	if notify.ReturnCode != "SUCCESS" || notify.ResultCode != "SUCCESS" {
		s.log.Warn("Payment callback indicates failure",
			"return_code", notify.ReturnCode,
			"result_code", notify.ResultCode,
		)
		// Record failure in monitor
		if s.monitorService != nil {
			s.monitorService.RecordPaymentResult(ctx, tenantID, merchant.ID, false, "callback_failed", 0)
		}
		return ErrPaymentFailed
	}

	// Get order by order number
	order, err := s.orderRepo.GetByOrderNo(ctx, tenantID, notify.OutTradeNo)
	if err != nil {
		s.log.Error("Order not found", "order_no", notify.OutTradeNo, "error", err)
		return ErrOrderNotFound
	}

	// Check if already paid
	if order.Status != models.OrderStatusPending {
		s.log.Info("Order already processed", "order_no", notify.OutTradeNo, "status", order.Status)
		return nil
	}

	// Get payment record
	payment, err := s.paymentRepo.GetByOrderID(ctx, tenantID, order.ID)
	if err != nil {
		s.log.Error("Payment record not found", "order_id", order.ID, "error", err)
		return ErrPaymentNotFound
	}

	// Requirements 4.4: Update payment record with merchant account used
	if err := s.paymentRepo.UpdateMerchantAccountID(ctx, tenantID, payment.ID, merchant.ID); err != nil {
		s.log.Warn("Failed to update merchant account ID", "payment_id", payment.ID, "error", err)
	}

	// Update payment record
	if err := s.paymentRepo.UpdatePaymentSuccess(ctx, tenantID, payment.ID, notify.TransactionID); err != nil {
		s.log.Error("Failed to update payment success", "payment_id", payment.ID, "error", err)
		return err
	}

	// Update order status
	paidAmount := float64(notify.TotalFee) / 100 // Convert from cents
	if err := s.orderRepo.UpdatePayment(ctx, tenantID, order.ID, string(models.PaymentMethodWechat), notify.TransactionID, paidAmount); err != nil {
		s.log.Error("Failed to update order payment", "order_id", order.ID, "error", err)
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
		Remark:     fmt.Sprintf("Payment received via merchant %s, transaction: %s", merchant.Name, notify.TransactionID),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Record success in monitor
	if s.monitorService != nil {
		s.monitorService.RecordPaymentResult(ctx, tenantID, merchant.ID, true, "", paidAmount)
	}

	// Calculate and distribute commission if order has promoter
	if order.PromoterID != "" {
		distributionSvc := NewDistributionService(s.db, s.log)
		if _, err := distributionSvc.CalculateOrderBrokerage(ctx, tenantID, order.ID, order.PaidAmount, order.PromoterID); err != nil {
			s.log.Error("Failed to calculate commission", "error", err, "order_id", order.ID, "promoter_id", order.PromoterID)
		}
	}

	// Push sales data update via WebSocket after payment
	if s.onPaymentSuccess != nil && order.RoomID != "" {
		go s.onPaymentSuccess(tenantID, order.RoomID, paidAmount, 1)
	}

	// Log successful callback
	s.logCallbackEvent(ctx, tenantID, notify, "success", "")

	s.log.Info("Multi-merchant payment callback processed successfully",
		"tenant_id", tenantID,
		"order_id", order.ID,
		"merchant_id", merchant.ID,
		"transaction_id", notify.TransactionID,
	)

	return nil
}


// verifySignature verifies the WeChat payment callback signature
// Requirements 4.2: Verify signature using correct merchant's API key
func (s *PaymentCallbackService) verifySignature(params map[string]string, apiKey string, signType string) error {
	// Get the sign from params
	receivedSign, ok := params["sign"]
	if !ok || receivedSign == "" {
		return fmt.Errorf("missing sign in callback params")
	}

	// Calculate expected sign
	expectedSign := s.calculateSign(params, apiKey, signType)

	// Compare signs (case-insensitive)
	if !strings.EqualFold(receivedSign, expectedSign) {
		return fmt.Errorf("signature mismatch: expected %s, got %s", expectedSign, receivedSign)
	}

	return nil
}

// calculateSign calculates the signature for WeChat payment
func (s *PaymentCallbackService) calculateSign(params map[string]string, apiKey string, signType string) string {
	// Sort keys
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sign" && params[k] != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	// Build string
	var builder strings.Builder
	for _, k := range keys {
		builder.WriteString(k)
		builder.WriteString("=")
		builder.WriteString(params[k])
		builder.WriteString("&")
	}
	builder.WriteString("key=")
	builder.WriteString(apiKey)

	// Calculate hash based on sign type
	if signType == "HMAC-SHA256" {
		// TODO: Implement HMAC-SHA256 if needed
		// For now, fall back to MD5
	}

	// MD5 hash (default)
	hash := md5.Sum([]byte(builder.String()))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// logCallbackEvent logs a callback event for audit purposes
func (s *PaymentCallbackService) logCallbackEvent(ctx context.Context, tenantID string, notify *models.WechatPaymentNotify, status string, errorMsg string) {
	s.log.Info("Payment callback event",
		"tenant_id", tenantID,
		"mch_id", notify.MchID,
		"out_trade_no", notify.OutTradeNo,
		"transaction_id", notify.TransactionID,
		"status", status,
		"error", errorMsg,
		"timestamp", time.Now().Format(time.RFC3339),
	)
}

// IdentifyMerchantByMchID identifies a merchant account by WeChat merchant ID
// Requirements 4.1: Identify merchant account by mch_id in callback
func (s *PaymentCallbackService) IdentifyMerchantByMchID(ctx context.Context, tenantID, mchID string) (*tenantModels.WechatMerchantAccount, error) {
	if mchID == "" {
		return nil, ErrCallbackInvalidMchID
	}

	merchant, err := s.merchantService.GetByMchID(ctx, tenantID, mchID)
	if err != nil {
		s.log.Error("Failed to identify merchant by mch_id",
			"tenant_id", tenantID,
			"mch_id", mchID,
			"error", err,
		)
		return nil, ErrCallbackMerchantNotFound
	}

	return merchant, nil
}

// VerifyCallbackSignature verifies the callback signature using the merchant's API key
// Requirements 4.2: Verify signature using correct merchant's API key
func (s *PaymentCallbackService) VerifyCallbackSignature(ctx context.Context, tenantID string, params map[string]string, mchID string) error {
	// Get merchant account
	merchant, err := s.merchantService.GetByMchID(ctx, tenantID, mchID)
	if err != nil {
		return ErrCallbackMerchantNotFound
	}

	// Get sign type from params, default to MD5
	signType := params["sign_type"]
	if signType == "" {
		signType = "MD5"
	}

	return s.verifySignature(params, merchant.APIKey, signType)
}

// GetMerchantForCallback gets the merchant account for a callback based on mch_id
// This is a convenience method that combines identification and retrieval
func (s *PaymentCallbackService) GetMerchantForCallback(ctx context.Context, tenantID, mchID string) (*tenantModels.WechatMerchantAccount, error) {
	return s.IdentifyMerchantByMchID(ctx, tenantID, mchID)
}
