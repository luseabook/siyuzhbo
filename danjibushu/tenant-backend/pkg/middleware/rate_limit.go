package middleware

import (
	"fmt"
	"net/http"
	"time"

	"live-commerce-tenant/pkg/redis"

	"github.com/labstack/echo/v4"
)

// RateLimitConfig defines rate limiting configuration
// Requirements 25.4: Add request frequency limit middleware
type RateLimitConfig struct {
	// Requests per window
	Limit int64
	// Time window duration
	Window time.Duration
	// Key generator function (default: IP-based)
	KeyGenerator func(c echo.Context) string
	// Skip function to bypass rate limiting for certain requests
	Skipper func(c echo.Context) bool
	// Error handler for rate limit exceeded
	ErrorHandler func(c echo.Context, identifier string, limit int64) error
}

// DefaultRateLimitConfig returns default rate limit configuration
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		Limit:  100,
		Window: time.Minute,
		KeyGenerator: func(c echo.Context) string {
			return c.RealIP()
		},
		Skipper: func(c echo.Context) bool {
			return false
		},
		ErrorHandler: func(c echo.Context, identifier string, limit int64) error {
			return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
				"code":    429,
				"message": "请求过于频繁，请稍后再试",
				"limit":   limit,
			})
		},
	}
}

// RedisRateLimitMiddleware creates a Redis-based rate limiting middleware
// Requirements 25.4: Add request frequency limit middleware with configurable strategies
func RedisRateLimitMiddleware(redisClient *redis.Client, config RateLimitConfig) echo.MiddlewareFunc {
	cache := redis.NewCache(redisClient, "ratelimit")

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Check if should skip
			if config.Skipper != nil && config.Skipper(c) {
				return next(c)
			}

			// Generate rate limit key
			key := config.KeyGenerator(c)
			if key == "" {
				return next(c)
			}

			// Check rate limit
			result, err := cache.CheckRateLimit(c.Request().Context(), key, config.Limit, config.Window)
			if err != nil {
				// On error, allow the request (fail-open)
				return next(c)
			}

			// Set rate limit headers
			c.Response().Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", config.Limit))
			c.Response().Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))
			c.Response().Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetAt.Unix()))

			if !result.Allowed {
				return config.ErrorHandler(c, key, config.Limit)
			}

			return next(c)
		}
	}
}

// APIRateLimitMiddleware creates a rate limiting middleware for API endpoints
// Uses user ID if authenticated, otherwise falls back to IP
func APIRateLimitMiddleware(redisClient *redis.Client, limit int64, window time.Duration) echo.MiddlewareFunc {
	config := RateLimitConfig{
		Limit:  limit,
		Window: window,
		KeyGenerator: func(c echo.Context) string {
			// Try to get user ID first
			if userID := GetUserID(c); userID != "" {
				return fmt.Sprintf("user:%s:%s", userID, c.Path())
			}
			// Fall back to IP + path
			return fmt.Sprintf("ip:%s:%s", c.RealIP(), c.Path())
		},
		Skipper: func(c echo.Context) bool {
			// Skip health check endpoints
			return c.Path() == "/health" || c.Path() == "/metrics"
		},
		ErrorHandler: func(c echo.Context, identifier string, limit int64) error {
			return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
				"code":    429,
				"message": "请求过于频繁，请稍后再试",
				"limit":   limit,
			})
		},
	}

	return RedisRateLimitMiddleware(redisClient, config)
}

// EndpointRateLimitConfig defines rate limit for specific endpoints
type EndpointRateLimitConfig struct {
	Path   string
	Method string
	Limit  int64
	Window time.Duration
}

