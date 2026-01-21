// Package security provides rate limiting functionality.
// Validates: Requirements 13.5
package security

import (
	"sync"
	"time"
)

// RateLimitConfig holds rate limiter configuration
type RateLimitConfig struct {
	RequestsPerSecond int           // Maximum requests per second per IP
	BurstSize         int           // Maximum burst size
	CleanupInterval   time.Duration // Interval to clean up expired entries
	ExpiryDuration    time.Duration // Duration after which entries expire
}

// DefaultRateLimitConfig returns default rate limit configuration
// Validates: Requirements 13.5 - 100 requests per second per IP
var DefaultRateLimitConfig = RateLimitConfig{
	RequestsPerSecond: 100,
	BurstSize:         150,
	CleanupInterval:   1 * time.Minute,
	ExpiryDuration:    5 * time.Minute,
}

// TokenBucket implements the token bucket algorithm for rate limiting
type TokenBucket struct {
	tokens     float64
	maxTokens  float64
	refillRate float64 // tokens per second
	lastRefill time.Time
	mu         sync.Mutex
}

// NewTokenBucket creates a new token bucket
func NewTokenBucket(maxTokens float64, refillRate float64) *TokenBucket {
	return &TokenBucket{
		tokens:     maxTokens,
		maxTokens:  maxTokens,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed and consumes a token if so
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()

	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}
	return false
}

// refill adds tokens based on elapsed time
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.refillRate
	if tb.tokens > tb.maxTokens {
		tb.tokens = tb.maxTokens
	}
	tb.lastRefill = now
}

// GetTokens returns the current number of tokens
func (tb *TokenBucket) GetTokens() float64 {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.refill()
	return tb.tokens
}

// RateLimiter manages rate limiting for multiple clients
type RateLimiter struct {
	config  RateLimitConfig
	buckets map[string]*clientBucket
	mu      sync.RWMutex
	stopCh  chan struct{}
}

type clientBucket struct {
	bucket   *TokenBucket
	lastSeen time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(config *RateLimitConfig) *RateLimiter {
	if config == nil {
		config = &DefaultRateLimitConfig
	}

	rl := &RateLimiter{
		config:  *config,
		buckets: make(map[string]*clientBucket),
		stopCh:  make(chan struct{}),
	}

	// Start cleanup goroutine
	go rl.cleanup()

	return rl
}

// Allow checks if a request from the given IP is allowed
// Validates: Requirements 13.5 - limit to 100 requests per second per IP
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	cb, exists := rl.buckets[ip]
	if !exists {
		cb = &clientBucket{
			bucket:   NewTokenBucket(float64(rl.config.BurstSize), float64(rl.config.RequestsPerSecond)),
			lastSeen: time.Now(),
		}
		rl.buckets[ip] = cb
	}

	cb.lastSeen = time.Now()
	return cb.bucket.Allow()
}

// GetRemainingTokens returns the remaining tokens for an IP
func (rl *RateLimiter) GetRemainingTokens(ip string) float64 {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	cb, exists := rl.buckets[ip]
	if !exists {
		return float64(rl.config.BurstSize)
	}
	return cb.bucket.GetTokens()
}

// cleanup removes expired entries periodically
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(rl.config.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rl.removeExpired()
		case <-rl.stopCh:
			return
		}
	}
}

// removeExpired removes entries that haven't been seen recently
func (rl *RateLimiter) removeExpired() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	for ip, cb := range rl.buckets {
		if now.Sub(cb.lastSeen) > rl.config.ExpiryDuration {
			delete(rl.buckets, ip)
		}
	}
}

// Stop stops the rate limiter cleanup goroutine
func (rl *RateLimiter) Stop() {
	close(rl.stopCh)
}

// GetConfig returns the rate limiter configuration
func (rl *RateLimiter) GetConfig() RateLimitConfig {
	return rl.config
}

// GetClientCount returns the number of tracked clients
func (rl *RateLimiter) GetClientCount() int {
	rl.mu.RLock()
	defer rl.mu.RUnlock()
	return len(rl.buckets)
}

// Reset resets the rate limiter for a specific IP
func (rl *RateLimiter) Reset(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.buckets, ip)
}

// ResetAll resets all rate limiters
func (rl *RateLimiter) ResetAll() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.buckets = make(map[string]*clientBucket)
}

// IsRateLimited checks if an IP is currently rate limited
func (rl *RateLimiter) IsRateLimited(ip string) bool {
	remaining := rl.GetRemainingTokens(ip)
	return remaining < 1
}

// RateLimitResult contains the result of a rate limit check
type RateLimitResult struct {
	Allowed         bool
	RemainingTokens float64
	RetryAfter      time.Duration
}

// Check performs a rate limit check and returns detailed result
func (rl *RateLimiter) Check(ip string) RateLimitResult {
	allowed := rl.Allow(ip)
	remaining := rl.GetRemainingTokens(ip)

	var retryAfter time.Duration
	if !allowed {
		// Calculate time until next token is available
		tokensNeeded := 1 - remaining
		if tokensNeeded > 0 {
			retryAfter = time.Duration(tokensNeeded/float64(rl.config.RequestsPerSecond)*1000) * time.Millisecond
		}
	}

	return RateLimitResult{
		Allowed:         allowed,
		RemainingTokens: remaining,
		RetryAfter:      retryAfter,
	}
}
