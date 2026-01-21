package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/redis"
)

// CachedCategoryService wraps CategoryService with Redis caching
// Requirements 25.1, 25.2: Cache hot data with appropriate TTL
type CachedCategoryService struct {
	*CategoryService
	cache *redis.FallbackCache
	log   *logger.Logger
}

// Cache TTL constants per design spec
const (
	CategoryListCacheTTL = 30 * time.Minute // 分类列表缓存 30分钟
)

// NewCachedCategoryService creates a new CachedCategoryService
func NewCachedCategoryService(db *database.PostgresPool, redisClient *redis.Client, log *logger.Logger) *CachedCategoryService {
	cache := redis.NewCache(redisClient, "category")
	logAdapter := redis.NewLoggerAdapter(log)
	fallbackCache := redis.NewFallbackCache(cache, logAdapter)
	
	return &CachedCategoryService{
		CategoryService: NewCategoryService(db, log),
		cache:           fallbackCache,
		log:             log,
	}
}

// categoryListCacheKey returns the cache key for category list
func categoryListCacheKey(tenantID string) string {
	return fmt.Sprintf("list:%s", tenantID)
}

// categoryDetailCacheKey returns the cache key for category detail
func categoryDetailCacheKey(tenantID, categoryID string) string {
	return fmt.Sprintf("detail:%s:%s", tenantID, categoryID)
}

// ListAll lists all categories with caching
// Requirements 25.1: Check Redis cache before querying database
// Requirements 25.2: Store result in Redis with appropriate TTL on cache miss
func (s *CachedCategoryService) ListAll(ctx context.Context, tenantID string) ([]*models.Category, error) {
	cacheKey := categoryListCacheKey(tenantID)
	
	var categories []*models.Category
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &categories, CategoryListCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.CategoryService.ListAll(ctx, tenantID)
	})
	
	if err != nil {
		return nil, err
	}
	
	return categories, nil
}

// GetByID gets a category by ID with caching
func (s *CachedCategoryService) GetByID(ctx context.Context, tenantID, id string) (*models.Category, error) {
	cacheKey := categoryDetailCacheKey(tenantID, id)
	
	var category models.Category
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &category, CategoryListCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.CategoryService.GetByID(ctx, tenantID, id)
	})
	
	if err != nil {
		return nil, err
	}
	
	return &category, nil
}

// Create creates a new category and invalidates cache
// Requirements 25.3: Invalidate related cache entries on modification
func (s *CachedCategoryService) Create(ctx context.Context, tenantID string, req *models.CreateCategoryRequest) (*models.Category, error) {
	category, err := s.CategoryService.Create(ctx, tenantID, req)
	if err != nil {
		return nil, err
	}
	
	// Invalidate category list cache
	s.invalidateCategoryListCache(ctx, tenantID)
	
	s.log.Info("Category cache invalidated after create", "tenant_id", tenantID, "category_id", category.ID)
	return category, nil
}

// Update updates a category and invalidates cache
// Requirements 25.3: Invalidate related cache entries on modification
func (s *CachedCategoryService) Update(ctx context.Context, tenantID, id string, req *models.UpdateCategoryRequest) (*models.Category, error) {
	category, err := s.CategoryService.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}
	
	// Invalidate caches
	s.invalidateCategoryListCache(ctx, tenantID)
	s.invalidateCategoryDetailCache(ctx, tenantID, id)
	
	s.log.Info("Category cache invalidated after update", "tenant_id", tenantID, "category_id", id)
	return category, nil
}

// Delete deletes a category and invalidates cache
// Requirements 25.3: Invalidate related cache entries on modification
func (s *CachedCategoryService) Delete(ctx context.Context, tenantID, id string) error {
	err := s.CategoryService.Delete(ctx, tenantID, id)
	if err != nil {
		return err
	}
	
	// Invalidate caches
	s.invalidateCategoryListCache(ctx, tenantID)
	s.invalidateCategoryDetailCache(ctx, tenantID, id)
	
	return nil
}

// UpdateSort updates category sort order and invalidates cache
func (s *CachedCategoryService) UpdateSort(ctx context.Context, tenantID string, req *models.UpdateCategorySortRequest) error {
	err := s.CategoryService.UpdateSort(ctx, tenantID, req)
	if err != nil {
		return err
	}
	
	// Invalidate category list cache
	s.invalidateCategoryListCache(ctx, tenantID)
	
	return nil
}

// invalidateCategoryListCache invalidates the category list cache
func (s *CachedCategoryService) invalidateCategoryListCache(ctx context.Context, tenantID string) {
	cacheKey := categoryListCacheKey(tenantID)
	s.cache.DeleteWithFallback(ctx, cacheKey)
}

// invalidateCategoryDetailCache invalidates the category detail cache
func (s *CachedCategoryService) invalidateCategoryDetailCache(ctx context.Context, tenantID, categoryID string) {
	cacheKey := categoryDetailCacheKey(tenantID, categoryID)
	s.cache.DeleteWithFallback(ctx, cacheKey)
}

// InvalidateCategoryCache invalidates all category caches for a tenant (for external use)
func (s *CachedCategoryService) InvalidateCategoryCache(ctx context.Context, tenantID string) {
	s.invalidateCategoryListCache(ctx, tenantID)
}
