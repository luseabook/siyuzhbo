package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/jackc/pgx/v5"
)

// OrderService handles order management operations
type OrderService struct {
	db                    *database.PostgresPool
	repo                  *repository.OrderRepository
	productRepo           *repository.ProductRepository
	productCommissionRepo *repository.ProductCommissionRepository
	log                   *logger.Logger
}

// NewOrderService creates a new OrderService
func NewOrderService(db *database.PostgresPool, log *logger.Logger) *OrderService {
	return &OrderService{
		db:                    db,
		repo:                  repository.NewOrderRepository(db),
		productRepo:           repository.NewProductRepository(db),
		productCommissionRepo: repository.NewProductCommissionRepository(db),
		log:                   log,
	}
}

// Common errors
var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrInvalidOrderStatus = errors.New("invalid order status for this operation")
	ErrProductNotFound    = errors.New("product not found")
	ErrProductOffline     = errors.New("product is offline")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrLimitExceeded      = errors.New("purchase limit exceeded")
	ErrMinBuyNotMet       = errors.New("minimum purchase quantity not met")
)

// Create creates a new order
// Requirements 32.1, 32.2, 32.3: Create order with items, address, and coupon
func (s *OrderService) Create(ctx context.Context, tenantID, memberID string, req *models.CreateOrderRequest) (*models.CreateOrderResponse, error) {
	// Validate items and calculate totals
	var totalAmount float64
	var orderItems []*models.OrderItem
	var stockLocks []*models.StockLock

	for _, itemReq := range req.Items {
		// Get product
		product, err := s.productRepo.GetByID(ctx, tenantID, itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", ErrProductNotFound, itemReq.ProductID)
		}

		// Check product status
		if product.Status != models.ProductStatusOnline {
			return nil, fmt.Errorf("%w: %s", ErrProductOffline, product.Name)
		}

		// Check minimum buy quantity
		if itemReq.Quantity < product.MinBuy {
			return nil, fmt.Errorf("%w: %s requires minimum %d", ErrMinBuyNotMet, product.Name, product.MinBuy)
		}

		// Check purchase limit
		if product.LimitBuy > 0 {
			purchased, err := s.repo.GetMemberPurchaseQuantity(ctx, tenantID, memberID, itemReq.ProductID)
			if err != nil {
				s.log.Error("Failed to get purchase quantity", "error", err)
			}
			if purchased+itemReq.Quantity > product.LimitBuy {
				return nil, fmt.Errorf("%w: %s limit is %d, you have purchased %d", ErrLimitExceeded, product.Name, product.LimitBuy, purchased)
			}
		}

		// Get price and check stock
		var price float64
		var stock int
		var skuSpec string

		if itemReq.SKUID != "" {
			// Get SKU
			skus, err := s.productRepo.GetSKUsByProductID(ctx, tenantID, itemReq.ProductID)
			if err != nil {
				return nil, err
			}
			var sku *models.ProductSKU
			for _, s := range skus {
				if s.ID == itemReq.SKUID {
					sku = s
					break
				}
			}
			if sku == nil {
				return nil, fmt.Errorf("SKU not found: %s", itemReq.SKUID)
			}
			price = sku.Price
			stock = sku.Stock
			// Build spec string
			for k, v := range sku.SpecValues {
				if skuSpec != "" {
					skuSpec += ", "
				}
				skuSpec += fmt.Sprintf("%s: %s", k, v)
			}
		} else {
			price = product.Price
			stock = product.Stock
		}

		// Check stock
		if stock < itemReq.Quantity {
			return nil, fmt.Errorf("%w: %s only has %d in stock", ErrInsufficientStock, product.Name, stock)
		}

		// Create order item
		itemTotal := price * float64(itemReq.Quantity)
		totalAmount += itemTotal

		orderItem := &models.OrderItem{
			ProductID:   itemReq.ProductID,
			SKUID:       itemReq.SKUID,
			ProductName: product.Name,
			ProductImg:  product.MainImage,
			SKUSpec:     skuSpec,
			Price:       price,
			Quantity:    itemReq.Quantity,
			TotalAmount: itemTotal,
			IsVirtual:   product.IsVirtual,
		}
		orderItems = append(orderItems, orderItem)

		// Create stock lock
		stockLock := &models.StockLock{
			ProductID: itemReq.ProductID,
			SKUID:     itemReq.SKUID,
			Quantity:  itemReq.Quantity,
			ExpireAt:  time.Now().Add(30 * time.Minute), // Lock for 30 minutes
		}
		stockLocks = append(stockLocks, stockLock)
	}

	// Calculate freight based on product freight settings
	freightAmount := 0.0
	for _, itemReq := range req.Items {
		product, err := s.productRepo.GetByID(ctx, tenantID, itemReq.ProductID)
		if err != nil {
			continue
		}
		// 虚拟商品不计算运费
		if product.IsVirtual {
			continue
		}
		// 根据运费类型计算
		if product.FreightType == "unified" {
			// 统一运费：取所有商品中最高的运费
			if product.UnifiedFreight > freightAmount {
				freightAmount = product.UnifiedFreight
			}
		} else if product.FreightTplID != "" {
			// 运费模板：调用运费计算服务（这里简化处理，实际应该调用 FreightService）
			// TODO: 完整实现应该根据收货地址和运费模板计算
		}
	}

	// Calculate discount using coupon
	discountAmount := 0.0
	var userCouponID string
	if req.CouponID != "" {
		// Get user coupon and validate
		couponDiscount, ucID, err := s.calculateCouponDiscount(ctx, tenantID, memberID, req.CouponID, totalAmount)
		if err != nil {
			s.log.Warn("Failed to apply coupon", "error", err, "coupon_id", req.CouponID)
		} else {
			discountAmount = couponDiscount
			userCouponID = ucID
		}
	}

	// Calculate paid amount
	paidAmount := totalAmount + freightAmount - discountAmount
	if paidAmount < 0 {
		paidAmount = 0
	}

	// Create order within a transaction to ensure atomicity
	order := &models.Order{
		MemberID:        memberID,
		Status:          models.OrderStatusPending,
		TotalAmount:     totalAmount,
		FreightAmount:   freightAmount,
		DiscountAmount:  discountAmount,
		PaidAmount:      paidAmount,
		ReceiverName:    req.ReceiverName,
		ReceiverPhone:   req.ReceiverPhone,
		ReceiverAddress: req.ReceiverAddress,
		Source:          req.Source,
		RoomID:          req.RoomID,
		Remark:          req.Remark,
	}

	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := s.repo.CreateWithTx(ctx, tx, tenantID, order); err != nil {
		return nil, err
	}

	// Create order items
	for _, item := range orderItems {
		item.OrderID = order.ID
		if err := s.repo.CreateItemWithTx(ctx, tx, tenantID, item); err != nil {
			return nil, fmt.Errorf("failed to create order item: %w", err)
		}
	}
	order.Items = orderItems

	// Lock stock and deduct
	for _, lock := range stockLocks {
		lock.OrderID = order.ID
		if err := s.repo.CreateStockLockWithTx(ctx, tx, tenantID, lock); err != nil {
			return nil, fmt.Errorf("failed to create stock lock: %w", err)
		}

		// Deduct stock
		if lock.SKUID != "" {
			if _, err := s.productRepo.UpdateSKUStockWithTx(ctx, tx, tenantID, lock.SKUID, -lock.Quantity); err != nil {
				return nil, fmt.Errorf("failed to deduct SKU stock: %w", err)
			}
		} else {
			if _, err := s.productRepo.UpdateProductStockWithTx(ctx, tx, tenantID, lock.ProductID, -lock.Quantity); err != nil {
				return nil, fmt.Errorf("failed to deduct product stock: %w", err)
			}
		}
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:  order.ID,
		ToStatus: models.OrderStatusPending,
		Remark:   "Order created",
	}
	if err := s.repo.CreateStatusLogWithTx(ctx, tx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Mark coupon as used
	if userCouponID != "" {
		if err := s.markCouponUsedWithTx(ctx, tx, tenantID, userCouponID, order.ID); err != nil {
			return nil, fmt.Errorf("failed to mark coupon as used: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit order transaction: %w", err)
	}

	s.log.Info("Order created", "tenant_id", tenantID, "order_id", order.ID, "order_no", order.OrderNo, "member_id", memberID)

	return &models.CreateOrderResponse{
		Order: order,
		PaymentInfo: &models.PaymentInfo{
			OrderID:    order.ID,
			OrderNo:    order.OrderNo,
			PayAmount:  paidAmount,
			ExpireTime: time.Now().Add(30 * time.Minute).Unix(),
		},
	}, nil
}

// GetByID gets an order by ID
func (s *OrderService) GetByID(ctx context.Context, tenantID, id string) (*models.Order, error) {
	order, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, ErrOrderNotFound
	}
	return order, nil
}

// GetByOrderNo gets an order by order number
func (s *OrderService) GetByOrderNo(ctx context.Context, tenantID, orderNo string) (*models.Order, error) {
	return s.repo.GetByOrderNo(ctx, tenantID, orderNo)
}

// List lists orders with pagination and filtering
// Requirements 10.1, 10.2: Filter and search orders
func (s *OrderService) List(ctx context.Context, tenantID string, filter *models.OrderFilter) (*models.OrderListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// GetStatistics gets order statistics
// Requirements 10.29: Order count by status
func (s *OrderService) GetStatistics(ctx context.Context, tenantID string) (*models.OrderStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}

// GetStatusLogs gets status logs for an order
// Requirements 10.32: View order status change history
func (s *OrderService) GetStatusLogs(ctx context.Context, tenantID, orderID string) ([]*models.OrderStatusLog, error) {
	return s.repo.GetStatusLogs(ctx, tenantID, orderID)
}

// Ship ships an order
// Requirements 10.4: Ship order with logistics info
func (s *OrderService) Ship(ctx context.Context, tenantID, orderID, operator string, req *models.ShipOrderRequest) error {
	order, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check status
	if order.Status != models.OrderStatusPaid {
		return ErrInvalidOrderStatus
	}

	// Update shipping info
	if err := s.repo.UpdateShipping(ctx, tenantID, orderID, req.ExpressCompany, req.ExpressNo, req.ShipTime); err != nil {
		return err
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    orderID,
		FromStatus: order.Status,
		ToStatus:   models.OrderStatusShipped,
		Operator:   operator,
		Remark:     fmt.Sprintf("Shipped via %s, tracking: %s", req.ExpressCompany, req.ExpressNo),
	}
	if req.NoLogistics {
		statusLog.Remark = "Shipped without logistics"
	}
	if err := s.repo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Create purchase records for limit tracking
	for _, item := range order.Items {
		if err := s.repo.CreatePurchaseRecord(ctx, tenantID, order.MemberID, item.ProductID, orderID, item.Quantity); err != nil {
			s.log.Error("Failed to create purchase record", "error", err)
		}
	}

	// 上报物流信息到微信
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s.uploadShippingToWechat(ctx, tenantID, order, req)
	}()

	s.log.Info("Order shipped", "tenant_id", tenantID, "order_id", orderID, "express", req.ExpressCompany, "tracking", req.ExpressNo)
	return nil
}

// uploadShippingToWechat 上报物流信息到微信
func (s *OrderService) uploadShippingToWechat(ctx context.Context, tenantID string, order *models.Order, req *models.ShipOrderRequest) {
	tenantSchema := "tenant_" + tenantID
	wechatOrderSvc := NewWechatOrderService(s.db, s.log)

	// 获取用户 openid
	openID := s.getMemberOpenID(ctx, tenantSchema, order.MemberID)
	if openID == "" {
		s.log.Warn("无法获取用户openid，跳过微信物流上报", "member_id", order.MemberID)
		return
	}

	// 获取订单商品描述
	itemDesc := "商品"
	if len(order.Items) > 0 {
		itemDesc = order.Items[0].ProductName
		if len(order.Items) > 1 {
			itemDesc += fmt.Sprintf(" 等%d件商品", len(order.Items))
		}
	}

	// 构建发货信息请求
	shippingReq := &WechatShippingRequest{
		OrderKey: OrderKey{
			OrderNumberType: 2, // 使用商户订单号
			OutTradeNo:      order.OrderNo,
		},
		DeliveryMode: 1, // 统一发货
		UploadTime:   time.Now().Format(time.RFC3339),
		Payer: Payer{
			OpenID: openID,
		},
	}

	if req.NoLogistics {
		// 无需物流
		shippingReq.LogisticsType = 3 // 虚拟商品
		shippingReq.ShippingList = []ShippingItem{
			{ItemDesc: itemDesc},
		}
	} else {
		// 实体物流
		shippingReq.LogisticsType = 1
		shippingReq.ShippingList = []ShippingItem{
			{
				TrackingNo:     req.ExpressNo,
				ExpressCompany: s.getExpressCompanyCode(req.ExpressCompany),
				ItemDesc:       itemDesc,
			},
		}
	}

	if err := wechatOrderSvc.UploadShippingInfo(ctx, tenantSchema, shippingReq); err != nil {
		s.log.Error("上报物流信息到微信失败", "error", err, "order_id", order.ID)
	} else {
		s.log.Info("上报物流信息到微信成功", "order_id", order.ID)
	}
}

// getMemberOpenID 获取会员的微信 openid
func (s *OrderService) getMemberOpenID(ctx context.Context, tenantSchema, memberID string) string {
	query := fmt.Sprintf(`SELECT COALESCE(openid, '') FROM %s.members WHERE id = $1`, tenantSchema)
	var openID string
	s.db.Pool().QueryRow(ctx, query, memberID).Scan(&openID)
	return openID
}

// getExpressCompanyCode 获取快递公司编码（微信要求的标准编码）
func (s *OrderService) getExpressCompanyCode(companyName string) string {
	// 常见快递公司编码映射
	codeMap := map[string]string{
		"顺丰":   "SF",
		"顺丰速运": "SF",
		"圆通":   "YTO",
		"圆通速递": "YTO",
		"中通":   "ZTO",
		"中通快递": "ZTO",
		"韵达":   "YD",
		"韵达快递": "YD",
		"申通":   "STO",
		"申通快递": "STO",
		"邮政":   "YZPY",
		"EMS":  "EMS",
		"京东":   "JD",
		"京东快递": "JD",
		"极兔":   "JTSD",
		"极兔速递": "JTSD",
		"德邦":   "DBL",
		"德邦快递": "DBL",
	}
	if code, ok := codeMap[companyName]; ok {
		return code
	}
	return companyName // 如果没有匹配，返回原名称
}

// BatchShip batch ships orders
// Requirements 10.5: Batch ship orders
func (s *OrderService) BatchShip(ctx context.Context, tenantID, operator string, req *models.BatchShipOrderRequest) (int, int, error) {
	success := 0
	failed := 0

	for _, item := range req.Orders {
		shipReq := &models.ShipOrderRequest{
			ExpressCompany: item.ExpressCompany,
			ExpressNo:      item.ExpressNo,
		}
		if err := s.Ship(ctx, tenantID, item.OrderID, operator, shipReq); err != nil {
			s.log.Error("Failed to ship order", "error", err, "order_id", item.OrderID)
			failed++
		} else {
			success++
		}
	}

	return success, failed, nil
}

// Complete marks order as completed
func (s *OrderService) Complete(ctx context.Context, tenantID, orderID, operator string) error {
	order, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check status
	if order.Status != models.OrderStatusShipped {
		return ErrInvalidOrderStatus
	}

	if err := s.repo.Complete(ctx, tenantID, orderID); err != nil {
		return err
	}

	// Consume stock locks
	if err := s.repo.ConsumeStockLocks(ctx, tenantID, orderID); err != nil {
		s.log.Error("Failed to consume stock locks", "error", err)
	}

	// Increment product sales
	for _, item := range order.Items {
		if err := s.productRepo.IncrementSales(ctx, tenantID, item.ProductID, item.Quantity); err != nil {
			s.log.Error("Failed to increment sales", "error", err, "product_id", item.ProductID)
		}
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    orderID,
		FromStatus: order.Status,
		ToStatus:   models.OrderStatusCompleted,
		Operator:   operator,
		Remark:     "Order completed",
	}
	if err := s.repo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	s.log.Info("Order completed", "tenant_id", tenantID, "order_id", orderID)
	return nil
}

// Cancel cancels an order
func (s *OrderService) Cancel(ctx context.Context, tenantID, orderID, operator, reason string) error {
	order, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check status - can only cancel pending orders
	if order.Status != models.OrderStatusPending {
		return ErrInvalidOrderStatus
	}

	if err := s.repo.UpdateStatus(ctx, tenantID, orderID, models.OrderStatusCancelled); err != nil {
		return err
	}

	// Release stock locks and restore stock
	locks, err := s.repo.GetStockLocksByOrderID(ctx, tenantID, orderID)
	if err != nil {
		s.log.Error("Failed to get stock locks", "error", err)
	} else {
		for _, lock := range locks {
			if lock.SKUID != "" {
				if _, err := s.productRepo.UpdateSKUStock(ctx, tenantID, lock.SKUID, lock.Quantity); err != nil {
					s.log.Error("Failed to restore SKU stock", "error", err)
				}
			} else {
				if _, err := s.productRepo.UpdateProductStock(ctx, tenantID, lock.ProductID, lock.Quantity); err != nil {
					s.log.Error("Failed to restore product stock", "error", err)
				}
			}
		}
	}

	if err := s.repo.ReleaseStockLocks(ctx, tenantID, orderID); err != nil {
		s.log.Error("Failed to release stock locks", "error", err)
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    orderID,
		FromStatus: order.Status,
		ToStatus:   models.OrderStatusCancelled,
		Operator:   operator,
		Remark:     reason,
	}
	if err := s.repo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	s.log.Info("Order cancelled", "tenant_id", tenantID, "order_id", orderID, "reason", reason)
	return nil
}

// UpdateReceiver updates order receiver info
// Requirements 10.10: Update receiver info before shipping
func (s *OrderService) UpdateReceiver(ctx context.Context, tenantID, orderID string, req *models.UpdateReceiverRequest) error {
	order, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check status - can only update before shipping
	if order.Status != models.OrderStatusPending && order.Status != models.OrderStatusPaid {
		return ErrInvalidOrderStatus
	}

	return s.repo.UpdateReceiver(ctx, tenantID, orderID, req)
}

// UpdateSellerRemark updates seller remark
// Requirements 10.22: Add seller remark
func (s *OrderService) UpdateSellerRemark(ctx context.Context, tenantID, orderID, remark string) error {
	_, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return ErrOrderNotFound
	}
	return s.repo.UpdateSellerRemark(ctx, tenantID, orderID, remark)
}

