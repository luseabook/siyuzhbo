package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// AfterSaleRepository handles after-sale data operations
type AfterSaleRepository struct {
	db *database.PostgresPool
}

// NewAfterSaleRepository creates a new AfterSaleRepository
func NewAfterSaleRepository(db *database.PostgresPool) *AfterSaleRepository {
	return &AfterSaleRepository{db: db}
}

// generateAfterSaleNo generates a unique after-sale number
func generateAfterSaleNo() string {
	now := time.Now()
	return fmt.Sprintf("AS%s%d", now.Format("20060102150405"), now.UnixNano()%10000)
}

// Create creates a new after-sale request
// Requirements 45.1: Create after-sale
func (r *AfterSaleRepository) Create(ctx context.Context, tenantID string, afterSale *models.AfterSale) error {
	schema := resolveTenantSchema(tenantID)
	if afterSale.ID == "" {
		afterSale.ID = uuid.New().String()
	}
	if afterSale.AfterSaleNo == "" {
		afterSale.AfterSaleNo = generateAfterSaleNo()
	}
	afterSale.CreatedAt = time.Now()
	afterSale.UpdatedAt = time.Now()

	// Set timeout (48 hours by default)
	timeout := time.Now().Add(48 * time.Hour)
	afterSale.TimeoutAt = &timeout

	// Convert images to JSON
	imagesJSON := "[]"
	if len(afterSale.Images) > 0 {
		imagesJSON = fmt.Sprintf(`["%s"]`, strings.Join(afterSale.Images, `","`))
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.after_sales (
			id, after_sale_no, order_id, order_item_id, member_id, type, status,
			reason, description, images, refund_amount,
			product_id, product_name, product_img, sku_spec, price, quantity,
			timeout_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		afterSale.ID, afterSale.AfterSaleNo, afterSale.OrderID, afterSale.OrderItemID,
		afterSale.MemberID, afterSale.Type, afterSale.Status,
		afterSale.Reason, afterSale.Description, imagesJSON, afterSale.RefundAmount,
		afterSale.ProductID, afterSale.ProductName, afterSale.ProductImg,
		afterSale.SKUSpec, afterSale.Price, afterSale.Quantity,
		afterSale.TimeoutAt, afterSale.CreatedAt, afterSale.UpdatedAt,
	)
	return err
}

// GetByID gets an after-sale by ID
// Requirements 45.2: View after-sale details
func (r *AfterSaleRepository) GetByID(ctx context.Context, tenantID, id string) (*models.AfterSale, error) {
	schema := resolveTenantSchema(tenantID)
	query := fmt.Sprintf(`
		SELECT a.id, a.after_sale_no, a.order_id, COALESCE(a.order_item_id, ''), a.member_id,
			a.type, a.status, a.reason, COALESCE(a.description, ''), a.images, a.refund_amount,
			COALESCE(a.product_id, ''), COALESCE(a.product_name, ''), COALESCE(a.product_img, ''),
			COALESCE(a.sku_spec, ''), COALESCE(a.price, 0), COALESCE(a.quantity, 1),
			COALESCE(a.processed_by, ''), a.processed_at, COALESCE(a.process_remark, ''),
			COALESCE(a.reject_reason, ''),
			COALESCE(a.return_address, ''), COALESCE(a.return_contact, ''), COALESCE(a.return_phone, ''),
			COALESCE(a.return_express_company, ''), COALESCE(a.return_express_no, ''),
			a.return_shipped_at, a.return_received_at,
			COALESCE(a.exchange_product_id, ''), COALESCE(a.exchange_sku_id, ''),
			COALESCE(a.exchange_express_company, ''), COALESCE(a.exchange_express_no, ''),
			a.exchange_shipped_at,
			COALESCE(a.refund_id, ''), a.refunded_at, a.timeout_at, a.auto_approved,
			a.created_at, a.updated_at,
			COALESCE(o.order_no, '') as order_no,
			COALESCE(m.nickname, '') as member_name
		FROM %s.after_sales a
		LEFT JOIN %s.orders o ON a.order_id = o.id
		LEFT JOIN %s.members m ON a.member_id = m.id
		WHERE a.id = $1
	`, schema, schema, schema)

	as := &models.AfterSale{}
	var imagesJSON []byte
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&as.ID, &as.AfterSaleNo, &as.OrderID, &as.OrderItemID, &as.MemberID,
		&as.Type, &as.Status, &as.Reason, &as.Description, &imagesJSON, &as.RefundAmount,
		&as.ProductID, &as.ProductName, &as.ProductImg, &as.SKUSpec, &as.Price, &as.Quantity,
		&as.ProcessedBy, &as.ProcessedAt, &as.ProcessRemark, &as.RejectReason,
		&as.ReturnAddress, &as.ReturnContact, &as.ReturnPhone,
		&as.ReturnExpressCompany, &as.ReturnExpressNo, &as.ReturnShippedAt, &as.ReturnReceivedAt,
		&as.ExchangeProductID, &as.ExchangeSKUID,
		&as.ExchangeExpressCompany, &as.ExchangeExpressNo, &as.ExchangeShippedAt,
		&as.RefundID, &as.RefundedAt, &as.TimeoutAt, &as.AutoApproved,
		&as.CreatedAt, &as.UpdatedAt,
		&as.OrderNo, &as.MemberName,
	)
	if err != nil {
		return nil, err
	}

	as.Images = parseJSONStringArray(imagesJSON)
	return as, nil
}

