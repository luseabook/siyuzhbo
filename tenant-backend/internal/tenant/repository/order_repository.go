package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// OrderRepository handles order data operations
type OrderRepository struct {
	db *database.PostgresPool
}

// NewOrderRepository creates a new OrderRepository
func NewOrderRepository(db *database.PostgresPool) *OrderRepository {
	return &OrderRepository{db: db}
}

// getSchemaName returns the schema name for a tenant
func getSchemaName(tenantID string) string {
	// ����Ѿ��� tenant_ ǰ׺��ֱ�ӷ���
	if strings.HasPrefix(tenantID, "tenant_") {
		return tenantID
	}
	return fmt.Sprintf("tenant_%s", tenantID)
}

// generateOrderNo generates a unique order number
func generateOrderNo() string {
	now := time.Now()
	return fmt.Sprintf("%s%d", now.Format("20060102150405"), now.UnixNano()%10000)
}

// Create creates a new order
// Requirements 32.1: Create order
func (r *OrderRepository) Create(ctx context.Context, tenantID string, order *models.Order) error {
	schema := getSchemaName(tenantID)
	if order.ID == "" {
		order.ID = uuid.New().String()
	}
	if order.OrderNo == "" {
		order.OrderNo = generateOrderNo()
	}
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.orders (
			id, order_no, member_id, status, total_amount, freight_amount,
			discount_amount, paid_amount, receiver_name, receiver_phone,
			receiver_address, source, room_id, promoter_id, remark, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		order.ID, order.OrderNo, order.MemberID, order.Status,
		order.TotalAmount, order.FreightAmount, order.DiscountAmount, order.PaidAmount,
		order.ReceiverName, order.ReceiverPhone, order.ReceiverAddress,
		order.Source, order.RoomID, order.PromoterID, order.Remark,
		order.CreatedAt, order.UpdatedAt,
	)
	return err
}