// GetOrdersForExport gets orders for export
// Requirements 10.25: Export orders to Excel
func (s *OrderService) GetOrdersForExport(ctx context.Context, tenantID string, filter *models.OrderExportFilter) ([]*models.Order, error) {
	orders, err := s.repo.GetOrdersForExport(ctx, tenantID, filter)
	if err != nil {
		return nil, err
	}

	// Load items for each order
	for _, order := range orders {
		items, err := s.repo.GetItemsByOrderID(ctx, tenantID, order.ID)
		if err != nil {
			s.log.Error("Failed to get order items", "error", err, "order_id", order.ID)
			continue
		}
		order.Items = items
	}

	return orders, nil
}

// CheckPurchaseLimit checks if member can purchase the product
// Requirements 32.10: Check purchase limit
func (s *OrderService) CheckPurchaseLimit(ctx context.Context, tenantID, memberID, productID string, quantity int) error {
	product, err := s.productRepo.GetByID(ctx, tenantID, productID)
	if err != nil {
		return ErrProductNotFound
	}

	if product.LimitBuy <= 0 {
		return nil // No limit
	}

	purchased, err := s.repo.GetMemberPurchaseQuantity(ctx, tenantID, memberID, productID)
	if err != nil {
		return err
	}

	if purchased+quantity > product.LimitBuy {
		return fmt.Errorf("%w: limit is %d, you have purchased %d", ErrLimitExceeded, product.LimitBuy, purchased)
	}

	return nil
}

