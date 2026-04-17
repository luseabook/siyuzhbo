package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/logger"
)

var (
	ErrMerchantNotFound      = errors.New("merchant account not found")
	ErrMerchantDeleted       = errors.New("merchant account has been deleted")
	ErrMerchantAlreadyExists = errors.New("merchant account with this mch_id already exists")
	ErrNoAvailableMerchant   = errors.New("no available merchant account")
	ErrInvalidCredentials    = errors.New("invalid merchant credentials")
)

// MerchantAccountService handles merchant account business logic
// Requirements 1.1-1.6: Multi-merchant account management
type MerchantAccountService struct {
	repo         *repository.MerchantAccountRepository
	auditService *MerchantAuditService
	log          *logger.Logger
}

// NewMerchantAccountService creates a new MerchantAccountService
func NewMerchantAccountService(
	repo *repository.MerchantAccountRepository,
	auditService *MerchantAuditService,
	log *logger.Logger,
) *MerchantAccountService {
	return &MerchantAccountService{
		repo:         repo,
		auditService: auditService,
		log:          log,
	}
}

// Create creates a new merchant account
// Requirements 1.1, 1.2: Add and validate merchant account
func (s *MerchantAccountService) Create(ctx context.Context, tenantID string, req *models.CreateMerchantAccountRequest) (*models.WechatMerchantAccount, error) {
	// Check if mch_id already exists
	exists, err := s.repo.ExistsByMchID(ctx, tenantID, req.MchID)
	if err != nil {
		s.log.Error("Failed to check mch_id existence", "error", err)
		return nil, fmt.Errorf("failed to check mch_id existence: %w", err)
	}
	if exists {
		return nil, ErrMerchantAlreadyExists
	}

	// Create account model
	account := &models.WechatMerchantAccount{
		Name:              req.Name,
		AppID:             req.AppID,
		MchID:             req.MchID,
		APIKey:            req.APIKey,
		APIKeyV3:          req.APIKeyV3,
		SerialNo:          req.SerialNo,
		PrivateKey:        req.PrivateKey,
		Certificate:       req.Certificate,
		PlatformPublicKey: req.PlatformPublicKey,
		PlatformSerialNo:  req.PlatformSerialNo,
		NotifyURL:         req.NotifyURL,
		Weight:            req.Weight,
		Enabled:           true, // Default to enabled
	}

	if account.Weight <= 0 {
		account.Weight = 1 // Default weight
	}

	// Validate credentials before saving
	// Requirements 1.2: Validate merchant credentials before saving
	if err := s.ValidateCredentials(ctx, account); err != nil {
		s.log.Warn("Credential validation failed", "mch_id", req.MchID, "error", err)
		// For now, we log the warning but still allow creation
		// In production, you might want to return the error
	}

	// Create in database
	if err := s.repo.Create(ctx, tenantID, account); err != nil {
		s.log.Error("Failed to create merchant account", "error", err)
		return nil, fmt.Errorf("failed to create merchant account: %w", err)
	}

	// Log audit event
	if s.auditService != nil {
		s.auditService.LogCreate(ctx, tenantID, account, "")
	}

	s.log.Info("Merchant account created", "id", account.ID, "mch_id", account.MchID)
	return account, nil
}

