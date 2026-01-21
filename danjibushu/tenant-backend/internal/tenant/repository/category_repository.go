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
	ErrCategoryNotFound      = errors.New("category not found")
	ErrCategoryAlreadyExists = errors.New("category with this name already exists")
	ErrCategoryHasProducts   = errors.New("category has associated products, cannot delete")
)

// CategoryRepository handles category database operations
type CategoryRepository struct {
	db *database.PostgresPool
}

// NewCategoryRepository creates a new CategoryRepository
func NewCategoryRepository(db *database.PostgresPool) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// Create creates a new category
// Requirements 8.1: Create category with name, sort order, and icon
func (r *CategoryRepository) Create(ctx context.Context, tenantID string, category *models.Category) error {
	if category.ID == "" {
		category.ID = uuid.New().String()
	}
	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.categories (id, name, icon, sort, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		category.ID, category.Name, category.Icon, category.Sort,
		category.CreatedAt, category.UpdatedAt,
	)
	if err != nil {
		if isCategoryUniqueViolation(err) {
			return ErrCategoryAlreadyExists
		}
		return fmt.Errorf("failed to create category: %w", err)
	}
	return nil
}

// isCategoryUniqueViolation checks if the error is a unique constraint violation
func isCategoryUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a category by ID
func (r *CategoryRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Category, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, icon, sort, created_at, updated_at
		FROM %s.categories WHERE id = $1
	`, schema)

	category := &models.Category{}
	var icon sql.NullString
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&category.ID, &category.Name, &icon, &category.Sort,
		&category.CreatedAt, &category.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, fmt.Errorf("failed to get category: %w", err)
	}
	if icon.Valid {
		category.Icon = icon.String
	}
	return category, nil
}

// Update updates a category
// Requirements 8.2: Update category information
func (r *CategoryRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateCategoryRequest) (*models.Category, error) {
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
	if req.Icon != "" {
		updates = append(updates, fmt.Sprintf("icon = $%d", argIndex))
		args = append(args, req.Icon)
		argIndex++
	}
	// Sort can be 0, so we always update it if provided in the request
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
	query := fmt.Sprintf("UPDATE %s.categories SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		if isCategoryUniqueViolation(err) {
			return nil, ErrCategoryAlreadyExists
		}
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrCategoryNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Delete deletes a category
// Requirements 8.3: Check if category has products before deletion
func (r *CategoryRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	// Check if category has associated products
	hasProducts, err := r.HasProducts(ctx, tenantID, id)
	if err != nil {
		return fmt.Errorf("failed to check category products: %w", err)
	}
	if hasProducts {
		return ErrCategoryHasProducts
	}

	query := fmt.Sprintf(`DELETE FROM %s.categories WHERE id = $1`, schema)
	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrCategoryNotFound
	}
	return nil
}

// HasProducts checks if a category has associated products
func (r *CategoryRepository) HasProducts(ctx context.Context, tenantID, categoryID string) (bool, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.products WHERE category_id = $1)`, schema)

	var exists bool
	err := r.db.Pool().QueryRow(ctx, query, categoryID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check products: %w", err)
	}
	return exists, nil
}

// List lists categories with pagination and filtering
func (r *CategoryRepository) List(ctx context.Context, tenantID string, filter *models.CategoryFilter) (*models.CategoryListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("c.name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.categories c %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count categories: %w", err)
	}

	// Get paginated results with product count
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT c.id, c.name, c.icon, c.sort, c.created_at, c.updated_at,
			   COALESCE((SELECT COUNT(*) FROM %s.products p WHERE p.category_id = c.id), 0) as product_count
		FROM %s.categories c %s
		ORDER BY c.sort ASC, c.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}
	defer rows.Close()

	categories := []*models.Category{}
	for rows.Next() {
		category := &models.Category{}
		var icon sql.NullString
		err := rows.Scan(
			&category.ID, &category.Name, &icon, &category.Sort,
			&category.CreatedAt, &category.UpdatedAt, &category.ProductCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		if icon.Valid {
			category.Icon = icon.String
		}
		categories = append(categories, category)
	}

	return &models.CategoryListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    categories,
	}, nil
}

// ListAll lists all categories without pagination (for dropdowns, etc.)
func (r *CategoryRepository) ListAll(ctx context.Context, tenantID string) ([]*models.Category, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT c.id, c.name, c.icon, c.sort, c.created_at, c.updated_at,
			   COALESCE((SELECT COUNT(*) FROM %s.products p WHERE p.category_id = c.id), 0) as product_count
		FROM %s.categories c
		ORDER BY c.sort ASC, c.created_at DESC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}
	defer rows.Close()

	categories := []*models.Category{}
	for rows.Next() {
		category := &models.Category{}
		var icon sql.NullString
		err := rows.Scan(
			&category.ID, &category.Name, &icon, &category.Sort,
			&category.CreatedAt, &category.UpdatedAt, &category.ProductCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		if icon.Valid {
			category.Icon = icon.String
		}
		categories = append(categories, category)
	}

	return categories, nil
}

// UpdateSort updates the sort order of multiple categories
// Requirements 8.4: Adjust category display order
func (r *CategoryRepository) UpdateSort(ctx context.Context, tenantID string, items []models.CategorySortItem) error {
	schema := database.GetSchemaName(tenantID)

	// Use a transaction to update all sort orders atomically
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := fmt.Sprintf(`UPDATE %s.categories SET sort = $1, updated_at = $2 WHERE id = $3`, schema)
	now := time.Now()

	for _, item := range items {
		result, err := tx.Exec(ctx, query, item.Sort, now, item.ID)
		if err != nil {
			return fmt.Errorf("failed to update category sort: %w", err)
		}
		if result.RowsAffected() == 0 {
			return ErrCategoryNotFound
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetProductCount gets the number of products in a category
func (r *CategoryRepository) GetProductCount(ctx context.Context, tenantID, categoryID string) (int, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s.products WHERE category_id = $1`, schema)

	var count int
	err := r.db.Pool().QueryRow(ctx, query, categoryID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}
	return count, nil
}
