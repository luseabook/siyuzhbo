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

// UserCoupon represents a user's coupon
type UserCoupon struct {
	ID          string     `json:"id" db:"id"`
	UserID      string     `json:"user_id" db:"user_id"`
	CouponID    string     `json:"coupon_id" db:"coupon_id"`
	Status      string     `json:"status" db:"status"` // unused, used, expired
	UsedAt      *time.Time `json:"used_at" db:"used_at"`
	UsedOrderID *string    `json:"used_order_id" db:"used_order_id"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	// Joined fields from coupon
	Name      string          `json:"name"`
	Amount    decimal.Decimal `json:"amount"`
	MinAmount decimal.Decimal `json:"minAmount"`
	StartTime time.Time       `json:"startTime"`
	EndTime   time.Time       `json:"endTime"`
}

// Coupon represents a coupon template
type Coupon struct {
	ID          string           `json:"id" db:"id"`
	Name        string           `json:"name" db:"name"`
	Type        string           `json:"type" db:"type"` // fixed, percent
	Amount      decimal.Decimal  `json:"amount" db:"amount"`
	MinAmount   decimal.Decimal  `json:"min_amount" db:"min_amount"`
	MaxDiscount *decimal.Decimal `json:"max_discount" db:"max_discount"`
	TotalCount  int              `json:"total_count" db:"total_count"`
	UsedCount   int              `json:"used_count" db:"used_count"`
	PerLimit    int              `json:"per_limit" db:"per_limit"`
	StartTime   time.Time        `json:"start_time" db:"start_time"`
	EndTime     time.Time        `json:"end_time" db:"end_time"`
	Status      string           `json:"status" db:"status"` // active, inactive
	CreatedAt   time.Time        `json:"created_at" db:"created_at"`
}

type UserCouponService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewUserCouponService(db *database.PostgresPool, log *logger.Logger) *UserCouponService {
	return &UserCouponService{db: db, log: log}
}

// List returns user's coupons filtered by status
func (s *UserCouponService) List(ctx context.Context, userID, status string, page, pageSize int) ([]*UserCoupon, int, error) {
	schema := ctx.Value("tenant_schema").(string)
	offset := (page - 1) * pageSize

	// Build status filter
	statusFilter := ""
	if status == "unused" {
		statusFilter = "AND uc.status = 'unused' AND COALESCE(c.use_end_time, c.end_time) > NOW()"
	} else if status == "used" {
		statusFilter = "AND uc.status = 'used'"
	} else if status == "expired" {
		statusFilter = "AND (uc.status = 'expired' OR (uc.status = 'unused' AND COALESCE(c.use_end_time, c.end_time) <= NOW()))"
	}

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.user_coupons uc
		JOIN %s.coupons c ON uc.coupon_id = c.id
		WHERE uc.user_id = $1 %s
	`, schema, schema, statusFilter)
	var total int
	err := s.db.Pool().QueryRow(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get list
	query := fmt.Sprintf(`
		SELECT uc.id, uc.user_id, uc.coupon_id, uc.status, uc.used_at, uc.used_order_id, uc.created_at,
			   c.name, COALESCE(c.value, c.amount), COALESCE(c.min_price, c.min_amount, 0),
			   COALESCE(c.use_start_time, c.start_time, NOW()), COALESCE(c.use_end_time, c.end_time, NOW())
		FROM %s.user_coupons uc
		JOIN %s.coupons c ON uc.coupon_id = c.id
		WHERE uc.user_id = $1 %s
		ORDER BY uc.created_at DESC
		LIMIT $2 OFFSET $3
	`, schema, schema, statusFilter)

	rows, err := s.db.Pool().Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var coupons []*UserCoupon
	for rows.Next() {
		var c UserCoupon
		err := rows.Scan(&c.ID, &c.UserID, &c.CouponID, &c.Status, &c.UsedAt, &c.UsedOrderID, &c.CreatedAt,
			&c.Name, &c.Amount, &c.MinAmount, &c.StartTime, &c.EndTime)
		if err != nil {
			return nil, 0, err
		}
		coupons = append(coupons, &c)
	}

	return coupons, total, nil
}

