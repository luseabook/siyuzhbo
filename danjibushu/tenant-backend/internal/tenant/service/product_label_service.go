package service

import (
	"context"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// ProductLabelService handles product label management operations
type ProductLabelService struct {
	db   *database.PostgresPool
	repo *repository.ProductLabelRepository
	log  *logger.Logger
}

// NewProductLabelService creates a new ProductLabelService
func NewProductLabelService(db *database.PostgresPool, log *logger.Logger) *ProductLabelService {
	return &ProductLabelService{
		db:   db,
		repo: repository.NewProductLabelRepository(db),
		log:  log,
	}
}

// Create creates a new product label
// Requirements 43.1: Create label with name, color, and sort order
func (s *ProductLabelService) Create(ctx context.Context, tenantID string, req *models.CreateProductLabelRequest) (*models.ProductLabel, error) {
	label := &models.ProductLabel{
		Name:  req.Name,
		Color: req.Color,
		Sort:  req.Sort,
	}

	if err := s.repo.Create(ctx, tenantID, label); err != nil {
		return nil, err
	}

	s.log.Info("Product label created", "tenant_id", tenantID, "label_id", label.ID, "name", label.Name)
	return label, nil
}

// GetByID gets a product label by ID
func (s *ProductLabelService) GetByID(ctx context.Context, tenantID, id string) (*models.ProductLabel, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Update updates a product label
// Requirements 43.2: Update label information
func (s *ProductLabelService) Update(ctx context.Context, tenantID, id string, req *models.UpdateProductLabelRequest) (*models.ProductLabel, error) {
	label, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Product label updated", "tenant_id", tenantID, "label_id", id)
	return label, nil
}

// Delete deletes a product label
// Requirements 43.3: Remove all product associations and delete label
func (s *ProductLabelService) Delete(ctx context.Context, tenantID, id string) error {
	// Check if label exists first
	label, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	// Delete will remove associations from products
	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Product label deleted", "tenant_id", tenantID, "label_id", id, "name", label.Name)
	return nil
}

// List lists product labels with pagination and filtering
func (s *ProductLabelService) List(ctx context.Context, tenantID string, filter *models.ProductLabelFilter) (*models.ProductLabelListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// ListAll lists all product labels without pagination
func (s *ProductLabelService) ListAll(ctx context.Context, tenantID string) ([]*models.ProductLabel, error) {
	return s.repo.ListAll(ctx, tenantID)
}

// GetProductCount gets the number of products with a specific label
func (s *ProductLabelService) GetProductCount(ctx context.Context, tenantID, labelID string) (int, error) {
	return s.repo.GetProductCount(ctx, tenantID, labelID)
}
