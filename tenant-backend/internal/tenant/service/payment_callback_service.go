package service

import (
	"context"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"sort"
	"strconv"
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
	ErrCallbackVerifyFailed     = errors.New("callback signature verification failed")
	ErrCallbackMerchantNotFound = errors.New("merchant account not found for callback")
	ErrCallbackInvalidMchID     = errors.New("invalid mch_id in callback")
	ErrCallbackConfigMissing    = errors.New("callback verification config missing")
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

// HandleMultiMerchantNotifyV3 handles WeChat payment API v3 callback with multi-merchant support
// SECURITY: Verifies signature before processing to prevent callback forgery
func (s *PaymentCallbackService) HandleMultiMerchantNotifyV3(ctx context.Context, tenantID string, notify *models.WechatPaymentNotifyV3, headers map[string]string, rawBody string) error {
	s.log.Info("HandleMultiMerchantNotifyV3 called", "tenant_id", tenantID, "id", notify.ID, "summary", notify.Summary)

	// 1. Get all enabled merchants
	merchants, err := s.merchantService.ListEnabled(ctx, tenantID)
	if err != nil {
		s.log.Error("Failed to list enabled merchants", "error", err)
		return err
	}

	var decryptedData *models.WechatPaymentV3DecryptedResource
	var usedMerchant *tenantModels.WechatMerchantAccount
	verifiedMerchantCount := 0

	// 2. Try to verify signature and decrypt with each merchant's credentials
	for _, m := range merchants {
		// SECURITY: Verify signature BEFORE decryption.
		if err := s.verifyWechatV3SignatureForMerchant(headers, rawBody, m); err != nil {
			s.log.Warn("V3 callback signature verification failed for merchant",
				"merchant_id", m.ID,
				"mch_id", m.MchID,
				"error", err,
			)
			continue
		}
		verifiedMerchantCount++

		// Use APIKeyV3 if available, otherwise fallback to APIKey (in case user put v3 key in v2 field)
		key := m.APIKeyV3
		if key == "" {
			key = m.APIKey
		}

		// WeChat V3 key must be 32 bytes
		if len(key) != 32 {
			continue
		}

		plaintext, err := s.decryptAES256GCM(key, notify.Resource.AssociatedData, notify.Resource.Nonce, notify.Resource.Ciphertext)
		if err == nil {
			// Decryption successful!
			decryptedData = &models.WechatPaymentV3DecryptedResource{}
			if err := json.Unmarshal([]byte(plaintext), decryptedData); err == nil {
				usedMerchant = m
				s.log.Info("Decryption successful", "merchant_id", m.ID, "mch_id", m.MchID, "out_trade_no", decryptedData.OutTradeNo)
				break
			} else {
				s.log.Warn("Decryption succeeded but JSON parsing failed", "merchant_id", m.ID, "error", err)
			}
		}
	}

	if usedMerchant == nil || decryptedData == nil {
		if verifiedMerchantCount == 0 {
			s.log.Error("No merchant passed V3 callback signature verification", "merchant_count", len(merchants))
			return ErrCallbackVerifyFailed
		}
		s.log.Error("Failed to decrypt V3 callback with any verified merchant key", "verified_merchant_count", verifiedMerchantCount)
		return ErrCallbackMerchantNotFound
	}

	// 3. Process the decrypted data

	// Verify notification result
	if decryptedData.TradeState != "SUCCESS" {
		s.log.Warn("Payment callback indicates failure", "trade_state", decryptedData.TradeState)
		if s.monitorService != nil {
			s.monitorService.RecordPaymentResult(ctx, tenantID, usedMerchant.ID, false, "callback_failed", 0)
		}
		return nil // Not an error, just a failed payment
	}

	// Get order by order number
	order, err := s.orderRepo.GetByOrderNo(ctx, tenantID, decryptedData.OutTradeNo)
	if err != nil {
		s.log.Error("Order not found", "order_no", decryptedData.OutTradeNo, "error", err)
		return ErrOrderNotFound
	}

	// Check if already paid
	if order.Status != models.OrderStatusPending {
		s.log.Info("Order already processed", "order_no", decryptedData.OutTradeNo, "status", order.Status)
		return nil
	}

	// Get payment record
	payment, err := s.paymentRepo.GetByOrderID(ctx, tenantID, order.ID)
	if err != nil {
		s.log.Error("Payment record not found", "order_id", order.ID, "error", err)
		return ErrPaymentNotFound
	}

	// Update payment record with merchant account used
	if err := s.paymentRepo.UpdateMerchantAccountID(ctx, tenantID, payment.ID, usedMerchant.ID); err != nil {
		s.log.Warn("Failed to update merchant account ID", "payment_id", payment.ID, "error", err)
	}

	// Update payment record
	if err := s.paymentRepo.UpdatePaymentSuccess(ctx, tenantID, payment.ID, decryptedData.TransactionID); err != nil {
		s.log.Error("Failed to update payment success", "payment_id", payment.ID, "error", err)
		return err
	}

	// Update order status
	paidAmount := float64(decryptedData.Amount.PayerTotal) / 100.0 // Convert from cents
	if err := s.orderRepo.UpdatePayment(ctx, tenantID, order.ID, string(models.PaymentMethodWechat), decryptedData.TransactionID, paidAmount); err != nil {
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
		Remark:     fmt.Sprintf("Payment received via merchant %s (V3), transaction: %s", usedMerchant.Name, decryptedData.TransactionID),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Record success in monitor
	if s.monitorService != nil {
		s.monitorService.RecordPaymentResult(ctx, tenantID, usedMerchant.ID, true, "", paidAmount)
	}

	// Calculate and distribute commission
	if order.PromoterID != "" {
		distributionSvc := NewDistributionService(s.db, s.log)
		if _, err := distributionSvc.CalculateOrderBrokerage(ctx, tenantID, order.ID, order.PaidAmount, order.PromoterID); err != nil {
			s.log.Error("Failed to calculate commission", "error", err, "order_id", order.ID, "promoter_id", order.PromoterID)
		}
	}

	// Push sales data update
	if s.onPaymentSuccess != nil && order.RoomID != "" {
		go s.onPaymentSuccess(tenantID, order.RoomID, paidAmount, 1)
	}

	s.log.Info("Multi-merchant payment V3 callback processed successfully",
		"tenant_id", tenantID,
		"order_id", order.ID,
		"merchant_id", usedMerchant.ID,
		"transaction_id", decryptedData.TransactionID,
	)

	return nil
}

// HandlePaymentNotifyPublicV3 handles WeChat V3 payment callback for public endpoint by iterating all tenants
func (s *PaymentCallbackService) HandlePaymentNotifyPublicV3(ctx context.Context, notify *models.WechatPaymentNotifyV3, headers map[string]string, rawBody string) error {
	s.log.Info("HandlePaymentNotifyPublicV3 called", "id", notify.ID)

	// List all tenant schemas
	rows, err := s.db.Pool().Query(ctx, `
		SELECT schema_name FROM information_schema.schemata 
		WHERE schema_name LIKE 'tenant_%'
	`)
	if err != nil {
		s.log.Error("Failed to list schemas", "error", err)
		return fmt.Errorf("list schemas failed: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var schemaName string
		if err := rows.Scan(&schemaName); err != nil {
			continue
		}
		tenantID := schemaName[7:] // remove "tenant_"

		// Try to handle with this tenant
		// We suppress errors unless it's a success
		if err := s.HandleMultiMerchantNotifyV3(ctx, tenantID, notify, headers, rawBody); err == nil {
			s.log.Info("Successfully handled V3 callback via public lookup", "tenant_id", tenantID)
			return nil
		}
	}

	return fmt.Errorf("could not find tenant/merchant for V3 callback")
}

// decryptAES256GCM decrypts AES-256-GCM ciphertext
func (s *PaymentCallbackService) decryptAES256GCM(apiKey, associatedData, nonce, ciphertext string) (string, error) {
	// Validate API key length for AES-256
	if len(apiKey) != 32 {
		return "", fmt.Errorf("invalid API key length: expected 32, got %d", len(apiKey))
	}

	key := []byte(apiKey)
	ad := []byte(associatedData)
	n := []byte(nonce)

	decodedCiphertext, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode ciphertext: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	plaintext, err := aesgcm.Open(nil, n, decodedCiphertext, ad)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}

// verifyWechatV3Signature verifies WeChat Pay API v3 signature
// Requirements: Verify callback authenticity using RSA-SHA256 signature
func (s *PaymentCallbackService) verifyWechatV3Signature(headers map[string]string, body string, platformPublicKey string) error {
	// Extract signature components from headers
	timestamp := headers["Wechatpay-Timestamp"]
	nonce := headers["Wechatpay-Nonce"]
	signature := headers["Wechatpay-Signature"]
	serial := headers["Wechatpay-Serial"]

	if timestamp == "" || nonce == "" || signature == "" || serial == "" {
		return fmt.Errorf("missing required signature headers")
	}

	// Verify timestamp to prevent replay attacks (within 5 minutes)
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp: %w", err)
	}
	now := time.Now().Unix()
	if now-ts > 300 || ts-now > 300 {
		return fmt.Errorf("timestamp out of range: %d (now: %d)", ts, now)
	}

	// Construct signature message
	message := fmt.Sprintf("%s\n%s\n%s\n", timestamp, nonce, body)

	// Decode signature
	signatureBytes, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return fmt.Errorf("failed to decode signature: %w", err)
	}

	// Parse platform certificate/public key
	block, _ := pem.Decode([]byte(platformPublicKey))
	if block == nil {
		return fmt.Errorf("failed to parse PEM block")
	}

	var rsaPublicKey *rsa.PublicKey
	if cert, err := x509.ParseCertificate(block.Bytes); err == nil {
		key, ok := cert.PublicKey.(*rsa.PublicKey)
		if !ok {
			return fmt.Errorf("certificate does not contain an RSA public key")
		}
		rsaPublicKey = key
	} else {
		pub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return fmt.Errorf("failed to parse platform key: %w", err)
		}
		key, ok := pub.(*rsa.PublicKey)
		if !ok {
			return fmt.Errorf("not an RSA public key")
		}
		rsaPublicKey = key
	}

	// Verify signature using RSA-SHA256
	hashed := sha256.Sum256([]byte(message))
	err = rsa.VerifyPKCS1v15(rsaPublicKey, crypto.SHA256, hashed[:], signatureBytes)
	if err != nil {
		return fmt.Errorf("signature verification failed: %w", err)
	}

	if s.log != nil {
		s.log.Info("WeChat V3 signature verified successfully", "serial", serial)
	}
	return nil
}

func (s *PaymentCallbackService) verifyWechatV3SignatureForMerchant(headers map[string]string, body string, merchant *tenantModels.WechatMerchantAccount) error {
	if merchant == nil {
		return ErrCallbackConfigMissing
	}
	if strings.TrimSpace(merchant.PlatformPublicKey) == "" {
		return fmt.Errorf("%w: platform public key is empty", ErrCallbackConfigMissing)
	}
	headerSerial := headers["Wechatpay-Serial"]
	if strings.TrimSpace(merchant.PlatformSerialNo) != "" && strings.TrimSpace(headerSerial) != strings.TrimSpace(merchant.PlatformSerialNo) {
		return fmt.Errorf("serial mismatch: expected %s, got %s", merchant.PlatformSerialNo, headerSerial)
	}
	return s.verifyWechatV3Signature(headers, body, merchant.PlatformPublicKey)
}