// SplitShip ships an order in multiple packages
// Requirements 10.6: Split order into multiple packages
func (s *OrderService) SplitShip(ctx context.Context, tenantID, orderID, operator string, req *models.SplitShipRequest) error {
	order, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check status
	if order.Status != models.OrderStatusPaid {
		return ErrInvalidOrderStatus
	}

	// Validate all item IDs belong to this order
	orderItemIDs := make(map[string]bool)
	for _, item := range order.Items {
		orderItemIDs[item.ID] = true
	}

	for _, pkg := range req.Packages {
		for _, itemID := range pkg.ItemIDs {
			if !orderItemIDs[itemID] {
				return fmt.Errorf("item %s does not belong to this order", itemID)
			}
		}
	}

	// Create shipments for each package
	for _, pkg := range req.Packages {
		shipment := &models.OrderShipment{
			OrderID:        orderID,
			ExpressCompany: pkg.ExpressCompany,
			ExpressNo:      pkg.ExpressNo,
		}

		if err := s.repo.CreateShipment(ctx, tenantID, shipment); err != nil {
			return err
		}

		// Link items to shipment
		for _, itemID := range pkg.ItemIDs {
			if err := s.repo.CreateShipmentItem(ctx, tenantID, shipment.ID, itemID); err != nil {
				s.log.Error("Failed to create shipment item", "error", err)
			}
		}
	}

	// Check if all items are shipped
	allShipped, err := s.repo.CheckAllItemsShipped(ctx, tenantID, orderID)
	if err != nil {
		s.log.Error("Failed to check shipped status", "error", err)
	}

	// Update order status if all items shipped
	if allShipped {
		if err := s.repo.UpdateStatus(ctx, tenantID, orderID, models.OrderStatusShipped); err != nil {
			return err
		}
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    orderID,
		FromStatus: order.Status,
		ToStatus:   models.OrderStatusShipped,
		Operator:   operator,
		Remark:     fmt.Sprintf("Split shipped into %d packages", len(req.Packages)),
	}
	if err := s.repo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	// Create purchase records
	for _, item := range order.Items {
		if err := s.repo.CreatePurchaseRecord(ctx, tenantID, order.MemberID, item.ProductID, orderID, item.Quantity); err != nil {
			s.log.Error("Failed to create purchase record", "error", err)
		}
	}

	s.log.Info("Order split shipped", "tenant_id", tenantID, "order_id", orderID, "packages", len(req.Packages))
	return nil
}