// Receive receives a coupon
func (s *UserCouponService) Receive(ctx context.Context, userID, couponID string) (*UserCoupon, error) {
	schema := ctx.Value("tenant_schema").(string)

	// Check coupon availability
	couponQuery := fmt.Sprintf(`
		SELECT id, name, COALESCE(value, amount), COALESCE(min_price, min_amount, 0),
			COALESCE(NULLIF(total, 0), total_count, 0), COALESCE(receive_count, used_count, 0),
			per_limit, COALESCE(use_start_time, start_time, NOW()), COALESCE(use_end_time, end_time, NOW()), status
		FROM %s.coupons WHERE id = $1
	`, schema)
	var coupon Coupon
	err := s.db.Pool().QueryRow(ctx, couponQuery, couponID).Scan(
		&coupon.ID, &coupon.Name, &coupon.Amount, &coupon.MinAmount, &coupon.TotalCount, &coupon.UsedCount,
		&coupon.PerLimit, &coupon.StartTime, &coupon.EndTime, &coupon.Status,
	)
	if err != nil {
		return nil, fmt.Errorf("优惠券不存在")
	}

	// Check if coupon is active
	if coupon.Status != "active" {
		return nil, fmt.Errorf("优惠券已下架")
	}

	// Check time validity
	now := time.Now()
	if now.Before(coupon.StartTime) || now.After(coupon.EndTime) {
		return nil, fmt.Errorf("优惠券不在有效期内")
	}

	// Check stock
	if coupon.TotalCount > 0 && coupon.UsedCount >= coupon.TotalCount {
		return nil, fmt.Errorf("优惠券已领完")
	}

	// Check per user limit
	if coupon.PerLimit > 0 {
		countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.user_coupons WHERE user_id = $1 AND coupon_id = $2`, schema)
		var userCount int
		s.db.Pool().QueryRow(ctx, countQuery, userID, couponID).Scan(&userCount)
		if userCount >= coupon.PerLimit {
			return nil, fmt.Errorf("已达到领取上限")
		}
	}

	// Create user coupon
	id := uuid.New().String()
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.user_coupons (id, user_id, coupon_id, status, created_at)
		VALUES ($1, $2, $3, 'unused', $4)
	`, schema)
	_, err = s.db.Pool().Exec(ctx, insertQuery, id, userID, couponID, now)
	if err != nil {
		return nil, err
	}

	// Update coupon receive counters in both current and legacy columns.
	updateQuery := fmt.Sprintf(`
		UPDATE %s.coupons
		SET receive_count = receive_count + 1,
			used_count = used_count + 1,
			remain = CASE WHEN total > 0 THEN GREATEST(remain - 1, 0) ELSE remain END,
			updated_at = NOW()
		WHERE id = $1
	`, schema)
	s.db.Pool().Exec(ctx, updateQuery, couponID)

	return &UserCoupon{
		ID:        id,
		UserID:    userID,
		CouponID:  couponID,
		Status:    "unused",
		CreatedAt: now,
		Name:      coupon.Name,
		Amount:    coupon.Amount,
		MinAmount: coupon.MinAmount,
		StartTime: coupon.StartTime,
		EndTime:   coupon.EndTime,
	}, nil
}

// GetAvailableCoupons returns available coupons for an order amount
func (s *UserCouponService) GetAvailableCoupons(ctx context.Context, userID string, orderAmount float64) ([]*UserCoupon, error) {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`
		SELECT uc.id, uc.user_id, uc.coupon_id, uc.status, uc.created_at,
			   c.name, COALESCE(c.value, c.amount), COALESCE(c.min_price, c.min_amount, 0),
			   COALESCE(c.use_start_time, c.start_time, NOW()), COALESCE(c.use_end_time, c.end_time, NOW())
		FROM %s.user_coupons uc
		JOIN %s.coupons c ON uc.coupon_id = c.id
		WHERE uc.user_id = $1 AND uc.status = 'unused' 
		  AND COALESCE(c.use_start_time, c.start_time, NOW()) <= NOW()
		  AND COALESCE(c.use_end_time, c.end_time, NOW()) > NOW()
		  AND COALESCE(c.min_price, c.min_amount, 0) <= $2
		ORDER BY COALESCE(c.value, c.amount) DESC
	`, schema, schema)

	rows, err := s.db.Pool().Query(ctx, query, userID, orderAmount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var coupons []*UserCoupon
	for rows.Next() {
		var c UserCoupon
		err := rows.Scan(&c.ID, &c.UserID, &c.CouponID, &c.Status, &c.CreatedAt,
			&c.Name, &c.Amount, &c.MinAmount, &c.StartTime, &c.EndTime)
		if err != nil {
			return nil, err
		}
		coupons = append(coupons, &c)
	}

	return coupons, nil
}

