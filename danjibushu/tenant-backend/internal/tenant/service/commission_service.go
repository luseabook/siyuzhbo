package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// CommissionService handles commission policy operations
type CommissionService struct {
	db   *database.PostgresPool
	repo *repository.ProductCommissionRepository
	log  *logger.Logger
}

// NewCommissionService creates a new CommissionService
func NewCommissionService(db *database.PostgresPool, log *logger.Logger) *CommissionService {
	return &CommissionService{
		db:   db,
		repo: repository.NewProductCommissionRepository(db),
		log:  log,
	}
}

// GetProductCommission gets commission policy for a product
// Requirements 2.1, 2.2: Get product commission settings
func (s *CommissionService) GetProductCommission(ctx context.Context, tenantID, productID string) (*models.CommissionPolicyResponse, error) {
	policy, err := s.repo.GetProductCommission(ctx, tenantID, productID)
	if err != nil {
		s.log.Error("Failed to get commission policy", "error", err, "tenant_id", tenantID, "product_id", productID)
		return nil, err
	}

	return &models.CommissionPolicyResponse{
		ProductID:  policy.ProductID,
		Enabled:    policy.Enabled,
		FirstRate:  policy.FirstRate,
		SecondRate: policy.SecondRate,
	}, nil
}

// UpdateProductCommission updates commission policy for a product
// Requirements 2.1, 2.2, 2.3: Update product commission settings
func (s *CommissionService) UpdateProductCommission(ctx context.Context, tenantID, productID string, req *models.UpdateCommissionPolicyRequest) (*models.CommissionPolicyResponse, error) {
	// Validate rates
	if req.FirstRate < 0 || req.FirstRate > 100 {
		return nil, fmt.Errorf("一级分佣比例必须在0-100之间")
	}
	if req.SecondRate < 0 || req.SecondRate > 100 {
		return nil, fmt.Errorf("二级分佣比例必须在0-100之间")
	}

	policy, err := s.repo.SaveProductCommission(ctx, tenantID, productID, req)
	if err != nil {
		s.log.Error("Failed to save commission policy", "error", err, "tenant_id", tenantID, "product_id", productID)
		return nil, err
	}

	s.log.Info("Commission policy updated", "tenant_id", tenantID, "product_id", productID, "enabled", req.Enabled)

	return &models.CommissionPolicyResponse{
		ProductID:  policy.ProductID,
		Enabled:    policy.Enabled,
		FirstRate:  policy.FirstRate,
		SecondRate: policy.SecondRate,
	}, nil
}

// GetEffectiveCommissionRates gets the effective commission rates for a product
// Requirements 2.4, 6.1: Commission calculation priority
func (s *CommissionService) GetEffectiveCommissionRates(ctx context.Context, tenantID, productID string, defaultFirstRate, defaultSecondRate float64) (firstRate, secondRate float64, isProductPolicy bool) {
	policy, err := s.repo.GetProductCommission(ctx, tenantID, productID)
	if err != nil || !policy.Enabled {
		// Use system default rates
		return defaultFirstRate, defaultSecondRate, false
	}

	// Use product-specific rates
	return policy.FirstRate, policy.SecondRate, true
}

// CopyProductCommission copies commission policy when copying a product
// Requirements 1.2: Copy commission policy
func (s *CommissionService) CopyProductCommission(ctx context.Context, tenantID, sourceProductID, targetProductID string) error {
	err := s.repo.CopyProductCommission(ctx, tenantID, sourceProductID, targetProductID)
	if err != nil {
		s.log.Error("Failed to copy commission policy", "error", err, "source", sourceProductID, "target", targetProductID)
		// Don't return error, commission policy is optional
	}
	return nil
}
