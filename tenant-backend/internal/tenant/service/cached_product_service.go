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

// CachedProductService wraps ProductService with Redis caching
// Requirements 25.1, 25.2: Cache hot data with appropriate TTL
type CachedProductService struct {
	*ProductService
	cache *redis.FallbackCache
	log   *logger.Logger
}

// Cache TTL constants per design spec
const (
	ProductDetailCacheTTL = 5 * time.Minute  // 商品详情缓存 5分钟
	ProductListCacheTTL   = 5 * time.Minute  // 商品列表缓存 5分钟
)

// NewCachedProductService creates a new CachedProductService
func NewCachedProductService(db *database.PostgresPool, redisClient *redis.Client, log *logger.Logger, shopConfigSvc *ShopConfigService) *CachedProductService {
	cache := redis.NewCache(redisClient, "product")
	logAdapter := redis.NewLoggerAdapter(log)
	fallbackCache := redis.NewFallbackCache(cache, logAdapter)
	
	return &CachedProductService{
		ProductService: NewProductService(db, log, shopConfigSvc),
		cache:          fallbackCache,
		log:            log,
	}
}

// productDetailCacheKey returns the cache key for product detail
func productDetailCacheKey(tenantID, productID string) string {
	return fmt.Sprintf("detail:%s:%s", tenantID, productID)
}

// GetByID gets a product by ID with caching
// Requirements 25.1: Check Redis cache before querying database
// Requirements 25.2: Store result in Redis with appropriate TTL on cache miss
func (s *CachedProductService) GetByID(ctx context.Context, tenantID, id string) (*models.Product, error) {
	cacheKey := productDetailCacheKey(tenantID, id)
	
	var product models.Product
	err := s.cache.GetWithFallbackAndTTL(ctx, cacheKey, &product, ProductDetailCacheTTL, func(ctx context.Context) (interface{}, error) {
		return s.ProductService.GetByID(ctx, tenantID, id)
	})
	
	if err != nil {
		return nil, err
	}
	
	return &product, nil
}

// Update updates a product and invalidates cache
// Requirements 25.3: Invalidate related cache entries on modification
func (s *CachedProductService) Update(ctx context.Context, tenantID, id string, req *models.UpdateProductRequest) (*models.Product, error) {
	product, err := s.ProductService.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}
	
	// Invalidate product detail cache
	cacheKey := productDetailCacheKey(tenantID, id)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	s.log.Info("Product cache invalidated", "tenant_id", tenantID, "product_id", id)
	return product, nil
}

// Delete deletes a product and invalidates cache
// Requirements 25.3: Invalidate related cache entries on modification
func (s *CachedProductService) Delete(ctx context.Context, tenantID, id string) error {
	err := s.ProductService.Delete(ctx, tenantID, id)
	if err != nil {
		return err
	}
	
	// Invalidate product detail cache
	cacheKey := productDetailCacheKey(tenantID, id)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	return nil
}

// SetOnline sets product status to online and invalidates cache
func (s *CachedProductService) SetOnline(ctx context.Context, tenantID, id string) error {
	err := s.ProductService.SetOnline(ctx, tenantID, id)
	if err != nil {
		return err
	}
	
	// Invalidate cache
	cacheKey := productDetailCacheKey(tenantID, id)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	return nil
}

// SetOffline sets product status to offline and invalidates cache
func (s *CachedProductService) SetOffline(ctx context.Context, tenantID, id string) error {
	err := s.ProductService.SetOffline(ctx, tenantID, id)
	if err != nil {
		return err
	}
	
	// Invalidate cache
	cacheKey := productDetailCacheKey(tenantID, id)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	return nil
}

// UpdateStock updates product stock and invalidates cache
func (s *CachedProductService) UpdateStock(ctx context.Context, tenantID, productID string, req *models.UpdateProductStockRequest) (*models.ProductStockResponse, error) {
	resp, err := s.ProductService.UpdateStock(ctx, tenantID, productID, req)
	if err != nil {
		return nil, err
	}
	
	// Invalidate cache
	cacheKey := productDetailCacheKey(tenantID, productID)
	s.cache.DeleteWithFallback(ctx, cacheKey)
	
	return resp, nil
}

// BatchUpdateStatus batch updates product status and invalidates cache
func (s *CachedProductService) BatchUpdateStatus(ctx context.Context, tenantID string, req *models.BatchProductStatusRequest) (int64, error) {
	affected, err := s.ProductService.BatchUpdateStatus(ctx, tenantID, req)
	if err != nil {
		return 0, err
	}
	
	// Invalidate cache for all affected products
	for _, productID := range req.ProductIDs {
		cacheKey := productDetailCacheKey(tenantID, productID)
		s.cache.DeleteWithFallback(ctx, cacheKey)
	}
	
	return affected, nil
}

// InvalidateProductCache invalidates product cache (for external use)
func (s *CachedProductService) InvalidateProductCache(ctx context.Context, tenantID, productID string) {
	cacheKey := productDetailCacheKey(tenantID, productID)
	s.cache.DeleteWithFallback(ctx, cacheKey)
}
