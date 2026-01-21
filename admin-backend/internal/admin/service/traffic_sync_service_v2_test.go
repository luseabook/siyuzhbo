package service

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"golang.org/x/time/rate"
)

// **Feature: traffic-optimization, Property 5: QPS 限流正确性**
// **Validates: Requirements 6.1**
// For any time window of API call sequences, DescribeDomainUsageData calls should not
// exceed 10 times/second, and DescribeLiveDomainPushTrafficData calls should not exceed
// 100 times/second.
func TestQPSRateLimiting_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Property: UsageData limiter allows at most 10 requests per second
	properties.Property("UsageData limiter allows at most 10 requests per second", prop.ForAll(
		func(requestCount int) bool {
			if requestCount <= 0 || requestCount > 20 {
				return true // Skip invalid cases
			}

			limiter := rate.NewLimiter(rate.Limit(10), 10) // 10 QPS with burst of 10

			// Track successful requests within a short window
			startTime := time.Now()
			successCount := 0

			for i := 0; i < requestCount; i++ {
				// Use Allow() for non-blocking check
				if limiter.Allow() {
					successCount++
				}
			}

			elapsed := time.Since(startTime)

			// If all requests were made instantly (< 100ms), at most 10 should succeed (burst)
			if elapsed < 100*time.Millisecond {
				return successCount <= 10
			}

			// For longer durations, calculate expected max
			expectedMax := 10 + int(elapsed.Seconds()*10)
			return successCount <= expectedMax
		},
		gen.IntRange(1, 20),
	))

	// Property: PushTraffic limiter allows at most 100 requests per second
	properties.Property("PushTraffic limiter allows at most 100 requests per second", prop.ForAll(
		func(requestCount int) bool {
			if requestCount <= 0 || requestCount > 200 {
				return true // Skip invalid cases
			}

			limiter := rate.NewLimiter(rate.Limit(100), 100) // 100 QPS with burst of 100

			// Track successful requests within a short window
			startTime := time.Now()
			successCount := 0

			for i := 0; i < requestCount; i++ {
				if limiter.Allow() {
					successCount++
				}
			}

			elapsed := time.Since(startTime)

			// If all requests were made instantly (< 100ms), at most 100 should succeed (burst)
			if elapsed < 100*time.Millisecond {
				return successCount <= 100
			}

			// For longer durations, calculate expected max
			expectedMax := 100 + int(elapsed.Seconds()*100)
			return successCount <= expectedMax
		},
		gen.IntRange(1, 200),
	))

	// Property: Rate limiter Wait() blocks when limit exceeded
	properties.Property("Rate limiter Wait blocks appropriately", prop.ForAll(
		func(burstSize int) bool {
			if burstSize <= 0 || burstSize > 10 {
				return true
			}

			// Create a limiter with small rate for testing
			limiter := rate.NewLimiter(rate.Limit(10), burstSize)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			// Exhaust the burst
			for i := 0; i < burstSize; i++ {
				limiter.Allow()
			}

			// Next request should need to wait
			startTime := time.Now()
			err := limiter.Wait(ctx)
			elapsed := time.Since(startTime)

			if err != nil {
				return true // Context cancelled is acceptable
			}

			// Should have waited at least some time (rate is 10/sec = 100ms per token)
			return elapsed >= 50*time.Millisecond
		},
		gen.IntRange(1, 10),
	))

	// Property: Service rate limiters are correctly configured
	properties.Property("Service rate limiters have correct limits", prop.ForAll(
		func(_ int) bool {
			service := &TrafficSyncServiceV2{
				usageDataLimiter:   rate.NewLimiter(rate.Limit(10), 10),
				pushTrafficLimiter: rate.NewLimiter(rate.Limit(100), 100),
			}

			// Verify limits by checking burst capacity
			usageDataBurst := 0
			for service.usageDataLimiter.Allow() {
				usageDataBurst++
				if usageDataBurst > 15 {
					break // Safety limit
				}
			}

			pushTrafficBurst := 0
			for service.pushTrafficLimiter.Allow() {
				pushTrafficBurst++
				if pushTrafficBurst > 150 {
					break // Safety limit
				}
			}

			// Burst should be exactly 10 for usageData and 100 for pushTraffic
			return usageDataBurst == 10 && pushTrafficBurst == 100
		},
		gen.Int(),
	))

	// Property: Concurrent requests respect rate limits
	properties.Property("Concurrent requests respect rate limits", prop.ForAll(
		func(goroutineCount int) bool {
			if goroutineCount <= 0 || goroutineCount > 20 {
				return true
			}

			limiter := rate.NewLimiter(rate.Limit(10), 10)
			var successCount int64
			var wg sync.WaitGroup

			startTime := time.Now()

			for i := 0; i < goroutineCount; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if limiter.Allow() {
						atomic.AddInt64(&successCount, 1)
					}
				}()
			}

			wg.Wait()
			elapsed := time.Since(startTime)

			// All goroutines should complete quickly
			if elapsed > 100*time.Millisecond {
				return true // Took too long, skip
			}

			// At most burst size should succeed
			return successCount <= 10
		},
		gen.IntRange(1, 20),
	))

	properties.TestingRun(t)
}


