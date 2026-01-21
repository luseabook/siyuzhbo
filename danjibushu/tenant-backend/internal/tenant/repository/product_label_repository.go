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
	ErrProductLabelNotFound      = errors.New("product label not found")
	ErrProductLabelAlreadyExists = errors.New("product label with this name already exists")
)

// ProductLabelRepository handles product label database operations
type ProductLabelRepository struct {
	db *database.PostgresPool
}

// NewProductLabelRepository creates a new ProductLabelRepository
func NewProductLabelRepository(db *database.PostgresPool) *ProductLabelRepository {
	return &ProductLabelRepository{db: db}
}

// Create creates a new product label
// Requirements 43.1: Create label with name, color, and sort order
func (r *ProductLabelRepository) Create(ctx context.Context, tenantID string, label *models.ProductLabel) error {
	if label.ID == "" {
		label.ID = uuid.New().String()
	}
	label.CreatedAt = time.Now()
	label.UpdatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.product_labels (id, name, color, sort, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		label.ID, label.Name, label.Color, label.Sort,
		label.CreatedAt, label.UpdatedAt,
	)
	if err != nil {
		if isProductLabelUniqueViolation(err) {
			return ErrProductLabelAlreadyExists
		}
		return fmt.Errorf("failed to create product label: %w", err)
	}
	return nil
}

// isProductLabelUniqueViolation checks if the error is a unique constraint violation
func isProductLabelUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a product label by ID
func (r *ProductLabelRepository) GetByID(ctx context.Context, tenantID, id string) (*models.ProductLabel, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, color, sort, created_at, updated_at
		FROM %s.product_labels WHERE id = $1
	`, schema)

	label := &models.ProductLabel{}
	var color sql.NullString
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&label.ID, &label.Name, &color, &label.Sort,
		&label.CreatedAt, &label.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductLabelNotFound
		}
		return nil, fmt.Errorf("failed to get product label: %w", err)
	}
	if color.Valid {
		label.Color = color.String
	}
	return label, nil
}

// Update updates a product label
// Requirements 43.2: Update label information
func (r *ProductLabelRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateProductLabelRequest) (*models.ProductLabel, error) {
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
	if req.Color != "" {
		updates = append(updates, fmt.Sprintf("color = $%d", argIndex))
		args = append(args, req.Color)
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
	query := fmt.Sprintf("UPDATE %s.product_labels SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		if isProductLabelUniqueViolation(err) {
			return nil, ErrProductLabelAlreadyExists
		}
		return nil, fmt.Errorf("failed to update product label: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrProductLabelNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Delete deletes a product label
// Requirements 43.3: Remove all product associations and delete label
func (r *ProductLabelRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	// First, remove the label from all products that have it
	// Products store labels as JSONB array, so we need to update them
	updateQuery := fmt.Sprintf(`
		UPDATE %s.products 
		SET labels = (
			SELECT COALESCE(jsonb_agg(elem), '[]'::jsonb)
			FROM jsonb_array_elements(COALESCE(labels, '[]'::jsonb)) elem
			WHERE elem->>'id' != $1
		),
		updated_at = $2
		WHERE labels @> $3::jsonb
	`, schema)
	
	labelJSON := fmt.Sprintf(`[{"id":"%s"}]`, id)
	_, err := r.db.Pool().Exec(ctx, updateQuery, id, time.Now(), labelJSON)
	if err != nil {
		return fmt.Errorf("failed to remove label from products: %w", err)
	}

	// Then delete the label
	query := fmt.Sprintf(`DELETE FROM %s.product_labels WHERE id = $1`, schema)
	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete product label: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProductLabelNotFound
	}
	return nil
}

// List lists product labels with pagination and filtering
func (r *ProductLabelRepository) List(ctx context.Context, tenantID string, filter *models.ProductLabelFilter) (*models.ProductLabelListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("l.name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.product_labels l %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count product labels: %w", err)
	}

	// Get paginated results with product count
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT l.id, l.name, l.color, l.sort, l.created_at, l.updated_at,
			   COALESCE((
				   SELECT COUNT(*) FROM %s.products p 
				   WHERE p.labels @> jsonb_build_array(jsonb_build_object('id', l.id))
			   ), 0) as product_count
		FROM %s.product_labels l %s
		ORDER BY l.sort ASC, l.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list product labels: %w", err)
	}
	defer rows.Close()

	labels := []*models.ProductLabel{}
	for rows.Next() {
		label := &models.ProductLabel{}
		var color sql.NullString
		err := rows.Scan(
			&label.ID, &label.Name, &color, &label.Sort,
			&label.CreatedAt, &label.UpdatedAt, &label.ProductCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product label: %w", err)
		}
		if color.Valid {
			label.Color = color.String
		}
		labels = append(labels, label)
	}

	return &models.ProductLabelListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    labels,
	}, nil
}

// ListAll lists all product labels without pagination (for dropdowns, etc.)
func (r *ProductLabelRepository) ListAll(ctx context.Context, tenantID string) ([]*models.ProductLabel, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT l.id, l.name, l.color, l.sort, l.created_at, l.updated_at,
			   COALESCE((
				   SELECT COUNT(*) FROM %s.products p 
				   WHERE p.labels @> jsonb_build_array(jsonb_build_object('id', l.id))
			   ), 0) as product_count
		FROM %s.product_labels l
		ORDER BY l.sort ASC, l.created_at DESC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list product labels: %w", err)
	}
	defer rows.Close()

	labels := []*models.ProductLabel{}
	for rows.Next() {
		label := &models.ProductLabel{}
		var color sql.NullString
		err := rows.Scan(
			&label.ID, &label.Name, &color, &label.Sort,
			&label.CreatedAt, &label.UpdatedAt, &label.ProductCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product label: %w", err)
		}
		if color.Valid {
			label.Color = color.String
		}
		labels = append(labels, label)
	}

	return labels, nil
}

// GetProductCount gets the number of products with a specific label
func (r *ProductLabelRepository) GetProductCount(ctx context.Context, tenantID, labelID string) (int, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.products 
		WHERE labels @> jsonb_build_array(jsonb_build_object('id', $1))
	`, schema)

	var count int
	err := r.db.Pool().QueryRow(ctx, query, labelID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}
	return count, nil
}