// UseCoupon marks a coupon as used
func (s *UserCouponService) UseCoupon(ctx context.Context, userCouponID, orderID string) error {
	schema := ctx.Value("tenant_schema").(string)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.user_coupons SET status = 'used', used_at = $1, used_order_id = $2 WHERE id = $3
	`, schema)
	_, err := s.db.Pool().Exec(ctx, query, now, orderID, userCouponID)
	return err
}

// UserCouponStats represents user's coupon statistics
type UserCouponStats struct {
	UnusedCount  int `json:"unused_count"`
	UsedCount    int `json:"used_count"`
	ExpiredCount int `json:"expired_count"`
	TotalCount   int `json:"total_count"`
}

// GetStats returns user's coupon statistics
func (s *UserCouponService) GetStats(ctx context.Context, userID string) (*UserCouponStats, error) {
	schema := ctx.Value("tenant_schema").(string)

	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) FILTER (WHERE uc.status = 'unused' AND COALESCE(c.use_end_time, c.end_time) > NOW()) as unused_count,
			COUNT(*) FILTER (WHERE uc.status = 'used') as used_count,
			COUNT(*) FILTER (WHERE uc.status = 'expired' OR (uc.status = 'unused' AND COALESCE(c.use_end_time, c.end_time) <= NOW())) as expired_count,
			COUNT(*) as total_count
		FROM %s.user_coupons uc
		LEFT JOIN %s.coupons c ON uc.coupon_id = c.id
		WHERE uc.user_id = $1
	`, schema, schema)

	stats := &UserCouponStats{}
	err := s.db.Pool().QueryRow(ctx, query, userID).Scan(
		&stats.UnusedCount, &stats.UsedCount, &stats.ExpiredCount, &stats.TotalCount,
	)
	if err != nil {
		return nil, err
	}

	return stats, nil
}

// CenterCoupon represents a coupon available in the coupon center
type CenterCoupon struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Type          string          `json:"type"`
	Amount        decimal.Decimal `json:"amount"`
	MinAmount     decimal.Decimal `json:"minAmount"`
	StartTime     time.Time       `json:"startTime"`
	EndTime       time.Time       `json:"endTime"`
	TotalCount    int             `json:"totalCount"`
	UsedCount     int             `json:"usedCount"`
	PerLimit      int             `json:"perLimit"`
	Received      bool            `json:"received"`
	ReceivedCount int             `json:"receivedCount"`
}

// GetCenterCoupons returns available coupons in the coupon center
func (s *UserCouponService) GetCenterCoupons(ctx context.Context, userID string, page, pageSize int) ([]*CenterCoupon, int, error) {
	schema := ctx.Value("tenant_schema").(string)
	offset := (page - 1) * pageSize

	// Count total available coupons
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.coupons 
		WHERE status = 'active'
		AND COALESCE(use_start_time, start_time, NOW()) <= NOW()
		AND COALESCE(use_end_time, end_time, NOW()) > NOW()
		AND (COALESCE(NULLIF(total, 0), total_count, 0) = 0 OR COALESCE(remain, total_count - used_count, 0) > 0)
	`, schema)
	var total int
	err := s.db.Pool().QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get available coupons with user's receive status
	query := fmt.Sprintf(`
		SELECT c.id, c.name, COALESCE(c.type, 'fixed') as type, COALESCE(c.value, c.amount),
			   COALESCE(c.min_price, c.min_amount, 0),
			   COALESCE(c.use_start_time, c.start_time, NOW()), COALESCE(c.use_end_time, c.end_time, NOW()),
			   COALESCE(NULLIF(c.total, 0), c.total_count, 0), COALESCE(c.receive_count, c.used_count, 0), c.per_limit,
			   COALESCE((SELECT COUNT(*) FROM %s.user_coupons uc WHERE uc.coupon_id = c.id AND uc.user_id = $1), 0) as received_count
		FROM %s.coupons c
		WHERE c.status = 'active'
		AND COALESCE(c.use_start_time, c.start_time, NOW()) <= NOW()
		AND COALESCE(c.use_end_time, c.end_time, NOW()) > NOW()
		AND (COALESCE(NULLIF(c.total, 0), c.total_count, 0) = 0 OR COALESCE(c.remain, c.total_count - c.used_count, 0) > 0)
		ORDER BY c.created_at DESC
		LIMIT $2 OFFSET $3
	`, schema, schema)

	rows, err := s.db.Pool().Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var coupons []*CenterCoupon
	for rows.Next() {
		var c CenterCoupon
		err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.Amount, &c.MinAmount,
			&c.StartTime, &c.EndTime, &c.TotalCount, &c.UsedCount, &c.PerLimit, &c.ReceivedCount)
		if err != nil {
			return nil, 0, err
		}
		c.Received = c.ReceivedCount >= c.PerLimit && c.PerLimit > 0
		coupons = append(coupons, &c)
	}

	return coupons, total, nil
}
