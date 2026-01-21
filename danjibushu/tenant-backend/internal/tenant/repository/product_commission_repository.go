package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrProductCommissionPolicyNotFound = errors.New("product commission policy not found")
)

// ProductCommissionRepository handles product commission policy database operations
type ProductCommissionRepository struct {
	db *database.PostgresPool
}

// NewProductCommissionRepository creates a new ProductCommissionRepository
func NewProductCommissionRepository(db *database.PostgresPool) *ProductCommissionRepository {
	return &ProductCommissionRepository{db: db}
}

// GetProductCommission gets commission policy for a product
// Requirements 2.1, 2.2: Get product commission settings
func (r *ProductCommissionRepository) GetProductCommission(ctx context.Context, tenantID, productID string) (*models.ProductCommissionPolicy, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, tenant_id, product_id, enabled, first_rate, second_rate, created_at, updated_at
		FROM %s.product_commission_policy
		WHERE product_id = $1
	`, schema)

	policy := &models.ProductCommissionPolicy{}
	var firstRate, secondRate sql.NullFloat64

	err := r.db.Pool().QueryRow(ctx, query, productID).Scan(
		&policy.ID, &policy.TenantID, &policy.ProductID,
		&policy.Enabled, &firstRate, &secondRate,
		&policy.CreatedAt, &policy.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Return default policy if not found
			return &models.ProductCommissionPolicy{
				ProductID:  productID,
				Enabled:    false,
				FirstRate:  0,
				SecondRate: 0,
			}, nil
		}
		return nil, fmt.Errorf("failed to get commission policy: %w", err)
	}

	if firstRate.Valid {
		policy.FirstRate = firstRate.Float64
	}
	if secondRate.Valid {
		policy.SecondRate = secondRate.Float64
	}

	return policy, nil
}


// SaveProductCommission saves or updates commission policy for a product
// Requirements 2.1, 2.2, 2.3: Save product commission settings
func (r *ProductCommissionRepository) SaveProductCommission(ctx context.Context, tenantID, productID string, req *models.UpdateCommissionPolicyRequest) (*models.ProductCommissionPolicy, error) {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	// Upsert query
	query := fmt.Sprintf(`
		INSERT INTO %s.product_commission_policy (id, tenant_id, product_id, enabled, first_rate, second_rate, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (tenant_id, product_id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			first_rate = EXCLUDED.first_rate,
			second_rate = EXCLUDED.second_rate,
			updated_at = EXCLUDED.updated_at
		RETURNING id, tenant_id, product_id, enabled, first_rate, second_rate, created_at, updated_at
	`, schema)

	policy := &models.ProductCommissionPolicy{}
	var firstRate, secondRate sql.NullFloat64

	err := r.db.Pool().QueryRow(ctx, query,
		uuid.New().String(), tenantID, productID,
		req.Enabled, req.FirstRate, req.SecondRate,
		now, now,
	).Scan(
		&policy.ID, &policy.TenantID, &policy.ProductID,
		&policy.Enabled, &firstRate, &secondRate,
		&policy.CreatedAt, &policy.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save commission policy: %w", err)
	}

	if firstRate.Valid {
		policy.FirstRate = firstRate.Float64
	}
	if secondRate.Valid {
		policy.SecondRate = secondRate.Float64
	}

	return policy, nil
}

// CopyProductCommission copies commission policy from one product to another
// Requirements 1.2: Copy commission policy when copying product
func (r *ProductCommissionRepository) CopyProductCommission(ctx context.Context, tenantID, sourceProductID, targetProductID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s.product_commission_policy (id, tenant_id, product_id, enabled, first_rate, second_rate, created_at, updated_at)
		SELECT $1, tenant_id, $2, enabled, first_rate, second_rate, $3, $4
		FROM %s.product_commission_policy
		WHERE product_id = $5
	`, schema, schema)

	_, err := r.db.Pool().Exec(ctx, query, uuid.New().String(), targetProductID, now, now, sourceProductID)
	if err != nil {
		return fmt.Errorf("failed to copy commission policy: %w", err)
	}

	return nil
}

// DeleteProductCommission deletes commission policy for a product
func (r *ProductCommissionRepository) DeleteProductCommission(ctx context.Context, tenantID, productID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.product_commission_policy WHERE product_id = $1`, schema)

	_, err := r.db.Pool().Exec(ctx, query, productID)
	if err != nil {
		return fmt.Errorf("failed to delete commission policy: %w", err)
	}

	return nil
}