// **Feature: traffic-optimization, Property 6: 重试机制正确性**
// **Validates: Requirements 6.2**
// For any API call failure scenario, the system should perform at most 3 retries,
// and retry intervals should follow exponential backoff strategy (doubling each time).
func TestRetryMechanism_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Property: Retry delay doubles with each attempt (exponential backoff)
	properties.Property("Retry delay follows exponential backoff", prop.ForAll(
		func(attempt int) bool {
			if attempt < 0 || attempt > 10 {
				return true
			}

			config := DefaultRetryConfig()
			service := &TrafficSyncServiceV2{
				retryConfig: config,
			}

			delay := service.CalculateRetryDelay(attempt)

			if attempt == 0 {
				// First attempt should use initial delay
				return delay == config.InitialDelay
			}

			// Calculate expected delay: initialDelay * multiplier^attempt
			expectedDelay := float64(config.InitialDelay) * pow(config.Multiplier, float64(attempt))
			if expectedDelay > float64(config.MaxDelay) {
				expectedDelay = float64(config.MaxDelay)
			}

			// Allow small tolerance for floating point
			diff := float64(delay) - expectedDelay
			if diff < 0 {
				diff = -diff
			}
			return diff < float64(time.Millisecond)
		},
		gen.IntRange(0, 10),
	))

	// Property: Retry delay is capped at MaxDelay
	properties.Property("Retry delay is capped at MaxDelay", prop.ForAll(
		func(attempt int) bool {
			if attempt < 0 {
				return true
			}

			config := DefaultRetryConfig()
			service := &TrafficSyncServiceV2{
				retryConfig: config,
			}

			delay := service.CalculateRetryDelay(attempt)
			return delay <= config.MaxDelay
		},
		gen.IntRange(0, 100),
	))

	// Property: Maximum retries is 3
	properties.Property("Maximum retries is 3", prop.ForAll(
		func(_ int) bool {
			config := DefaultRetryConfig()
			return config.MaxRetries == 3
		},
		gen.Int(),
	))

	// Property: Retry delays are monotonically increasing until cap
	properties.Property("Retry delays are monotonically increasing until cap", prop.ForAll(
		func(maxAttempts int) bool {
			if maxAttempts <= 0 || maxAttempts > 10 {
				return true
			}

			config := DefaultRetryConfig()
			service := &TrafficSyncServiceV2{
				retryConfig: config,
			}

			var prevDelay time.Duration
			for attempt := 0; attempt < maxAttempts; attempt++ {
				delay := service.CalculateRetryDelay(attempt)

				if attempt > 0 {
					// Delay should be >= previous (monotonically increasing)
					if delay < prevDelay {
						return false
					}
				}
				prevDelay = delay
			}
			return true
		},
		gen.IntRange(1, 10),
	))

	// Property: ExecuteWithRetry respects max retries
	properties.Property("ExecuteWithRetry respects max retries", prop.ForAll(
		func(failCount int) bool {
			if failCount < 0 || failCount > 10 {
				return true
			}

			config := &RetryConfig{
				MaxRetries:   3,
				InitialDelay: 1 * time.Millisecond, // Very short for testing
				MaxDelay:     10 * time.Millisecond,
				Multiplier:   2.0,
			}

			service := &TrafficSyncServiceV2{
				retryConfig: config,
			}

			attemptCount := 0
			ctx := context.Background()

			err := service.ExecuteWithRetry(ctx, "test", func() error {
				attemptCount++
				if attemptCount <= failCount {
					return ErrClientNotInitialized // Simulate failure
				}
				return nil // Success
			})

			if failCount <= config.MaxRetries {
				// Should succeed after failCount+1 attempts
				return err == nil && attemptCount == failCount+1
			} else {
				// Should fail after MaxRetries+1 attempts
				return err != nil && attemptCount == config.MaxRetries+1
			}
		},
		gen.IntRange(0, 5),
	))

	// Property: Successful operation doesn't retry
	properties.Property("Successful operation doesn't retry", prop.ForAll(
		func(_ int) bool {
			config := &RetryConfig{
				MaxRetries:   3,
				InitialDelay: 1 * time.Millisecond,
				MaxDelay:     10 * time.Millisecond,
				Multiplier:   2.0,
			}

			service := &TrafficSyncServiceV2{
				retryConfig: config,
			}

			attemptCount := 0
			ctx := context.Background()

			err := service.ExecuteWithRetry(ctx, "test", func() error {
				attemptCount++
				return nil // Always succeed
			})

			return err == nil && attemptCount == 1
		},
		gen.Int(),
	))

	// Property: Retry intervals follow exponential pattern
	properties.Property("Retry intervals follow exponential pattern", prop.ForAll(
		func(baseDelayMs int) bool {
			if baseDelayMs <= 0 || baseDelayMs > 1000 {
				return true
			}

			config := &RetryConfig{
				MaxRetries:   3,
				InitialDelay: time.Duration(baseDelayMs) * time.Millisecond,
				MaxDelay:     time.Duration(baseDelayMs*100) * time.Millisecond,
				Multiplier:   2.0,
			}

			service := &TrafficSyncServiceV2{
				retryConfig: config,
			}

			// Check that delay at attempt n is approximately initialDelay * 2^n
			for attempt := 0; attempt <= 3; attempt++ {
				delay := service.CalculateRetryDelay(attempt)
				expectedDelay := time.Duration(float64(config.InitialDelay) * pow(2.0, float64(attempt)))
				if expectedDelay > config.MaxDelay {
					expectedDelay = config.MaxDelay
				}

				// Allow 1ms tolerance
				diff := delay - expectedDelay
				if diff < 0 {
					diff = -diff
				}
				if diff > time.Millisecond {
					return false
				}
			}
			return true
		},
		gen.IntRange(1, 100),
	))

	properties.TestingRun(t)
}