// MergeShip ships multiple orders in one package
// Requirements 10.7: Merge multiple orders into one package
func (s *OrderService) MergeShip(ctx context.Context, tenantID, operator string, req *models.MergeShipRequest) error {
	// Validate all orders belong to the same member and are in paid status
	var memberID string
	for i, orderID := range req.OrderIDs {
		order, err := s.repo.GetByID(ctx, tenantID, orderID)
		if err != nil {
			return fmt.Errorf("order %s not found", orderID)
		}

		if order.Status != models.OrderStatusPaid {
			return fmt.Errorf("order %s is not in paid status", orderID)
		}

		if i == 0 {
			memberID = order.MemberID
		} else if order.MemberID != memberID {
			return errors.New("all orders must belong to the same member")
		}
	}

	// Ship each order with the same tracking info
	for _, orderID := range req.OrderIDs {
		shipReq := &models.ShipOrderRequest{
			ExpressCompany: req.ExpressCompany,
			ExpressNo:      req.ExpressNo,
		}
		if err := s.Ship(ctx, tenantID, orderID, operator, shipReq); err != nil {
			s.log.Error("Failed to ship order in merge", "error", err, "order_id", orderID)
		}
	}

	s.log.Info("Orders merge shipped", "tenant_id", tenantID, "order_count", len(req.OrderIDs), "express", req.ExpressCompany)
	return nil
}

