package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
)

var (
	ErrTenantAlreadyApproved = errors.New("tenant is already approved")
	ErrTenantAlreadyDisabled = errors.New("tenant is already disabled")
	ErrTenantDisabled        = errors.New("tenant is disabled")
	ErrTenantNotDisabled     = errors.New("tenant is not disabled")
)

// TenantService handles tenant management operations
type TenantService struct {
	db            *database.PostgresPool
	repo          *repository.TenantRepository
	schemaManager *database.SchemaManager
	log           *logger.Logger
}

// NewTenantService creates a new TenantService
func NewTenantService(db *database.PostgresPool, log *logger.Logger) *TenantService {
	return &TenantService{
		db:            db,
		repo:          repository.NewTenantRepository(db),
		schemaManager: database.NewSchemaManager(db),
		log:           log,
	}
}

// GetLogger returns the logger instance
func (s *TenantService) GetLogger() *logger.Logger {
	return s.log
}

// Create creates a new tenant (directly active, no approval needed)
func (s *TenantService) Create(ctx context.Context, req *models.CreateTenantRequest) (*models.Tenant, error) {
	// Generate secret key
	secretKey, err := generateSecretKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate secret key: %w", err)
	}

	tenant := &models.Tenant{
		ID:           generateID(),
		Name:         req.Name,
		ContactName:  req.ContactName,
		ContactPhone: req.ContactPhone,
		Email:        req.Email,
		Status:       "active", // 直接激活，无需审核
		SecretKey:    secretKey,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	// 自动创建租户 schema 和配置
	if err := s.schemaManager.InitializeTenantSchema(ctx, tenant.ID); err != nil {
		// Schema 创建失败，回滚租户记录
		s.log.Error("Failed to create tenant schema, rolling back", "tenant_id", tenant.ID, "error", err)
		if delErr := s.repo.Delete(ctx, tenant.ID); delErr != nil {
			s.log.Error("Failed to rollback tenant creation", "tenant_id", tenant.ID, "error", delErr)
		}
		return nil, fmt.Errorf("failed to initialize tenant schema: %w", err)
	}

	// 创建租户配置
	if err := s.createTenantConfig(ctx, tenant.ID); err != nil {
		s.log.Warn("Failed to create tenant config", "tenant_id", tenant.ID, "error", err)
	}

	s.log.Info("Tenant created and activated", "tenant_id", tenant.ID, "name", tenant.Name)
	return tenant, nil
}

// GetByID gets a tenant by ID
func (s *TenantService) GetByID(ctx context.Context, id string) (*models.Tenant, error) {
	return s.repo.GetByID(ctx, id)
}

// Update updates a tenant
func (s *TenantService) Update(ctx context.Context, id string, req *models.UpdateTenantRequest) (*models.Tenant, error) {
	return s.repo.Update(ctx, id, req)
}

// Delete deletes a tenant
func (s *TenantService) Delete(ctx context.Context, id string) error {
	// Check if tenant exists
	tenant, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Drop tenant schema if it exists
	exists, err := s.schemaManager.SchemaExists(ctx, id)
	if err != nil {
		s.log.Warn("Failed to check schema existence", "tenant_id", id, "error", err)
	} else if exists {
		if err := s.schemaManager.DropSchema(ctx, id); err != nil {
			s.log.Warn("Failed to drop tenant schema", "tenant_id", id, "error", err)
		}
	}

	// Delete tenant config
	configQuery := `DELETE FROM public.tenant_configs WHERE tenant_id = $1`
	_ = s.db.Exec(ctx, configQuery, id)

	// Delete tenant
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	s.log.Info("Tenant deleted", "tenant_id", id, "name", tenant.Name)
	return nil
}

// List lists tenants with pagination and filtering
func (s *TenantService) List(ctx context.Context, filter *models.TenantFilter) (*models.TenantListResponse, error) {
	return s.repo.List(ctx, filter)
}

// Approve approves a tenant and creates their schema
func (s *TenantService) Approve(ctx context.Context, tenantID string) error {
	// Get tenant to check current status
	tenant, err := s.repo.GetByID(ctx, tenantID)
	if err != nil {
		return err
	}

	// Check if tenant is already approved
	if tenant.Status == "active" {
		return ErrTenantAlreadyApproved
	}

	// Check if tenant is disabled
	if tenant.Status == "disabled" {
		return ErrTenantDisabled
	}

	// Update tenant status to active
	if err := s.repo.UpdateStatus(ctx, tenantID, "active"); err != nil {
		return fmt.Errorf("failed to update tenant status: %w", err)
	}

	// Create tenant schema and initialize tables
	if err := s.schemaManager.InitializeTenantSchema(ctx, tenantID); err != nil {
		// Rollback status change if schema creation fails
		_ = s.repo.UpdateStatus(ctx, tenantID, "pending")
		return fmt.Errorf("failed to create tenant schema: %w", err)
	}

	// Create tenant config with default values
	if err := s.createTenantConfig(ctx, tenantID); err != nil {
		s.log.Warn("Failed to create tenant config", "tenant_id", tenantID, "error", err)
	}

	s.log.Info("Tenant approved", "tenant_id", tenantID, "name", tenant.Name)
	return nil
}

