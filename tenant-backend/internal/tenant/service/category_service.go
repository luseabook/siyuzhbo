package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/jackc/pgx/v5"
)

// CategoryService handles category management operations
type CategoryService struct {
	db   *database.PostgresPool
	repo *repository.CategoryRepository
	log  *logger.Logger
}

// NewCategoryService creates a new CategoryService
func NewCategoryService(db *database.PostgresPool, log *logger.Logger) *CategoryService {
	return &CategoryService{
		db:   db,
		repo: repository.NewCategoryRepository(db),
		log:  log,
	}
}

// Create creates a new category
// Requirements 8.1: Create category with name, sort order, and icon
func (s *CategoryService) Create(ctx context.Context, tenantID string, req *models.CreateCategoryRequest) (*models.Category, error) {
	category := &models.Category{
		Name: req.Name,
		Icon: req.Icon,
		Sort: req.Sort,
	}

	if err := s.repo.Create(ctx, tenantID, category); err != nil {
		return nil, err
	}

	s.log.Info("Category created", "tenant_id", tenantID, "category_id", category.ID, "name", category.Name)
	return category, nil
}

// GetByID gets a category by ID
func (s *CategoryService) GetByID(ctx context.Context, tenantID, id string) (*models.Category, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Update updates a category
// Requirements 8.2: Update category information
func (s *CategoryService) Update(ctx context.Context, tenantID, id string, req *models.UpdateCategoryRequest) (*models.Category, error) {
	category, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Category updated", "tenant_id", tenantID, "category_id", id)
	return category, nil
}

// Delete deletes a category
// Requirements 8.3: Check if category has products before deletion
func (s *CategoryService) Delete(ctx context.Context, tenantID, id string) error {
	// Check if category exists first
	category, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	// Delete will check for associated products
	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Category deleted", "tenant_id", tenantID, "category_id", id, "name", category.Name)
	return nil
}

// List lists categories with pagination and filtering
func (s *CategoryService) List(ctx context.Context, tenantID string, filter *models.CategoryFilter) (*models.CategoryListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// ListAll lists all categories without pagination
func (s *CategoryService) ListAll(ctx context.Context, tenantID string) ([]*models.Category, error) {
	return s.repo.ListAll(ctx, tenantID)
}

// UpdateSort updates the sort order of multiple categories
// Requirements 8.4: Adjust category display order
func (s *CategoryService) UpdateSort(ctx context.Context, tenantID string, req *models.UpdateCategorySortRequest) error {
	if len(req.Categories) == 0 {
		return fmt.Errorf("no categories provided for sorting")
	}

	schema := database.GetSchemaName(tenantID)
	if err := s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.repo.UpdateSortWithTx(ctx, tx, schema, req.Categories)
	}); err != nil {
		return err
	}

	s.log.Info("Category sort order updated", "tenant_id", tenantID, "count", len(req.Categories))
	return nil
}

// GetProductCount gets the number of products in a category
func (s *CategoryService) GetProductCount(ctx context.Context, tenantID, categoryID string) (int, error) {
	return s.repo.GetProductCount(ctx, tenantID, categoryID)
}

// HasProducts checks if a category has associated products
func (s *CategoryService) HasProducts(ctx context.Context, tenantID, categoryID string) (bool, error) {
	return s.repo.HasProducts(ctx, tenantID, categoryID)
}