// GetShipments gets all shipments for an order
func (s *OrderService) GetShipments(ctx context.Context, tenantID, orderID string) ([]*models.OrderShipment, error) {
	shipments, err := s.repo.GetShipmentsByOrderID(ctx, tenantID, orderID)
	if err != nil {
		return nil, err
	}

	// Load items for each shipment
	for _, shipment := range shipments {
		items, err := s.repo.GetShipmentItemsByShipmentID(ctx, tenantID, shipment.ID)
		if err != nil {
			s.log.Error("Failed to get shipment items", "error", err)
			continue
		}
		shipment.Items = items
	}

	return shipments, nil
}

// AddShipment adds a new shipment to an order (supports multiple packages)
// Allows adding shipments to orders in paid or shipped status
func (s *OrderService) AddShipment(ctx context.Context, tenantID, orderID, operator string, req *models.AddShipmentRequest) (*models.OrderShipment, error) {
	order, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	// Allow adding shipments to paid or shipped orders
	if order.Status != models.OrderStatusPaid && order.Status != models.OrderStatusShipped {
		return nil, ErrInvalidOrderStatus
	}

	// Create shipment record
	shipment := &models.OrderShipment{
		OrderID:        orderID,
		ExpressCompany: req.ExpressCompany,
		ExpressNo:      req.ExpressNo,
	}
	if err := s.repo.CreateShipment(ctx, tenantID, shipment); err != nil {
		return nil, err
	}

	// If order is still in paid status, update to shipped
	if order.Status == models.OrderStatusPaid {
		if err := s.repo.UpdateShipping(ctx, tenantID, orderID, req.ExpressCompany, req.ExpressNo, nil); err != nil {
			s.log.Error("Failed to update shipping status", "error", err)
		}

		// Create status log
		statusLog := &models.OrderStatusLog{
			OrderID:    orderID,
			FromStatus: order.Status,
			ToStatus:   models.OrderStatusShipped,
			Operator:   operator,
			Remark:     fmt.Sprintf("发货: %s %s", req.ExpressCompany, req.ExpressNo),
		}
		if err := s.repo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
			s.log.Error("Failed to create status log", "error", err)
		}

		// Create purchase records for limit tracking
		for _, item := range order.Items {
			if err := s.repo.CreatePurchaseRecord(ctx, tenantID, order.MemberID, item.ProductID, orderID, item.Quantity); err != nil {
				s.log.Error("Failed to create purchase record", "error", err)
			}
		}
	} else {
		// Order already shipped, just log the new package
		statusLog := &models.OrderStatusLog{
			OrderID:    orderID,
			FromStatus: order.Status,
			ToStatus:   order.Status,
			Operator:   operator,
			Remark:     fmt.Sprintf("添加包裹: %s %s", req.ExpressCompany, req.ExpressNo),
		}
		if err := s.repo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
			s.log.Error("Failed to create status log", "error", err)
		}
	}

	s.log.Info("Shipment added to order", "tenant_id", tenantID, "order_id", orderID, "express", req.ExpressCompany, "tracking", req.ExpressNo)
	return shipment, nil
}

