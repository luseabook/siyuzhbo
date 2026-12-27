package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/redis"
)

// FeatureSwitchConfig represents the feature switch configuration
type FeatureSwitchConfig struct {
	ID                    string `json:"id,omitempty"`
	TenantID              string `json:"tenant_id,omitempty"`
	ReviewMode            bool   `json:"review_mode"`
	EnableLive            bool   `json:"enable_live"`
	EnableCommerce        bool   `json:"enable_commerce"`
	EnableDistribution    bool   `json:"enable_distribution"`
	EnableCoupon          bool   `json:"enable_coupon"`
	EnableRedPacket       bool   `json:"enable_red_packet"`
	EnableSeckill         bool   `json:"enable_seckill"`
	EnableCombination     bool   `json:"enable_combination"`
	EnableBargain         bool   `json:"enable_bargain"`
	EnableIntegral        bool   `json:"enable_integral"`
	EnableLottery         bool   `json:"enable_lottery"`
	EnablePromotion       bool   `json:"enable_promotion"`
	EnableNewcomer        bool   `json:"enable_newcomer"`
	EnableCustomerService bool   `json:"enable_customer_service"`
	EnableFeedback        bool   `json:"enable_feedback"`
}

// CachedFeatureSwitchService provides feature switch operations with caching
// Requirements 25.1, 25.2: Cache hot data with appropriate TTL
type CachedFeatureSwitchService struct {
	db    *database.PostgresPool
	cache *redis.FallbackCache
	log   *logger.Logger
}

// Cache TTL constants per design spec
const (
	FeatureSwitchCacheTTL = 5 * time.Minute // 功能开关配置缓存 5分钟
)

// NewCachedFeatureSwitchService creates a new CachedFeatureSwitchService
func NewCachedFeatureSwitchService(db *database.PostgresPool, redisClient *redis.Client, log *logger.Logger) *CachedFeatureSwitchService {
	cache := redis.NewCache(redisClient, "feature_switch")
	logAdapter := redis.NewLoggerAdapter(log)
	fallbackCache := redis.NewFallbackCache(cache, logAdapter)
	
	return &CachedFeatureSwitchService{
		db:    db,
		cache: fallbackCache,
		log:   log,
	}
}

// featureSwitchCacheKey returns the cache key for feature switch config
func featureSwitchCacheKey(tenantSchema string) string {
	return fmt.Sprintf("config:%s", tenantSchema)
}

// getDefaultFeatureSwitchConfig returns default feature switch config
func getDefaultFeatureSwitchConfig() *FeatureSwitchConfig {
	return &FeatureSwitchConfig{
		ReviewMode:            false,
		EnableLive:            true,
		EnableCommerce:        false,
		EnableDistribution:    true,
		EnableCoupon:          true,
		EnableRedPacket:       true,
		EnableSeckill:         false,
		EnableCombination:     false,
		EnableBargain:         false,
		EnableIntegral:        true,
		EnableLottery:         false,
		EnablePromotion:       false,
		EnableNewcomer:        false,
		EnableCustomerService: true,
		EnableFeedback:        true,
	}
}

// GetConfig returns the feature switch configuration with caching
// Requirements 25.1: Check Redis cache before querying database
// Requirements 25.2: Store result in Redis with appropriate TTL on cache miss
func (s *CachedFeatureSwitchService) GetConfig(ctx context.Context, tenantSchema string) (*FeatureSwitchConfig, error) {
	cacheKey := featureSwitchCacheKey(tenantSchema)
	
	var config FeatureSwitchConfig
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &config, FeatureSwitchCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.loadConfigFromDB(ctx, tenantSchema)
	})
	
	if err != nil {
		// Return default config on error
		return getDefaultFeatureSwitchConfig(), nil
	}
	
	return &config, nil
}

// loadConfigFromDB loads feature switch config from database
func (s *CachedFeatureSwitchService) loadConfigFromDB(ctx context.Context, tenantSchema string) (*FeatureSwitchConfig, error) {
	if s.db == nil {
		return getDefaultFeatureSwitchConfig(), nil
	}

	query := fmt.Sprintf(`
		SELECT COALESCE(config, '{}') FROM %s.feature_switch_configs WHERE id = 'default' LIMIT 1
	`, tenantSchema)

	var configJSON string
	err := s.db.Pool().QueryRow(ctx, query).Scan(&configJSON)
	if err != nil {
		return getDefaultFeatureSwitchConfig(), nil
	}

	var config FeatureSwitchConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return getDefaultFeatureSwitchConfig(), nil
	}

	return &config, nil
}

// SaveConfig saves feature switch config and invalidates cache
// Requirements 25.3: Invalidate related cache entries on modification
func (s *CachedFeatureSwitchService) SaveConfig(ctx context.Context, tenantSchema string, config *FeatureSwitchConfig) error {
	if s.db == nil {
		return fmt.Errorf("database not initialized")
	}

	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}

	// Ensure table exists
	createTableQuery := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.feature_switch_configs (
			id VARCHAR(50) PRIMARY KEY DEFAULT 'default',
			config JSONB NOT NULL DEFAULT '{}',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`, tenantSchema)
	_, _ = s.db.Pool().Exec(ctx, createTableQuery)

	query := fmt.Sprintf(`
		INSERT INTO %s.feature_switch_configs (id, config, created_at, updated_at)
		VALUES ('default', $1, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE SET config = $1, updated_at = NOW()
	`, tenantSchema)

	_, err = s.db.Pool().Exec(ctx, query, configJSON)
	if err != nil {
		return err
	}

	// Invalidate cache
	cacheKey := featureSwitchCacheKey(tenantSchema)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	s.log.Info("Feature switch config cache invalidated", "tenant_schema", tenantSchema)
	return nil
}

// InvalidateCache invalidates the feature switch cache for a tenant
func (s *CachedFeatureSwitchService) InvalidateCache(ctx context.Context, tenantSchema string) {
	cacheKey := featureSwitchCacheKey(tenantSchema)
	s.cache.DeleteWithFallback(ctx, cacheKey)
}
