package repository

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// CouponRepository handles coupon database operations
type CouponRepository struct {
	db *database.PostgresPool
}

// NewCouponRepository creates a new CouponRepository
func NewCouponRepository(db *database.PostgresPool) *CouponRepository {
	return &CouponRepository{db: db}
}

// GrantToMember grants a coupon to a member
func (r *CouponRepository) GrantToMember(ctx context.Context, tenantID, couponID, memberID, source string) error {
	schema := database.GetSchemaName(tenantID)
	
	// Get coupon info first
	var validDays int
	var couponName string
	couponQuery := fmt.Sprintf(`SELECT name, valid_days FROM %s.coupons WHERE id = $1`, schema)
	err := r.db.Pool().QueryRow(ctx, couponQuery, couponID).Scan(&couponName, &validDays)
	if err != nil {
		return fmt.Errorf("coupon not found: %w", err)
	}

	// Calculate expire time
	expireAt := time.Now().AddDate(0, 0, validDays)

	// Create member coupon record
	id := uuid.New().String()
	query := fmt.Sprintf(`
		INSERT INTO %s.member_coupons (id, member_id, coupon_id, coupon_name, status, source, expire_at, created_at)
		VALUES ($1, $2, $3, $4, 'unused', $5, $6, $7)
	`, schema)

	_, err = r.db.Pool().Exec(ctx, query, id, memberID, couponID, couponName, source, expireAt, time.Now())
	if err != nil {
		return fmt.Errorf("failed to grant coupon: %w", err)
	}

	return nil
}
