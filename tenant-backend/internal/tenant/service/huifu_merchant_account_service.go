package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// HuifuMerchantAccountService handles Huifu merchant account business logic
type HuifuMerchantAccountService struct {
	repo         *repository.HuifuMerchantAccountRepository
	auditService *MerchantAuditService // Reuse existing audit service if applicable, or generic solution
	log          *logger.Logger
}

// NewHuifuMerchantAccountService creates a new HuifuMerchantAccountService
func NewHuifuMerchantAccountService(
	repo *repository.HuifuMerchantAccountRepository,
	auditService *MerchantAuditService,
	log *logger.Logger,
) *HuifuMerchantAccountService {
	return &HuifuMerchantAccountService{
		repo:         repo,
		auditService: auditService,
		log:          log,
	}
}

// Create creates a new merchant account
func (s *HuifuMerchantAccountService) Create(ctx context.Context, tenantID string, req *models.CreateHuifuMerchantRequest) (*models.HuifuMerchantAccount, error) {
	// Check if huifu_id already exists
	exists, err := s.repo.ExistsByHuifuID(ctx, tenantID, req.HuifuID)
	if err != nil {
		s.log.Error("Failed to check huifu_id existence", "error", err)
		return nil, fmt.Errorf("failed to check huifu_id existence: %w", err)
	}
	if exists {
		return nil, ErrMerchantAlreadyExists
	}

	// Create account model
	account := &models.HuifuMerchantAccount{
		ID:         uuid.New().String(),
		Name:       req.Name,
		SysID:      req.SysID,
		ProductID:  req.ProductID,
		HuifuID:    req.HuifuID,
		SubAppID:   req.SubAppID,
		PrivateKey: req.PrivateKey,
		PublicKey:  req.PublicKey,
		NotifyURL:  req.NotifyURL,
		Weight:     req.Weight,
		Enabled:    req.Enabled,
	}

	if account.Weight <= 0 {
		account.Weight = 1 // Default weight
	}

	// Validate credentials before saving
	if err := s.ValidateCredentials(ctx, account); err != nil {
		s.log.Warn("Huifu credential validation failed", "huifu_id", req.HuifuID, "error", err)
		// For now warn but allow
	}

	// Create in database
	if err := s.repo.Create(ctx, tenantID, account); err != nil {
		s.log.Error("Failed to create huifu merchant account", "error", err)
		return nil, fmt.Errorf("failed to create huifu merchant account: %w", err)
	}

	// Log audit event (using generic log if possible, or skip for now)
	s.log.Info("Huifu Merchant account created", "id", account.ID, "huifu_id", account.HuifuID)
	return account, nil
}

// Update updates an existing merchant account
func (s *HuifuMerchantAccountService) Update(ctx context.Context, tenantID, id string, req *models.UpdateHuifuMerchantRequest) (*models.HuifuMerchantAccount, error) {
	// Get existing account
	account, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		s.log.Error("Failed to get huifu merchant account", "id", id, "error", err)
		return nil, ErrMerchantNotFound
	}

	if account.IsDeleted {
		return nil, ErrMerchantDeleted
	}

	// Update fields if provided
	if req.Name != "" {
		account.Name = req.Name
	}
	if req.SysID != "" {
		account.SysID = req.SysID
	}
	if req.ProductID != "" {
		account.ProductID = req.ProductID
	}
	if req.HuifuID != "" {
		account.HuifuID = req.HuifuID
	}
	if req.SubAppID != "" {
		account.SubAppID = req.SubAppID
	}
	if req.PrivateKey != "" {
		account.PrivateKey = req.PrivateKey
	}
	if req.PublicKey != "" {
		account.PublicKey = req.PublicKey
	}
	if req.NotifyURL != "" {
		account.NotifyURL = req.NotifyURL
	}
	if req.Weight > 0 {
		account.Weight = req.Weight
	}

	// Update in database
	if err := s.repo.Update(ctx, tenantID, account); err != nil {
		s.log.Error("Failed to update huifu merchant account", "id", id, "error", err)
		return nil, fmt.Errorf("failed to update huifu merchant account: %w", err)
	}

	s.log.Info("Huifu Merchant account updated", "id", id)
	return account, nil
}

// Delete soft-deletes a merchant account
func (s *HuifuMerchantAccountService) Delete(ctx context.Context, tenantID, id string, operatorID string) error {
	account, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return ErrMerchantNotFound
	}
	if account.IsDeleted {
		return ErrMerchantDeleted
	}

	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		s.log.Error("Failed to delete huifu merchant account", "id", id, "error", err)
		return fmt.Errorf("failed to delete huifu merchant account: %w", err)
	}

	s.log.Info("Huifu Merchant account deleted", "id", id)
	return nil
}

// GetByID gets a merchant account by ID
func (s *HuifuMerchantAccountService) GetByID(ctx context.Context, tenantID, id string) (*models.HuifuMerchantAccount, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// List returns all non-deleted merchant accounts
func (s *HuifuMerchantAccountService) List(ctx context.Context, tenantID string) ([]*models.HuifuMerchantAccount, error) {
	return s.repo.List(ctx, tenantID)
}

// SetEnabled enables or disables a merchant account
func (s *HuifuMerchantAccountService) SetEnabled(ctx context.Context, tenantID, id string, enabled bool, operatorID string) error {
	account, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return ErrMerchantNotFound
	}
	if account.IsDeleted {
		return ErrMerchantDeleted
	}

	if account.Enabled == enabled {
		return nil
	}

	if err := s.repo.SetEnabled(ctx, tenantID, id, enabled); err != nil {
		return fmt.Errorf("failed to set enabled status: %w", err)
	}

	s.log.Info("Huifu Merchant account enabled status changed", "id", id, "enabled", enabled)
	return nil
}

// ValidateCredentials validates merchant credentials
func (s *HuifuMerchantAccountService) ValidateCredentials(ctx context.Context, account *models.HuifuMerchantAccount) error {
	if account.SysID == "" || account.ProductID == "" || account.HuifuID == "" {
		return fmt.Errorf("%w: sys_id, product_id, huifu_id are required", ErrInvalidCredentials)
	}
	if account.PrivateKey == "" || account.PublicKey == "" {
		return fmt.Errorf("%w: keys are required", ErrInvalidCredentials)
	}
	return nil
}

// Count returns the count of non-deleted merchant accounts
func (s *HuifuMerchantAccountService) Count(ctx context.Context, tenantID string) (int, error) {
	return s.repo.Count(ctx, tenantID)
}
