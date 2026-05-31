package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// CouponType represents the type of coupon
type CouponType string

const (
	CouponTypeFullReduce CouponType = "full_reduce" // 满减券
	CouponTypeDiscount   CouponType = "discount"    // 折扣券
	CouponTypeProduct    CouponType = "product"     // 商品券
)

// CouponStatus represents the status of coupon
type CouponStatus string

const (
	CouponStatusDraft    CouponStatus = "draft"    // 草稿
	CouponStatusActive   CouponStatus = "active"   // 进行中
	CouponStatusPaused   CouponStatus = "paused"   // 已暂停
	CouponStatusExpired  CouponStatus = "expired"  // 已过期
	CouponStatusFinished CouponStatus = "finished" // 已领完
)

// CouponScope represents the scope of coupon
type CouponScope string

const (
	CouponScopeAll      CouponScope = "all"      // 全场通用
	CouponScopeCategory CouponScope = "category" // 指定分类
	CouponScopeProduct  CouponScope = "product"  // 指定商品
)

// CouponReceiveType represents how coupon can be received
type CouponReceiveType string

const (
	CouponReceiveManual CouponReceiveType = "manual" // 用户领取
	CouponReceiveAuto   CouponReceiveType = "auto"   // 自动发放
	CouponReceiveAdmin  CouponReceiveType = "admin"  // 管理员发放
)