// CreateWithTx creates a new order within a transaction
func (r *OrderRepository) CreateWithTx(ctx context.Context, tx pgx.Tx, tenantID string, order *models.Order) error {
	schema := getSchemaName(tenantID)
	if order.ID == "" {
		order.ID = uuid.New().String()
	}
	if order.OrderNo == "" {
		order.OrderNo = generateOrderNo()
	}
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.orders (
			id, order_no, member_id, status, total_amount, freight_amount,
			discount_amount, paid_amount, receiver_name, receiver_phone,
			receiver_address, source, room_id, promoter_id, remark, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`, schema)

	_, err := tx.Exec(ctx, query,
		order.ID, order.OrderNo, order.MemberID, order.Status,
		order.TotalAmount, order.FreightAmount, order.DiscountAmount, order.PaidAmount,
		order.ReceiverName, order.ReceiverPhone, order.ReceiverAddress,
		order.Source, order.RoomID, order.PromoterID, order.Remark,
		order.CreatedAt, order.UpdatedAt,
	)
	return err
}

// CreateItem creates an order item
func (r *OrderRepository) CreateItem(ctx context.Context, tenantID string, item *models.OrderItem) error {
	schema := getSchemaName(tenantID)
	if item.ID == "" {
		item.ID = uuid.New().String()
	}
	item.CreatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.order_items (
			id, order_id, product_id, sku_id, product_name, product_img, sku_spec,
			price, quantity, is_virtual, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		item.ID, item.OrderID, item.ProductID, item.SKUID,
		item.ProductName, item.ProductImg, item.SKUSpec, item.Price, item.Quantity, item.IsVirtual, item.CreatedAt,
	)
	return err
}

// CreateItemWithTx creates an order item within a transaction
func (r *OrderRepository) CreateItemWithTx(ctx context.Context, tx pgx.Tx, tenantID string, item *models.OrderItem) error {
	schema := getSchemaName(tenantID)
	if item.ID == "" {
		item.ID = uuid.New().String()
	}
	item.CreatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.order_items (
			id, order_id, product_id, sku_id, product_name, product_img, sku_spec,
			price, quantity, is_virtual, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, schema)

	_, err := tx.Exec(ctx, query,
		item.ID, item.OrderID, item.ProductID, item.SKUID,
		item.ProductName, item.ProductImg, item.SKUSpec, item.Price, item.Quantity, item.IsVirtual, item.CreatedAt,
	)
	return err
}

// CreateStockLockWithTx creates a stock lock within a transaction
func (r *OrderRepository) CreateStockLockWithTx(ctx context.Context, tx pgx.Tx, tenantID string, lock *models.StockLock) error {
	schema := getSchemaName(tenantID)
	if lock.ID == "" {
		lock.ID = uuid.New().String()
	}
	lock.CreatedAt = time.Now()
	lock.Status = "locked"

	query := fmt.Sprintf(`
		INSERT INTO %s.stock_locks (id, order_id, product_id, sku_id, quantity, status, created_at, expire_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schema)

	_, err := tx.Exec(ctx, query,
		lock.ID, lock.OrderID, lock.ProductID, lock.SKUID, lock.Quantity, lock.Status, lock.CreatedAt, lock.ExpireAt,
	)
	return err
}

// CreateStatusLogWithTx creates an order status change log within a transaction
func (r *OrderRepository) CreateStatusLogWithTx(ctx context.Context, tx pgx.Tx, tenantID string, log *models.OrderStatusLog) error {
	schema := getSchemaName(tenantID)
	if log.ID == "" {
		log.ID = uuid.New().String()
	}
	log.CreatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.order_status_logs (id, order_id, from_status, to_status, operator, remark, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, schema)

	_, err := tx.Exec(ctx, query,
		log.ID, log.OrderID, log.FromStatus, log.ToStatus, log.Operator, log.Remark, log.CreatedAt,
	)
	return err
}

// GetByID gets an order by ID with items
func (r *OrderRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Order, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT o.id, o.order_no, o.member_id, o.status, o.total_amount, o.freight_amount,
			o.discount_amount, o.paid_amount, COALESCE(o.refunded_amount, 0), COALESCE(o.pay_method, ''), COALESCE(o.pay_transaction_id, ''), o.paid_at,
			COALESCE(o.receiver_name, ''), COALESCE(o.receiver_phone, ''), COALESCE(o.receiver_address, ''),
			o.shipped_at, COALESCE(o.express_company, ''), COALESCE(o.express_no, ''), o.completed_at,
			COALESCE(o.source, ''), COALESCE(o.room_id, ''), COALESCE(o.promoter_id, ''), COALESCE(o.remark, ''), COALESCE(o.seller_remark, ''),
			o.created_at, o.updated_at,
			COALESCE(m.nickname, '') as member_name, COALESCE(m.phone, '') as member_phone
		FROM %s.orders o
		LEFT JOIN %s.members m ON o.member_id = m.id
		WHERE o.id = $1
	`, schema, schema)

	order := &models.Order{}
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&order.ID, &order.OrderNo, &order.MemberID, &order.Status,
		&order.TotalAmount, &order.FreightAmount, &order.DiscountAmount, &order.PaidAmount, &order.RefundedAmount,
		&order.PayMethod, &order.PayTransactionID, &order.PaidAt,
		&order.ReceiverName, &order.ReceiverPhone, &order.ReceiverAddress,
		&order.ShippedAt, &order.ExpressCompany, &order.ExpressNo, &order.CompletedAt,
		&order.Source, &order.RoomID, &order.PromoterID, &order.Remark, &order.SellerRemark,
		&order.CreatedAt, &order.UpdatedAt, &order.MemberName, &order.MemberPhone,
	)
	if err != nil {
		return nil, err
	}

	// Get order items
	items, err := r.GetItemsByOrderID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	order.Items = items

	return order, nil
}

// GetByOrderNo gets an order by order number
func (r *OrderRepository) GetByOrderNo(ctx context.Context, tenantID, orderNo string) (*models.Order, error) {
	query := fmt.Sprintf(`SELECT id FROM %s.orders WHERE order_no = $1`, getSchemaName(tenantID))
	var id string
	err := r.db.Pool().QueryRow(ctx, query, orderNo).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetByID(ctx, tenantID, id)
}

// GetItemsByOrderID gets all items for an order
func (r *OrderRepository) GetItemsByOrderID(ctx context.Context, tenantID, orderID string) ([]*models.OrderItem, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, product_id, sku_id, product_name, COALESCE(product_img, ''), sku_spec,
			price, quantity, is_virtual, created_at
		FROM %s.order_items
		WHERE order_id = $1
		ORDER BY created_at
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Initialize as empty slice instead of nil to ensure JSON returns [] instead of null
	items := make([]*models.OrderItem, 0)
	for rows.Next() {
		item := &models.OrderItem{}
		err := rows.Scan(
			&item.ID, &item.OrderID, &item.ProductID, &item.SKUID,
			&item.ProductName, &item.ProductImg, &item.SKUSpec, &item.Price, &item.Quantity, &item.IsVirtual, &item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		item.TotalAmount = item.Price * float64(item.Quantity)
		items = append(items, item)
	}

	return items, nil
}

// UpdateStatus updates order status
func (r *OrderRepository) UpdateStatus(ctx context.Context, tenantID, id string, status models.OrderStatus) error {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.orders SET status = $1, updated_at = $2 WHERE id = $3
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, status, time.Now(), id)
	return err
}

// GetStatus gets the current status of an order
func (r *OrderRepository) GetStatus(ctx context.Context, tenantID, id string) (models.OrderStatus, error) {
	query := fmt.Sprintf(`SELECT status FROM %s.orders WHERE id = $1`, getSchemaName(tenantID))
	var status models.OrderStatus
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(&status)
	return status, err
}

// UpdatePayment updates order payment info
// Requirements 32.5: Update order status after payment
func (r *OrderRepository) UpdatePayment(ctx context.Context, tenantID, id string, payMethod, transactionID string, paidAmount float64) error {
	schema := getSchemaName(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.orders 
		SET status = $1, pay_method = $2, pay_transaction_id = $3, 
			paid_amount = $4, paid_at = $5, updated_at = $6
		WHERE id = $7
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, models.OrderStatusPaid, payMethod, transactionID, paidAmount, now, now, id)
	return err
}

// UpdateOrderAmount updates the order amount (e.g. after random discount application)
// This does NOT change the order status
func (r *OrderRepository) UpdateOrderAmount(ctx context.Context, tenantID, id string, amount float64) error {
	schema := getSchemaName(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.orders 
		SET paid_amount = $1, updated_at = $2
		WHERE id = $3 AND status = $4
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, amount, now, id, models.OrderStatusPending)
	return err
}

// UpdateShipping updates order shipping info
// Requirements 10.4: Ship order with logistics info
func (r *OrderRepository) UpdateShipping(ctx context.Context, tenantID, id string, expressCompany, expressNo string, shipTime *time.Time) error {
	schema := getSchemaName(tenantID)
	now := time.Now()
	if shipTime == nil {
		shipTime = &now
	}
	query := fmt.Sprintf(`
		UPDATE %s.orders 
		SET status = $1, express_company = $2, express_no = $3, 
			shipped_at = $4, updated_at = $5
		WHERE id = $6
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, models.OrderStatusShipped, expressCompany, expressNo, shipTime, now, id)
	return err
}

