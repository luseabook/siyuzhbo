package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/redis"
)

// CachedDIYService wraps DIYService with Redis caching
// Requirements 25.1, 25.2: Cache hot data with appropriate TTL
type CachedDIYService struct {
	*DIYService
	cache *redis.FallbackCache
	log   *logger.Logger
}

// Cache TTL constants per design spec
const (
	DIYPageCacheTTL       = 10 * time.Minute // DIY页面配置缓存 10分钟
	ThemeConfigCacheTTL   = 10 * time.Minute // 主题配置缓存 10分钟
	FloatingMenuCacheTTL  = 10 * time.Minute // 悬浮菜单缓存 10分钟
	UserCenterCacheTTL    = 10 * time.Minute // 个人中心配置缓存 10分钟
	CategoryConfigCacheTTL = 10 * time.Minute // 分类配置缓存 10分钟
	ProductDetailConfigCacheTTL = 10 * time.Minute // 商品详情配置缓存 10分钟
)

// NewCachedDIYService creates a new CachedDIYService
func NewCachedDIYService(db *database.PostgresPool, redisClient *redis.Client, log *logger.Logger) *CachedDIYService {
	cache := redis.NewCache(redisClient, "diy")
	logAdapter := redis.NewLoggerAdapter(log)
	fallbackCache := redis.NewFallbackCache(cache, logAdapter)
	
	return &CachedDIYService{
		DIYService: NewDIYService(db, log),
		cache:      fallbackCache,
		log:        log,
	}
}

// homePageCacheKey returns the cache key for home page
func homePageCacheKey(tenantSchema string) string {
	return fmt.Sprintf("home:%s", tenantSchema)
}

// themeConfigCacheKey returns the cache key for theme config
func themeConfigCacheKey(tenantSchema string) string {
	return fmt.Sprintf("theme:%s", tenantSchema)
}

// floatingMenuCacheKey returns the cache key for floating menu config
func floatingMenuCacheKey(tenantSchema string) string {
	return fmt.Sprintf("floating_menu:%s", tenantSchema)
}

// userCenterCacheKey returns the cache key for user center config
func userCenterCacheKey(tenantSchema string) string {
	return fmt.Sprintf("user_center:%s", tenantSchema)
}

// categoryCacheKey returns the cache key for category config
func categoryCacheKey(tenantSchema string) string {
	return fmt.Sprintf("category_config:%s", tenantSchema)
}

// productDetailConfigCacheKey returns the cache key for product detail config
func productDetailConfigCacheKey(tenantSchema string) string {
	return fmt.Sprintf("product_detail_config:%s", tenantSchema)
}

// GetHomePage returns the default homepage DIY config with caching
// Requirements 25.1: Check Redis cache before querying database
// Requirements 25.2: Store result in Redis with appropriate TTL on cache miss
func (s *CachedDIYService) GetHomePage(ctx context.Context) (*DIYConfig, error) {
	// Note: This method doesn't have tenant context, so we use a generic key
	cacheKey := "home:default"
	
	var config DIYConfig
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &config, DIYPageCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.DIYService.GetHomePage(ctx)
	})
	
	if err != nil {
		return nil, err
	}
	
	return &config, nil
}

// GetHomePageConfig returns the current home page with caching
func (s *CachedDIYService) GetHomePageConfig(ctx context.Context, tenantSchema string) (*DiyPage, error) {
	cacheKey := homePageCacheKey(tenantSchema)
	
	var page DiyPage
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &page, DIYPageCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.DIYService.GetHomePageConfig(ctx, tenantSchema)
	})
	
	if err != nil {
		return nil, err
	}
	
	return &page, nil
}

// GetThemeConfig returns theme configuration with caching
func (s *CachedDIYService) GetThemeConfig(ctx context.Context, tenantSchema string) (*ThemeConfig, error) {
	cacheKey := themeConfigCacheKey(tenantSchema)
	
	var config ThemeConfig
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &config, ThemeConfigCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.DIYService.GetThemeConfig(ctx, tenantSchema)
	})
	
	if err != nil {
		return nil, err
	}
	
	return &config, nil
}

// SaveThemeConfig saves theme configuration and invalidates cache
// Requirements 25.3: Invalidate related cache entries on modification
func (s *CachedDIYService) SaveThemeConfig(ctx context.Context, tenantSchema string, config *ThemeConfig) error {
	err := s.DIYService.SaveThemeConfig(ctx, tenantSchema, config)
	if err != nil {
		return err
	}
	
	// Invalidate cache
	cacheKey := themeConfigCacheKey(tenantSchema)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	s.log.Info("Theme config cache invalidated", "tenant_schema", tenantSchema)
	return nil
}

// GetFloatingMenuConfig returns floating menu configuration with caching
func (s *CachedDIYService) GetFloatingMenuConfig(ctx context.Context, tenantSchema string) (*FloatingMenuConfig, error) {
	cacheKey := floatingMenuCacheKey(tenantSchema)
	
	var config FloatingMenuConfig
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &config, FloatingMenuCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.DIYService.GetFloatingMenuConfig(ctx, tenantSchema)
	})
	
	if err != nil {
		return nil, err
	}
	
	return &config, nil
}