// UpdateStatus updates after-sale status
func (r *AfterSaleRepository) UpdateStatus(ctx context.Context, tenantID, id string, status models.AfterSaleStatus) error {
	schema := resolveTenantSchema(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.after_sales SET status = $1, updated_at = $2 WHERE id = $3
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, status, time.Now(), id)
	return err
}

// UpdateProcess updates after-sale processing info
// Requirements 45.3, 45.4: Process after-sale (approve/reject)
func (r *AfterSaleRepository) UpdateProcess(ctx context.Context, tenantID, id string, req *models.ProcessAfterSaleRequest, operator string, status models.AfterSaleStatus) error {
	schema := resolveTenantSchema(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.after_sales 
		SET status = $1, processed_by = $2, processed_at = $3, process_remark = $4,
			reject_reason = $5, return_address = $6, return_contact = $7, return_phone = $8,
			updated_at = $9
		WHERE id = $10
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query,
		status, operator, now, req.Remark, req.RejectReason,
		req.ReturnAddress, req.ReturnContact, req.ReturnPhone, now, id,
	)
	return err
}

// UpdateReturnShipment updates return shipment info
func (r *AfterSaleRepository) UpdateReturnShipment(ctx context.Context, tenantID, id, expressCompany, expressNo string) error {
	schema := resolveTenantSchema(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.after_sales 
		SET return_express_company = $1, return_express_no = $2, return_shipped_at = $3,
			status = $4, updated_at = $5
		WHERE id = $6
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, expressCompany, expressNo, now, models.AfterSaleStatusReturned, now, id)
	return err
}

// UpdateReturnReceived updates return received status
// Requirements 45.6: Confirm return received
func (r *AfterSaleRepository) UpdateReturnReceived(ctx context.Context, tenantID, id string) error {
	schema := resolveTenantSchema(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.after_sales SET return_received_at = $1, updated_at = $2 WHERE id = $3
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, now, now, id)
	return err
}

// UpdateExchangeShipment updates exchange shipment info
// Requirements 45.7: Ship exchange product
func (r *AfterSaleRepository) UpdateExchangeShipment(ctx context.Context, tenantID, id, expressCompany, expressNo string) error {
	schema := resolveTenantSchema(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.after_sales 
		SET exchange_express_company = $1, exchange_express_no = $2, exchange_shipped_at = $3,
			status = $4, updated_at = $5
		WHERE id = $6
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, expressCompany, expressNo, now, models.AfterSaleStatusCompleted, now, id)
	return err
}

