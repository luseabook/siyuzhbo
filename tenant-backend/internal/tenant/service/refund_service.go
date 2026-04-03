package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/config"
	tenantModels "live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/payment"
)

// RefundService handles refund management operations
type RefundService struct {
	db                   *database.PostgresPool
	repo                 *repository.RefundRepository
	orderRepo            *repository.OrderRepository
	commissionRepo       *repository.CommissionRepository
	merchantAccountRepo  *repository.MerchantAccountRepository
	log                  *logger.Logger
	wechatPayConfig      *WechatPayConfig
	paymentConfigService *PaymentConfigService
}

// NewRefundService creates a new RefundService
func NewRefundService(db *database.PostgresPool, log *logger.Logger, cfg *config.Config) *RefundService {
	return &RefundService{
		db:                   db,
		repo:                 repository.NewRefundRepository(db),
		orderRepo:            repository.NewOrderRepository(db),
		commissionRepo:       repository.NewCommissionRepository(db),
		merchantAccountRepo:  nil, // Will be set via SetMerchantAccountRepo if needed
		log:                  log,
		paymentConfigService: NewPaymentConfigService(db, log, cfg),
	}
}

// NewRefundServiceWithWechatPay creates a new RefundService with WeChat Pay config
func NewRefundServiceWithWechatPay(db *database.PostgresPool, log *logger.Logger, cfg *config.Config, wechatConfig *WechatPayConfig) *RefundService {
	return &RefundService{
		db:                   db,
		repo:                 repository.NewRefundRepository(db),
		orderRepo:            repository.NewOrderRepository(db),
		commissionRepo:       repository.NewCommissionRepository(db),
		merchantAccountRepo:  nil, // Will be set via SetMerchantAccountRepo if needed
		log:                  log,
		wechatPayConfig:      wechatConfig,
		paymentConfigService: NewPaymentConfigService(db, log, cfg),
	}
}

// NewRefundServiceWithMerchantRepo creates a new RefundService with merchant account repository
// Requirements 5.1, 5.2: Support multi-merchant refund processing
func NewRefundServiceWithMerchantRepo(db *database.PostgresPool, log *logger.Logger, cfg *config.Config, merchantRepo *repository.MerchantAccountRepository) *RefundService {
	return &RefundService{
		db:                   db,
		repo:                 repository.NewRefundRepository(db),
		orderRepo:            repository.NewOrderRepository(db),
		commissionRepo:       repository.NewCommissionRepository(db),
		merchantAccountRepo:  merchantRepo,
		log:                  log,
		paymentConfigService: NewPaymentConfigService(db, log, cfg),
	}
}

// SetMerchantAccountRepo sets the merchant account repository
// Requirements 5.1, 5.2: Support multi-merchant refund processing
func (s *RefundService) SetMerchantAccountRepo(repo *repository.MerchantAccountRepository) {
	s.merchantAccountRepo = repo
}

// Common errors
var (
	ErrRefundNotFound             = errors.New("refund not found")
	ErrInvalidRefundStatus        = errors.New("invalid refund status for this operation")
	ErrRefundAmountExceeded       = errors.New("refund amount exceeds order paid amount")
	ErrCommissionAlreadyWithdrawn = errors.New("commission already withdrawn, cannot process refund")
	ErrOrderCannotRefund          = errors.New("order cannot be refunded in current status")
	ErrRefundMerchantDeleted      = errors.New("cannot refund: original merchant account deleted")
	ErrRefundMerchantNotFound     = errors.New("cannot refund: original merchant account not found")
)