// TransitionStatus transitions order to a new status with validation
// Requirements 10.29, 10.32: State machine management with logging
func (s *OrderService) TransitionStatus(ctx context.Context, tenantID, orderID, operator string, targetStatus models.OrderStatus, remark string) error {
	// Get current status
	currentStatus, err := s.repo.GetStatus(ctx, tenantID, orderID)
	if err != nil {
		return ErrOrderNotFound
	}

	// Validate transition
	if !currentStatus.CanTransitionTo(targetStatus) {
		return fmt.Errorf("%w: cannot transition from %s to %s", ErrInvalidOrderStatus, currentStatus, targetStatus)
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, tenantID, orderID, targetStatus); err != nil {
		return err
	}

	// Create status log
	statusLog := &models.OrderStatusLog{
		OrderID:    orderID,
		FromStatus: currentStatus,
		ToStatus:   targetStatus,
		Operator:   operator,
		Remark:     remark,
	}
	if err := s.repo.CreateStatusLog(ctx, tenantID, statusLog); err != nil {
		s.log.Error("Failed to create status log", "error", err)
	}

	s.log.Info("Order status transitioned",
		"tenant_id", tenantID,
		"order_id", orderID,
		"from", currentStatus,
		"to", targetStatus,
	)

	return nil
}

// GetOrderWithLogs gets an order with its status logs
func (s *OrderService) GetOrderWithLogs(ctx context.Context, tenantID, orderID string) (*models.Order, []*models.OrderStatusLog, error) {
	order, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return nil, nil, ErrOrderNotFound
	}

	logs, err := s.repo.GetStatusLogs(ctx, tenantID, orderID)
	if err != nil {
		s.log.Error("Failed to get status logs", "error", err)
		logs = []*models.OrderStatusLog{}
	}

	return order, logs, nil
}

// AutoCancelExpiredOrders cancels orders that have been pending for too long
// Requirements 10.30: Auto cancel unpaid orders
func (s *OrderService) AutoCancelExpiredOrders(ctx context.Context, tenantID string, expireMinutes int) (int, error) {
	// This would typically be called by a scheduled job
	// For now, we just provide the method signature
	s.log.Info("Auto cancel expired orders", "tenant_id", tenantID, "expire_minutes", expireMinutes)
	return 0, nil
}

// AutoCompleteShippedOrders auto-completes orders that have been shipped for too long
// Requirements 10.31: Auto confirm receipt
func (s *OrderService) AutoCompleteShippedOrders(ctx context.Context, tenantID string, expireDays int) (int, error) {
	// This would typically be called by a scheduled job
	s.log.Info("Auto complete shipped orders", "tenant_id", tenantID, "expire_days", expireDays)
	return 0, nil
}

// ExportOrders exports orders to Excel format
// Requirements 10.25: Export orders to Excel
// Requirements 5.1, 5.2, 5.3, 5.4, 5.5: Include commission information
func (s *OrderService) ExportOrders(ctx context.Context, tenantID string, filter *models.OrderExportFilter) ([]*models.OrderExportRow, error) {
	orders, err := s.repo.GetOrdersForExport(ctx, tenantID, filter)
	if err != nil {
		return nil, err
	}

	rows := make([]*models.OrderExportRow, len(orders))
	for i, order := range orders {
		// Load items
		items, err := s.repo.GetItemsByOrderID(ctx, tenantID, order.ID)
		if err != nil {
			s.log.Error("Failed to get order items", "error", err, "order_id", order.ID)
		}

		// Build product info string and calculate commission info
		var productInfo string
		var commissionType string = "系统默认"
		var firstRate, secondRate float64
		var firstCommission, secondCommission float64
		var hasCustomCommission bool

		for j, item := range items {
			if j > 0 {
				productInfo += "; "
			}
			productInfo += fmt.Sprintf("%s x%d", item.ProductName, item.Quantity)
			if item.SKUSpec != "" {
				productInfo += fmt.Sprintf(" (%s)", item.SKUSpec)
			}

			// Get product commission policy
			// Requirements 5.1, 5.2, 5.3: Get commission info for each product
			policy, err := s.productCommissionRepo.GetProductCommission(ctx, tenantID, item.ProductID)
			if err != nil {
				s.log.Error("Failed to get product commission policy", "error", err, "product_id", item.ProductID)
				continue
			}

			// Requirements 5.4, 5.5: Determine commission type
			if policy != nil && policy.Enabled {
				hasCustomCommission = true
				firstRate = policy.FirstRate
				secondRate = policy.SecondRate
			}
		}

		// Set commission type based on whether custom commission is used
		// Requirements 5.4: 系统默认, Requirements 5.5: 商品独立
		if hasCustomCommission {
			commissionType = "商品独立"
		}

		// Calculate commission amounts based on paid amount
		// Requirements 5.3: Calculate commission amounts
		if order.PaidAmount > 0 {
			firstCommission = order.PaidAmount * firstRate / 100
			secondCommission = order.PaidAmount * secondRate / 100
		}

		paidAt := ""
		if order.PaidAt != nil {
			paidAt = order.PaidAt.Format("2006-01-02 15:04:05")
		}
		shippedAt := ""
		if order.ShippedAt != nil {
			shippedAt = order.ShippedAt.Format("2006-01-02 15:04:05")
		}

		rows[i] = &models.OrderExportRow{
			OrderNo:         order.OrderNo,
			Status:          order.Status.GetStatusDisplayName(),
			MemberName:      order.MemberName,
			MemberPhone:     order.MemberPhone,
			ReceiverName:    order.ReceiverName,
			ReceiverPhone:   order.ReceiverPhone,
			ReceiverAddress: order.ReceiverAddress,
			ProductInfo:     productInfo,
			TotalAmount:     order.TotalAmount,
			FreightAmount:   order.FreightAmount,
			DiscountAmount:  order.DiscountAmount,
			PaidAmount:      order.PaidAmount,
			PayMethod:       order.PayMethod,
			PaidAt:          paidAt,
			ShippedAt:       shippedAt,
			ExpressCompany:  order.ExpressCompany,
			ExpressNo:       order.ExpressNo,
			Remark:          order.Remark,
			SellerRemark:    order.SellerRemark,
			CreatedAt:       order.CreatedAt.Format("2006-01-02 15:04:05"),
			// Commission fields - Requirements 5.1, 5.2, 5.3
			CommissionType:   commissionType,
			FirstRate:        firstRate,
			SecondRate:       secondRate,
			FirstCommission:  firstCommission,
			SecondCommission: secondCommission,
		}
	}

	return rows, nil
}