// CouponDetail represents a coupon template with full details
type CouponDetail struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Type         CouponType        `json:"type"`
	TypeName     string            `json:"type_name"`
	Value        decimal.Decimal   `json:"value"`
	MinPrice     decimal.Decimal   `json:"min_price"`
	UseStartTime time.Time         `json:"use_start_time"`
	UseEndTime   time.Time         `json:"use_end_time"`
	Total        int               `json:"total"`
	Remain       int               `json:"remain"`
	PerLimit     int               `json:"per_limit"`
	Scope        CouponScope       `json:"scope"`
	ScopeName    string            `json:"scope_name"`
	ScopeIDs     string            `json:"scope_ids"`
	ReceiveType  CouponReceiveType `json:"receive_type"`
	Status       CouponStatus      `json:"status"`
	StatusName   string            `json:"status_name"`
	ReceiveCount int               `json:"receive_count"`
	UseCount     int               `json:"use_count"`
	Description  string            `json:"description"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// CouponStatistics represents coupon statistics
type CouponStatistics struct {
	TotalCoupons  int     `json:"total_coupons"`
	ActiveCoupons int     `json:"active_coupons"`
	TotalIssued   int     `json:"total_issued"`
	TotalUsed     int     `json:"total_used"`
	TotalValue    float64 `json:"total_value"`
}

// CouponRecord represents one user's receive/use record for an operator coupon.
type CouponRecord struct {
	ID           string          `json:"id"`
	CouponID     string          `json:"coupon_id"`
	CouponName   string          `json:"coupon_name"`
	CouponType   CouponType      `json:"coupon_type"`
	CouponValue  decimal.Decimal `json:"coupon_value"`
	MinPrice     decimal.Decimal `json:"min_price"`
	UserID       string          `json:"user_id"`
	UserNickname string          `json:"user_nickname"`
	UserPhone    string          `json:"user_phone"`
	Status       string          `json:"status"`
	StatusName   string          `json:"status_name"`
	OrderID      string          `json:"order_id"`
	OrderNo      string          `json:"order_no"`
	ReceivedAt   time.Time       `json:"received_at"`
	UsedAt       *time.Time      `json:"used_at"`
}

// CreateCouponRequest represents request to create a coupon
type CreateCouponRequest struct {
	Name         string            `json:"name"`
	Type         CouponType        `json:"type"`
	Value        decimal.Decimal   `json:"value"`
	MinPrice     decimal.Decimal   `json:"min_price"`
	UseStartTime time.Time         `json:"use_start_time"`
	UseEndTime   time.Time         `json:"use_end_time"`
	Total        int               `json:"total"`
	PerLimit     int               `json:"per_limit"`
	Scope        CouponScope       `json:"scope"`
	ScopeIDs     string            `json:"scope_ids"`
	ReceiveType  CouponReceiveType `json:"receive_type"`
	Description  string            `json:"description"`
}

// CouponFilter represents filter options for listing coupons
type CouponFilter struct {
	Name      string       `json:"name"`
	Type      CouponType   `json:"type"`
	Status    CouponStatus `json:"status"`
	StartDate string       `json:"start_date"`
	EndDate   string       `json:"end_date"`
	Page      int          `json:"page"`
	PageSize  int          `json:"page_size"`
}

// CouponService handles coupon operations for operators
type CouponService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewCouponService creates a new coupon service
func NewCouponService(db *database.PostgresPool, log *logger.Logger) *CouponService {
	return &CouponService{db: db, log: log}
}

func (s *CouponService) getTypeName(t CouponType) string {
	switch t {
	case CouponTypeFullReduce:
		return "满减券"
	case CouponTypeDiscount:
		return "折扣券"
	case CouponTypeProduct:
		return "商品券"
	default:
		return string(t)
	}
}

func (s *CouponService) getScopeName(scope CouponScope) string {
	switch scope {
	case CouponScopeAll:
		return "全场通用"
	case CouponScopeCategory:
		return "指定分类"
	case CouponScopeProduct:
		return "指定商品"
	default:
		return string(scope)
	}
}

func (s *CouponService) getStatusName(status CouponStatus) string {
	switch status {
	case CouponStatusDraft:
		return "草稿"
	case CouponStatusActive:
		return "进行中"
	case CouponStatusPaused:
		return "已暂停"
	case CouponStatusExpired:
		return "已过期"
	case CouponStatusFinished:
		return "已领完"
	default:
		return string(status)
	}
}

func (s *CouponService) getUserCouponStatusName(status string) string {
	switch status {
	case "unused":
		return "未使用"
	case "used":
		return "已使用"
	case "expired":
		return "已过期"
	default:
		return status
	}
}

// List returns coupons with filtering and pagination
func (s *CouponService) List(ctx context.Context, tenantID string, filter *CouponFilter) ([]*CouponDetail, int64, *CouponStatistics, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if filter.Name != "" {
		where += fmt.Sprintf(" AND name ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}
	if filter.Type != "" {
		where += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, filter.Type)
		argIndex++
	}
	if filter.Status != "" {
		where += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.StartDate != "" {
		where += fmt.Sprintf(" AND use_start_time >= $%d", argIndex)
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != "" {
		where += fmt.Sprintf(" AND use_end_time <= $%d", argIndex)
		args = append(args, filter.EndDate+" 23:59:59")
		argIndex++
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.coupons %s", schema, where)
	var total int64
	if err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, nil, err
	}

	// Pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// Query with pagination
	query := fmt.Sprintf(`
		SELECT id, name, type, value, min_price, use_start_time, use_end_time,
			total, remain, per_limit, scope, scope_ids, receive_type, status,
			receive_count, use_count, description, created_at, updated_at
		FROM %s.coupons %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, nil, err
	}
	defer rows.Close()

	var coupons []*CouponDetail
	for rows.Next() {
		var c CouponDetail
		if err := rows.Scan(
			&c.ID, &c.Name, &c.Type, &c.Value, &c.MinPrice, &c.UseStartTime, &c.UseEndTime,
			&c.Total, &c.Remain, &c.PerLimit, &c.Scope, &c.ScopeIDs, &c.ReceiveType, &c.Status,
			&c.ReceiveCount, &c.UseCount, &c.Description, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, 0, nil, err
		}
		c.TypeName = s.getTypeName(c.Type)
		c.ScopeName = s.getScopeName(c.Scope)
		c.StatusName = s.getStatusName(c.Status)
		coupons = append(coupons, &c)
	}

	// Get statistics
	stats, err := s.GetStatistics(ctx, tenantID)
	if err != nil {
		s.log.Error("Failed to get coupon statistics", "error", err)
	}

	return coupons, total, stats, nil
}

