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

// RefundRepository handles refund data operations
type RefundRepository struct {
	db *database.PostgresPool
}

// NewRefundRepository creates a new RefundRepository
func NewRefundRepository(db *database.PostgresPool) *RefundRepository {
	return &RefundRepository{db: db}
}

// getSchemaName returns the schema name for a tenant
func (r *RefundRepository) getSchemaName(tenantID string) string {
	if strings.HasPrefix(tenantID, "tenant_") {
		return tenantID
	}
	return "tenant_" + tenantID
}

// generateRefundNo generates a unique refund number
func generateRefundNo() string {
	now := time.Now()
	return fmt.Sprintf("RF%s%d", now.Format("20060102150405"), now.UnixNano()%10000)
}

// Create creates a new refund
// Requirements 10.11: Apply for refund
func (r *RefundRepository) Create(ctx context.Context, tenantID string, refund *models.Refund) error {
	schema := r.getSchemaName(tenantID)
	
	if refund.ID == "" {
		refund.ID = uuid.New().String()
	}
	if refund.RefundNo == "" {
		refund.RefundNo = generateRefundNo()
	}
	refund.CreatedAt = time.Now()
	refund.UpdatedAt = time.Now()

	// Convert images to JSON
	imagesJSON := "[]"
	if len(refund.Images) > 0 {
		imagesJSON = fmt.Sprintf(`["%s"]`, strings.Join(refund.Images, `","`))
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.refunds (
			id, refund_no, order_id, member_id, type, status, amount,
			reason, description, images, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		refund.ID, refund.RefundNo, refund.OrderID, refund.MemberID,
		refund.Type, refund.Status, refund.Amount,
		refund.Reason, refund.Description, imagesJSON,
		refund.CreatedAt, refund.UpdatedAt,
	)
	return err
}

// CreateItem creates a refund item
func (r *RefundRepository) CreateItem(ctx context.Context, tenantID string, item *models.RefundItem) error {
	schema := r.getSchemaName(tenantID)
	
	if item.ID == "" {
		item.ID = uuid.New().String()
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.refund_items (
			id, refund_id, order_item_id, product_id, product_name,
			sku_spec, price, quantity, refund_amount, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		item.ID, item.RefundID, item.OrderItemID, item.ProductID,
		item.ProductName, item.SKUSpec, item.Price, item.Quantity,
		item.RefundAmount, time.Now(),
	)
	return err
}

// GetByID gets a refund by ID
func (r *RefundRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Refund, error) {
	schema := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT r.id, r.refund_no, r.order_id, r.member_id, r.type, r.status, r.amount,
			r.reason, COALESCE(r.description, ''), r.images,
			COALESCE(r.reviewed_by, ''), r.reviewed_at, COALESCE(r.reject_reason, ''),
			COALESCE(r.return_address, ''), COALESCE(r.return_express_no, ''), r.return_received_at,
			COALESCE(r.refund_transaction_id, ''), r.refunded_at, r.commission_rolled_back,
			r.created_at, r.updated_at,
			COALESCE(o.order_no, '') as order_no,
			COALESCE(m.nickname, '') as member_name
		FROM %s.refunds r
		LEFT JOIN %s.orders o ON r.order_id = o.id
		LEFT JOIN %s.members m ON r.member_id = m.id
		WHERE r.id = $1
	`, schema, schema, schema)

	refund := &models.Refund{}
	var imagesJSON []byte
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&refund.ID, &refund.RefundNo, &refund.OrderID, &refund.MemberID,
		&refund.Type, &refund.Status, &refund.Amount,
		&refund.Reason, &refund.Description, &imagesJSON,
		&refund.ReviewedBy, &refund.ReviewedAt, &refund.RejectReason,
		&refund.ReturnAddress, &refund.ReturnExpressNo, &refund.ReturnReceivedAt,
		&refund.RefundTransactionID, &refund.RefundedAt, &refund.CommissionRolledBack,
		&refund.CreatedAt, &refund.UpdatedAt,
		&refund.OrderNo, &refund.MemberName,
	)
	if err != nil {
		return nil, err
	}

	// Parse images JSON
	refund.Images = parseJSONStringArray(imagesJSON)

	// Get refund items
	items, err := r.GetItemsByRefundID(ctx, tenantID, id)
	if err == nil {
		refund.Items = items
	}

	return refund, nil
}

// GetItemsByRefundID gets all items for a refund
func (r *RefundRepository) GetItemsByRefundID(ctx context.Context, tenantID, refundID string) ([]*models.RefundItem, error) {
	schema := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT id, refund_id, order_item_id, product_id, product_name,
			COALESCE(sku_spec, ''), price, quantity, refund_amount
		FROM %s.refund_items
		WHERE refund_id = $1
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, refundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*models.RefundItem
	for rows.Next() {
		item := &models.RefundItem{}
		err := rows.Scan(
			&item.ID, &item.RefundID, &item.OrderItemID, &item.ProductID,
			&item.ProductName, &item.SKUSpec, &item.Price, &item.Quantity, &item.RefundAmount,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

// UpdateStatus updates refund status
func (r *RefundRepository) UpdateStatus(ctx context.Context, tenantID, id string, status models.RefundStatus) error {
	schema := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		UPDATE %s.refunds SET status = $1, updated_at = $2 WHERE id = $3
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, status, time.Now(), id)
	return err
}

// UpdateReview updates refund review info
// Requirements 10.11, 10.12: Process refund
func (r *RefundRepository) UpdateReview(ctx context.Context, tenantID, id string, reviewedBy string, approved bool, rejectReason, returnAddress string, adjustedAmount float64) error {
	schema := r.getSchemaName(tenantID)
	
	now := time.Now()
	var status models.RefundStatus
	if approved {
		status = models.RefundStatusApproved
	} else {
		status = models.RefundStatusRejected
	}

	// If adjusted amount is provided and approved, update the amount
	if approved && adjustedAmount > 0 {
		query := fmt.Sprintf(`
			UPDATE %s.refunds 
			SET status = $1, reviewed_by = $2, reviewed_at = $3, 
				reject_reason = $4, return_address = $5, amount = $6, updated_at = $7
			WHERE id = $8
		`, schema)
		_, err := r.db.Pool().Exec(ctx, query, status, reviewedBy, now, rejectReason, returnAddress, adjustedAmount, now, id)
		return err
	}

	query := fmt.Sprintf(`
		UPDATE %s.refunds 
		SET status = $1, reviewed_by = $2, reviewed_at = $3, 
			reject_reason = $4, return_address = $5, updated_at = $6
		WHERE id = $7
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, status, reviewedBy, now, rejectReason, returnAddress, now, id)
	return err
}

// UpdateReturnInfo updates return shipping info
func (r *RefundRepository) UpdateReturnInfo(ctx context.Context, tenantID, id, expressNo string) error {
	schema := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		UPDATE %s.refunds SET return_express_no = $1, updated_at = $2 WHERE id = $3
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, expressNo, time.Now(), id)
	return err
}

