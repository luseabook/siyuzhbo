package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// FallbackFunc is a function type that retrieves data from the database
// when cache operations fail. It should return the data and any error.
type FallbackFunc func(ctx context.Context) (interface{}, error)

// FallbackCache provides cache operations with automatic fallback to database
// when cache operations fail per Requirements 5.3.
// Cache errors are logged but not propagated to users.
type FallbackCache struct {
	cache  *Cache
	logger Logger
}

// Logger interface for logging cache errors
type Logger interface {
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

// defaultLogger is a no-op logger used when no logger is provided
type defaultLogger struct{}

func (l *defaultLogger) Warn(msg string, args ...interface{})  {}
func (l *defaultLogger) Error(msg string, args ...interface{}) {}

// NewFallbackCache creates a new FallbackCache instance
// per Requirements 5.3: cache failures should fallback to database without error
func NewFallbackCache(cache *Cache, logger Logger) *FallbackCache {
	if logger == nil {
		logger = &defaultLogger{}
	}
	return &FallbackCache{
		cache:  cache,
		logger: logger,
	}
}

// GetWithFallback attempts to get a value from cache, falling back to the
// provided function if cache fails. Cache errors are logged but not returned.
// This implements Requirements 5.3: cache failures fallback to database without error.
func (fc *FallbackCache) GetWithFallback(ctx context.Context, key string, dest interface{}, fallback FallbackFunc) error {
	// Try to get from cache first
	err := fc.cache.GetJSON(ctx, key, dest)
	if err == nil {
		return nil // Cache hit
	}

	// Log cache miss/error but don't propagate to user
	if err != redis.Nil {
		fc.logger.Warn("cache get failed, falling back to database",
			"key", key,
			"error", err.Error())
	}

	// Fallback to database
	value, err := fallback(ctx)
	if err != nil {
		return err // Database error should be returned
	}

	// Try to populate cache for next time (best effort, don't fail on error)
	if cacheErr := fc.cache.SetJSON(ctx, key, value, CacheDuration5Min); cacheErr != nil {
		fc.logger.Warn("failed to populate cache after fallback",
			"key", key,
			"error", cacheErr.Error())
	}

	// Copy value to dest
	data, _ := json.Marshal(value)
	return json.Unmarshal(data, dest)
}

// GetWithFallbackAndTTL is like GetWithFallback but allows specifying cache TTL
func (fc *FallbackCache) GetWithFallbackAndTTL(ctx context.Context, key string, dest interface{}, ttl time.Duration, fallback FallbackFunc) error {
	// Try to get from cache first
	err := fc.cache.GetJSON(ctx, key, dest)
	if err == nil {
		return nil // Cache hit
	}

	// Log cache miss/error but don't propagate to user
	if err != redis.Nil {
		fc.logger.Warn("cache get failed, falling back to database",
			"key", key,
			"error", err.Error())
	}

	// Fallback to database
	value, err := fallback(ctx)
	if err != nil {
		return err // Database error should be returned
	}

	// Try to populate cache for next time (best effort, don't fail on error)
	if cacheErr := fc.cache.SetJSON(ctx, key, value, ttl); cacheErr != nil {
		fc.logger.Warn("failed to populate cache after fallback",
			"key", key,
			"error", cacheErr.Error())
	}

	// Copy value to dest
	data, _ := json.Marshal(value)
	return json.Unmarshal(data, dest)
}

// SetWithFallback attempts to set a value in cache. If cache fails,
// the error is logged but not returned per Requirements 5.3.
func (fc *FallbackCache) SetWithFallback(ctx context.Context, key string, value interface{}, expiration time.Duration) {
	if err := fc.cache.SetJSON(ctx, key, value, expiration); err != nil {
		fc.logger.Warn("cache set failed",
			"key", key,
			"error", err.Error())
	}
}

// DeleteWithFallback attempts to delete a value from cache. If cache fails,
// the error is logged but not returned per Requirements 5.3.
func (fc *FallbackCache) DeleteWithFallback(ctx context.Context, key string) {
	if err := fc.cache.Delete(ctx, key); err != nil {
		fc.logger.Warn("cache delete failed",
			"key", key,
			"error", err.Error())
	}
}

// InvalidateWithFallback attempts to invalidate multiple cache keys.
// If cache fails, the error is logged but not returned per Requirements 5.3.
func (fc *FallbackCache) InvalidateWithFallback(ctx context.Context, keys ...string) {
	if err := fc.cache.DeleteMultiple(ctx, keys...); err != nil {
		fc.logger.Warn("cache invalidate failed",
			"keys", keys,
			"error", err.Error())
	}
}

// GetStringWithFallback attempts to get a string value from cache,
// falling back to the provided function if cache fails.
func (fc *FallbackCache) GetStringWithFallback(ctx context.Context, key string, fallback func(ctx context.Context) (string, error)) (string, error) {
	// Try to get from cache first
	value, err := fc.cache.Get(ctx, key)
	if err == nil {
		return value, nil // Cache hit
	}

	// Log cache miss/error but don't propagate to user
	if err != redis.Nil {
		fc.logger.Warn("cache get failed, falling back to database",
			"key", key,
			"error", err.Error())
	}

	// Fallback to database
	value, err = fallback(ctx)
	if err != nil {
		return "", err // Database error should be returned
	}

	// Try to populate cache for next time (best effort, don't fail on error)
	if cacheErr := fc.cache.Set(ctx, key, value, CacheDuration5Min); cacheErr != nil {
		fc.logger.Warn("failed to populate cache after fallback",
			"key", key,
			"error", cacheErr.Error())
	}

	return value, nil
}

// IncrementWithFallback attempts to increment a counter in cache.
// If cache fails, returns 0 and logs the error per Requirements 5.3.
func (fc *FallbackCache) IncrementWithFallback(ctx context.Context, key string) int64 {
	count, err := fc.cache.Increment(ctx, key)
	if err != nil {
		fc.logger.Warn("cache increment failed",
			"key", key,
			"error", err.Error())
		return 0
	}
	return count
}

// LockWithFallback attempts to acquire a distributed lock.
// If cache fails, returns false and logs the error per Requirements 5.3.
func (fc *FallbackCache) LockWithFallback(ctx context.Context, key string, expiration time.Duration) bool {
	acquired, err := fc.cache.Lock(ctx, key, expiration)
	if err != nil {
		fc.logger.Warn("cache lock failed",
			"key", key,
			"error", err.Error())
		return false
	}
	return acquired
}

// UnlockWithFallback attempts to release a distributed lock.
// If cache fails, logs the error per Requirements 5.3.
func (fc *FallbackCache) UnlockWithFallback(ctx context.Context, key string) {
	if err := fc.cache.Unlock(ctx, key); err != nil {
		fc.logger.Warn("cache unlock failed",
			"key", key,
			"error", err.Error())
	}
}

// RateLimitWithFallback checks rate limit with fallback behavior.
// If cache fails, allows the request (fail-open) and logs the error.
func (fc *FallbackCache) RateLimitWithFallback(ctx context.Context, key string, limit int64, window time.Duration) bool {
	allowed, err := fc.cache.SimpleRateLimit(ctx, key, limit, window)
	if err != nil {
		fc.logger.Warn("cache rate limit check failed, allowing request",
			"key", key,
			"error", err.Error())
		return true // Fail-open: allow request when cache fails
	}
	return allowed
}

// HealthCheck checks if the cache is healthy
func (fc *FallbackCache) HealthCheck(ctx context.Context) error {
	return fc.cache.Client().HealthCheck(ctx)
}

// IsHealthy returns true if cache is healthy, false otherwise
// This can be used to check cache health without returning an error
func (fc *FallbackCache) IsHealthy(ctx context.Context) bool {
	err := fc.cache.Client().HealthCheck(ctx)
	if err != nil {
		fc.logger.Warn("cache health check failed", "error", err.Error())
		return false
	}
	return true
}

// CacheStats returns cache statistics for monitoring
type CacheStats struct {
	Hits       uint32 `json:"hits"`
	Misses     uint32 `json:"misses"`
	Timeouts   uint32 `json:"timeouts"`
	TotalConns uint32 `json:"total_conns"`
	IdleConns  uint32 `json:"idle_conns"`
	StaleConns uint32 `json:"stale_conns"`
}

// GetStats returns cache pool statistics
func (fc *FallbackCache) GetStats() *CacheStats {
	stats := fc.cache.Client().PoolStats()
	return &CacheStats{
		Hits:       stats.Hits,
		Misses:     stats.Misses,
		Timeouts:   stats.Timeouts,
		TotalConns: stats.TotalConns,
		IdleConns:  stats.IdleConns,
		StaleConns: stats.StaleConns,
	}
}

// Cache returns the underlying cache for direct access when needed
func (fc *FallbackCache) Cache() *Cache {
	return fc.cache
}

// SessionWithFallback provides session operations with fallback behavior

// GetSessionWithFallback retrieves a session, falling back to database if cache fails
func (fc *FallbackCache) GetSessionWithFallback(ctx context.Context, sessionID string, fallback func(ctx context.Context, sessionID string) (*Session, error)) (*Session, error) {
	session, err := fc.cache.GetSession(ctx, sessionID)
	if err == nil {
		return session, nil
	}

	// Log cache error but don't propagate
	if err != redis.Nil {
		fc.logger.Warn("cache session get failed, falling back to database",
			"session_id", sessionID,
			"error", err.Error())
	}

	// Fallback to database
	session, err = fallback(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// Try to populate cache
	if cacheErr := fc.cache.SetSession(ctx, sessionID, session, SessionDuration); cacheErr != nil {
		fc.logger.Warn("failed to populate session cache after fallback",
			"session_id", sessionID,
			"error", cacheErr.Error())
	}

	return session, nil
}

// SetSessionWithFallback stores a session with fallback behavior
func (fc *FallbackCache) SetSessionWithFallback(ctx context.Context, sessionID string, session *Session, expiration time.Duration) {
	if err := fc.cache.SetSession(ctx, sessionID, session, expiration); err != nil {
		fc.logger.Warn("cache session set failed",
			"session_id", sessionID,
			"error", err.Error())
	}
}

// DeleteSessionWithFallback removes a session with fallback behavior
func (fc *FallbackCache) DeleteSessionWithFallback(ctx context.Context, sessionID string) {
	if err := fc.cache.DeleteSession(ctx, sessionID); err != nil {
		fc.logger.Warn("cache session delete failed",
			"session_id", sessionID,
			"error", err.Error())
	}
}

// CacheError represents a cache error that was handled via fallback
type CacheError struct {
	Operation string
	Key       string
	Err       error
}

func (e *CacheError) Error() string {
	return fmt.Sprintf("cache %s failed for key %s: %v", e.Operation, e.Key, e.Err)
}

// IsCacheError checks if an error is a cache error
func IsCacheError(err error) bool {
	_, ok := err.(*CacheError)
	return ok
}