// UpdateReceiver updates order receiver info
// Requirements 10.10: Update receiver info before shipping
func (r *OrderRepository) UpdateReceiver(ctx context.Context, tenantID, id string, req *models.UpdateReceiverRequest) error {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.orders 
		SET receiver_name = $1, receiver_phone = $2, receiver_address = $3, updated_at = $4
		WHERE id = $5
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, req.ReceiverName, req.ReceiverPhone, req.ReceiverAddress, time.Now(), id)
	return err
}

// UpdateSellerRemark updates seller remark
// Requirements 10.22: Add seller remark
func (r *OrderRepository) UpdateSellerRemark(ctx context.Context, tenantID, id, remark string) error {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.orders SET seller_remark = $1, updated_at = $2 WHERE id = $3
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, remark, time.Now(), id)
	return err
}

// Complete marks order as completed
func (r *OrderRepository) Complete(ctx context.Context, tenantID, id string) error {
	schema := getSchemaName(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.orders SET status = $1, completed_at = $2, updated_at = $3 WHERE id = $4
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, models.OrderStatusCompleted, now, now, id)
	return err
}

// List lists orders with pagination and filtering
// Requirements 10.1, 10.2: Filter and search orders
func (r *OrderRepository) List(ctx context.Context, tenantID string, filter *models.OrderFilter) (*models.OrderListResponse, error) {
	schema := getSchemaName(tenantID)
	// Build WHERE clause
	conditions := []string{"(o.is_deleted = false OR o.is_deleted IS NULL)"} // 过滤已删除的订单
	args := []interface{}{}
	argIndex := 1
	needProductJoin := false

	if filter.Status != "" {
		// 特殊处理 refund 状态，查询退款相关的订单
		if filter.Status == "refund" {
			conditions = append(conditions, fmt.Sprintf("o.status IN ($%d, $%d)", argIndex, argIndex+1))
			args = append(args, models.OrderStatusRefunding, models.OrderStatusRefunded)
			argIndex += 2
		} else {
			conditions = append(conditions, fmt.Sprintf("o.status = $%d", argIndex))
			args = append(args, filter.Status)
			argIndex++
		}
	}
	if filter.MemberID != "" {
		conditions = append(conditions, fmt.Sprintf("o.member_id = $%d", argIndex))
		args = append(args, filter.MemberID)
		argIndex++
	}
	if filter.OrderNo != "" {
		conditions = append(conditions, fmt.Sprintf("o.order_no LIKE $%d", argIndex))
		args = append(args, "%"+filter.OrderNo+"%")
		argIndex++
	}
	if filter.ReceiverName != "" {
		conditions = append(conditions, fmt.Sprintf("o.receiver_name LIKE $%d", argIndex))
		args = append(args, "%"+filter.ReceiverName+"%")
		argIndex++
	}
	if filter.ReceiverPhone != "" {
		conditions = append(conditions, fmt.Sprintf("o.receiver_phone LIKE $%d", argIndex))
		args = append(args, "%"+filter.ReceiverPhone+"%")
		argIndex++
	}
	if filter.MemberName != "" {
		conditions = append(conditions, fmt.Sprintf("m.nickname LIKE $%d", argIndex))
		args = append(args, "%"+filter.MemberName+"%")
		argIndex++
	}
	if filter.PromoterID != "" {
		conditions = append(conditions, fmt.Sprintf("o.promoter_id = $%d", argIndex))
		args = append(args, filter.PromoterID)
		argIndex++
	}
	if filter.RoomID != "" {
		conditions = append(conditions, fmt.Sprintf("o.room_id = $%d", argIndex))
		args = append(args, filter.RoomID)
		argIndex++
	}
	if filter.Source != "" {
		conditions = append(conditions, fmt.Sprintf("o.source = $%d", argIndex))
		args = append(args, filter.Source)
		argIndex++
	}
	if filter.StartDate != "" {
		conditions = append(conditions, fmt.Sprintf("o.created_at >= $%d", argIndex))
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != "" {
		conditions = append(conditions, fmt.Sprintf("o.created_at <= $%d", argIndex))
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}
	if filter.MinAmount != nil {
		conditions = append(conditions, fmt.Sprintf("o.paid_amount >= $%d", argIndex))
		args = append(args, *filter.MinAmount)
		argIndex++
	}
	if filter.MaxAmount != nil {
		conditions = append(conditions, fmt.Sprintf("o.paid_amount <= $%d", argIndex))
		args = append(args, *filter.MaxAmount)
		argIndex++
	}
	// 商品名称筛选
	if filter.ProductName != "" {
		conditions = append(conditions, fmt.Sprintf("oi.product_name LIKE $%d", argIndex))
		args = append(args, "%"+filter.ProductName+"%")
		argIndex++
		needProductJoin = true
	}
	// 商品ID筛选
	if filter.ProductID != "" {
		conditions = append(conditions, fmt.Sprintf("oi.product_id = $%d", argIndex))
		args = append(args, filter.ProductID)
		argIndex++
		needProductJoin = true
	}

	// conditions 已经包含 is_deleted 过滤条件，所以永远不为空
	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// 构建JOIN子句
	productJoin := ""
	if needProductJoin {
		productJoin = fmt.Sprintf("LEFT JOIN %s.order_items oi ON o.id = oi.order_id", schema)
	}

	// Count total (使用DISTINCT避免重复计数)
	countQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT o.id) FROM %s.orders o
		LEFT JOIN %s.members m ON o.member_id = m.id
		%s
		%s
	`, schema, schema, productJoin, whereClause)

	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, err
	}

	// Pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	// Query orders (使用DISTINCT避免重复)
	query := fmt.Sprintf(`
		SELECT DISTINCT o.id, o.order_no, o.member_id, o.status, o.total_amount, o.freight_amount,
			o.discount_amount, o.paid_amount, COALESCE(o.pay_method, ''), COALESCE(o.pay_transaction_id, ''), o.paid_at,
			COALESCE(o.receiver_name, ''), COALESCE(o.receiver_phone, ''), COALESCE(o.receiver_address, ''),
			o.shipped_at, COALESCE(o.express_company, ''), COALESCE(o.express_no, ''), o.completed_at,
			COALESCE(o.source, ''), COALESCE(o.room_id, ''), COALESCE(o.promoter_id, ''), COALESCE(o.remark, ''), COALESCE(o.seller_remark, ''),
			o.created_at, o.updated_at,
			COALESCE(m.nickname, '') as member_name, COALESCE(m.phone, '') as member_phone
		FROM %s.orders o
		LEFT JOIN %s.members m ON o.member_id = m.id
		%s
		%s
		ORDER BY o.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, productJoin, whereClause, argIndex, argIndex+1)

	args = append(args, perPage, offset)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		order := &models.Order{}
		err := rows.Scan(
			&order.ID, &order.OrderNo, &order.MemberID, &order.Status,
			&order.TotalAmount, &order.FreightAmount, &order.DiscountAmount, &order.PaidAmount,
			&order.PayMethod, &order.PayTransactionID, &order.PaidAt,
			&order.ReceiverName, &order.ReceiverPhone, &order.ReceiverAddress,
			&order.ShippedAt, &order.ExpressCompany, &order.ExpressNo, &order.CompletedAt,
			&order.Source, &order.RoomID, &order.PromoterID, &order.Remark, &order.SellerRemark,
			&order.CreatedAt, &order.UpdatedAt, &order.MemberName, &order.MemberPhone,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}

	// 批量加载所有订单的商品信息（避免 N+1 查询）
	if len(orders) > 0 {
		orderIDs := make([]string, len(orders))
		for i, o := range orders {
			orderIDs[i] = o.ID
		}

		// 一次查询获取所有订单的商品
		items, err := r.GetItemsByOrderIDs(ctx, tenantID, orderIDs)
		if err != nil {
			return nil, err
		}

		// 按 order_id 分组
		itemsByOrder := make(map[string][]*models.OrderItem)
		for _, item := range items {
			itemsByOrder[item.OrderID] = append(itemsByOrder[item.OrderID], item)
		}

		// 分配商品到订单
		for _, order := range orders {
			order.Items = itemsByOrder[order.ID]
			if order.Items == nil {
				order.Items = []*models.OrderItem{}
			}
		}
	}

	return &models.OrderListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    orders,
	}, nil
}

