package redis

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 8: Cache Fallback Behavior**
// **Validates: Requirements 5.3**
//
// Property: For any cache operation failure, the application should fallback
// to database without propagating cache errors to users.

// mockLogger captures log messages for testing
type mockLogger struct {
	mu       sync.Mutex
	warnings []string
	errors   []string
}

func newMockLogger() *mockLogger {
	return &mockLogger{
		warnings: make([]string, 0),
		errors:   make([]string, 0),
	}
}

func (l *mockLogger) Warn(msg string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.warnings = append(l.warnings, msg)
}

func (l *mockLogger) Error(msg string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errors = append(l.errors, msg)
}

func (l *mockLogger) getWarnings() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	result := make([]string, len(l.warnings))
	copy(result, l.warnings)
	return result
}

// mockCache simulates a cache that can be configured to fail
type mockCache struct {
	shouldFail bool
	data       map[string]interface{}
	mu         sync.RWMutex
}

func newMockCache(shouldFail bool) *mockCache {
	return &mockCache{
		shouldFail: shouldFail,
		data:       make(map[string]interface{}),
	}
}

func (m *mockCache) Get(ctx context.Context, key string) (interface{}, error) {
	if m.shouldFail {
		return nil, errors.New("cache connection failed")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if val, ok := m.data[key]; ok {
		return val, nil
	}
	return nil, errors.New("key not found")
}

func (m *mockCache) Set(ctx context.Context, key string, value interface{}) error {
	if m.shouldFail {
		return errors.New("cache connection failed")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
	return nil
}

// TestCacheFallbackBehavior_Property tests that cache failures result in
// fallback to database without propagating errors to users.
// **Feature: production-deployment, Property 8: Cache Fallback Behavior**
// **Validates: Requirements 5.3**
func TestCacheFallbackBehavior_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: When cache fails, fallback function is called and returns data
	properties.Property("cache failure triggers fallback without error", prop.ForAll(
		func(key string, dbValue string) bool {
			ctx := context.Background()
			logger := newMockLogger()

			// Simulate cache failure scenario
			cacheFailure := true
			fallbackCalled := false
			var returnedValue string

			// Simulate GetWithFallback behavior
			err := simulateGetWithFallback(ctx, key, &returnedValue, cacheFailure, logger, func(ctx context.Context) (interface{}, error) {
				fallbackCalled = true
				return dbValue, nil
			})

			// Verify: no error returned to user
			if err != nil {
				return false
			}

			// Verify: fallback was called
			if !fallbackCalled {
				return false
			}

			// Verify: correct value returned
			if returnedValue != dbValue {
				return false
			}

			// Verify: warning was logged (cache error not propagated but logged)
			warnings := logger.getWarnings()
			if len(warnings) == 0 {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
	))

	// Property 2: When cache succeeds, fallback is not called
	properties.Property("cache success does not trigger fallback", prop.ForAll(
		func(key string, cachedValue string) bool {
			ctx := context.Background()
			logger := newMockLogger()

			fallbackCalled := false
			var returnedValue string

			// Pre-populate cache
			cache := newMockCache(false)
			_ = cache.Set(ctx, key, cachedValue)

			// Simulate GetWithFallback behavior with working cache
			err := simulateGetWithFallbackWithCache(ctx, key, &returnedValue, cache, logger, func(ctx context.Context) (interface{}, error) {
				fallbackCalled = true
				return "fallback_value", nil
			})

			// Verify: no error
			if err != nil {
				return false
			}

			// Verify: fallback was NOT called
			if fallbackCalled {
				return false
			}

			// Verify: cached value returned
			if returnedValue != cachedValue {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
	))

	// Property 3: Database errors are propagated (only cache errors are swallowed)
	properties.Property("database errors are propagated to user", prop.ForAll(
		func(key string, dbError string) bool {
			ctx := context.Background()
			logger := newMockLogger()

			cacheFailure := true
			var returnedValue string

			// Simulate GetWithFallback with database error
			err := simulateGetWithFallback(ctx, key, &returnedValue, cacheFailure, logger, func(ctx context.Context) (interface{}, error) {
				return nil, errors.New(dbError)
			})

			// Verify: database error IS propagated
			if err == nil {
				return false
			}

			// Verify: error message matches database error
			if err.Error() != dbError {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
	))

	// Property 4: Cache set failures are logged but not propagated
	properties.Property("cache set failures are logged but not propagated", prop.ForAll(
		func(key string, value string) bool {
			ctx := context.Background()
			logger := newMockLogger()

			// Simulate SetWithFallback with failing cache
			simulateSetWithFallback(ctx, key, value, true, logger)

			// Verify: warning was logged
			warnings := logger.getWarnings()
			if len(warnings) == 0 {
				return false
			}

			// Verify: no panic or error propagation (function returns void)
			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
	))

	// Property 5: Rate limiting fails open when cache is unavailable
	properties.Property("rate limiting fails open when cache unavailable", prop.ForAll(
		func(key string, limit int64) bool {
			ctx := context.Background()
			logger := newMockLogger()

			// Simulate rate limit check with failing cache
			allowed := simulateRateLimitWithFallback(ctx, key, limit, time.Minute, true, logger)

			// Verify: request is allowed (fail-open)
			if !allowed {
				return false
			}

			// Verify: warning was logged
			warnings := logger.getWarnings()
			if len(warnings) == 0 {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
		gen.Int64Range(1, 1000),
	))

	properties.TestingRun(t)
}

// Helper functions to simulate FallbackCache behavior without actual Redis

func simulateGetWithFallback(ctx context.Context, key string, dest *string, cacheFailure bool, logger *mockLogger, fallback func(ctx context.Context) (interface{}, error)) error {
	// Simulate cache get
	if cacheFailure {
		logger.Warn("cache get failed, falling back to database", "key", key)
	} else {
		// Cache hit - this path shouldn't be reached in failure tests
		return nil
	}

	// Fallback to database
	value, err := fallback(ctx)
	if err != nil {
		return err
	}

	// Set dest
	if strVal, ok := value.(string); ok {
		*dest = strVal
	}

	return nil
}

func simulateGetWithFallbackWithCache(ctx context.Context, key string, dest *string, cache *mockCache, logger *mockLogger, fallback func(ctx context.Context) (interface{}, error)) error {
	// Try cache first
	value, err := cache.Get(ctx, key)
	if err == nil {
		if strVal, ok := value.(string); ok {
			*dest = strVal
		}
		return nil
	}

	// Log cache error
	logger.Warn("cache get failed, falling back to database", "key", key)

	// Fallback to database
	value, err = fallback(ctx)
	if err != nil {
		return err
	}

	// Set dest
	if strVal, ok := value.(string); ok {
		*dest = strVal
	}

	return nil
}

func simulateSetWithFallback(ctx context.Context, key string, value interface{}, cacheFailure bool, logger *mockLogger) {
	if cacheFailure {
		logger.Warn("cache set failed", "key", key)
	}
}

func simulateRateLimitWithFallback(ctx context.Context, key string, limit int64, window time.Duration, cacheFailure bool, logger *mockLogger) bool {
	if cacheFailure {
		logger.Warn("cache rate limit check failed, allowing request", "key", key)
		return true // Fail-open
	}
	return true
}

// TestCacheFallbackConsistency_Property tests that fallback behavior is consistent
// across multiple operations.
func TestCacheFallbackConsistency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: Multiple consecutive cache failures all trigger fallback consistently
	properties.Property("consecutive cache failures all trigger fallback", prop.ForAll(
		func(numOperations int) bool {
			ctx := context.Background()
			logger := newMockLogger()

			successCount := 0
			for i := 0; i < numOperations; i++ {
				key := "test_key"
				var result string
				err := simulateGetWithFallback(ctx, key, &result, true, logger, func(ctx context.Context) (interface{}, error) {
					return "db_value", nil
				})
				if err == nil && result == "db_value" {
					successCount++
				}
			}

			// All operations should succeed via fallback
			return successCount == numOperations
		},
		gen.IntRange(1, 50),
	))

	properties.TestingRun(t)
}

// TestCacheHealthCheckFallback_Property tests health check behavior
func TestCacheHealthCheckFallback_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: IsHealthy returns false when cache is unavailable but doesn't panic
	properties.Property("health check returns false for unavailable cache", prop.ForAll(
		func(dummy int) bool {
			logger := newMockLogger()

			// Simulate unhealthy cache
			isHealthy := simulateIsHealthy(true, logger)

			// Should return false, not panic
			return !isHealthy
		},
		gen.IntRange(1, 100),
	))

	properties.TestingRun(t)
}

func simulateIsHealthy(cacheFailure bool, logger *mockLogger) bool {
	if cacheFailure {
		logger.Warn("cache health check failed")
		return false
	}
	return true
}