// DefaultEndpointRateLimits returns default rate limits for different endpoint types
// Requirements 25.4: Configure different rate limiting strategies for different interfaces
func DefaultEndpointRateLimits() []EndpointRateLimitConfig {
	return []EndpointRateLimitConfig{
		// Public endpoints - more restrictive
		{Path: "/api/v1/public/*", Method: "*", Limit: 60, Window: time.Minute},
		
		// Authentication endpoints - very restrictive to prevent brute force
		{Path: "/api/v1/public/operator/login", Method: "POST", Limit: 10, Window: time.Minute},
		{Path: "/api/v1/user/login", Method: "POST", Limit: 10, Window: time.Minute},
		
		// User endpoints - moderate
		{Path: "/api/v1/user/*", Method: "*", Limit: 120, Window: time.Minute},
		
		// Operator endpoints - less restrictive
		{Path: "/api/v1/operator/*", Method: "*", Limit: 200, Window: time.Minute},
		
		// Order creation - moderate to prevent abuse
		{Path: "/api/v1/user/orders", Method: "POST", Limit: 30, Window: time.Minute},
		
		// Payment endpoints - restrictive
		{Path: "/api/v1/user/orders/*/pay", Method: "POST", Limit: 20, Window: time.Minute},
		
		// Live room endpoints - moderate
		{Path: "/api/v1/public/live/*", Method: "*", Limit: 100, Window: time.Minute},
		
		// Comment/chat endpoints - moderate to prevent spam
		{Path: "/api/v1/user/live/*/comment", Method: "POST", Limit: 30, Window: time.Minute},
		
		// Feedback submission - restrictive
		{Path: "/api/v1/user/feedbacks", Method: "POST", Limit: 10, Window: time.Minute},
		
		// Share recording - moderate
		{Path: "/api/v1/user/share/record", Method: "POST", Limit: 60, Window: time.Minute},
	}
}

// MultiEndpointRateLimitMiddleware creates a middleware that applies different rate limits
// based on endpoint configuration
func MultiEndpointRateLimitMiddleware(redisClient *redis.Client, configs []EndpointRateLimitConfig) echo.MiddlewareFunc {
	cache := redis.NewCache(redisClient, "ratelimit")

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			path := c.Path()
			method := c.Request().Method

			// Find matching config
			var matchedConfig *EndpointRateLimitConfig
			for _, cfg := range configs {
				if matchPath(path, cfg.Path) && (cfg.Method == "*" || cfg.Method == method) {
					matchedConfig = &cfg
					break
				}
			}

			// If no config matches, use default
			if matchedConfig == nil {
				return next(c)
			}

			// Generate rate limit key
			var key string
			if userID := GetUserID(c); userID != "" {
				key = fmt.Sprintf("user:%s:%s:%s", userID, method, path)
			} else {
				key = fmt.Sprintf("ip:%s:%s:%s", c.RealIP(), method, path)
			}

			// Check rate limit
			result, err := cache.CheckRateLimit(c.Request().Context(), key, matchedConfig.Limit, matchedConfig.Window)
			if err != nil {
				// On error, allow the request (fail-open)
				return next(c)
			}

			// Set rate limit headers
			c.Response().Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", matchedConfig.Limit))
			c.Response().Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))
			c.Response().Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetAt.Unix()))

			if !result.Allowed {
				return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
					"code":    429,
					"message": "请求过于频繁，请稍后再试",
					"limit":   matchedConfig.Limit,
					"window":  matchedConfig.Window.String(),
				})
			}

			return next(c)
		}
	}
}

// matchPath checks if a path matches a pattern (supports * wildcard)
func matchPath(path, pattern string) bool {
	if pattern == "*" {
		return true
	}

	// Handle wildcard at the end
	if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
		prefix := pattern[:len(pattern)-1]
		return len(path) >= len(prefix) && path[:len(prefix)] == prefix
	}

	return path == pattern
}

// GlobalRateLimitMiddleware creates a global rate limit middleware
// This is a simple IP-based rate limiter for all requests
func GlobalRateLimitMiddleware(redisClient *redis.Client, limit int64, window time.Duration) echo.MiddlewareFunc {
	config := RateLimitConfig{
		Limit:  limit,
		Window: window,
		KeyGenerator: func(c echo.Context) string {
			return fmt.Sprintf("global:%s", c.RealIP())
		},
		Skipper: func(c echo.Context) bool {
			// Skip health check and metrics endpoints
			path := c.Path()
			return path == "/health" || path == "/metrics"
		},
		ErrorHandler: func(c echo.Context, identifier string, limit int64) error {
			return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
				"code":    429,
				"message": "请求过于频繁，请稍后再试",
			})
		},
	}

	return RedisRateLimitMiddleware(redisClient, config)
}
