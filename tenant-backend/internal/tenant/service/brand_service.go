package service

import (
	"context"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// BrandService handles brand management operations
type BrandService struct {
	db   *database.PostgresPool
	repo *repository.BrandRepository
	log  *logger.Logger
}

// NewBrandService creates a new BrandService
func NewBrandService(db *database.PostgresPool, log *logger.Logger) *BrandService {
	return &BrandService{
		db:   db,
		repo: repository.NewBrandRepository(db),
		log:  log,
	}
}

// Create creates a new brand
// Requirements 42.1: Create brand with name, logo, and sort order
func (s *BrandService) Create(ctx context.Context, tenantID string, req *models.CreateBrandRequest) (*models.Brand, error) {
	brand := &models.Brand{
		Name: req.Name,
		Logo: req.Logo,
		Sort: req.Sort,
	}

	if err := s.repo.Create(ctx, tenantID, brand); err != nil {
		return nil, err
	}

	s.log.Info("Brand created", "tenant_id", tenantID, "brand_id", brand.ID, "name", brand.Name)
	return brand, nil
}

// GetByID gets a brand by ID
func (s *BrandService) GetByID(ctx context.Context, tenantID, id string) (*models.Brand, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Update updates a brand
// Requirements 42.2: Update brand information
func (s *BrandService) Update(ctx context.Context, tenantID, id string, req *models.UpdateBrandRequest) (*models.Brand, error) {
	brand, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Brand updated", "tenant_id", tenantID, "brand_id", id)
	return brand, nil
}

// Delete deletes a brand
// Requirements 42.3: Check if brand has products before deletion
func (s *BrandService) Delete(ctx context.Context, tenantID, id string) error {
	// Check if brand exists first
	brand, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	// Delete will check for associated products
	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Brand deleted", "tenant_id", tenantID, "brand_id", id, "name", brand.Name)
	return nil
}

// List lists brands with pagination and filtering
func (s *BrandService) List(ctx context.Context, tenantID string, filter *models.BrandFilter) (*models.BrandListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// ListAll lists all brands without pagination
func (s *BrandService) ListAll(ctx context.Context, tenantID string) ([]*models.Brand, error) {
	return s.repo.ListAll(ctx, tenantID)
}

// HasProducts checks if a brand has associated products
func (s *BrandService) HasProducts(ctx context.Context, tenantID, brandID string) (bool, error) {
	return s.repo.HasProducts(ctx, tenantID, brandID)
}

// GetProductCount gets the number of products for a brand
func (s *BrandService) GetProductCount(ctx context.Context, tenantID, brandID string) (int, error) {
	return s.repo.GetProductCount(ctx, tenantID, brandID)
}