// GetStatistics gets order statistics by status
// Requirements 10.29: Order count by status
func (r *OrderRepository) GetStatistics(ctx context.Context, tenantID string) (*models.OrderStatistics, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) FILTER (WHERE status = 'pending') as pending,
			COUNT(*) FILTER (WHERE status = 'paid') as paid,
			COUNT(*) FILTER (WHERE status = 'shipped') as shipped,
			COUNT(*) FILTER (WHERE status = 'completed') as completed,
			COUNT(*) FILTER (WHERE status = 'cancelled') as cancelled,
			COUNT(*) FILTER (WHERE status = 'refunding') as refunding,
			COUNT(*) FILTER (WHERE status = 'refunded') as refunded,
			COUNT(*) as total
		FROM %s.orders
	`, schema)

	stats := &models.OrderStatistics{}
	err := r.db.Pool().QueryRow(ctx, query).Scan(
		&stats.Pending, &stats.Paid, &stats.Shipped, &stats.Completed,
		&stats.Cancelled, &stats.Refunding, &stats.Refunded, &stats.Total,
	)
	return stats, err
}

// CreateStatusLog creates an order status change log
// Requirements 10.32: Record order status change history
func (r *OrderRepository) CreateStatusLog(ctx context.Context, tenantID string, log *models.OrderStatusLog) error {
	schema := getSchemaName(tenantID)
	if log.ID == "" {
		log.ID = uuid.New().String()
	}
	log.CreatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.order_status_logs (id, order_id, from_status, to_status, operator, remark, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		log.ID, log.OrderID, log.FromStatus, log.ToStatus, log.Operator, log.Remark, log.CreatedAt,
	)
	return err
}

// GetStatusLogs gets status logs for an order
func (r *OrderRepository) GetStatusLogs(ctx context.Context, tenantID, orderID string) ([]*models.OrderStatusLog, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, from_status, to_status, operator, remark, created_at
		FROM %s.order_status_logs
		WHERE order_id = $1
		ORDER BY created_at DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.OrderStatusLog
	for rows.Next() {
		log := &models.OrderStatusLog{}
		err := rows.Scan(&log.ID, &log.OrderID, &log.FromStatus, &log.ToStatus, &log.Operator, &log.Remark, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	return logs, nil
}

// CreateStockLock creates a stock lock
func (r *OrderRepository) CreateStockLock(ctx context.Context, tenantID string, lock *models.StockLock) error {
	schema := getSchemaName(tenantID)
	if lock.ID == "" {
		lock.ID = uuid.New().String()
	}
	lock.CreatedAt = time.Now()
	lock.Status = "locked"

	query := fmt.Sprintf(`
		INSERT INTO %s.stock_locks (id, order_id, product_id, sku_id, quantity, status, created_at, expire_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		lock.ID, lock.OrderID, lock.ProductID, lock.SKUID, lock.Quantity, lock.Status, lock.CreatedAt, lock.ExpireAt,
	)
	return err
}

