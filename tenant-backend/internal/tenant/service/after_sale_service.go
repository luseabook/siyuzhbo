package service

import (
	"context"
	"errors"
	"fmt"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/config"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// AfterSaleService handles after-sale management operations
type AfterSaleService struct {
	db            *database.PostgresPool
	repo          *repository.AfterSaleRepository
	orderRepo     *repository.OrderRepository
	refundService *RefundService
	log           *logger.Logger
}

// NewAfterSaleService creates a new AfterSaleService
func NewAfterSaleService(db *database.PostgresPool, log *logger.Logger, cfg *config.Config) *AfterSaleService {
	return &AfterSaleService{
		db:            db,
		repo:          repository.NewAfterSaleRepository(db),
		orderRepo:     repository.NewOrderRepository(db),
		refundService: NewRefundService(db, log, cfg),
		log:           log,
	}
}

// Common errors
var (
	ErrAfterSaleNotFound      = errors.New("after-sale not found")
	ErrInvalidAfterSaleStatus = errors.New("invalid after-sale status for this operation")
	ErrAfterSaleExists        = errors.New("after-sale already exists for this order item")
)

// Create creates a new after-sale request
// Requirements 45.1: Create after-sale
func (s *AfterSaleService) Create(ctx context.Context, tenantID, memberID string, req *models.CreateAfterSaleRequest) (*models.AfterSale, error) {
	// Get order
	order, err := s.orderRepo.GetByID(ctx, tenantID, req.OrderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	// Verify order belongs to member
	if order.MemberID != memberID {
		return nil, errors.New("order does not belong to this member")
	}

	// Check order status - can apply after-sale for paid, shipped, or completed orders
	if order.Status != models.OrderStatusPaid &&
		order.Status != models.OrderStatusShipped &&
		order.Status != models.OrderStatusCompleted {
		return nil, errors.New("order cannot apply for after-sale in current status")
	}

	// Get product info from order item
	var productID, productName, productImg, skuSpec string
	var price float64
	quantity := req.Quantity
	if quantity <= 0 {
		quantity = 1
	}

	if req.OrderItemID != "" {
		for _, item := range order.Items {
			if item.ID == req.OrderItemID {
				productID = item.ProductID
				productName = item.ProductName
				productImg = item.ProductImg
				skuSpec = item.SKUSpec
				price = item.Price
				break
			}
		}
	} else if len(order.Items) > 0 {
		// Use first item if not specified
		item := order.Items[0]
		productID = item.ProductID
		productName = item.ProductName
		productImg = item.ProductImg
		skuSpec = item.SKUSpec
		price = item.Price
	}

	// Calculate refund amount if not specified
	refundAmount := req.RefundAmount
	if refundAmount <= 0 {
		refundAmount = price * float64(quantity)
	}

	// Create after-sale
	afterSale := &models.AfterSale{
		OrderID:      req.OrderID,
		OrderItemID:  req.OrderItemID,
		MemberID:     memberID,
		Type:         req.Type,
		Status:       models.AfterSaleStatusPending,
		Reason:       req.Reason,
		Description:  req.Description,
		Images:       req.Images,
		RefundAmount: refundAmount,
		ProductID:    productID,
		ProductName:  productName,
		ProductImg:   productImg,
		SKUSpec:      skuSpec,
		Price:        price,
		Quantity:     quantity,
	}

	if err := s.repo.Create(ctx, tenantID, afterSale); err != nil {
		return nil, err
	}

	// Create log
	log := &models.AfterSaleLog{
		AfterSaleID: afterSale.ID,
		Action:      "create",
		Operator:    "user",
		Remark:      fmt.Sprintf("After-sale created: %s", req.Reason),
	}
	if err := s.repo.CreateLog(ctx, tenantID, log); err != nil {
		s.log.Error("Failed to create after-sale log", "error", err)
	}

	s.log.Info("After-sale created", "tenant_id", tenantID, "after_sale_id", afterSale.ID, "order_id", req.OrderID)
	return afterSale, nil
}

// GetByID gets an after-sale by ID
// Requirements 45.2: View after-sale details
func (s *AfterSaleService) GetByID(ctx context.Context, tenantID, id string) (*models.AfterSale, error) {
	afterSale, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, ErrAfterSaleNotFound
	}
	return afterSale, nil
}

// List lists after-sales with pagination and filtering
// Requirements 45.1: View after-sale list
func (s *AfterSaleService) List(ctx context.Context, tenantID string, filter *models.AfterSaleFilter) (*models.AfterSaleListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// GetStatistics gets after-sale statistics
// Requirements 45.9: View after-sale statistics
func (s *AfterSaleService) GetStatistics(ctx context.Context, tenantID string) (*models.AfterSaleStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}

// Process processes an after-sale request
// Requirements 45.3, 45.4, 45.5: Process after-sale (approve/reject)
func (s *AfterSaleService) Process(ctx context.Context, tenantID, afterSaleID, operator string, req *models.ProcessAfterSaleRequest) error {
	afterSale, err := s.repo.GetByID(ctx, tenantID, afterSaleID)
	if err != nil {
		return ErrAfterSaleNotFound
	}

	// Check status
	if afterSale.Status != models.AfterSaleStatusPending {
		return ErrInvalidAfterSaleStatus
	}

	var newStatus models.AfterSaleStatus
	var action string

	switch req.Action {
	case "approve":
		action = "approve"
		if afterSale.Type == models.AfterSaleTypeRefund {
			// Refund only - execute refund directly
			// Requirements 45.3: Approve refund
			newStatus = models.AfterSaleStatusCompleted

			// Execute refund
			if err := s.executeRefund(ctx, tenantID, afterSale, operator); err != nil {
				s.log.Error("Failed to execute refund", "error", err)
				return err
			}
		} else if afterSale.Type == models.AfterSaleTypeReturn || afterSale.Type == models.AfterSaleTypeExchange {
			// Return/Exchange - wait for user to return
			// Requirements 45.5: Generate return address
			newStatus = models.AfterSaleStatusWaitReturn
		}
	case "reject":
		// Requirements 45.4: Reject after-sale
		action = "reject"
		newStatus = models.AfterSaleStatusRejected
	default:
		return errors.New("invalid action")
	}

	// Update after-sale
	if err := s.repo.UpdateProcess(ctx, tenantID, afterSaleID, req, operator, newStatus); err != nil {
		return err
	}

	// Create log
	log := &models.AfterSaleLog{
		AfterSaleID: afterSaleID,
		Action:      action,
		Operator:    operator,
		Remark:      req.Remark,
	}
	if req.Action == "reject" {
		log.Remark = fmt.Sprintf("Rejected: %s", req.RejectReason)
	}
	if err := s.repo.CreateLog(ctx, tenantID, log); err != nil {
		s.log.Error("Failed to create after-sale log", "error", err)
	}

	s.log.Info("After-sale processed", "tenant_id", tenantID, "after_sale_id", afterSaleID, "action", req.Action)
	return nil
}

// SubmitReturnShipment submits return shipment info
func (s *AfterSaleService) SubmitReturnShipment(ctx context.Context, tenantID, afterSaleID string, req *models.SubmitReturnShipmentRequest) error {
	afterSale, err := s.repo.GetByID(ctx, tenantID, afterSaleID)
	if err != nil {
		return ErrAfterSaleNotFound
	}

	// Check status
	if afterSale.Status != models.AfterSaleStatusWaitReturn {
		return ErrInvalidAfterSaleStatus
	}

	if err := s.repo.UpdateReturnShipment(ctx, tenantID, afterSaleID, req.ExpressCompany, req.ExpressNo); err != nil {
		return err
	}

	// Create log
	log := &models.AfterSaleLog{
		AfterSaleID: afterSaleID,
		Action:      "return_shipped",
		Operator:    "user",
		Remark:      fmt.Sprintf("Return shipped: %s %s", req.ExpressCompany, req.ExpressNo),
	}
	if err := s.repo.CreateLog(ctx, tenantID, log); err != nil {
		s.log.Error("Failed to create after-sale log", "error", err)
	}

	s.log.Info("Return shipment submitted", "tenant_id", tenantID, "after_sale_id", afterSaleID)
	return nil
}

// ConfirmReturnReceived confirms return received
// Requirements 45.6: Confirm return received and execute refund
func (s *AfterSaleService) ConfirmReturnReceived(ctx context.Context, tenantID, afterSaleID, operator string, req *models.ConfirmReturnReceivedRequest) error {
	afterSale, err := s.repo.GetByID(ctx, tenantID, afterSaleID)
	if err != nil {
		return ErrAfterSaleNotFound
	}

	// Check status
	if afterSale.Status != models.AfterSaleStatusReturned {
		return ErrInvalidAfterSaleStatus
	}

	if !req.Received {
		// Return not received properly - can reject or request re-send
		log := &models.AfterSaleLog{
			AfterSaleID: afterSaleID,
			Action:      "return_issue",
			Operator:    operator,
			Remark:      req.Remark,
		}
		if err := s.repo.CreateLog(ctx, tenantID, log); err != nil {
			s.log.Error("Failed to create after-sale log", "error", err)
		}
		return nil
	}

	// Mark return as received
	if err := s.repo.UpdateReturnReceived(ctx, tenantID, afterSaleID); err != nil {
		return err
	}

	// Execute refund or exchange
	if afterSale.Type == models.AfterSaleTypeReturn {
		if err := s.executeRefund(ctx, tenantID, afterSale, operator); err != nil {
			return err
		}
	}
	// For exchange, need to ship exchange product separately

	// Create log
	log := &models.AfterSaleLog{
		AfterSaleID: afterSaleID,
		Action:      "return_received",
		Operator:    operator,
		Remark:      "Return received and processed",
	}
	if err := s.repo.CreateLog(ctx, tenantID, log); err != nil {
		s.log.Error("Failed to create after-sale log", "error", err)
	}

	s.log.Info("Return received and processed", "tenant_id", tenantID, "after_sale_id", afterSaleID)
	return nil
}

// ShipExchange ships exchange product
// Requirements 45.7: Ship exchange product
func (s *AfterSaleService) ShipExchange(ctx context.Context, tenantID, afterSaleID, operator string, req *models.ShipExchangeRequest) error {
	afterSale, err := s.repo.GetByID(ctx, tenantID, afterSaleID)
	if err != nil {
		return ErrAfterSaleNotFound
	}

	// Check type and status
	if afterSale.Type != models.AfterSaleTypeExchange {
		return errors.New("not an exchange request")
	}
	if afterSale.Status != models.AfterSaleStatusReturned {
		return ErrInvalidAfterSaleStatus
	}

	if err := s.repo.UpdateExchangeShipment(ctx, tenantID, afterSaleID, req.ExpressCompany, req.ExpressNo); err != nil {
		return err
	}

	// Create log
	log := &models.AfterSaleLog{
		AfterSaleID: afterSaleID,
		Action:      "exchange_shipped",
		Operator:    operator,
		Remark:      fmt.Sprintf("Exchange shipped: %s %s", req.ExpressCompany, req.ExpressNo),
	}
	if err := s.repo.CreateLog(ctx, tenantID, log); err != nil {
		s.log.Error("Failed to create after-sale log", "error", err)
	}

	s.log.Info("Exchange product shipped", "tenant_id", tenantID, "after_sale_id", afterSaleID)
	return nil
}

// executeRefund executes refund for after-sale
func (s *AfterSaleService) executeRefund(ctx context.Context, tenantID string, afterSale *models.AfterSale, operator string) error {
	// Create refund request
	refundReq := &models.CreateRefundRequest{
		OrderID:     afterSale.OrderID,
		Type:        models.RefundTypeRefundOnly,
		Amount:      afterSale.RefundAmount,
		Reason:      afterSale.Reason,
		Description: afterSale.Description,
		Images:      afterSale.Images,
	}

	// Create refund through refund service
	refund, err := s.refundService.Create(ctx, tenantID, afterSale.MemberID, refundReq)
	if err != nil {
		return err
	}

	// Auto-approve the refund
	reviewReq := &models.ReviewRefundRequest{
		Approved: true,
	}
	if err := s.refundService.Review(ctx, tenantID, refund.ID, operator, reviewReq); err != nil {
		s.log.Error("Failed to auto-approve refund", "error", err)
	}

	// Update after-sale with refund ID
	if err := s.repo.UpdateRefundComplete(ctx, tenantID, afterSale.ID, refund.ID); err != nil {
		s.log.Error("Failed to update after-sale refund info", "error", err)
	}

	return nil
}

// Cancel cancels an after-sale request
func (s *AfterSaleService) Cancel(ctx context.Context, tenantID, afterSaleID, memberID string) error {
	afterSale, err := s.repo.GetByID(ctx, tenantID, afterSaleID)
	if err != nil {
		return ErrAfterSaleNotFound
	}

	// Verify ownership
	if afterSale.MemberID != memberID {
		return errors.New("after-sale does not belong to this member")
	}

	// Check status - can only cancel pending or wait_return
	if afterSale.Status != models.AfterSaleStatusPending && afterSale.Status != models.AfterSaleStatusWaitReturn {
		return ErrInvalidAfterSaleStatus
	}

	if err := s.repo.UpdateStatus(ctx, tenantID, afterSaleID, models.AfterSaleStatusCancelled); err != nil {
		return err
	}

	// Create log
	log := &models.AfterSaleLog{
		AfterSaleID: afterSaleID,
		Action:      "cancel",
		Operator:    "user",
		Remark:      "Cancelled by user",
	}
	if err := s.repo.CreateLog(ctx, tenantID, log); err != nil {
		s.log.Error("Failed to create after-sale log", "error", err)
	}

	s.log.Info("After-sale cancelled", "tenant_id", tenantID, "after_sale_id", afterSaleID)
	return nil
}

// GetLogs gets logs for an after-sale
func (s *AfterSaleService) GetLogs(ctx context.Context, tenantID, afterSaleID string) ([]*models.AfterSaleLog, error) {
	return s.repo.GetLogsByAfterSaleID(ctx, tenantID, afterSaleID)
}

// ProcessTimeoutAfterSales processes timed out after-sales
// Requirements 45.8: Auto approve on timeout
func (s *AfterSaleService) ProcessTimeoutAfterSales(ctx context.Context, tenantID string) (int, error) {
	afterSales, err := s.repo.GetTimeoutAfterSales(ctx, tenantID)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, as := range afterSales {
		// Auto approve
		if err := s.repo.UpdateAutoApproved(ctx, tenantID, as.ID); err != nil {
			s.log.Error("Failed to auto-approve after-sale", "error", err, "after_sale_id", as.ID)
			continue
		}

		// Execute refund if refund type
		if as.Type == models.AfterSaleTypeRefund {
			if err := s.executeRefund(ctx, tenantID, as, "system"); err != nil {
				s.log.Error("Failed to execute auto refund", "error", err, "after_sale_id", as.ID)
			}
		}

		// Create log
		log := &models.AfterSaleLog{
			AfterSaleID: as.ID,
			Action:      "auto_approve",
			Operator:    "system",
			Remark:      "Auto approved due to timeout",
		}
		if err := s.repo.CreateLog(ctx, tenantID, log); err != nil {
			s.log.Error("Failed to create after-sale log", "error", err)
		}

		count++
	}

	if count > 0 {
		s.log.Info("Processed timeout after-sales", "tenant_id", tenantID, "count", count)
	}

	return count, nil
}
