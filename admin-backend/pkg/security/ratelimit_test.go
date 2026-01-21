package security

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 16: Rate Limiting Enforcement**
// **Validates: Requirements 13.5**
// For any IP address, requests exceeding rate limit should receive 429 response.
func TestRateLimitingEnforcement_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for IP addresses
	ipGen := gen.RegexMatch(`192\.168\.\d{1,3}\.\d{1,3}`)

	// Property: First request is always allowed
	properties.Property("first request is always allowed", prop.ForAll(
		func(ip string) bool {
			config := &RateLimitConfig{
				RequestsPerSecond: 100,
				BurstSize:         100,
				CleanupInterval:   1 * time.Hour,
				ExpiryDuration:    1 * time.Hour,
			}
			rl := NewRateLimiter(config)
			defer rl.Stop()
			return rl.Allow(ip)
		},
		ipGen,
	))

	// Property: Requests within limit are allowed
	properties.Property("requests within limit are allowed", prop.ForAll(
		func(ip string, numRequests int) bool {
			config := &RateLimitConfig{
				RequestsPerSecond: 100,
				BurstSize:         100,
				CleanupInterval:   1 * time.Hour,
				ExpiryDuration:    1 * time.Hour,
			}
			rl := NewRateLimiter(config)
			defer rl.Stop()

			for i := 0; i < numRequests; i++ {
				if !rl.Allow(ip) {
					return false
				}
			}
			return true
		},
		ipGen,
		gen.IntRange(1, 50), // Well within burst limit
	))

	// Property: Requests exceeding burst limit are rejected
	properties.Property("requests exceeding burst limit are rejected", prop.ForAll(
		func(ip string) bool {
			config := &RateLimitConfig{
				RequestsPerSecond: 10,
				BurstSize:         10,
				CleanupInterval:   1 * time.Hour,
				ExpiryDuration:    1 * time.Hour,
			}
			rl := NewRateLimiter(config)
			defer rl.Stop()

			// Exhaust all tokens
			for i := 0; i < 10; i++ {
				rl.Allow(ip)
			}

			// Next request should be rejected
			return !rl.Allow(ip)
		},
		ipGen,
	))

	// Property: Different IPs have independent limits
	properties.Property("different IPs have independent limits", prop.ForAll(
		func(ip1, ip2 string) bool {
			if ip1 == ip2 {
				return true // Skip if IPs are the same
			}

			config := &RateLimitConfig{
				RequestsPerSecond: 10,
				BurstSize:         10,
				CleanupInterval:   1 * time.Hour,
				ExpiryDuration:    1 * time.Hour,
			}
			rl := NewRateLimiter(config)
			defer rl.Stop()

			// Exhaust tokens for ip1
			for i := 0; i < 10; i++ {
				rl.Allow(ip1)
			}

			// ip2 should still be allowed
			return rl.Allow(ip2)
		},
		ipGen,
		ipGen,
	))

	// Property: Remaining tokens decrease with each request
	properties.Property("remaining tokens decrease with each request", prop.ForAll(
		func(ip string) bool {
			config := &RateLimitConfig{
				RequestsPerSecond: 100,
				BurstSize:         100,
				CleanupInterval:   1 * time.Hour,
				ExpiryDuration:    1 * time.Hour,
			}
			rl := NewRateLimiter(config)
			defer rl.Stop()

			before := rl.GetRemainingTokens(ip)
			rl.Allow(ip)
			after := rl.GetRemainingTokens(ip)

			return after < before
		},
		ipGen,
	))

	// Property: Reset restores tokens
	properties.Property("reset restores tokens", prop.ForAll(
		func(ip string) bool {
			config := &RateLimitConfig{
				RequestsPerSecond: 10,
				BurstSize:         10,
				CleanupInterval:   1 * time.Hour,
				ExpiryDuration:    1 * time.Hour,
			}
			rl := NewRateLimiter(config)
			defer rl.Stop()

			// Use some tokens
			for i := 0; i < 5; i++ {
				rl.Allow(ip)
			}

			// Reset
			rl.Reset(ip)

			// Should have full tokens again
			return rl.GetRemainingTokens(ip) == float64(config.BurstSize)
		},
		ipGen,
	))

	// Property: Check returns correct allowed status
	properties.Property("Check returns correct allowed status", prop.ForAll(
		func(ip string) bool {
			config := &RateLimitConfig{
				RequestsPerSecond: 10,
				BurstSize:         10,
				CleanupInterval:   1 * time.Hour,
				ExpiryDuration:    1 * time.Hour,
			}
			rl := NewRateLimiter(config)
			defer rl.Stop()

			result := rl.Check(ip)
			return result.Allowed && result.RemainingTokens > 0
		},
		ipGen,
	))

	properties.TestingRun(t)
}