// ReleaseStockLocks releases stock locks for an order
func (r *OrderRepository) ReleaseStockLocks(ctx context.Context, tenantID, orderID string) error {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.stock_locks SET status = 'released' WHERE order_id = $1 AND status = 'locked'
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, orderID)
	return err
}

// ConsumeStockLocks marks stock locks as consumed (after payment)
func (r *OrderRepository) ConsumeStockLocks(ctx context.Context, tenantID, orderID string) error {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.stock_locks SET status = 'consumed' WHERE order_id = $1 AND status = 'locked'
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, orderID)
	return err
}

// GetStockLocksByOrderID gets stock locks for an order
func (r *OrderRepository) GetStockLocksByOrderID(ctx context.Context, tenantID, orderID string) ([]*models.StockLock, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, product_id, sku_id, quantity, status, created_at, expire_at
		FROM %s.stock_locks
		WHERE order_id = $1
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locks []*models.StockLock
	for rows.Next() {
		lock := &models.StockLock{}
		err := rows.Scan(&lock.ID, &lock.OrderID, &lock.ProductID, &lock.SKUID, &lock.Quantity, &lock.Status, &lock.CreatedAt, &lock.ExpireAt)
		if err != nil {
			return nil, err
		}
		locks = append(locks, lock)
	}

	return locks, nil
}