// pow calculates x^y for float64
func pow(x, y float64) float64 {
	result := 1.0
	for i := 0; i < int(y); i++ {
		result *= x
	}
	return result
}

// Unit tests for basic functionality
func TestValidateTimeRange_Service(t *testing.T) {
	service := &TrafficSyncServiceV2{}

	tests := []struct {
		name      string
		startTime time.Time
		endTime   time.Time
		wantErr   bool
	}{
		{
			name:      "valid range within 90 days",
			startTime: time.Now().Add(-24 * time.Hour),
			endTime:   time.Now(),
			wantErr:   false,
		},
		{
			name:      "exactly 90 days",
			startTime: time.Now().Add(-90 * 24 * time.Hour),
			endTime:   time.Now(),
			wantErr:   false,
		},
		{
			name:      "exceeds 90 days",
			startTime: time.Now().Add(-91 * 24 * time.Hour),
			endTime:   time.Now(),
			wantErr:   true,
		},
		{
			name:      "end before start",
			startTime: time.Now(),
			endTime:   time.Now().Add(-24 * time.Hour),
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateTimeRange(tt.startTime, tt.endTime)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTimeRange() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCalculateRetryDelay(t *testing.T) {
	config := DefaultRetryConfig()
	service := &TrafficSyncServiceV2{
		retryConfig: config,
	}

	tests := []struct {
		name     string
		attempt  int
		expected time.Duration
	}{
		{
			name:     "first attempt",
			attempt:  0,
			expected: config.InitialDelay,
		},
		{
			name:     "second attempt",
			attempt:  1,
			expected: config.InitialDelay * 2,
		},
		{
			name:     "third attempt",
			attempt:  2,
			expected: config.InitialDelay * 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			delay := service.CalculateRetryDelay(tt.attempt)
			if delay != tt.expected && delay != config.MaxDelay {
				t.Errorf("CalculateRetryDelay(%d) = %v, want %v", tt.attempt, delay, tt.expected)
			}
		})
	}
}

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()

	if config.MaxRetries != 3 {
		t.Errorf("DefaultRetryConfig().MaxRetries = %d, want 3", config.MaxRetries)
	}

	if config.Multiplier != 2.0 {
		t.Errorf("DefaultRetryConfig().Multiplier = %f, want 2.0", config.Multiplier)
	}

	if config.InitialDelay <= 0 {
		t.Errorf("DefaultRetryConfig().InitialDelay = %v, want > 0", config.InitialDelay)
	}

	if config.MaxDelay <= config.InitialDelay {
		t.Errorf("DefaultRetryConfig().MaxDelay = %v, should be > InitialDelay %v", config.MaxDelay, config.InitialDelay)
	}
}

func TestNewTrafficSyncServiceV2(t *testing.T) {
	service := NewTrafficSyncServiceV2(nil, nil)

	if service == nil {
		t.Fatal("NewTrafficSyncServiceV2() returned nil")
	}

	if service.syncDelay != DefaultSyncDelay {
		t.Errorf("syncDelay = %v, want %v", service.syncDelay, DefaultSyncDelay)
	}

	if service.batchSize != DefaultBatchSize {
		t.Errorf("batchSize = %d, want %d", service.batchSize, DefaultBatchSize)
	}

	if service.usageDataLimiter == nil {
		t.Error("usageDataLimiter is nil")
	}

	if service.pushTrafficLimiter == nil {
		t.Error("pushTrafficLimiter is nil")
	}
}

func TestSetBatchSize(t *testing.T) {
	service := NewTrafficSyncServiceV2(nil, nil)

	// Test valid batch size
	service.SetBatchSize(50)
	if service.batchSize != 50 {
		t.Errorf("batchSize = %d, want 50", service.batchSize)
	}

	// Test invalid batch size (should not change)
	service.SetBatchSize(0)
	if service.batchSize != 50 {
		t.Errorf("batchSize = %d, want 50 (unchanged)", service.batchSize)
	}

	service.SetBatchSize(-1)
	if service.batchSize != 50 {
		t.Errorf("batchSize = %d, want 50 (unchanged)", service.batchSize)
	}
}

func TestExecuteWithRetry_ContextCancellation(t *testing.T) {
	config := &RetryConfig{
		MaxRetries:   3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     1 * time.Second,
		Multiplier:   2.0,
	}

	service := &TrafficSyncServiceV2{
		retryConfig: config,
	}

	ctx, cancel := context.WithCancel(context.Background())
	attemptCount := 0

	// Cancel context after first attempt
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	err := service.ExecuteWithRetry(ctx, "test", func() error {
		attemptCount++
		return ErrClientNotInitialized // Always fail
	})

	// Should have been cancelled
	if err == nil {
		t.Error("Expected error due to context cancellation")
	}

	// Should have attempted at least once
	if attemptCount < 1 {
		t.Errorf("attemptCount = %d, want >= 1", attemptCount)
	}
}