// UpdateRefundComplete updates refund completion info
func (r *AfterSaleRepository) UpdateRefundComplete(ctx context.Context, tenantID, id, refundID string) error {
	schema := resolveTenantSchema(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.after_sales 
		SET refund_id = $1, refunded_at = $2, status = $3, updated_at = $4
		WHERE id = $5
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, refundID, now, models.AfterSaleStatusCompleted, now, id)
	return err
}

// UpdateAutoApproved marks after-sale as auto-approved
// Requirements 45.8: Auto approve on timeout
func (r *AfterSaleRepository) UpdateAutoApproved(ctx context.Context, tenantID, id string) error {
	schema := resolveTenantSchema(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.after_sales 
		SET auto_approved = TRUE, status = $1, processed_at = $2, updated_at = $3
		WHERE id = $4
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, models.AfterSaleStatusProcessing, now, now, id)
	return err
}

// List lists after-sales with pagination and filtering
// Requirements 45.1: View after-sale list
func (r *AfterSaleRepository) List(ctx context.Context, tenantID string, filter *models.AfterSaleFilter) (*models.AfterSaleListResponse, error) {
	schema := resolveTenantSchema(tenantID)
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("a.status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.Type != "" {
		conditions = append(conditions, fmt.Sprintf("a.type = $%d", argIndex))
		args = append(args, filter.Type)
		argIndex++
	}
	if filter.OrderID != "" {
		conditions = append(conditions, fmt.Sprintf("a.order_id = $%d", argIndex))
		args = append(args, filter.OrderID)
		argIndex++
	}
	if filter.OrderNo != "" {
		conditions = append(conditions, fmt.Sprintf("o.order_no LIKE $%d", argIndex))
		args = append(args, "%"+filter.OrderNo+"%")
		argIndex++
	}
	if filter.MemberID != "" {
		conditions = append(conditions, fmt.Sprintf("a.member_id = $%d", argIndex))
		args = append(args, filter.MemberID)
		argIndex++
	}
	if filter.AfterSaleNo != "" {
		conditions = append(conditions, fmt.Sprintf("a.after_sale_no LIKE $%d", argIndex))
		args = append(args, "%"+filter.AfterSaleNo+"%")
		argIndex++
	}
	if filter.StartDate != "" {
		conditions = append(conditions, fmt.Sprintf("a.created_at >= $%d", argIndex))
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != "" {
		conditions = append(conditions, fmt.Sprintf("a.created_at <= $%d", argIndex))
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.after_sales a
		LEFT JOIN %s.orders o ON a.order_id = o.id
		%s
	`, schema, schema, whereClause)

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

	// Query after-sales
	query := fmt.Sprintf(`
		SELECT a.id, a.after_sale_no, a.order_id, COALESCE(a.order_item_id, ''), a.member_id,
			a.type, a.status, a.reason, COALESCE(a.description, ''), a.images, a.refund_amount,
			COALESCE(a.product_id, ''), COALESCE(a.product_name, ''), COALESCE(a.product_img, ''),
			COALESCE(a.sku_spec, ''), COALESCE(a.price, 0), COALESCE(a.quantity, 1),
			COALESCE(a.processed_by, ''), a.processed_at, COALESCE(a.process_remark, ''),
			COALESCE(a.reject_reason, ''),
			a.timeout_at, a.auto_approved, a.created_at, a.updated_at,
			COALESCE(o.order_no, '') as order_no,
			COALESCE(m.nickname, '') as member_name
		FROM %s.after_sales a
		LEFT JOIN %s.orders o ON a.order_id = o.id
		LEFT JOIN %s.members m ON a.member_id = m.id
		%s
		ORDER BY a.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, schema, whereClause, argIndex, argIndex+1)

	args = append(args, perPage, offset)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var afterSales []*models.AfterSale
	for rows.Next() {
		as := &models.AfterSale{}
		var imagesJSON []byte
		err := rows.Scan(
			&as.ID, &as.AfterSaleNo, &as.OrderID, &as.OrderItemID, &as.MemberID,
			&as.Type, &as.Status, &as.Reason, &as.Description, &imagesJSON, &as.RefundAmount,
			&as.ProductID, &as.ProductName, &as.ProductImg, &as.SKUSpec, &as.Price, &as.Quantity,
			&as.ProcessedBy, &as.ProcessedAt, &as.ProcessRemark, &as.RejectReason,
			&as.TimeoutAt, &as.AutoApproved, &as.CreatedAt, &as.UpdatedAt,
			&as.OrderNo, &as.MemberName,
		)
		if err != nil {
			return nil, err
		}
		as.Images = parseJSONStringArray(imagesJSON)
		afterSales = append(afterSales, as)
	}

	return &models.AfterSaleListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    afterSales,
	}, nil
}