// GetItemsByOrderIDs gets order items for multiple orders in a single query (避免 N+1 查询)
// This method is used to efficiently load items for multiple orders at once
func (r *OrderRepository) GetItemsByOrderIDs(ctx context.Context, tenantID string, orderIDs []string) ([]*models.OrderItem, error) {
	if len(orderIDs) == 0 {
		return []*models.OrderItem{}, nil
	}

	schema := getSchemaName(tenantID)

	// 构建 IN 查询的占位符
	placeholders := make([]string, len(orderIDs))
	args := make([]interface{}, len(orderIDs))
	for i, id := range orderIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT id, order_id, product_id, sku_id, product_name,
		       COALESCE(product_img, ''), sku_spec, price, quantity, is_virtual, created_at
		FROM %s.order_items
		WHERE order_id IN (%s)
		ORDER BY order_id, created_at
	`, schema, strings.Join(placeholders, ","))

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]*models.OrderItem, 0)
	for rows.Next() {
		item := &models.OrderItem{}
		err := rows.Scan(
			&item.ID, &item.OrderID, &item.ProductID, &item.SKUID,
			&item.ProductName, &item.ProductImg, &item.SKUSpec,
			&item.Price, &item.Quantity, &item.IsVirtual, &item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		item.TotalAmount = item.Price * float64(item.Quantity)
		items = append(items, item)
	}

	return items, nil
}

// CreatePurchaseRecord creates a member purchase record
// Requirements 32.10: Track purchase quantity for limit check
func (r *OrderRepository) CreatePurchaseRecord(ctx context.Context, tenantID, memberID, productID, orderID string, quantity int) error {
	schema := getSchemaName(tenantID)
	id := uuid.New().String()
	query := fmt.Sprintf(`
		INSERT INTO %s.member_purchase_records (id, member_id, product_id, quantity, order_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, id, memberID, productID, quantity, orderID, time.Now())
	return err
}