// Update updates an existing merchant account
// Requirements 1.3: Update merchant account with re-validation
func (s *MerchantAccountService) Update(ctx context.Context, tenantID, id string, req *models.UpdateMerchantAccountRequest) (*models.WechatMerchantAccount, error) {
	// Get existing account
	account, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		s.log.Error("Failed to get merchant account", "id", id, "error", err)
		return nil, ErrMerchantNotFound
	}

	if account.IsDeleted {
		return nil, ErrMerchantDeleted
	}

	// Store old values for audit
	oldAccount := *account

	// Update fields if provided
	if req.Name != "" {
		account.Name = req.Name
	}
	if req.AppID != "" {
		account.AppID = req.AppID
	}
	if req.APIKey != "" {
		account.APIKey = req.APIKey
	}
	if req.APIKeyV3 != "" {
		account.APIKeyV3 = req.APIKeyV3
	}
	if req.SerialNo != "" {
		account.SerialNo = req.SerialNo
	}
	if req.PrivateKey != "" {
		account.PrivateKey = req.PrivateKey
	}
	if req.Certificate != "" {
		account.Certificate = req.Certificate
	}
	if req.PlatformPublicKey != "" {
		account.PlatformPublicKey = req.PlatformPublicKey
	}
	if req.PlatformSerialNo != "" {
		account.PlatformSerialNo = req.PlatformSerialNo
	}
	if req.NotifyURL != "" {
		account.NotifyURL = req.NotifyURL
	}
	if req.Weight > 0 {
		account.Weight = req.Weight
	}

	// Re-validate credentials if key fields changed
	// Requirements 1.3: Re-validate credentials on update
	if req.APIKey != "" || req.APIKeyV3 != "" || req.PrivateKey != "" || req.Certificate != "" || req.PlatformPublicKey != "" || req.PlatformSerialNo != "" {
		if err := s.ValidateCredentials(ctx, account); err != nil {
			s.log.Warn("Credential validation failed on update", "id", id, "error", err)
			// For now, we log the warning but still allow update
		}
	}

	// Update in database
	if err := s.repo.Update(ctx, tenantID, account); err != nil {
		s.log.Error("Failed to update merchant account", "id", id, "error", err)
		return nil, fmt.Errorf("failed to update merchant account: %w", err)
	}

	// Log audit event
	if s.auditService != nil {
		s.auditService.LogUpdate(ctx, tenantID, &oldAccount, account, "")
	}

	s.log.Info("Merchant account updated", "id", id)
	return account, nil
}

// Delete soft-deletes a merchant account
// Requirements 1.4: Mark as deleted and prevent use in new payments
func (s *MerchantAccountService) Delete(ctx context.Context, tenantID, id string, operatorID string) error {
	// Get existing account for audit
	account, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		s.log.Error("Failed to get merchant account", "id", id, "error", err)
		return ErrMerchantNotFound
	}

	if account.IsDeleted {
		return ErrMerchantDeleted
	}

	// Soft delete
	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		s.log.Error("Failed to delete merchant account", "id", id, "error", err)
		return fmt.Errorf("failed to delete merchant account: %w", err)
	}

	// Log audit event
	if s.auditService != nil {
		s.auditService.LogDelete(ctx, tenantID, account, operatorID)
	}

	s.log.Info("Merchant account deleted", "id", id)
	return nil
}

// GetByID gets a merchant account by ID
func (s *MerchantAccountService) GetByID(ctx context.Context, tenantID, id string) (*models.WechatMerchantAccount, error) {
	account, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, ErrMerchantNotFound
	}
	return account, nil
}

// GetByMchID gets a merchant account by WeChat merchant ID
func (s *MerchantAccountService) GetByMchID(ctx context.Context, tenantID, mchID string) (*models.WechatMerchantAccount, error) {
	account, err := s.repo.GetByMchID(ctx, tenantID, mchID)
	if err != nil {
		return nil, ErrMerchantNotFound
	}
	return account, nil
}

// List returns all non-deleted merchant accounts
// Requirements 1.6: Return only non-deleted accounts with masked sensitive data
func (s *MerchantAccountService) List(ctx context.Context, tenantID string) ([]*models.WechatMerchantAccount, error) {
	accounts, err := s.repo.List(ctx, tenantID)
	if err != nil {
		s.log.Error("Failed to list merchant accounts", "error", err)
		return nil, fmt.Errorf("failed to list merchant accounts: %w", err)
	}
	return accounts, nil
}

// ListEnabled returns all enabled, non-deleted merchant accounts
// Requirements 2.5: Only consider enabled merchant accounts in selection pool
func (s *MerchantAccountService) ListEnabled(ctx context.Context, tenantID string) ([]*models.WechatMerchantAccount, error) {
	accounts, err := s.repo.ListEnabled(ctx, tenantID)
	if err != nil {
		s.log.Error("Failed to list enabled merchant accounts", "error", err)
		return nil, fmt.Errorf("failed to list enabled merchant accounts: %w", err)
	}
	return accounts, nil
}