// GetPrintData gets print data for an order
// Requirements 10.23, 10.24: Print order receipt and shipping label
func (s *OrderService) GetPrintData(ctx context.Context, tenantID, orderID, printType string) (*models.OrderPrintData, error) {
	order, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	items := make([]*models.OrderPrintItem, len(order.Items))
	for i, item := range order.Items {
		items[i] = &models.OrderPrintItem{
			ProductName: item.ProductName,
			SKUSpec:     item.SKUSpec,
			Price:       item.Price,
			Quantity:    item.Quantity,
			TotalAmount: item.TotalAmount,
		}
	}

	return &models.OrderPrintData{
		OrderNo:         order.OrderNo,
		Status:          order.Status.GetStatusDisplayName(),
		ReceiverName:    order.ReceiverName,
		ReceiverPhone:   order.ReceiverPhone,
		ReceiverAddress: order.ReceiverAddress,
		Items:           items,
		TotalAmount:     order.TotalAmount,
		FreightAmount:   order.FreightAmount,
		DiscountAmount:  order.DiscountAmount,
		PaidAmount:      order.PaidAmount,
		Remark:          order.Remark,
		CreatedAt:       order.CreatedAt.Format("2006-01-02 15:04:05"),
		PrintType:       printType,
	}, nil
}

// BatchGetPrintData gets print data for multiple orders
// Requirements 10.33: Batch print orders
func (s *OrderService) BatchGetPrintData(ctx context.Context, tenantID string, req *models.BatchPrintRequest) ([]*models.OrderPrintData, error) {
	printDataList := make([]*models.OrderPrintData, 0, len(req.OrderIDs))

	for _, orderID := range req.OrderIDs {
		printData, err := s.GetPrintData(ctx, tenantID, orderID, req.PrintType)
		if err != nil {
			s.log.Error("Failed to get print data", "error", err, "order_id", orderID)
			continue
		}
		printDataList = append(printDataList, printData)
	}

	return printDataList, nil
}

// GetPendingShipmentOrders gets orders that are ready for shipment (paid status)
// Requirements 10.5: Get orders ready for batch shipment
func (s *OrderService) GetPendingShipmentOrders(ctx context.Context, tenantID string) ([]*models.PendingShipmentOrder, error) {
	return s.repo.GetPendingShipmentOrders(ctx, tenantID)
}

// calculateCouponDiscount calculates the discount amount for a coupon
func (s *OrderService) calculateCouponDiscount(ctx context.Context, tenantID, memberID, couponID string, orderAmount float64) (float64, string, error) {
	schema := database.GetSchemaName(tenantID)

	// Get user coupon
	query := fmt.Sprintf(`
		SELECT uc.id, uc.status, c.type, c.value, c.min_price, c.use_start_time, c.use_end_time
		FROM %s.user_coupons uc
		JOIN %s.coupons c ON uc.coupon_id = c.id
		WHERE uc.coupon_id = $1 AND uc.user_id = $2 AND uc.status = 'unused'
		ORDER BY uc.created_at DESC
		LIMIT 1
	`, schema, schema)

	var userCouponID string
	var status string
	var couponType string
	var value float64
	var minPrice float64
	var startTime, endTime time.Time

	err := s.db.Pool().QueryRow(ctx, query, couponID, memberID).Scan(
		&userCouponID, &status, &couponType, &value, &minPrice, &startTime, &endTime,
	)
	if err != nil {
		return 0, "", fmt.Errorf("优惠券不可用")
	}

	// Check time validity
	now := time.Now()
	if now.Before(startTime) || now.After(endTime) {
		return 0, "", fmt.Errorf("优惠券不在有效期内")
	}

	// Check minimum order amount
	if orderAmount < minPrice {
		return 0, "", fmt.Errorf("订单金额未达到优惠券使用门槛")
	}

	// Calculate discount based on coupon type
	var discount float64
	switch couponType {
	case "full_reduce":
		// 满减券：直接减去优惠金额
		discount = value
	case "discount":
		// 折扣券：value 是折扣率，如 0.8 表示 8 折
		if value <= 0 || value >= 1 {
			return 0, "", fmt.Errorf("invalid discount rate: %v, must be between 0 and 1", value)
		}
		discount = orderAmount * (1 - value)
	case "product":
		// 商品券：直接减去优惠金额
		discount = value
	default:
		discount = value
	}

	// Ensure discount doesn't exceed order amount
	if discount > orderAmount {
		discount = orderAmount
	}

	return discount, userCouponID, nil
}