// UpdateReturnReceived updates return received status
func (r *RefundRepository) UpdateReturnReceived(ctx context.Context, tenantID, id string) error {
	schema := r.getSchemaName(tenantID)
	
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.refunds SET return_received_at = $1, updated_at = $2 WHERE id = $3
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, now, now, id)
	return err
}

// UpdateRefundComplete updates refund completion info
// Requirements 10.14: Refund completed
func (r *RefundRepository) UpdateRefundComplete(ctx context.Context, tenantID, id, transactionID string) error {
	schema := r.getSchemaName(tenantID)
	
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.refunds 
		SET status = $1, refund_transaction_id = $2, refunded_at = $3, updated_at = $4
		WHERE id = $5
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, models.RefundStatusCompleted, transactionID, now, now, id)
	return err
}

// UpdateCommissionRolledBack marks commission as rolled back
// Requirements 23.7: Rollback commission on refund
func (r *RefundRepository) UpdateCommissionRolledBack(ctx context.Context, tenantID, id string) error {
	schema := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		UPDATE %s.refunds SET commission_rolled_back = TRUE, updated_at = $1 WHERE id = $2
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	return err
}

// List lists refunds with pagination and filtering
func (r *RefundRepository) List(ctx context.Context, tenantID string, filter *models.RefundFilter) (*models.RefundListResponse, error) {
	schema := r.getSchemaName(tenantID)
	
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("r.status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.Type != "" {
		conditions = append(conditions, fmt.Sprintf("r.type = $%d", argIndex))
		args = append(args, filter.Type)
		argIndex++
	}
	if filter.OrderID != "" {
		conditions = append(conditions, fmt.Sprintf("r.order_id = $%d", argIndex))
		args = append(args, filter.OrderID)
		argIndex++
	}
	if filter.OrderNo != "" {
		conditions = append(conditions, fmt.Sprintf("o.order_no LIKE $%d", argIndex))
		args = append(args, "%"+filter.OrderNo+"%")
		argIndex++
	}
	if filter.MemberID != "" {
		conditions = append(conditions, fmt.Sprintf("r.member_id = $%d", argIndex))
		args = append(args, filter.MemberID)
		argIndex++
	}
	if filter.RefundNo != "" {
		conditions = append(conditions, fmt.Sprintf("r.refund_no LIKE $%d", argIndex))
		args = append(args, "%"+filter.RefundNo+"%")
		argIndex++
	}
	if filter.StartDate != "" {
		conditions = append(conditions, fmt.Sprintf("r.created_at >= $%d", argIndex))
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != "" {
		conditions = append(conditions, fmt.Sprintf("r.created_at <= $%d", argIndex))
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.refunds r
		LEFT JOIN %s.orders o ON r.order_id = o.id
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

	// Query refunds
	query := fmt.Sprintf(`
		SELECT r.id, r.refund_no, r.order_id, r.member_id, r.type, r.status, r.amount,
			r.reason, COALESCE(r.description, ''), r.images,
			COALESCE(r.reviewed_by, ''), r.reviewed_at, COALESCE(r.reject_reason, ''),
			COALESCE(r.return_address, ''), COALESCE(r.return_express_no, ''), r.return_received_at,
			COALESCE(r.refund_transaction_id, ''), r.refunded_at, r.commission_rolled_back,
			r.created_at, r.updated_at,
			COALESCE(o.order_no, '') as order_no,
			COALESCE(m.nickname, '') as member_name
		FROM %s.refunds r
		LEFT JOIN %s.orders o ON r.order_id = o.id
		LEFT JOIN %s.members m ON r.member_id = m.id
		%s
		ORDER BY r.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, schema, whereClause, argIndex, argIndex+1)

	args = append(args, perPage, offset)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refunds []*models.Refund
	for rows.Next() {
		refund := &models.Refund{}
		var imagesJSON []byte
		err := rows.Scan(
			&refund.ID, &refund.RefundNo, &refund.OrderID, &refund.MemberID,
			&refund.Type, &refund.Status, &refund.Amount,
			&refund.Reason, &refund.Description, &imagesJSON,
			&refund.ReviewedBy, &refund.ReviewedAt, &refund.RejectReason,
			&refund.ReturnAddress, &refund.ReturnExpressNo, &refund.ReturnReceivedAt,
			&refund.RefundTransactionID, &refund.RefundedAt, &refund.CommissionRolledBack,
			&refund.CreatedAt, &refund.UpdatedAt,
			&refund.OrderNo, &refund.MemberName,
		)
		if err != nil {
			return nil, err
		}
		refund.Images = parseJSONStringArray(imagesJSON)
		refunds = append(refunds, refund)
	}

	return &models.RefundListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    refunds,
	}, nil
}

// GetStatistics gets refund statistics
func (r *RefundRepository) GetStatistics(ctx context.Context, tenantID string) (*models.RefundStatistics, error) {
	schema := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_count,
			COALESCE(SUM(amount), 0) as total_amount,
			COUNT(*) FILTER (WHERE status = 'pending') as pending_count,
			COUNT(*) FILTER (WHERE status = 'approved') as approved_count,
			COUNT(*) FILTER (WHERE status = 'completed') as completed_count,
			COUNT(*) FILTER (WHERE status = 'rejected') as rejected_count
		FROM %s.refunds
	`, schema)

	stats := &models.RefundStatistics{}
	err := r.db.Pool().QueryRow(ctx, query).Scan(
		&stats.TotalCount, &stats.TotalAmount,
		&stats.PendingCount, &stats.ApprovedCount,
		&stats.CompletedCount, &stats.RejectedCount,
	)
	return stats, err
}

// GetByOrderID gets refunds by order ID
func (r *RefundRepository) GetByOrderID(ctx context.Context, tenantID, orderID string) ([]*models.Refund, error) {
	filter := &models.RefundFilter{
		OrderID: orderID,
		Page:    1,
		PerPage: 100,
	}
	result, err := r.List(ctx, tenantID, filter)
	if err != nil {
		return nil, err
	}
	return result.Data, nil
}

// parseJSONStringArray parses a JSON array of strings
func parseJSONStringArray(data []byte) []string {
	if len(data) == 0 || string(data) == "null" || string(data) == "[]" {
		return []string{}
	}
	// Simple parsing - in production, use json.Unmarshal
	str := string(data)
	str = strings.Trim(str, "[]")
	if str == "" {
		return []string{}
	}
	parts := strings.Split(str, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.Trim(p, `" `)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