// GetStatistics gets after-sale statistics
// Requirements 45.9: View after-sale statistics
func (r *AfterSaleRepository) GetStatistics(ctx context.Context, tenantID string) (*models.AfterSaleStatistics, error) {
	schema := resolveTenantSchema(tenantID)
	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_count,
			COALESCE(SUM(refund_amount), 0) as total_amount,
			COUNT(*) FILTER (WHERE status = 'pending') as pending_count,
			COUNT(*) FILTER (WHERE status IN ('processing', 'wait_return', 'returned')) as processing_count,
			COUNT(*) FILTER (WHERE status = 'completed') as completed_count,
			COUNT(*) FILTER (WHERE status = 'rejected') as rejected_count
		FROM %s.after_sales
	`, schema)

	stats := &models.AfterSaleStatistics{}
	err := r.db.Pool().QueryRow(ctx, query).Scan(
		&stats.TotalCount, &stats.TotalAmount,
		&stats.PendingCount, &stats.ProcessingCount,
		&stats.CompletedCount, &stats.RejectedCount,
	)
	return stats, err
}

// CreateLog creates an after-sale log entry
func (r *AfterSaleRepository) CreateLog(ctx context.Context, tenantID string, log *models.AfterSaleLog) error {
	schema := resolveTenantSchema(tenantID)
	if log.ID == "" {
		log.ID = uuid.New().String()
	}
	log.CreatedAt = time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.after_sale_logs (id, after_sale_id, action, operator, remark, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		log.ID, log.AfterSaleID, log.Action, log.Operator, log.Remark, log.CreatedAt,
	)
	return err
}

// GetLogsByAfterSaleID gets logs for an after-sale
func (r *AfterSaleRepository) GetLogsByAfterSaleID(ctx context.Context, tenantID, afterSaleID string) ([]*models.AfterSaleLog, error) {
	schema := resolveTenantSchema(tenantID)
	query := fmt.Sprintf(`
		SELECT id, after_sale_id, action, COALESCE(operator, ''), COALESCE(remark, ''), created_at
		FROM %s.after_sale_logs
		WHERE after_sale_id = $1
		ORDER BY created_at DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, afterSaleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.AfterSaleLog
	for rows.Next() {
		log := &models.AfterSaleLog{}
		err := rows.Scan(&log.ID, &log.AfterSaleID, &log.Action, &log.Operator, &log.Remark, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	return logs, nil
}

// GetTimeoutAfterSales gets after-sales that have timed out
// Requirements 45.8: Auto approve on timeout
func (r *AfterSaleRepository) GetTimeoutAfterSales(ctx context.Context, tenantID string) ([]*models.AfterSale, error) {
	schema := resolveTenantSchema(tenantID)
	query := fmt.Sprintf(`
		SELECT id FROM %s.after_sales
		WHERE status = 'pending' AND timeout_at < NOW() AND auto_approved = FALSE
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var afterSales []*models.AfterSale
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		as, err := r.GetByID(ctx, tenantID, id)
		if err != nil {
			continue
		}
		afterSales = append(afterSales, as)
	}

	return afterSales, nil
}