// SaveFloatingMenuConfig saves floating menu configuration and invalidates cache
func (s *CachedDIYService) SaveFloatingMenuConfig(ctx context.Context, tenantSchema string, config *FloatingMenuConfig) error {
	err := s.DIYService.SaveFloatingMenuConfig(ctx, tenantSchema, config)
	if err != nil {
		return err
	}
	
	// Invalidate cache
	cacheKey := floatingMenuCacheKey(tenantSchema)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	return nil
}

// GetUserCenterConfig returns user center configuration with caching
func (s *CachedDIYService) GetUserCenterConfig(ctx context.Context, tenantSchema string) (*UserCenterConfig, error) {
	cacheKey := userCenterCacheKey(tenantSchema)
	
	var config UserCenterConfig
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &config, UserCenterCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.DIYService.GetUserCenterConfig(ctx, tenantSchema)
	})
	
	if err != nil {
		return nil, err
	}
	
	return &config, nil
}

// SaveUserCenterConfig saves user center configuration and invalidates cache
func (s *CachedDIYService) SaveUserCenterConfig(ctx context.Context, tenantSchema string, config *UserCenterConfig) error {
	err := s.DIYService.SaveUserCenterConfig(ctx, tenantSchema, config)
	if err != nil {
		return err
	}
	
	// Invalidate cache
	cacheKey := userCenterCacheKey(tenantSchema)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	return nil
}

// GetCategoryConfig returns category page configuration with caching
func (s *CachedDIYService) GetCategoryConfig(ctx context.Context, tenantSchema string) (*CategoryConfig, error) {
	cacheKey := categoryCacheKey(tenantSchema)
	
	var config CategoryConfig
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &config, CategoryConfigCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.DIYService.GetCategoryConfig(ctx, tenantSchema)
	})
	
	if err != nil {
		return nil, err
	}
	
	return &config, nil
}

// SaveCategoryConfig saves category page configuration and invalidates cache
func (s *CachedDIYService) SaveCategoryConfig(ctx context.Context, tenantSchema string, config *CategoryConfig) error {
	err := s.DIYService.SaveCategoryConfig(ctx, tenantSchema, config)
	if err != nil {
		return err
	}
	
	// Invalidate cache
	cacheKey := categoryCacheKey(tenantSchema)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	return nil
}

// GetProductDetailConfig returns product detail page configuration with caching
func (s *CachedDIYService) GetProductDetailConfig(ctx context.Context, tenantSchema string) (*ProductDetailConfig, error) {
	cacheKey := productDetailConfigCacheKey(tenantSchema)
	
	var config ProductDetailConfig
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &config, ProductDetailConfigCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.DIYService.GetProductDetailConfig(ctx, tenantSchema)
	})
	
	if err != nil {
		return nil, err
	}
	
	return &config, nil
}

// SaveProductDetailConfig saves product detail page configuration and invalidates cache
func (s *CachedDIYService) SaveProductDetailConfig(ctx context.Context, tenantSchema string, config *ProductDetailConfig) error {
	err := s.DIYService.SaveProductDetailConfig(ctx, tenantSchema, config)
	if err != nil {
		return err
	}
	
	// Invalidate cache
	cacheKey := productDetailConfigCacheKey(tenantSchema)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	return nil
}

// UpdateDiyPage updates a DIY page and invalidates cache
func (s *CachedDIYService) UpdateDiyPage(ctx context.Context, tenantSchema, id string, page *DiyPage) (*DiyPage, error) {
	result, err := s.DIYService.UpdateDiyPage(ctx, tenantSchema, id, page)
	if err != nil {
		return nil, err
	}
	
	// Invalidate home page cache if this is the home page
	if page.IsHome {
		cacheKey := homePageCacheKey(tenantSchema)
		s.cache.DeleteWithFallback(ctx, cacheKey)
	}
	
	return result, nil
}

// SetHomePage sets a DIY page as home page and invalidates cache
func (s *CachedDIYService) SetHomePage(ctx context.Context, tenantSchema, id string) (*DiyPage, error) {
	result, err := s.DIYService.SetHomePage(ctx, tenantSchema, id)
	if err != nil {
		return nil, err
	}
	
	// Invalidate home page cache
	cacheKey := homePageCacheKey(tenantSchema)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	return result, nil
}

// InvalidateDIYCache invalidates all DIY caches for a tenant (for external use)
func (s *CachedDIYService) InvalidateDIYCache(ctx context.Context, tenantSchema string) {
	s.cache.DeleteWithFallback(ctx, homePageCacheKey(tenantSchema))
	s.cache.DeleteWithFallback(ctx, themeConfigCacheKey(tenantSchema))
	s.cache.DeleteWithFallback(ctx, floatingMenuCacheKey(tenantSchema))
	s.cache.DeleteWithFallback(ctx, userCenterCacheKey(tenantSchema))
	s.cache.DeleteWithFallback(ctx, categoryCacheKey(tenantSchema))
	s.cache.DeleteWithFallback(ctx, productDetailConfigCacheKey(tenantSchema))
}