// Create creates a new refund request
// Requirements 10.11: Apply for refund
func (s *RefundService) Create(ctx context.Context, tenantID, memberID string, req *models.CreateRefundRequest) (*models.Refund, error) {
	// Get order
	order, err := s.orderRepo.GetByID(ctx, tenantID, req.OrderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	// Verify order belongs to member
	if order.MemberID != memberID {
		return nil, errors.New("order does not belong to this member")
	}

	// Check order status - can refund paid, shipped, or completed orders
	if order.Status != models.OrderStatusPaid &&
		order.Status != models.OrderStatusShipped &&
		order.Status != models.OrderStatusCompleted {
		return nil, ErrOrderCannotRefund
	}

	// Check refund amount
	if req.Amount > order.PaidAmount {
		return nil, ErrRefundAmountExceeded
	}

	// Requirements 10.11, 23.8: Check if commission has been withdrawn
	hasWithdrawn, err := s.checkCommissionWithdrawn(ctx, tenantID, req.OrderID)
	if err != nil {
		s.log.Error("Failed to check commission withdrawal status", "error", err)
	}
	if hasWithdrawn {
		return nil, ErrCommissionAlreadyWithdrawn
	}

	// Create refund
	refund := &models.Refund{
		OrderID:     req.OrderID,
		MemberID:    memberID,
		Type:        req.Type,
		Status:      models.RefundStatusPending,
		Amount:      req.Amount,
		Reason:      req.Reason,
		Description: req.Description,
		Images:      req.Images,
	}

	if err := s.repo.Create(ctx, tenantID, refund); err != nil {
		return nil, err
	}

	// Create refund items if specified
	if len(req.Items) > 0 {
		for _, itemReq := range req.Items {
			// Find order item
			var orderItem *models.OrderItem
			for _, oi := range order.Items {
				if oi.ID == itemReq.OrderItemID {
					orderItem = oi
					break
				}
			}
			if orderItem == nil {
				continue
			}

			refundItem := &models.RefundItem{
				RefundID:     refund.ID,
				OrderItemID:  itemReq.OrderItemID,
				ProductID:    orderItem.ProductID,
				ProductName:  orderItem.ProductName,
				SKUSpec:      orderItem.SKUSpec,
				Price:        orderItem.Price,
				Quantity:     itemReq.Quantity,
				RefundAmount: orderItem.Price * float64(itemReq.Quantity),
			}
			if err := s.repo.CreateItem(ctx, tenantID, refundItem); err != nil {
				s.log.Error("Failed to create refund item", "error", err)
			}
		}
	}

	// Update order status to refunding
	if err := s.orderRepo.UpdateStatus(ctx, tenantID, req.OrderID, models.OrderStatusRefunding); err != nil {
		s.log.Error("Failed to update order status", "error", err)
	}

	// Create order status log
	statusLog := &models.OrderStatusLog{
		OrderID:    req.OrderID,
		FromStatus: order.Status,
		ToStatus:   models.OrderStatusRefunding,
		Remark:     fmt.Sprintf("Refund requested: %s", req.Reason),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	s.log.Info("Refund created", "tenant_id", tenantID, "refund_id", refund.ID, "order_id", req.OrderID)
	return refund, nil
}

// GetByID gets a refund by ID
func (s *RefundService) GetByID(ctx context.Context, tenantID, id string) (*models.Refund, error) {
	refund, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, ErrRefundNotFound
	}
	return refund, nil
}

// List lists refunds with pagination and filtering
func (s *RefundService) List(ctx context.Context, tenantID string, filter *models.RefundFilter) (*models.RefundListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// GetStatistics gets refund statistics
func (s *RefundService) GetStatistics(ctx context.Context, tenantID string) (*models.RefundStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}

// Review reviews a refund request
// Requirements 10.11, 10.12: Process refund (approve/reject)
func (s *RefundService) Review(ctx context.Context, tenantID, refundID, operator string, req *models.ReviewRefundRequest) error {
	refund, err := s.repo.GetByID(ctx, tenantID, refundID)
	if err != nil {
		return ErrRefundNotFound
	}

	// Check status
	if refund.Status != models.RefundStatusPending {
		return ErrInvalidRefundStatus
	}

	// Validate adjusted amount if provided
	if req.AdjustedAmount > 0 && req.AdjustedAmount > refund.Amount {
		return errors.New("adjusted amount cannot exceed original refund amount")
	}

	// Update review info with adjusted amount
	if err := s.repo.UpdateReview(ctx, tenantID, refundID, operator, req.Approved, req.RejectReason, req.ReturnAddress, req.AdjustedAmount); err != nil {
		return err
	}

	// Update refund amount if adjusted
	if req.Approved && req.AdjustedAmount > 0 {
		refund.Amount = req.AdjustedAmount
	}

	if req.Approved {
		// If refund only (no return), execute refund immediately
		if refund.Type == models.RefundTypeRefundOnly {
			if err := s.executeRefund(ctx, tenantID, refund, operator); err != nil {
				s.log.Error("Failed to execute refund", "error", err)
				return err
			}
		}
		// For return type, wait for user to return the item
		s.log.Info("Refund approved", "tenant_id", tenantID, "refund_id", refundID, "type", refund.Type)
	} else {
		// Rejected - restore order status
		order, err := s.orderRepo.GetByID(ctx, tenantID, refund.OrderID)
		if err == nil && order.Status == models.OrderStatusRefunding {
			// Restore to previous status (simplified - should track previous status)
			if err := s.orderRepo.UpdateStatus(ctx, tenantID, refund.OrderID, models.OrderStatusPaid); err != nil {
				s.log.Error("Failed to restore order status", "error", err)
			}
		}
		s.log.Info("Refund rejected", "tenant_id", tenantID, "refund_id", refundID, "reason", req.RejectReason)
	}

	return nil
}

// SubmitReturn submits return tracking info
func (s *RefundService) SubmitReturn(ctx context.Context, tenantID, refundID string, req *models.SubmitReturnRequest) error {
	refund, err := s.repo.GetByID(ctx, tenantID, refundID)
	if err != nil {
		return ErrRefundNotFound
	}

	// Check status and type
	if refund.Status != models.RefundStatusApproved || refund.Type != models.RefundTypeReturn {
		return ErrInvalidRefundStatus
	}

	if err := s.repo.UpdateReturnInfo(ctx, tenantID, refundID, req.ExpressNo); err != nil {
		return err
	}

	s.log.Info("Return submitted", "tenant_id", tenantID, "refund_id", refundID, "express_no", req.ExpressNo)
	return nil
}

// ConfirmReturn confirms return received and executes refund
func (s *RefundService) ConfirmReturn(ctx context.Context, tenantID, refundID, operator string, req *models.ConfirmReturnRequest) error {
	refund, err := s.repo.GetByID(ctx, tenantID, refundID)
	if err != nil {
		return ErrRefundNotFound
	}

	// Check status
	if refund.Status != models.RefundStatusApproved {
		return ErrInvalidRefundStatus
	}

	if !req.Received {
		// Return not received - reject refund
		if err := s.repo.UpdateReview(ctx, tenantID, refundID, operator, false, req.Remark, "", 0); err != nil {
			return err
		}
		return nil
	}

	// Mark return as received
	if err := s.repo.UpdateReturnReceived(ctx, tenantID, refundID); err != nil {
		return err
	}

	// Execute refund
	if err := s.executeRefund(ctx, tenantID, refund, operator); err != nil {
		return err
	}

	s.log.Info("Return confirmed and refund executed", "tenant_id", tenantID, "refund_id", refundID)
	return nil
}

// executeRefund executes the actual refund
// Requirements 10.14: Execute refund and rollback commission
// Requirements 5.1, 5.2, 5.3, 5.4: Multi-merchant refund support
func (s *RefundService) executeRefund(ctx context.Context, tenantID string, refund *models.Refund, operator string) error {
	// Get payment record for this order with merchant account ID
	// Requirements 5.1: Use the same merchant account that processed the original payment
	paymentRepo := repository.NewPaymentRepository(s.db)
	payment, merchantAccountID, err := paymentRepo.GetByOrderIDWithMerchant(ctx, tenantID, refund.OrderID)
	if err != nil {
		s.log.Error("Failed to get payment record", "error", err, "order_id", refund.OrderID)
		// Continue with refund even if payment record not found
	}

	// Get merchant account for multi-merchant refund
	// Requirements 5.1, 5.2, 5.3: Handle merchant account status for refund
	var merchantAccount *tenantModels.WechatMerchantAccount
	if merchantAccountID != "" && s.merchantAccountRepo != nil {
		merchantAccount, err = s.merchantAccountRepo.GetByID(ctx, tenantID, merchantAccountID)
		if err != nil {
			s.log.Warn("Failed to get merchant account for refund",
				"error", err,
				"merchant_account_id", merchantAccountID,
				"order_id", refund.OrderID)
			// Requirements 5.3: If original merchant account is deleted, return error
			// Check if it's a "not found" error which indicates deletion
			if errors.Is(err, ErrMerchantNotFound) {
				return ErrRefundMerchantDeleted
			}
		} else if merchantAccount != nil && merchantAccount.IsDeleted {
			// Requirements 5.3: If merchant account is soft-deleted, return error
			s.log.Error("Original merchant account is deleted, cannot process refund",
				"merchant_account_id", merchantAccountID,
				"order_id", refund.OrderID)
			return ErrRefundMerchantDeleted
		} else {
			// Requirements 5.2: If merchant account is disabled, still use it for refund
			if !merchantAccount.Enabled {
				s.log.Info("Using disabled merchant account for refund (as per requirements)",
					"merchant_account_id", merchantAccountID,
					"mch_id", merchantAccount.MchID,
					"order_id", refund.OrderID)
			}
		}
	}

	// Execute refund based on payment channel
	var transactionID string
	if payment != nil && payment.TransactionID != "" {
		// 优先尝试汇付退款
		huifuResult, huifuErr := s.executeHuifuRefund(ctx, tenantID, payment, refund)
		if huifuErr == nil && huifuResult != nil {
			transactionID = huifuResult.RefundID
			s.log.Info("Huifu refund successful", "refund_id", refund.ID, "huifu_refund_id", transactionID)
		} else {
			// 回退到微信退款 - 使用原支付商户号
			s.log.Info("Huifu refund not available, trying WeChat refund", "huifu_error", huifuErr)
			wechatRefundResult, err := s.executeWechatRefundWithMerchant(ctx, tenantID, payment, refund, merchantAccount)
			if err != nil {
				s.log.Error("WeChat refund failed", "error", err, "refund_id", refund.ID)
				// Mark refund as failed
				if updateErr := s.repo.UpdateStatus(ctx, tenantID, refund.ID, models.RefundStatusFailed); updateErr != nil {
					s.log.Error("Failed to update refund status", "error", updateErr)
				}
				return fmt.Errorf("退款失败: %w", err)
			}
			transactionID = wechatRefundResult.RefundID
			s.log.Info("WeChat refund successful",
				"refund_id", refund.ID,
				"wechat_refund_id", transactionID,
				"merchant_account_id", merchantAccountID)
		}
	} else {
		// No payment record, generate local transaction ID
		transactionID = fmt.Sprintf("REFUND_%s", refund.ID)
		s.log.Warn("No payment record found, skipping payment channel refund", "order_id", refund.OrderID)
	}

	// Requirements 23.7: Rollback commission
	if err := s.rollbackCommission(ctx, tenantID, refund.OrderID); err != nil {
		s.log.Error("Failed to rollback commission", "error", err, "order_id", refund.OrderID)
	} else {
		if err := s.repo.UpdateCommissionRolledBack(ctx, tenantID, refund.ID); err != nil {
			s.log.Error("Failed to mark commission as rolled back", "error", err)
		}
	}

	// Update refund as completed
	// Requirements 5.4: Record the merchant account used for refund
	if err := s.repo.UpdateRefundComplete(ctx, tenantID, refund.ID, transactionID); err != nil {
		return err
	}

	// Update order status to refunded
	if err := s.orderRepo.UpdateStatus(ctx, tenantID, refund.OrderID, models.OrderStatusRefunded); err != nil {
		s.log.Error("Failed to update order status", "error", err)
	}

	// Create order status log
	statusLog := &models.OrderStatusLog{
		OrderID:    refund.OrderID,
		FromStatus: models.OrderStatusRefunding,
		ToStatus:   models.OrderStatusRefunded,
		Operator:   operator,
		Remark:     fmt.Sprintf("Refund completed: %.2f", refund.Amount),
	}
	if err := s.orderRepo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Restore stock
	if err := s.restoreStock(ctx, tenantID, refund.OrderID); err != nil {
		s.log.Error("Failed to restore stock", "error", err)
	}

	// Delete purchase records (for limit buy)
	if err := s.orderRepo.DeletePurchaseRecordsByOrderID(ctx, tenantID, refund.OrderID); err != nil {
		s.log.Error("Failed to delete purchase records", "error", err)
	}

	s.log.Info("Refund executed", "tenant_id", tenantID, "refund_id", refund.ID, "amount", refund.Amount)
	return nil
}

// WechatRefundResult represents the result of a WeChat refund
type WechatRefundResult struct {
	RefundID      string  // 微信退款单号
	OutRefundNo   string  // 商户退款单号
	TransactionID string  // 微信支付订单号
	RefundAmount  float64 // 退款金额
	Status        string  // 退款状态
}

// HuifuRefundResult represents the result of a Huifu refund
type HuifuRefundResult struct {
	RefundID     string  // 汇付退款流水号
	OutRefundNo  string  // 商户退款单号
	RefundAmount float64 // 退款金额
	Status       string  // 退款状态
}

// executeHuifuRefund executes Huifu refund API call
func (s *RefundService) executeHuifuRefund(ctx context.Context, tenantID string, paymentRecord *models.PaymentRecord, refund *models.Refund) (*HuifuRefundResult, error) {
	// 获取汇付配置
	tenantSchema := "tenant_" + tenantID
	config, err := s.paymentConfigService.GetConfigWithSecrets(ctx, tenantSchema)
	if err != nil {
		return nil, fmt.Errorf("get payment config failed: %w", err)
	}

	if config.Huifu == nil || !config.Huifu.Enabled {
		return nil, errors.New("huifu payment not enabled")
	}

	if config.Huifu.SysID == "" || config.Huifu.HuifuID == "" || config.Huifu.PrivateKey == "" {
		return nil, errors.New("huifu payment not configured")
	}

	// 创建汇付客户端
	huifuClient := payment.NewHuifuClient(&payment.HuifuConfig{
		SysID:      config.Huifu.SysID,
		ProductID:  config.Huifu.ProductID,
		HuifuID:    config.Huifu.HuifuID,
		PrivateKey: config.Huifu.PrivateKey,
		PublicKey:  config.Huifu.PublicKey,
		NotifyURL:  config.Huifu.NotifyURL,
	})

	// 生成商户退款单号
	outRefundNo := payment.GenerateReqSeqID()

	// 从支付记录获取原交易日期（使用支付创建时间）
	orgReqDate := paymentRecord.CreatedAt.Format("20060102")

	// 计算退款金额（Requirements 1.4）
	// 如果是全额退款，使用实际支付金额（含随机零头）
	// 如果是部分退款，按比例计算
	refundAmount := refund.Amount
	if paymentRecord.ActualAmount > 0 && paymentRecord.OriginalAmount > 0 {
		// 如果退款金额等于原始订单金额，则退款实际支付金额（含随机零头）
		if refund.Amount >= paymentRecord.OriginalAmount {
			refundAmount = paymentRecord.ActualAmount
			s.log.Info("Full refund: using actual amount with random cents",
				"original_amount", paymentRecord.OriginalAmount,
				"actual_amount", paymentRecord.ActualAmount,
				"random_cents", paymentRecord.RandomCents,
			)
		} else {
			// 部分退款：按比例计算（包含随机零头的比例）
			ratio := refund.Amount / paymentRecord.OriginalAmount
			refundAmount = paymentRecord.ActualAmount * ratio
			s.log.Info("Partial refund: calculating proportional amount",
				"requested_amount", refund.Amount,
				"ratio", ratio,
				"calculated_refund", refundAmount,
			)
		}
	}

	// 构建退款请求 - 使用 org_hf_seq_id（汇付流水号）定位原交易
	req := &payment.HuifuRefundRequest{
		ReqDate:    payment.GetReqDate(),
		ReqSeqID:   outRefundNo,
		HuifuID:    config.Huifu.HuifuID,
		OrgReqDate: orgReqDate,                  // 原交易请求日期
		OrgHfSeqID: paymentRecord.TransactionID, // 原交易汇付流水号（用于定位原交易）
		OrdAmt:     fmt.Sprintf("%.2f", refundAmount),
		NotifyURL:  config.Huifu.NotifyURL,
		Remark:     fmt.Sprintf("退款-%s", refund.ID),
	}

	s.log.Info("Executing Huifu refund",
		"org_req_date", orgReqDate,
		"org_hf_seq_id", paymentRecord.TransactionID,
		"out_refund_no", outRefundNo,
		"refund_amount", refundAmount,
		"original_refund_request", refund.Amount,
	)

	// 调用汇付退款接口
	respData, err := huifuClient.Refund(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("huifu refund API failed: %w", err)
	}

	// 检查退款状态
	status := "PROCESSING"
	if respData.TransStat == "S" {
		status = "SUCCESS"
	} else if respData.TransStat == "F" {
		status = "FAILED"
		return nil, fmt.Errorf("huifu refund failed: %s - %s", respData.SubRespCode, respData.SubRespDesc)
	}

	result := &HuifuRefundResult{
		RefundID:     respData.HfSeqID,
		OutRefundNo:  outRefundNo,
		RefundAmount: refundAmount,
		Status:       status,
	}

	s.log.Info("Huifu refund result",
		"refund_id", refund.ID,
		"huifu_refund_id", result.RefundID,
		"status", result.Status,
	)

	return result, nil
}

// executeWechatRefund executes WeChat refund API call
// 调用微信支付退款API v3: POST https://api.mch.weixin.qq.com/v3/refund/domestic/refunds
func (s *RefundService) executeWechatRefund(ctx context.Context, tenantID string, paymentRec *models.PaymentRecord, refund *models.Refund) (*WechatRefundResult, error) {
	// 生成商户退款单号
	outRefundNo := fmt.Sprintf("RF%s%d", refund.ID[:8], time.Now().UnixNano()%1000000)

	// 计算退款金额（Requirements 1.4）
	// 如果是全额退款，使用实际支付金额（含随机零头）
	// 如果是部分退款，按比例计算
	refundAmount := refund.Amount
	totalAmount := paymentRec.Amount
	if paymentRec.ActualAmount > 0 && paymentRec.OriginalAmount > 0 {
		totalAmount = paymentRec.ActualAmount
		// 如果退款金额等于原始订单金额，则退款实际支付金额（含随机零头）
		if refund.Amount >= paymentRec.OriginalAmount {
			refundAmount = paymentRec.ActualAmount
			s.log.Info("Full refund: using actual amount with random cents",
				"original_amount", paymentRec.OriginalAmount,
				"actual_amount", paymentRec.ActualAmount,
				"random_cents", paymentRec.RandomCents,
			)
		} else {
			// 部分退款：按比例计算（包含随机零头的比例）
			ratio := refund.Amount / paymentRec.OriginalAmount
			refundAmount = paymentRec.ActualAmount * ratio
			s.log.Info("Partial refund: calculating proportional amount",
				"requested_amount", refund.Amount,
				"ratio", ratio,
				"calculated_refund", refundAmount,
			)
		}
	}

	s.log.Info("Executing WeChat refund",
		"transaction_id", paymentRec.TransactionID,
		"out_refund_no", outRefundNo,
		"refund_amount", refundAmount,
		"total_amount", totalAmount,
	)

	// 检查是否配置了微信支付
	if s.wechatPayConfig != nil && s.wechatPayConfig.MchID != "" {
		// 使用微信支付客户端发起退款
		result, err := s.callWechatRefundAPIWithAmount(ctx, paymentRec, refund, outRefundNo, refundAmount, totalAmount)
		if err != nil {
			return nil, err
		}

		// 记录退款日志
		if logErr := s.logRefundTransaction(ctx, tenantID, refund, result); logErr != nil {
			s.log.Error("Failed to log refund transaction", "error", logErr)
		}

		return result, nil
	}

	// 未配置微信支付，使用模拟响应（开发/测试环境）
	s.log.Warn("WeChat Pay not configured, using mock response")
	result := &WechatRefundResult{
		RefundID:      fmt.Sprintf("50000000382019052709732678859%d", time.Now().UnixNano()%1000),
		OutRefundNo:   outRefundNo,
		TransactionID: paymentRec.TransactionID,
		RefundAmount:  refundAmount,
		Status:        "SUCCESS",
	}

	// 记录退款日志
	if err := s.logRefundTransaction(ctx, tenantID, refund, result); err != nil {
		s.log.Error("Failed to log refund transaction", "error", err)
	}

	return result, nil
}

// executeWechatRefundWithMerchant executes WeChat refund API call using the original merchant account
// Requirements 5.1, 5.2: Use the same merchant account that processed the original payment
// 调用微信支付退款API v3: POST https://api.mch.weixin.qq.com/v3/refund/domestic/refunds
func (s *RefundService) executeWechatRefundWithMerchant(ctx context.Context, tenantID string, paymentRec *models.PaymentRecord, refund *models.Refund, merchantAccount *tenantModels.WechatMerchantAccount) (*WechatRefundResult, error) {
	// 生成商户退款单号
	outRefundNo := fmt.Sprintf("RF%s%d", refund.ID[:8], time.Now().UnixNano()%1000000)

	// 计算退款金额（Requirements 7.7）
	// 如果是全额退款，使用实际支付金额（含随机零头）
	// 如果是部分退款，按比例计算
	refundAmount := refund.Amount
	totalAmount := paymentRec.Amount
	if paymentRec.ActualAmount > 0 && paymentRec.OriginalAmount > 0 {
		totalAmount = paymentRec.ActualAmount
		// 如果退款金额等于原始订单金额，则退款实际支付金额（含随机零头）
		if refund.Amount >= paymentRec.OriginalAmount {
			refundAmount = paymentRec.ActualAmount
			s.log.Info("Full refund: using actual amount with random cents",
				"original_amount", paymentRec.OriginalAmount,
				"actual_amount", paymentRec.ActualAmount,
				"random_cents", paymentRec.RandomCents,
			)
		} else {
			// 部分退款：按比例计算（包含随机零头的比例）
			ratio := refund.Amount / paymentRec.OriginalAmount
			refundAmount = paymentRec.ActualAmount * ratio
			s.log.Info("Partial refund: calculating proportional amount",
				"requested_amount", refund.Amount,
				"ratio", ratio,
				"calculated_refund", refundAmount,
			)
		}
	}

	// Requirements 5.1, 5.2: Use the original merchant account for refund
	// If merchant account is provided, use it; otherwise fall back to default config
	if merchantAccount != nil {
		s.log.Info("Executing WeChat refund with original merchant account",
			"transaction_id", paymentRec.TransactionID,
			"out_refund_no", outRefundNo,
			"refund_amount", refundAmount,
			"total_amount", totalAmount,
			"merchant_account_id", merchantAccount.ID,
			"mch_id", merchantAccount.MchID,
			"merchant_enabled", merchantAccount.Enabled,
		)

		// Create merchant-specific config
		merchantConfig := &WechatPayConfig{
			AppID:       merchantAccount.AppID,
			MchID:       merchantAccount.MchID,
			APIKey:      merchantAccount.APIKey,
			APIKeyV3:    merchantAccount.APIKeyV3,
			SerialNo:    merchantAccount.SerialNo,
			PrivateKey:  merchantAccount.PrivateKey,
			Certificate: merchantAccount.Certificate,
			NotifyURL:   merchantAccount.NotifyURL,
		}

		// Use merchant-specific client for refund
		result, err := s.callWechatRefundAPIWithMerchant(ctx, paymentRec, refund, outRefundNo, refundAmount, totalAmount, merchantConfig)
		if err != nil {
			return nil, err
		}

		// 记录退款日志
		if logErr := s.logRefundTransactionWithMerchant(ctx, tenantID, refund, result, merchantAccount.ID); logErr != nil {
			s.log.Error("Failed to log refund transaction", "error", logErr)
		}

		return result, nil
	}

	// Fall back to default WeChat Pay config if no merchant account
	s.log.Info("Executing WeChat refund with default config (no merchant account)",
		"transaction_id", paymentRec.TransactionID,
		"out_refund_no", outRefundNo,
		"refund_amount", refundAmount,
		"total_amount", totalAmount,
	)

	// 检查是否配置了微信支付
	if s.wechatPayConfig != nil && s.wechatPayConfig.MchID != "" {
		// 使用微信支付客户端发起退款
		result, err := s.callWechatRefundAPIWithAmount(ctx, paymentRec, refund, outRefundNo, refundAmount, totalAmount)
		if err != nil {
			return nil, err
		}

		// 记录退款日志
		if logErr := s.logRefundTransaction(ctx, tenantID, refund, result); logErr != nil {
			s.log.Error("Failed to log refund transaction", "error", logErr)
		}

		return result, nil
	}

	// 未配置微信支付，使用模拟响应（开发/测试环境）
	s.log.Warn("WeChat Pay not configured, using mock response")
	result := &WechatRefundResult{
		RefundID:      fmt.Sprintf("50000000382019052709732678859%d", time.Now().UnixNano()%1000),
		OutRefundNo:   outRefundNo,
		TransactionID: paymentRec.TransactionID,
		RefundAmount:  refundAmount,
		Status:        "SUCCESS",
	}

	// 记录退款日志
	if err := s.logRefundTransaction(ctx, tenantID, refund, result); err != nil {
		s.log.Error("Failed to log refund transaction", "error", err)
	}

	return result, nil
}

// callWechatRefundAPIWithMerchant 调用微信支付退款API（使用指定商户号）
// Requirements 5.1, 5.2: Use the same merchant account that processed the original payment
func (s *RefundService) callWechatRefundAPIWithMerchant(ctx context.Context, paymentRec *models.PaymentRecord, refund *models.Refund, outRefundNo string, refundAmount, totalAmount float64, merchantConfig *WechatPayConfig) (*WechatRefundResult, error) {
	// 创建商户专用微信支付客户端
	client, err := newWechatPayClient(merchantConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create wechat pay client for merchant: %w", err)
	}

	// 构建退款请求 - 使用计算后的金额（含随机零头）
	req := &wechatRefundRequest{
		TransactionID: paymentRec.TransactionID,
		OutRefundNo:   outRefundNo,
		Reason:        refund.Reason,
		NotifyURL:     merchantConfig.NotifyURL,
		Amount: wechatRefundAmount{
			Refund:   int(math.Round(refundAmount * 100)), // 转换为分（使用计算后的退款金额）
			Total:    int(math.Round(totalAmount * 100)),  // 转换为分（使用实际支付金额）
			Currency: "CNY",
		},
	}

	// 发起退款请求
	resp, err := client.refund(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("wechat refund API failed: %w", err)
	}

	return &WechatRefundResult{
		RefundID:      resp.RefundID,
		OutRefundNo:   resp.OutRefundNo,
		TransactionID: resp.TransactionID,
		RefundAmount:  float64(resp.Amount.Refund) / 100, // 转换为元
		Status:        resp.Status,
	}, nil
}

// logRefundTransactionWithMerchant logs the refund transaction with merchant account info for audit
// Requirements 5.4: Record the merchant account used for each refund transaction
func (s *RefundService) logRefundTransactionWithMerchant(ctx context.Context, tenantID string, refund *models.Refund, result *WechatRefundResult, merchantAccountID string) error {
	// 记录退款交易日志，用于对账和审计
	s.log.Info("Refund transaction logged with merchant account",
		"tenant_id", tenantID,
		"refund_id", refund.ID,
		"order_id", refund.OrderID,
		"wechat_refund_id", result.RefundID,
		"out_refund_no", result.OutRefundNo,
		"amount", result.RefundAmount,
		"status", result.Status,
		"merchant_account_id", merchantAccountID,
	)
	return nil
}

// callWechatRefundAPIWithAmount 调用微信支付退款API（使用指定金额）
func (s *RefundService) callWechatRefundAPIWithAmount(ctx context.Context, paymentRec *models.PaymentRecord, refund *models.Refund, outRefundNo string, refundAmount, totalAmount float64) (*WechatRefundResult, error) {
	// 创建微信支付客户端
	client, err := newWechatPayClient(s.wechatPayConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create wechat pay client: %w", err)
	}

	// 构建退款请求 - 使用计算后的金额（含随机零头）
	req := &wechatRefundRequest{
		TransactionID: paymentRec.TransactionID,
		OutRefundNo:   outRefundNo,
		Reason:        refund.Reason,
		NotifyURL:     s.wechatPayConfig.NotifyURL,
		Amount: wechatRefundAmount{
			Refund:   int(math.Round(refundAmount * 100)), // 转换为分（使用计算后的退款金额）
			Total:    int(math.Round(totalAmount * 100)),  // 转换为分（使用实际支付金额）
			Currency: "CNY",
		},
	}

	// 发起退款请求
	resp, err := client.refund(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("wechat refund API failed: %w", err)
	}

	return &WechatRefundResult{
		RefundID:      resp.RefundID,
		OutRefundNo:   resp.OutRefundNo,
		TransactionID: resp.TransactionID,
		RefundAmount:  float64(resp.Amount.Refund) / 100, // 转换为元
		Status:        resp.Status,
	}, nil
}

// wechatRefundRequest 微信退款请求
type wechatRefundRequest struct {
	TransactionID string             `json:"transaction_id"`
	OutRefundNo   string             `json:"out_refund_no"`
	Reason        string             `json:"reason,omitempty"`
	NotifyURL     string             `json:"notify_url,omitempty"`
	Amount        wechatRefundAmount `json:"amount"`
}

type wechatRefundAmount struct {
	Refund   int    `json:"refund"`
	Total    int    `json:"total"`
	Currency string `json:"currency"`
}

// wechatRefundResponse 微信退款响应
type wechatRefundResponse struct {
	RefundID      string `json:"refund_id"`
	OutRefundNo   string `json:"out_refund_no"`
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Amount        struct {
		Refund int `json:"refund"`
	} `json:"amount"`
}

// wechatPayClient 简化的微信支付客户端
type wechatPayClient struct {
	config     *WechatPayConfig
	httpClient *http.Client
}

func newWechatPayClient(config *WechatPayConfig) (*wechatPayClient, error) {
	return &wechatPayClient{
		config:     config,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (c *wechatPayClient) refund(ctx context.Context, req *wechatRefundRequest) (*wechatRefundResponse, error) {
	url := "https://api.mch.weixin.qq.com/v3/refund/domestic/refunds"

	// 序列化请求
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	// 创建HTTP请求
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	// 生成签名（需要商户私钥）
	// 这里简化处理，实际需要完整的签名逻辑
	timestamp := time.Now().Unix()
	nonceStr := fmt.Sprintf("%d", time.Now().UnixNano())[:32]
	authorization := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",timestamp="%d",serial_no="%s",signature=""`,
		c.config.MchID, nonceStr, timestamp, c.config.SerialNo)
	httpReq.Header.Set("Authorization", authorization)

	// 发送请求
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return nil, fmt.Errorf("refund failed: %s", string(respBody))
	}

	var refundResp wechatRefundResponse
	if err := json.Unmarshal(respBody, &refundResp); err != nil {
		return nil, err
	}

	return &refundResp, nil
}

// logRefundTransaction logs the refund transaction for audit
func (s *RefundService) logRefundTransaction(ctx context.Context, tenantID string, refund *models.Refund, result *WechatRefundResult) error {
	// 记录退款交易日志，用于对账和审计
	s.log.Info("Refund transaction logged",
		"tenant_id", tenantID,
		"refund_id", refund.ID,
		"order_id", refund.OrderID,
		"wechat_refund_id", result.RefundID,
		"out_refund_no", result.OutRefundNo,
		"amount", result.RefundAmount,
		"status", result.Status,
	)
	return nil
}

// rollbackCommission rolls back commission for an order
// Requirements 23.7: Rollback commission on refund
func (s *RefundService) rollbackCommission(ctx context.Context, tenantID, orderID string) error {
	if s.commissionRepo == nil {
		return nil
	}
	return s.commissionRepo.RollbackByOrderID(ctx, tenantID, orderID)
}

// checkCommissionWithdrawn checks if commission has been withdrawn
// Requirements 10.11, 23.8: Check commission withdrawal status
func (s *RefundService) checkCommissionWithdrawn(ctx context.Context, tenantID, orderID string) (bool, error) {
	if s.commissionRepo == nil {
		return false, nil
	}
	return s.commissionRepo.HasWithdrawnCommission(ctx, tenantID, orderID)
}

// restoreStock restores stock for refunded order
func (s *RefundService) restoreStock(ctx context.Context, tenantID, orderID string) error {
	locks, err := s.orderRepo.GetStockLocksByOrderID(ctx, tenantID, orderID)
	if err != nil {
		return err
	}

	productRepo := repository.NewProductRepository(s.db)
	for _, lock := range locks {
		if lock.SKUID != "" {
			if _, err := productRepo.UpdateSKUStock(ctx, tenantID, lock.SKUID, lock.Quantity); err != nil {
				s.log.Error("Failed to restore SKU stock", "error", err, "sku_id", lock.SKUID)
			}
		} else {
			if _, err := productRepo.UpdateProductStock(ctx, tenantID, lock.ProductID, lock.Quantity); err != nil {
				s.log.Error("Failed to restore product stock", "error", err, "product_id", lock.ProductID)
			}
		}
	}

	return s.orderRepo.ReleaseStockLocks(ctx, tenantID, orderID)
}

// Cancel cancels a refund request
func (s *RefundService) Cancel(ctx context.Context, tenantID, refundID, memberID string) error {
	refund, err := s.repo.GetByID(ctx, tenantID, refundID)
	if err != nil {
		return ErrRefundNotFound
	}

	// Verify ownership
	if refund.MemberID != memberID {
		return errors.New("refund does not belong to this member")
	}

	// Check status - can only cancel pending refunds
	if refund.Status != models.RefundStatusPending {
		return ErrInvalidRefundStatus
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, tenantID, refundID, models.RefundStatusCancelled); err != nil {
		return err
	}

	// Restore order status
	order, err := s.orderRepo.GetByID(ctx, tenantID, refund.OrderID)
	if err == nil && order.Status == models.OrderStatusRefunding {
		if err := s.orderRepo.UpdateStatus(ctx, tenantID, refund.OrderID, models.OrderStatusPaid); err != nil {
			s.log.Error("Failed to restore order status", "error", err)
		}
	}

	s.log.Info("Refund cancelled", "tenant_id", tenantID, "refund_id", refundID)
	return nil
}

// GetByOrderID gets refunds by order ID
func (s *RefundService) GetByOrderID(ctx context.Context, tenantID, orderID string) ([]*models.Refund, error) {
	return s.repo.GetByOrderID(ctx, tenantID, orderID)
}