// GetMemberPurchaseQuantity gets total purchase quantity for a member and product
// Requirements 32.10: Check purchase limit
func (r *OrderRepository) GetMemberPurchaseQuantity(ctx context.Context, tenantID, memberID, productID string) (int, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT COALESCE(SUM(quantity), 0) FROM %s.member_purchase_records
		WHERE member_id = $1 AND product_id = $2
	`, schema)

	var total int
	err := r.db.Pool().QueryRow(ctx, query, memberID, productID).Scan(&total)
	return total, err
}

// DeletePurchaseRecordsByOrderID deletes purchase records for an order (for refund)
func (r *OrderRepository) DeletePurchaseRecordsByOrderID(ctx context.Context, tenantID, orderID string) error {
	query := fmt.Sprintf(`DELETE FROM %s.member_purchase_records WHERE order_id = $1`, getSchemaName(tenantID))
	_, err := r.db.Pool().Exec(ctx, query, orderID)
	return err
}

// BatchUpdateStatus batch updates order status
func (r *OrderRepository) BatchUpdateStatus(ctx context.Context, tenantID string, orderIDs []string, status models.OrderStatus) (int64, error) {
	schema := getSchemaName(tenantID)
	if len(orderIDs) == 0 {
		return 0, nil
	}

	placeholders := make([]string, len(orderIDs))
	args := make([]interface{}, len(orderIDs)+2)
	args[0] = status
	args[1] = time.Now()
	for i, id := range orderIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+3)
		args[i+2] = id
	}

	query := fmt.Sprintf(`
		UPDATE %s.orders SET status = $1, updated_at = $2
		WHERE id IN (%s)
	`, schema, strings.Join(placeholders, ","))

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

// GetOrdersForExport gets orders for export
// Requirements 10.25: Export orders to Excel
func (r *OrderRepository) GetOrdersForExport(ctx context.Context, tenantID string, filter *models.OrderExportFilter) ([]*models.Order, error) {
	schema := getSchemaName(tenantID)
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("o.status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.StartDate != "" {
		conditions = append(conditions, fmt.Sprintf("o.created_at >= $%d", argIndex))
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != "" {
		conditions = append(conditions, fmt.Sprintf("o.created_at <= $%d", argIndex))
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}
	if len(filter.OrderIDs) > 0 {
		placeholders := make([]string, len(filter.OrderIDs))
		for i, id := range filter.OrderIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, id)
			argIndex++
		}
		conditions = append(conditions, fmt.Sprintf("o.id IN (%s)", strings.Join(placeholders, ",")))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT o.id, o.order_no, o.member_id, o.status, o.total_amount, o.freight_amount,
			o.discount_amount, o.paid_amount, COALESCE(o.pay_method, ''), COALESCE(o.pay_transaction_id, ''), o.paid_at,
			COALESCE(o.receiver_name, ''), COALESCE(o.receiver_phone, ''), COALESCE(o.receiver_address, ''),
			o.shipped_at, COALESCE(o.express_company, ''), COALESCE(o.express_no, ''), o.completed_at,
			COALESCE(o.source, ''), COALESCE(o.room_id, ''), COALESCE(o.promoter_id, ''), COALESCE(o.remark, ''), COALESCE(o.seller_remark, ''),
			o.created_at, o.updated_at,
			COALESCE(m.nickname, '') as member_name, COALESCE(m.phone, '') as member_phone
		FROM %s.orders o
		LEFT JOIN %s.members m ON o.member_id = m.id
		%s
		ORDER BY o.created_at DESC
	`, schema, schema, whereClause)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		order := &models.Order{}
		err := rows.Scan(
			&order.ID, &order.OrderNo, &order.MemberID, &order.Status,
			&order.TotalAmount, &order.FreightAmount, &order.DiscountAmount, &order.PaidAmount,
			&order.PayMethod, &order.PayTransactionID, &order.PaidAt,
			&order.ReceiverName, &order.ReceiverPhone, &order.ReceiverAddress,
			&order.ShippedAt, &order.ExpressCompany, &order.ExpressNo, &order.CompletedAt,
			&order.Source, &order.RoomID, &order.PromoterID, &order.Remark, &order.SellerRemark,
			&order.CreatedAt, &order.UpdatedAt, &order.MemberName, &order.MemberPhone,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}

	return orders, nil
}

// CreateShipment creates a shipment record
// Requirements 10.6: Support split shipping
func (r *OrderRepository) CreateShipment(ctx context.Context, tenantID string, shipment *models.OrderShipment) error {
	schema := getSchemaName(tenantID)
	if shipment.ID == "" {
		shipment.ID = uuid.New().String()
	}
	shipment.ShippedAt = time.Now()
	shipment.CreatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.order_shipments (id, order_id, express_company, express_no, shipped_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		shipment.ID, shipment.OrderID, shipment.ExpressCompany, shipment.ExpressNo,
		shipment.ShippedAt, shipment.CreatedAt,
	)
	return err
}

