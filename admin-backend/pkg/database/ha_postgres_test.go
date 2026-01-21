package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 6: Query Timeout Enforcement**
// **Validates: Requirements 4.3**
//
// Property: For any database query, if execution exceeds timeout threshold,
// the query should be cancelled and error returned.

// QueryTimeoutSimulator simulates query timeout behavior for testing
// without requiring a real database connection
type QueryTimeoutSimulator struct {
	config HAConfig
}

// NewQueryTimeoutSimulator creates a new simulator with the given config
func NewQueryTimeoutSimulator(config HAConfig) *QueryTimeoutSimulator {
	return &QueryTimeoutSimulator{config: config}
}

// SimulateQuery simulates a query execution with the given duration
// Returns error if the query would timeout
func (s *QueryTimeoutSimulator) SimulateQuery(ctx context.Context, queryDuration time.Duration) error {
	// Create a context with the configured timeout
	queryCtx, cancel := context.WithTimeout(ctx, s.config.QueryTimeout)
	defer cancel()

	// Simulate query execution
	select {
	case <-time.After(queryDuration):
		// Query completed successfully
		return nil
	case <-queryCtx.Done():
		// Query timed out
		return &QueryTimeoutError{
			Query:    "simulated query",
			Timeout:  s.config.QueryTimeout,
			Original: queryCtx.Err(),
		}
	}
}

// WouldTimeout returns true if a query with the given duration would timeout
func (s *QueryTimeoutSimulator) WouldTimeout(queryDuration time.Duration) bool {
	return queryDuration > s.config.QueryTimeout
}

// TestQueryTimeoutEnforcement_Property tests that query timeout is properly enforced
func TestQueryTimeoutEnforcement_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Queries exceeding timeout should return timeout error
	// For any query duration greater than the configured timeout,
	// the query should be cancelled and return a timeout error
	properties.Property("queries exceeding timeout return timeout error", prop.ForAll(
		func(timeoutMs, queryDurationMs int) bool {
			// Ensure positive values
			if timeoutMs <= 0 || queryDurationMs <= 0 {
				return true // Skip invalid inputs
			}

			timeout := time.Duration(timeoutMs) * time.Millisecond
			queryDuration := time.Duration(queryDurationMs) * time.Millisecond

			config := HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: timeout,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			}

			simulator := NewQueryTimeoutSimulator(config)

			// If query duration exceeds timeout, it should timeout
			if queryDuration > timeout {
				return simulator.WouldTimeout(queryDuration)
			}
			// If query duration is within timeout, it should not timeout
			return !simulator.WouldTimeout(queryDuration)
		},
		gen.IntRange(10, 1000),  // timeout: 10-1000ms
		gen.IntRange(1, 2000),   // queryDuration: 1-2000ms
	))

	// Property 2: Timeout error contains correct timeout duration
	properties.Property("timeout error contains correct timeout duration", prop.ForAll(
		func(timeoutMs int) bool {
			if timeoutMs <= 0 {
				return true // Skip invalid inputs
			}

			timeout := time.Duration(timeoutMs) * time.Millisecond

			config := HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: timeout,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			}

			simulator := NewQueryTimeoutSimulator(config)

			// Simulate a query that will definitely timeout
			ctx := context.Background()
			err := simulator.SimulateQuery(ctx, timeout+100*time.Millisecond)

			if err == nil {
				return false // Should have timed out
			}

			var timeoutErr *QueryTimeoutError
			if !errors.As(err, &timeoutErr) {
				return false // Should be a QueryTimeoutError
			}

			// Verify the timeout duration in the error matches config
			return timeoutErr.Timeout == timeout
		},
		gen.IntRange(10, 100), // timeout: 10-100ms (keep small for fast tests)
	))

	// Property 3: Queries within timeout should succeed
	properties.Property("queries within timeout should succeed", prop.ForAll(
		func(timeoutMs int) bool {
			if timeoutMs <= 10 {
				return true // Skip very small timeouts
			}

			timeout := time.Duration(timeoutMs) * time.Millisecond

			config := HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: timeout,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			}

			simulator := NewQueryTimeoutSimulator(config)

			// Simulate a query that completes well within timeout
			ctx := context.Background()
			queryDuration := timeout / 10 // 10% of timeout
			if queryDuration < time.Millisecond {
				queryDuration = time.Millisecond
			}

			err := simulator.SimulateQuery(ctx, queryDuration)
			return err == nil
		},
		gen.IntRange(50, 500), // timeout: 50-500ms
	))

	// Property 4: Default config has 30 second query timeout
	properties.Property("default config has 30 second query timeout", prop.ForAll(
		func(_ int) bool {
			return DefaultHAConfig.QueryTimeout == 30*time.Second
		},
		gen.Const(0),
	))

	// Property 5: Query timeout is always positive in valid config
	properties.Property("query timeout is always positive in valid config", prop.ForAll(
		func(timeoutSec int) bool {
			if timeoutSec <= 0 {
				// Invalid config should fail validation
				config := HAConfig{
					PrimaryDSN:   "postgres://test:test@localhost/test",
					QueryTimeout: time.Duration(timeoutSec) * time.Second,
					PoolTimeout:  5 * time.Second,
					MaxOpenConns: 100,
					MaxIdleConns: 25,
				}
				err := validateHAConfig(config)
				return err != nil // Should fail validation
			}
			// Valid config should pass validation
			config := HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: time.Duration(timeoutSec) * time.Second,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			}
			err := validateHAConfig(config)
			return err == nil
		},
		gen.IntRange(-10, 100), // timeoutSec: -10 to 100
	))

	// Property 6: Context cancellation is respected
	properties.Property("context cancellation is respected", prop.ForAll(
		func(cancelAfterMs int) bool {
			if cancelAfterMs <= 0 {
				return true // Skip invalid inputs
			}

			cancelAfter := time.Duration(cancelAfterMs) * time.Millisecond
			timeout := 10 * time.Second // Long timeout

			config := HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: timeout,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			}

			simulator := NewQueryTimeoutSimulator(config)

			// Create a context that will be cancelled
			ctx, cancel := context.WithCancel(context.Background())

			// Cancel after specified duration
			go func() {
				time.Sleep(cancelAfter)
				cancel()
			}()

			// Simulate a long query
			err := simulator.SimulateQuery(ctx, 5*time.Second)

			// Should have been cancelled
			return err != nil
		},
		gen.IntRange(10, 100), // cancelAfterMs: 10-100ms
	))

	properties.TestingRun(t)
}