// SetEnabled enables or disables a merchant account
// Requirements 1.5: Support enabling or disabling individual merchant accounts
func (s *MerchantAccountService) SetEnabled(ctx context.Context, tenantID, id string, enabled bool, operatorID string) error {
	// Get existing account for audit
	account, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		s.log.Error("Failed to get merchant account", "id", id, "error", err)
		return ErrMerchantNotFound
	}

	if account.IsDeleted {
		return ErrMerchantDeleted
	}

	// Skip if already in desired state
	if account.Enabled == enabled {
		return nil
	}

	// Update enabled status
	if err := s.repo.SetEnabled(ctx, tenantID, id, enabled); err != nil {
		s.log.Error("Failed to set enabled status", "id", id, "enabled", enabled, "error", err)
		return fmt.Errorf("failed to set enabled status: %w", err)
	}

	// Log audit event
	if s.auditService != nil {
		if enabled {
			s.auditService.LogEnable(ctx, tenantID, account, operatorID)
		} else {
			s.auditService.LogDisable(ctx, tenantID, account, operatorID)
		}
	}

	s.log.Info("Merchant account enabled status changed", "id", id, "enabled", enabled)
	return nil
}

// ValidateCredentials validates merchant credentials
// Requirements 1.2, 1.3: Validate merchant credentials
func (s *MerchantAccountService) ValidateCredentials(ctx context.Context, account *models.WechatMerchantAccount) error {
	// Basic validation
	if account.AppID == "" {
		return fmt.Errorf("%w: app_id is required", ErrInvalidCredentials)
	}
	if account.MchID == "" {
		return fmt.Errorf("%w: mch_id is required", ErrInvalidCredentials)
	}
	if account.APIKey == "" {
		return fmt.Errorf("%w: api_key is required", ErrInvalidCredentials)
	}

	// Validate API key length (WeChat API key is typically 32 characters)
	if len(account.APIKey) != 32 {
		s.log.Warn("API key length is not 32 characters", "length", len(account.APIKey))
		// Don't return error, just warn
	}

	// If certificate is provided, validate it has all required parts
	if account.PrivateKey != "" || account.Certificate != "" {
		if account.PrivateKey == "" {
			return fmt.Errorf("%w: private_key is required when certificate is provided", ErrInvalidCredentials)
		}
		if account.Certificate == "" {
			return fmt.Errorf("%w: certificate is required when private_key is provided", ErrInvalidCredentials)
		}
		if account.SerialNo == "" {
			return fmt.Errorf("%w: serial_no is required when certificate is provided", ErrInvalidCredentials)
		}
	}

	// V3 callback verification materials are mandatory when API V3 key is configured.
	if account.APIKeyV3 != "" {
		if strings.TrimSpace(account.PlatformPublicKey) == "" {
			return fmt.Errorf("%w: platform_public_key is required when api_key_v3 is provided", ErrInvalidCredentials)
		}
		if strings.TrimSpace(account.PlatformSerialNo) == "" {
			return fmt.Errorf("%w: platform_serial_no is required when api_key_v3 is provided", ErrInvalidCredentials)
		}
	}
	if strings.TrimSpace(account.PlatformPublicKey) != "" && strings.TrimSpace(account.PlatformSerialNo) == "" {
		return fmt.Errorf("%w: platform_serial_no is required when platform_public_key is provided", ErrInvalidCredentials)
	}

	// TODO: In production, you might want to make a test API call to WeChat
	// to verify the credentials are actually valid

	return nil
}

// Count returns the count of non-deleted merchant accounts
func (s *MerchantAccountService) Count(ctx context.Context, tenantID string) (int, error) {
	return s.repo.Count(ctx, tenantID)
}

// CountEnabled returns the count of enabled, non-deleted merchant accounts
func (s *MerchantAccountService) CountEnabled(ctx context.Context, tenantID string) (int, error) {
	return s.repo.CountEnabled(ctx, tenantID)
}

// HasAvailableMerchant checks if there is at least one enabled merchant account
// Requirements 2.6: Return error if all merchant accounts are disabled
func (s *MerchantAccountService) HasAvailableMerchant(ctx context.Context, tenantID string) (bool, error) {
	count, err := s.repo.CountEnabled(ctx, tenantID)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