// CreateShipmentItem creates a shipment item record
func (r *OrderRepository) CreateShipmentItem(ctx context.Context, tenantID, shipmentID, orderItemID string) error {
	schema := getSchemaName(tenantID)
	id := uuid.New().String()
	query := fmt.Sprintf(`
		INSERT INTO %s.order_shipment_items (id, shipment_id, order_item_id, created_at)
		VALUES ($1, $2, $3, $4)
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, id, shipmentID, orderItemID, time.Now())
	return err
}

// GetShipmentsByOrderID gets all shipments for an order
func (r *OrderRepository) GetShipmentsByOrderID(ctx context.Context, tenantID, orderID string) ([]*models.OrderShipment, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, order_id, express_company, express_no, shipped_at, created_at
		FROM %s.order_shipments
		WHERE order_id = $1
		ORDER BY created_at
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shipments []*models.OrderShipment
	for rows.Next() {
		shipment := &models.OrderShipment{}
		err := rows.Scan(
			&shipment.ID, &shipment.OrderID, &shipment.ExpressCompany,
			&shipment.ExpressNo, &shipment.ShippedAt, &shipment.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		shipments = append(shipments, shipment)
	}

	return shipments, nil
}

// GetShipmentItemsByShipmentID gets all items for a shipment
func (r *OrderRepository) GetShipmentItemsByShipmentID(ctx context.Context, tenantID, shipmentID string) ([]string, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT order_item_id FROM %s.order_shipment_items WHERE shipment_id = $1
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, shipmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var itemIDs []string
	for rows.Next() {
		var itemID string
		if err := rows.Scan(&itemID); err != nil {
			return nil, err
		}
		itemIDs = append(itemIDs, itemID)
	}

	return itemIDs, nil
}

// GetShippedItemIDs gets all shipped item IDs for an order
func (r *OrderRepository) GetShippedItemIDs(ctx context.Context, tenantID, orderID string) ([]string, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT si.order_item_id 
		FROM %s.order_shipment_items si
		JOIN %s.order_shipments s ON si.shipment_id = s.id
		WHERE s.order_id = $1
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var itemIDs []string
	for rows.Next() {
		var itemID string
		if err := rows.Scan(&itemID); err != nil {
			return nil, err
		}
		itemIDs = append(itemIDs, itemID)
	}

	return itemIDs, nil
}

// CheckAllItemsShipped checks if all items in an order have been shipped
func (r *OrderRepository) CheckAllItemsShipped(ctx context.Context, tenantID, orderID string) (bool, error) {
	schema := getSchemaName(tenantID)
	// Get total item count
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.order_items WHERE order_id = $1`, schema)
	var totalCount int
	if err := r.db.Pool().QueryRow(ctx, countQuery, orderID).Scan(&totalCount); err != nil {
		return false, err
	}

	// Get shipped item count
	shippedQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT si.order_item_id) 
		FROM %s.order_shipment_items si
		JOIN %s.order_shipments s ON si.shipment_id = s.id
		WHERE s.order_id = $1
	`, schema, schema)
	var shippedCount int
	if err := r.db.Pool().QueryRow(ctx, shippedQuery, orderID).Scan(&shippedCount); err != nil {
		return false, err
	}

	return shippedCount >= totalCount, nil
}

// GetPendingShipmentOrders gets orders that are ready for shipment (paid status)
// Requirements 10.5: Get orders ready for batch shipment
func (r *OrderRepository) GetPendingShipmentOrders(ctx context.Context, tenantID string) ([]*models.PendingShipmentOrder, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT o.id, o.order_no, o.receiver_name, o.receiver_phone, o.receiver_address,
			COALESCE(m.nickname, '') as member_name, o.created_at
		FROM %s.orders o
		LEFT JOIN %s.members m ON o.member_id = m.id
		WHERE o.status = 'paid'
		ORDER BY o.created_at ASC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.PendingShipmentOrder
	for rows.Next() {
		order := &models.PendingShipmentOrder{}
		err := rows.Scan(
			&order.ID, &order.OrderNo, &order.ReceiverName, &order.ReceiverPhone,
			&order.ReceiverAddress, &order.MemberName, &order.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}

	return orders, nil
}

// GetUserOrderCounts gets order counts by status for a user
func (r *OrderRepository) GetUserOrderCounts(ctx context.Context, tenantID, memberID string) (map[string]int, error) {
	schema := getSchemaName(tenantID)

	// Check if is_deleted column exists
	checkQuery := fmt.Sprintf(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_schema = '%s' AND table_name = 'orders' AND column_name = 'is_deleted'
		)
	`, schema)
	var hasDeletedColumn bool
	r.db.Pool().QueryRow(ctx, checkQuery).Scan(&hasDeletedColumn)

	// Build query based on column existence
	var query string
	if hasDeletedColumn {
		query = fmt.Sprintf(`
			SELECT status, COUNT(*) as count
			FROM %s.orders
			WHERE member_id = $1 AND (is_deleted IS NULL OR is_deleted = false)
			GROUP BY status
		`, schema)
	} else {
		query = fmt.Sprintf(`
			SELECT status, COUNT(*) as count
			FROM %s.orders
			WHERE member_id = $1
			GROUP BY status
		`, schema)
	}

	rows, err := r.db.Pool().Query(ctx, query, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[string]int{
		"pending":        0,
		"paid":           0,
		"shipped":        0,
		"completed":      0,
		"cancelled":      0,
		"refunding":      0,
		"refunded":       0,
		"pending_review": 0,
		"all":            0,
	}

	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		counts[status] = count
		counts["all"] += count
	}

	return counts, nil
}

// UserDelete soft deletes an order for a user
func (r *OrderRepository) UserDelete(ctx context.Context, tenantID, orderID, memberID string) error {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.orders 
		SET is_deleted = true, deleted_at = NOW()
		WHERE id = $1 AND member_id = $2
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, orderID, memberID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("order not found or access denied")
	}

	return nil
}