// GetByID returns a coupon by ID
func (s *CouponService) GetByID(ctx context.Context, tenantID, id string) (*CouponDetail, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, type, value, min_price, use_start_time, use_end_time,
			total, remain, per_limit, scope, scope_ids, receive_type, status,
			receive_count, use_count, description, created_at, updated_at
		FROM %s.coupons WHERE id = $1
	`, schema)

	var c CouponDetail
	err := s.db.Pool().QueryRow(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.Type, &c.Value, &c.MinPrice, &c.UseStartTime, &c.UseEndTime,
		&c.Total, &c.Remain, &c.PerLimit, &c.Scope, &c.ScopeIDs, &c.ReceiveType, &c.Status,
		&c.ReceiveCount, &c.UseCount, &c.Description, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.TypeName = s.getTypeName(c.Type)
	c.ScopeName = s.getScopeName(c.Scope)
	c.StatusName = s.getStatusName(c.Status)
	return &c, nil
}

// Create creates a new coupon
func (s *CouponService) Create(ctx context.Context, tenantID string, req *CreateCouponRequest) (*CouponDetail, error) {
	schema := database.GetSchemaName(tenantID)
	id := uuid.New().String()
	now := time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.coupons (
			id, name, type, value, min_price, use_start_time, use_end_time,
			total, remain, per_limit, scope, scope_ids, receive_type, status,
			receive_count, use_count, description, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
	`, schema)

	_, err := s.db.Pool().Exec(ctx, query,
		id, req.Name, req.Type, req.Value, req.MinPrice, req.UseStartTime, req.UseEndTime,
		req.Total, req.Total, req.PerLimit, req.Scope, req.ScopeIDs, req.ReceiveType, CouponStatusDraft,
		0, 0, req.Description, now, now,
	)
	if err != nil {
		return nil, err
	}

	return s.GetByID(ctx, tenantID, id)
}

// Update updates a coupon
func (s *CouponService) Update(ctx context.Context, tenantID, id string, req *CreateCouponRequest) (*CouponDetail, error) {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	// Get current coupon to calculate remain
	current, err := s.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	// Calculate new remain based on total change
	issued := current.Total - current.Remain
	newRemain := req.Total - issued
	if newRemain < 0 {
		newRemain = 0
	}

	query := fmt.Sprintf(`
		UPDATE %s.coupons SET
			name = $1, type = $2, value = $3, min_price = $4, use_start_time = $5, use_end_time = $6,
			total = $7, remain = $8, per_limit = $9, scope = $10, scope_ids = $11, receive_type = $12,
			description = $13, updated_at = $14
		WHERE id = $15
	`, schema)

	_, err = s.db.Pool().Exec(ctx, query,
		req.Name, req.Type, req.Value, req.MinPrice, req.UseStartTime, req.UseEndTime,
		req.Total, newRemain, req.PerLimit, req.Scope, req.ScopeIDs, req.ReceiveType,
		req.Description, now, id,
	)
	if err != nil {
		return nil, err
	}

	return s.GetByID(ctx, tenantID, id)
}

// Delete deletes a coupon
func (s *CouponService) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf("DELETE FROM %s.coupons WHERE id = $1 AND status = 'draft'", schema)
	result, err := s.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("只能删除草稿状态的优惠券")
	}
	return nil
}

// UpdateStatus updates coupon status
func (s *CouponService) UpdateStatus(ctx context.Context, tenantID, id string, status CouponStatus) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()
	query := fmt.Sprintf("UPDATE %s.coupons SET status = $1, updated_at = $2 WHERE id = $3", schema)
	_, err := s.db.Pool().Exec(ctx, query, status, now, id)
	return err
}

