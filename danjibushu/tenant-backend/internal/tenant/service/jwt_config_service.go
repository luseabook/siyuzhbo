package service

import (
	"context"
	"sync"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// JWTConfigService manages JWT configuration for multi-tenant SaaS architecture
// It provides tenant-specific JWT secrets with caching and fallback to global config
type JWTConfigService struct {
	db              *database.PostgresPool
	log             *logger.Logger
	sysConfigSvc    *SystemConfigService
	defaultSecret   string // Fallback secret from config file
	cache           map[string]*cachedJWTConfig
	cacheMu         sync.RWMutex
	cacheTTL        time.Duration
}

type cachedJWTConfig struct {
	config    *JWTConfig
	expiresAt time.Time
}

// NewJWTConfigService creates a new JWT config service
func NewJWTConfigService(db *database.PostgresPool, log *logger.Logger, defaultSecret string) *JWTConfigService {
	return &JWTConfigService{
		db:            db,
		log:           log,
		sysConfigSvc:  NewSystemConfigService(db, log),
		defaultSecret: defaultSecret,
		cache:         make(map[string]*cachedJWTConfig),
		cacheTTL:      5 * time.Minute, // Cache for 5 minutes
	}
}

// GetOperatorSecret returns the JWT secret for operator authentication
// Priority: Tenant Config > Global Config > Config File
func (s *JWTConfigService) GetOperatorSecret(ctx context.Context, tenantID string) string {
	config := s.getJWTConfig(ctx, tenantID)
	if config != nil && config.OperatorSecret != "" {
		return config.OperatorSecret
	}
	return s.defaultSecret
}

// GetUserSecret returns the JWT secret for user authentication
// Priority: Tenant Config > Global Config > Config File
func (s *JWTConfigService) GetUserSecret(ctx context.Context, tenantID string) string {
	config := s.getJWTConfig(ctx, tenantID)
	if config != nil && config.UserSecret != "" {
		return config.UserSecret
	}
	// Fall back to operator secret if user secret not set
	if config != nil && config.OperatorSecret != "" {
		return config.OperatorSecret
	}
	return s.defaultSecret
}

// GetOperatorExpireHours returns the JWT expire time for operators
func (s *JWTConfigService) GetOperatorExpireHours(ctx context.Context, tenantID string) int {
	config := s.getJWTConfig(ctx, tenantID)
	if config != nil && config.OperatorExpireHours > 0 {
		return config.OperatorExpireHours
	}
	return 168 // Default 7 days
}

// GetUserExpireHours returns the JWT expire time for users
func (s *JWTConfigService) GetUserExpireHours(ctx context.Context, tenantID string) int {
	config := s.getJWTConfig(ctx, tenantID)
	if config != nil && config.UserExpireHours > 0 {
		return config.UserExpireHours
	}
	return 168 // Default 7 days
}

// getJWTConfig gets JWT config with caching
func (s *JWTConfigService) getJWTConfig(ctx context.Context, tenantID string) *JWTConfig {
	// Check cache first
	s.cacheMu.RLock()
	if cached, ok := s.cache[tenantID]; ok && time.Now().Before(cached.expiresAt) {
		s.cacheMu.RUnlock()
		return cached.config
	}
	s.cacheMu.RUnlock()

	// Load from database
	config := s.loadJWTConfig(ctx, tenantID)

	// Update cache
	s.cacheMu.Lock()
	s.cache[tenantID] = &cachedJWTConfig{
		config:    config,
		expiresAt: time.Now().Add(s.cacheTTL),
	}
	s.cacheMu.Unlock()

	return config
}

// loadJWTConfig loads JWT config from database
// Priority: Tenant Config > Global Config
func (s *JWTConfigService) loadJWTConfig(ctx context.Context, tenantID string) *JWTConfig {
	// 1. Try tenant-specific config first
	tenantSchema := database.GetSchemaName(tenantID)
	tenantConfig, err := s.sysConfigSvc.GetTenantJWTConfig(ctx, tenantSchema)
	if err == nil && tenantConfig != nil {
		s.log.Debug("Using tenant-specific JWT config", "tenant_id", tenantID)
		return tenantConfig
	}

	// 2. Fall back to global config
	globalConfig, err := s.sysConfigSvc.GetGlobalJWTConfig(ctx)
	if err == nil && globalConfig != nil {
		s.log.Debug("Using global JWT config", "tenant_id", tenantID)
		return globalConfig
	}

	// 3. Return nil to use config file default
	s.log.Debug("No database JWT config found, using config file", "tenant_id", tenantID)
	return nil
}

// InvalidateCache invalidates the cache for a specific tenant
func (s *JWTConfigService) InvalidateCache(tenantID string) {
	s.cacheMu.Lock()
	delete(s.cache, tenantID)
	s.cacheMu.Unlock()
}

// InvalidateAllCache invalidates all cached configs
func (s *JWTConfigService) InvalidateAllCache() {
	s.cacheMu.Lock()
	s.cache = make(map[string]*cachedJWTConfig)
	s.cacheMu.Unlock()
}