// markCouponUsed marks a user coupon as used
func (s *OrderService) markCouponUsed(ctx context.Context, tenantID, userCouponID, orderID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.user_coupons 
		SET status = 'used', used_at = $1, used_order_id = $2 
		WHERE id = $3 AND status = 'unused'
	`, schema)

	result, err := s.db.Pool().Exec(ctx, query, now, orderID, userCouponID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("优惠券已被使用")
	}

	// Update coupon use count
	updateQuery := fmt.Sprintf(`
		UPDATE %s.coupons SET use_count = use_count + 1 
		WHERE id = (SELECT coupon_id FROM %s.user_coupons WHERE id = $1)
	`, schema, schema)
	s.db.Pool().Exec(ctx, updateQuery, userCouponID)

	return nil
}

// markCouponUsedWithTx marks a user coupon as used within a transaction
func (s *OrderService) markCouponUsedWithTx(ctx context.Context, tx pgx.Tx, tenantID, userCouponID, orderID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.user_coupons
		SET status = 'used', used_at = $1, used_order_id = $2
		WHERE id = $3 AND status = 'unused'
	`, schema)

	result, err := tx.Exec(ctx, query, now, orderID, userCouponID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("优惠券已被使用")
	}

	// Update coupon use count
	updateQuery := fmt.Sprintf(`
		UPDATE %s.coupons SET use_count = use_count + 1
		WHERE id = (SELECT coupon_id FROM %s.user_coupons WHERE id = $1)
	`, schema, schema)
	tx.Exec(ctx, updateQuery, userCouponID)

	return nil
}

// GetUserOrderCounts gets order counts by status for a user
func (s *OrderService) GetUserOrderCounts(ctx context.Context, tenantID, memberID string) (map[string]int, error) {
	return s.repo.GetUserOrderCounts(ctx, tenantID, memberID)
}

// UserDelete soft deletes an order for a user
func (s *OrderService) UserDelete(ctx context.Context, tenantID, orderID, memberID string) error {
	return s.repo.UserDelete(ctx, tenantID, orderID, memberID)
}

// PartialRefund creates a partial refund for an order
// Requirements: Operator can initiate partial refund for paid/shipped/completed orders
func (s *OrderService) PartialRefund(ctx context.Context, tenantID, orderID string, amount float64, reason, description, operator string) (map[string]interface{}, error) {
	order, err := s.repo.GetByID(ctx, tenantID, orderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	// Check order status - can only refund paid, shipped, or completed orders
	if order.Status != models.OrderStatusPaid &&
		order.Status != models.OrderStatusShipped &&
		order.Status != models.OrderStatusCompleted {
		return nil, fmt.Errorf("订单状态不支持退款")
	}

	// Check refund amount
	refundedAmount := order.RefundedAmount
	maxRefundable := order.PaidAmount - refundedAmount
	if amount > maxRefundable {
		return nil, fmt.Errorf("退款金额不能超过可退金额 %.2f", maxRefundable)
	}

	// Create refund record
	refundID := fmt.Sprintf("RF%d%s", time.Now().UnixNano()/1000000, orderID[:8])
	schema := database.GetSchemaName(tenantID)

	// Insert refund record
	refundQuery := fmt.Sprintf(`
		INSERT INTO %s.refunds (id, order_id, member_id, type, status, amount, reason, description, operator, created_at, updated_at)
		VALUES ($1, $2, $3, 'refund', 'approved', $4, $5, $6, $7, NOW(), NOW())
	`, schema)
	_, err = s.db.Pool().Exec(ctx, refundQuery, refundID, orderID, order.MemberID, amount, reason, description, operator)
	if err != nil {
		s.log.Error("Failed to create refund record", "error", err)
		return nil, fmt.Errorf("创建退款记录失败")
	}

	// Update order refunded_amount
	newRefundedAmount := refundedAmount + amount
	updateQuery := fmt.Sprintf(`
		UPDATE %s.orders SET refunded_amount = $1, updated_at = NOW() WHERE id = $2
	`, schema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, newRefundedAmount, orderID)
	if err != nil {
		s.log.Error("Failed to update order refunded amount", "error", err)
	}

	// If fully refunded, update order status
	if newRefundedAmount >= order.PaidAmount {
		statusQuery := fmt.Sprintf(`UPDATE %s.orders SET status = 'refunded', updated_at = NOW() WHERE id = $1`, schema)
		s.db.Pool().Exec(ctx, statusQuery, orderID)

		// Create status log
		logQuery := fmt.Sprintf(`
			INSERT INTO %s.order_status_logs (id, order_id, from_status, to_status, operator, remark, created_at)
			VALUES ($1, $2, $3, 'refunded', $4, $5, NOW())
		`, schema)
		logID := fmt.Sprintf("LOG%d", time.Now().UnixNano()/1000000)
		s.db.Pool().Exec(ctx, logQuery, logID, orderID, order.Status, operator, fmt.Sprintf("部分退款完成，累计退款 %.2f", newRefundedAmount))
	}

	s.log.Info("Partial refund created", "tenant_id", tenantID, "order_id", orderID, "amount", amount, "operator", operator)

	return map[string]interface{}{
		"refund_id":       refundID,
		"amount":          amount,
		"refunded_amount": newRefundedAmount,
		"message":         "退款成功",
	}, nil
}