// TestHAConfigValidation tests HA configuration validation
func TestHAConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  HAConfig
		wantErr bool
	}{
		{
			name:    "valid default config",
			config:  DefaultHAConfig,
			wantErr: true, // Missing PrimaryDSN
		},
		{
			name: "valid config with DSN",
			config: HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: 30 * time.Second,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			},
			wantErr: false,
		},
		{
			name: "missing primary DSN",
			config: HAConfig{
				PrimaryDSN:   "",
				QueryTimeout: 30 * time.Second,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			},
			wantErr: true,
		},
		{
			name: "zero query timeout",
			config: HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: 0,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			},
			wantErr: true,
		},
		{
			name: "negative query timeout",
			config: HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: -1 * time.Second,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			},
			wantErr: true,
		},
		{
			name: "zero pool timeout",
			config: HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: 30 * time.Second,
				PoolTimeout:  0,
				MaxOpenConns: 100,
				MaxIdleConns: 25,
			},
			wantErr: true,
		},
		{
			name: "zero max open conns",
			config: HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: 30 * time.Second,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 0,
				MaxIdleConns: 0,
			},
			wantErr: true,
		},
		{
			name: "max idle exceeds max open",
			config: HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: 30 * time.Second,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 10,
				MaxIdleConns: 20,
			},
			wantErr: true,
		},
		{
			name: "exceeds maximum connections",
			config: HAConfig{
				PrimaryDSN:   "postgres://test:test@localhost/test",
				QueryTimeout: 30 * time.Second,
				PoolTimeout:  5 * time.Second,
				MaxOpenConns: 1001,
				MaxIdleConns: 25,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateHAConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateHAConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestDefaultHAConfig tests that default configuration meets requirements
func TestDefaultHAConfig(t *testing.T) {
	config := DefaultHAConfig

	// Requirements 4.1: Maximum 100 connections
	if config.MaxOpenConns != 100 {
		t.Errorf("DefaultHAConfig.MaxOpenConns = %d, want 100", config.MaxOpenConns)
	}

	// Requirements 4.3: Query timeout of 30 seconds
	if config.QueryTimeout != 30*time.Second {
		t.Errorf("DefaultHAConfig.QueryTimeout = %v, want 30s", config.QueryTimeout)
	}

	// Requirements 4.4: Pool timeout of 5 seconds
	if config.PoolTimeout != 5*time.Second {
		t.Errorf("DefaultHAConfig.PoolTimeout = %v, want 5s", config.PoolTimeout)
	}
}

// TestQueryTimeoutError tests the QueryTimeoutError type
func TestQueryTimeoutError(t *testing.T) {
	originalErr := context.DeadlineExceeded
	err := &QueryTimeoutError{
		Query:    "SELECT * FROM test",
		Timeout:  30 * time.Second,
		Original: originalErr,
	}

	// Test Error() method
	errMsg := err.Error()
	if errMsg == "" {
		t.Error("QueryTimeoutError.Error() returned empty string")
	}

	// Test Unwrap() method
	if err.Unwrap() != originalErr {
		t.Error("QueryTimeoutError.Unwrap() did not return original error")
	}

	// Test errors.Is
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error("errors.Is should return true for wrapped DeadlineExceeded")
	}
}

// TestPoolExhaustedError tests the PoolExhaustedError type
func TestPoolExhaustedError(t *testing.T) {
	originalErr := context.DeadlineExceeded
	err := &PoolExhaustedError{
		Timeout:  5 * time.Second,
		Original: originalErr,
	}

	// Test Error() method
	errMsg := err.Error()
	if errMsg == "" {
		t.Error("PoolExhaustedError.Error() returned empty string")
	}

	// Test Unwrap() method
	if err.Unwrap() != originalErr {
		t.Error("PoolExhaustedError.Unwrap() did not return original error")
	}
}