// GetStatistics returns coupon statistics
func (s *CouponService) GetStatistics(ctx context.Context, tenantID string) (*CouponStatistics, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_coupons,
			COUNT(*) FILTER (WHERE status = 'active') as active_coupons,
			COALESCE(SUM(receive_count), 0) as total_issued,
			COALESCE(SUM(use_count), 0) as total_used,
			COALESCE(SUM(value * use_count), 0) as total_value
		FROM %s.coupons
	`, schema)

	var stats CouponStatistics
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&stats.TotalCoupons, &stats.ActiveCoupons, &stats.TotalIssued, &stats.TotalUsed, &stats.TotalValue,
	)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

// DistributeCoupons distributes coupons to users
func (s *CouponService) DistributeCoupons(ctx context.Context, tenantID, couponID string, userIDs []string) (int, int, []string, error) {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	successCount := 0
	failedCount := 0
	failedUsers := []string{}

	for _, userID := range userIDs {
		id := uuid.New().String()
		query := fmt.Sprintf(`
			INSERT INTO %s.user_coupons (id, user_id, coupon_id, status, created_at)
			VALUES ($1, $2, $3, 'unused', $4)
		`, schema)
		_, err := s.db.Pool().Exec(ctx, query, id, userID, couponID, now)
		if err != nil {
			failedCount++
			failedUsers = append(failedUsers, userID)
		} else {
			successCount++
		}
	}

	// Update coupon receive count and remain (atomic check to prevent negative remain)
	if successCount > 0 {
		updateQuery := fmt.Sprintf(`
			UPDATE %s.coupons SET receive_count = receive_count + $1, remain = remain - $1, updated_at = $2 WHERE id = $3 AND remain >= $1
		`, schema)
		result, err := s.db.Pool().Exec(ctx, updateQuery, successCount, now, couponID)
		if err != nil {
			return successCount, failedCount, failedUsers, fmt.Errorf("failed to update coupon counts: %w", err)
		}
		if result.RowsAffected() == 0 {
			return 0, len(userIDs), nil, fmt.Errorf("coupon stock insufficient")
		}
	}

	return successCount, failedCount, failedUsers, nil
}

// GetRecords returns receive/use records for a coupon.
func (s *CouponService) GetRecords(ctx context.Context, tenantID, couponID string, page, pageSize int) ([]*CouponRecord, int64, error) {
	schema := database.GetSchemaName(tenantID)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM %s.user_coupons uc
		WHERE uc.coupon_id = $1
	`, schema)
	var total int64
	if err := s.db.Pool().QueryRow(ctx, countQuery, couponID).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT
			uc.id,
			uc.coupon_id,
			c.name,
			c.type,
			c.value,
			COALESCE(c.min_price, c.min_amount, 0),
			uc.user_id,
			COALESCE(m.nickname, ''),
			COALESCE(m.phone, ''),
			uc.status,
			COALESCE(uc.used_order_id, uc.order_id, ''),
			COALESCE(o.order_no, ''),
			uc.created_at,
			uc.used_at
		FROM %s.user_coupons uc
		JOIN %s.coupons c ON uc.coupon_id = c.id
		LEFT JOIN %s.members m ON uc.user_id = m.id
		LEFT JOIN %s.orders o ON COALESCE(uc.used_order_id, uc.order_id) = o.id
		WHERE uc.coupon_id = $1
		ORDER BY uc.created_at DESC
		LIMIT $2 OFFSET $3
	`, schema, schema, schema, schema)

	rows, err := s.db.Pool().Query(ctx, query, couponID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	records := make([]*CouponRecord, 0)
	for rows.Next() {
		var record CouponRecord
		if err := rows.Scan(
			&record.ID,
			&record.CouponID,
			&record.CouponName,
			&record.CouponType,
			&record.CouponValue,
			&record.MinPrice,
			&record.UserID,
			&record.UserNickname,
			&record.UserPhone,
			&record.Status,
			&record.OrderID,
			&record.OrderNo,
			&record.ReceivedAt,
			&record.UsedAt,
		); err != nil {
			return nil, 0, err
		}
		record.StatusName = s.getUserCouponStatusName(record.Status)
		records = append(records, &record)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return records, total, nil
}
