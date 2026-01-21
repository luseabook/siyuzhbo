package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrBrandNotFound      = errors.New("brand not found")
	ErrBrandAlreadyExists = errors.New("brand with this name already exists")
	ErrBrandHasProducts   = errors.New("brand has associated products, cannot delete")
)

// BrandRepository handles brand database operations
type BrandRepository struct {
	db *database.PostgresPool
}

// NewBrandRepository creates a new BrandRepository
func NewBrandRepository(db *database.PostgresPool) *BrandRepository {
	return &BrandRepository{db: db}
}

// Create creates a new brand
// Requirements 42.1: Create brand with name, logo, and sort order
func (r *BrandRepository) Create(ctx context.Context, tenantID string, brand *models.Brand) error {
	if brand.ID == "" {
		brand.ID = uuid.New().String()
	}
	brand.CreatedAt = time.Now()
	brand.UpdatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.brands (id, name, logo, sort, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		brand.ID, brand.Name, brand.Logo, brand.Sort,
		brand.CreatedAt, brand.UpdatedAt,
	)
	if err != nil {
		if isBrandUniqueViolation(err) {
			return ErrBrandAlreadyExists
		}
		return fmt.Errorf("failed to create brand: %w", err)
	}
	return nil
}

// isBrandUniqueViolation checks if the error is a unique constraint violation
func isBrandUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a brand by ID
func (r *BrandRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Brand, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, logo, sort, created_at, updated_at
		FROM %s.brands WHERE id = $1
	`, schema)

	brand := &models.Brand{}
	var logo sql.NullString
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&brand.ID, &brand.Name, &logo, &brand.Sort,
		&brand.CreatedAt, &brand.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBrandNotFound
		}
		return nil, fmt.Errorf("failed to get brand: %w", err)
	}
	if logo.Valid {
		brand.Logo = logo.String
	}
	return brand, nil
}

// Update updates a brand
// Requirements 42.2: Update brand information
func (r *BrandRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateBrandRequest) (*models.Brand, error) {
	schema := database.GetSchemaName(tenantID)

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Name != "" {
		updates = append(updates, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, req.Name)
		argIndex++
	}
	if req.Logo != "" {
		updates = append(updates, fmt.Sprintf("logo = $%d", argIndex))
		args = append(args, req.Logo)
		argIndex++
	}
	// Sort can be 0, so we always update it
	updates = append(updates, fmt.Sprintf("sort = $%d", argIndex))
	args = append(args, req.Sort)
	argIndex++

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.brands SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		if isBrandUniqueViolation(err) {
			return nil, ErrBrandAlreadyExists
		}
		return nil, fmt.Errorf("failed to update brand: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrBrandNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Delete deletes a brand
// Requirements 42.3: Check if brand has products before deletion
func (r *BrandRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	// Check if brand has associated products
	hasProducts, err := r.HasProducts(ctx, tenantID, id)
	if err != nil {
		return fmt.Errorf("failed to check brand products: %w", err)
	}
	if hasProducts {
		return ErrBrandHasProducts
	}

	query := fmt.Sprintf(`DELETE FROM %s.brands WHERE id = $1`, schema)
	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete brand: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrBrandNotFound
	}
	return nil
}

// HasProducts checks if a brand has associated products
func (r *BrandRepository) HasProducts(ctx context.Context, tenantID, brandID string) (bool, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.products WHERE brand_id = $1)`, schema)

	var exists bool
	err := r.db.Pool().QueryRow(ctx, query, brandID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check products: %w", err)
	}
	return exists, nil
}

// List lists brands with pagination and filtering
func (r *BrandRepository) List(ctx context.Context, tenantID string, filter *models.BrandFilter) (*models.BrandListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("b.name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.brands b %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count brands: %w", err)
	}

	// Get paginated results with product count
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT b.id, b.name, b.logo, b.sort, b.created_at, b.updated_at,
			   COALESCE((SELECT COUNT(*) FROM %s.products p WHERE p.brand_id = b.id), 0) as product_count
		FROM %s.brands b %s
		ORDER BY b.sort ASC, b.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list brands: %w", err)
	}
	defer rows.Close()

	brands := []*models.Brand{}
	for rows.Next() {
		brand := &models.Brand{}
		var logo sql.NullString
		err := rows.Scan(
			&brand.ID, &brand.Name, &logo, &brand.Sort,
			&brand.CreatedAt, &brand.UpdatedAt, &brand.ProductCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan brand: %w", err)
		}
		if logo.Valid {
			brand.Logo = logo.String
		}
		brands = append(brands, brand)
	}

	return &models.BrandListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    brands,
	}, nil
}

// ListAll lists all brands without pagination (for dropdowns, etc.)
func (r *BrandRepository) ListAll(ctx context.Context, tenantID string) ([]*models.Brand, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT b.id, b.name, b.logo, b.sort, b.created_at, b.updated_at,
			   COALESCE((SELECT COUNT(*) FROM %s.products p WHERE p.brand_id = b.id), 0) as product_count
		FROM %s.brands b
		ORDER BY b.sort ASC, b.created_at DESC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list brands: %w", err)
	}
	defer rows.Close()

	brands := []*models.Brand{}
	for rows.Next() {
		brand := &models.Brand{}
		var logo sql.NullString
		err := rows.Scan(
			&brand.ID, &brand.Name, &logo, &brand.Sort,
			&brand.CreatedAt, &brand.UpdatedAt, &brand.ProductCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan brand: %w", err)
		}
		if logo.Valid {
			brand.Logo = logo.String
		}
		brands = append(brands, brand)
	}

	return brands, nil
}

// GetProductCount gets the number of products for a brand
func (r *BrandRepository) GetProductCount(ctx context.Context, tenantID, brandID string) (int, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s.products WHERE brand_id = $1`, schema)

	var count int
	err := r.db.Pool().QueryRow(ctx, query, brandID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}
	return count, nil
}