func TestNewRateLimiter(t *testing.T) {
	// Test with default config
	rl := NewRateLimiter(nil)
	defer rl.Stop()

	config := rl.GetConfig()
	if config.RequestsPerSecond != 100 {
		t.Errorf("RequestsPerSecond = %v, want 100", config.RequestsPerSecond)
	}

	// Test with custom config
	customConfig := &RateLimitConfig{
		RequestsPerSecond: 50,
		BurstSize:         75,
		CleanupInterval:   2 * time.Minute,
		ExpiryDuration:    10 * time.Minute,
	}
	customRL := NewRateLimiter(customConfig)
	defer customRL.Stop()

	customRLConfig := customRL.GetConfig()
	if customRLConfig.RequestsPerSecond != 50 {
		t.Errorf("RequestsPerSecond = %v, want 50", customRLConfig.RequestsPerSecond)
	}
}

func TestTokenBucket(t *testing.T) {
	tb := NewTokenBucket(10, 10)

	// Should allow first 10 requests
	for i := 0; i < 10; i++ {
		if !tb.Allow() {
			t.Errorf("Request %d should be allowed", i+1)
		}
	}

	// 11th request should be denied
	if tb.Allow() {
		t.Error("11th request should be denied")
	}

	// Wait for refill
	time.Sleep(200 * time.Millisecond)

	// Should allow more requests after refill
	if !tb.Allow() {
		t.Error("Request after refill should be allowed")
	}
}

func TestRateLimiterAllow(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         10,
		CleanupInterval:   1 * time.Hour,
		ExpiryDuration:    1 * time.Hour,
	}
	rl := NewRateLimiter(config)
	defer rl.Stop()

	ip := "192.168.1.1"

	// First 10 requests should be allowed
	for i := 0; i < 10; i++ {
		if !rl.Allow(ip) {
			t.Errorf("Request %d should be allowed", i+1)
		}
	}

	// 11th request should be denied
	if rl.Allow(ip) {
		t.Error("11th request should be denied")
	}
}

func TestRateLimiterIndependentIPs(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         10,
		CleanupInterval:   1 * time.Hour,
		ExpiryDuration:    1 * time.Hour,
	}
	rl := NewRateLimiter(config)
	defer rl.Stop()

	ip1 := "192.168.1.1"
	ip2 := "192.168.1.2"

	// Exhaust tokens for ip1
	for i := 0; i < 10; i++ {
		rl.Allow(ip1)
	}

	// ip1 should be rate limited
	if rl.Allow(ip1) {
		t.Error("ip1 should be rate limited")
	}

	// ip2 should still be allowed
	if !rl.Allow(ip2) {
		t.Error("ip2 should be allowed")
	}
}

func TestRateLimiterReset(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         10,
		CleanupInterval:   1 * time.Hour,
		ExpiryDuration:    1 * time.Hour,
	}
	rl := NewRateLimiter(config)
	defer rl.Stop()

	ip := "192.168.1.1"

	// Use all tokens
	for i := 0; i < 10; i++ {
		rl.Allow(ip)
	}

	// Should be rate limited
	if rl.Allow(ip) {
		t.Error("Should be rate limited")
	}

	// Reset
	rl.Reset(ip)

	// Should be allowed again
	if !rl.Allow(ip) {
		t.Error("Should be allowed after reset")
	}
}

func TestRateLimiterCheck(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         10,
		CleanupInterval:   1 * time.Hour,
		ExpiryDuration:    1 * time.Hour,
	}
	rl := NewRateLimiter(config)
	defer rl.Stop()

	ip := "192.168.1.1"

	// First check should be allowed
	result := rl.Check(ip)
	if !result.Allowed {
		t.Error("First request should be allowed")
	}
	if result.RemainingTokens >= 10 {
		t.Error("Remaining tokens should be less than 10 after check")
	}

	// Exhaust remaining tokens
	for i := 0; i < 9; i++ {
		rl.Allow(ip)
	}

	// Next check should be denied
	result = rl.Check(ip)
	if result.Allowed {
		t.Error("Request should be denied after exhausting tokens")
	}
	if result.RetryAfter <= 0 {
		t.Error("RetryAfter should be positive when rate limited")
	}
}

func TestRateLimiterClientCount(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         10,
		CleanupInterval:   1 * time.Hour,
		ExpiryDuration:    1 * time.Hour,
	}
	rl := NewRateLimiter(config)
	defer rl.Stop()

	// Initially no clients
	if rl.GetClientCount() != 0 {
		t.Error("Initial client count should be 0")
	}

	// Add some clients
	rl.Allow("192.168.1.1")
	rl.Allow("192.168.1.2")
	rl.Allow("192.168.1.3")

	if rl.GetClientCount() != 3 {
		t.Errorf("Client count = %v, want 3", rl.GetClientCount())
	}

	// Reset all
	rl.ResetAll()

	if rl.GetClientCount() != 0 {
		t.Error("Client count should be 0 after reset all")
	}
}

func TestIsRateLimited(t *testing.T) {
	config := &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         10,
		CleanupInterval:   1 * time.Hour,
		ExpiryDuration:    1 * time.Hour,
	}
	rl := NewRateLimiter(config)
	defer rl.Stop()

	ip := "192.168.1.1"

	// Initially not rate limited
	if rl.IsRateLimited(ip) {
		t.Error("Should not be rate limited initially")
	}

	// Exhaust tokens
	for i := 0; i < 10; i++ {
		rl.Allow(ip)
	}

	// Should be rate limited
	if !rl.IsRateLimited(ip) {
		t.Error("Should be rate limited after exhausting tokens")
	}
}