// Disable disables a tenant
func (s *TenantService) Disable(ctx context.Context, tenantID string) error {
	// Get tenant to check current status
	tenant, err := s.repo.GetByID(ctx, tenantID)
	if err != nil {
		return err
	}

	// Check if tenant is already disabled
	if tenant.Status == "disabled" {
		return ErrTenantAlreadyDisabled
	}

	// Update tenant status to disabled
	if err := s.repo.UpdateStatus(ctx, tenantID, "disabled"); err != nil {
		return fmt.Errorf("failed to disable tenant: %w", err)
	}

	s.log.Info("Tenant disabled", "tenant_id", tenantID, "name", tenant.Name)
	return nil
}

// Enable enables a disabled tenant
func (s *TenantService) Enable(ctx context.Context, tenantID string) error {
	// Get tenant to check current status
	tenant, err := s.repo.GetByID(ctx, tenantID)
	if err != nil {
		return err
	}

	// Check if tenant is disabled
	if tenant.Status != "disabled" {
		return ErrTenantNotDisabled
	}

	// Update tenant status to active
	if err := s.repo.UpdateStatus(ctx, tenantID, "active"); err != nil {
		return fmt.Errorf("failed to enable tenant: %w", err)
	}

	s.log.Info("Tenant enabled", "tenant_id", tenantID, "name", tenant.Name)
	return nil
}

// GetSecretKey gets a tenant's secret key
func (s *TenantService) GetSecretKey(ctx context.Context, tenantID string) (string, error) {
	return s.repo.GetSecretKey(ctx, tenantID)
}

// RegenerateSecretKey regenerates a tenant's secret key
func (s *TenantService) RegenerateSecretKey(ctx context.Context, tenantID string) (string, error) {
	// Check if tenant exists
	_, err := s.repo.GetByID(ctx, tenantID)
	if err != nil {
		return "", err
	}

	// Generate new secret key
	secretKey, err := generateSecretKey()
	if err != nil {
		return "", fmt.Errorf("failed to generate secret key: %w", err)
	}

	// Update secret key
	if err := s.repo.UpdateSecretKey(ctx, tenantID, secretKey); err != nil {
		return "", err
	}

	s.log.Info("Tenant secret key regenerated", "tenant_id", tenantID)
	return secretKey, nil
}

// createTenantConfig creates default config for a tenant
func (s *TenantService) createTenantConfig(ctx context.Context, tenantID string) error {
	query := `
		INSERT INTO public.tenant_configs (tenant_id, traffic_quota, used_traffic, max_rooms, max_products, max_members, updated_at)
		VALUES ($1, 0, 0, 10, 1000, 100000, $2)
		ON CONFLICT (tenant_id) DO NOTHING
	`
	return s.db.Exec(ctx, query, tenantID, time.Now())
}

// Note: VerifyTenant and HandleHeartbeat are now implemented in tenant_verify_service.go
// with proper JWT token generation and validation (Requirements 6.1, 6.2, 6.5)

// ========== 任务 4.3: 租户资源配额管理 ==========

// GetQuota gets tenant quota settings
func (s *TenantService) GetQuota(ctx context.Context, tenantID string) (*models.TenantQuota, error) {
	// Check if tenant exists
	_, err := s.repo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return s.repo.GetQuota(ctx, tenantID)
}

// UpdateQuota updates tenant quota settings
func (s *TenantService) UpdateQuota(ctx context.Context, tenantID string, req *models.UpdateQuotaRequest) (*models.TenantQuota, error) {
	// Check if tenant exists
	_, err := s.repo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	quota, err := s.repo.UpdateQuota(ctx, tenantID, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Tenant quota updated", "tenant_id", tenantID)
	return quota, nil
}

// GetQuotaUsage gets tenant quota usage
func (s *TenantService) GetQuotaUsage(ctx context.Context, tenantID string) (*models.QuotaUsage, error) {
	// Check if tenant exists
	_, err := s.repo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return s.repo.GetQuotaUsage(ctx, tenantID)
}

// CheckQuotaExceeded checks if tenant has exceeded any quota
func (s *TenantService) CheckQuotaExceeded(ctx context.Context, tenantID string) (map[string]bool, error) {
	usage, err := s.GetQuotaUsage(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	exceeded := map[string]bool{
		"traffic":    usage.TrafficPercent >= 100,
		"rooms":      usage.RoomsPercent >= 100,
		"products":   usage.ProductsPercent >= 100,
		"members":    usage.MembersPercent >= 100,
		"concurrent": usage.ConcurrentPercent >= 100,
		"storage":    usage.StoragePercent >= 100,
	}

	return exceeded, nil
}

// ========== 任务 4.4: 租户监控数据查询 ==========

// GetTenantMonitorData gets complete monitoring data for a tenant
func (s *TenantService) GetTenantMonitorData(ctx context.Context, tenantID string) (*models.TenantMonitorData, error) {
	return s.repo.GetTenantMonitorData(ctx, tenantID)
}

// GetTenantsOverview gets overview statistics for all tenants
func (s *TenantService) GetTenantsOverview(ctx context.Context) (*models.TenantOverview, error) {
	return s.repo.GetTenantsOverview(ctx)
}

// ListTenantMonitorData lists tenant monitoring data with pagination
func (s *TenantService) ListTenantMonitorData(ctx context.Context, filter *models.TenantMonitorFilter) (*models.TenantMonitorListResponse, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}
	return s.repo.ListTenantMonitorData(ctx, filter)
}

// Helper functions
func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func generateSecretKey() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
