package database

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 5: Database Connection Pool Bounds**
// **Validates: Requirements 4.1, 4.4**
//
// Property: For any database operation, the connection pool should maintain
// connections within configured min/max bounds.

// TestDatabaseConnectionPoolBounds_Property tests that the connection pool
// maintains connections within configured bounds for any sequence of operations.
func TestDatabaseConnectionPoolBounds_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Pool configuration validation
	// For any valid configuration, MaxIdleConns <= MaxOpenConns
	properties.Property("valid config has MaxIdleConns <= MaxOpenConns", prop.ForAll(
		func(maxOpen, maxIdle int) bool {
			config := PoolConfig{
				MaxOpenConns:    maxOpen,
				MaxIdleConns:    maxIdle,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			}
			validator := NewPoolBoundsValidator(config)
			err := validator.ValidateConfig()

			// If maxIdle > maxOpen, validation should fail
			if maxIdle > maxOpen {
				return err != nil
			}
			// If maxOpen <= 0, validation should fail
			if maxOpen <= 0 {
				return err != nil
			}
			// Otherwise, validation should pass
			return err == nil
		},
		gen.IntRange(1, 200),  // maxOpen: 1-200
		gen.IntRange(0, 100),  // maxIdle: 0-100
	))

	// Property 2: Total connections never exceed MaxOpenConns
	// For any sequence of acquire/release operations, total connections stay within bounds
	properties.Property("total connections never exceed MaxOpenConns", prop.ForAll(
		func(maxOpen int, operations []bool) bool {
			config := PoolConfig{
				MaxOpenConns:    maxOpen,
				MaxIdleConns:    maxOpen / 4,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			}
			validator := NewPoolBoundsValidator(config)

			stats := PoolStats{
				TotalConns:    0,
				IdleConns:     0,
				AcquiredConns: 0,
				MaxConns:      int32(maxOpen),
			}

			for _, isAcquire := range operations {
				var err error
				if isAcquire {
					stats, err = validator.SimulateAcquire(stats)
					if err != nil {
						// Pool exhausted is expected, continue
						continue
					}
				} else {
					stats, err = validator.SimulateRelease(stats)
					if err != nil {
						// No connections to release is expected, continue
						continue
					}
				}

				// Verify bounds after each operation
				if stats.TotalConns > int32(maxOpen) {
					return false
				}
				if stats.TotalConns < 0 {
					return false
				}
			}

			return true
		},
		gen.IntRange(10, 100),                                  // maxOpen: 10-100
		gen.SliceOfN(200, gen.Bool()).SuchThat(func(s []bool) bool { return len(s) > 0 }), // operations: acquire(true) or release(false)
	))

	// Property 3: Acquired connections never exceed total connections
	properties.Property("acquired connections never exceed total connections", prop.ForAll(
		func(maxOpen int, acquireCount int) bool {
			config := PoolConfig{
				MaxOpenConns:    maxOpen,
				MaxIdleConns:    maxOpen / 4,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			}
			validator := NewPoolBoundsValidator(config)

			stats := PoolStats{
				TotalConns:    0,
				IdleConns:     0,
				AcquiredConns: 0,
				MaxConns:      int32(maxOpen),
			}

			// Acquire connections
			for i := 0; i < acquireCount; i++ {
				newStats, err := validator.SimulateAcquire(stats)
				if err != nil {
					// Pool exhausted, stop acquiring
					break
				}
				stats = newStats

				// Verify invariant
				if stats.AcquiredConns > stats.TotalConns {
					return false
				}
			}

			return true
		},
		gen.IntRange(10, 100), // maxOpen: 10-100
		gen.IntRange(1, 150),  // acquireCount: 1-150 (may exceed maxOpen)
	))

	// Property 4: Pool stats validation is consistent
	properties.Property("pool stats validation is consistent", prop.ForAll(
		func(total, idle, acquired int32) bool {
			config := DefaultPoolConfig
			validator := NewPoolBoundsValidator(config)

			stats := PoolStats{
				TotalConns:    total,
				IdleConns:     idle,
				AcquiredConns: acquired,
				MaxConns:      int32(config.MaxOpenConns),
			}

			err := validator.ValidateStats(stats)
			isValid := err == nil

			// Manual validation
			expectedValid := true
			if total > int32(config.MaxOpenConns) {
				expectedValid = false
			}
			if acquired > total {
				expectedValid = false
			}
			if idle > total-acquired {
				expectedValid = false
			}
			if idle < 0 || total < 0 {
				expectedValid = false
			}

			return isValid == expectedValid
		},
		gen.Int32Range(-10, 150), // total: -10 to 150
		gen.Int32Range(-10, 100), // idle: -10 to 100
		gen.Int32Range(-10, 150), // acquired: -10 to 150
	))

	// Property 5: Available connections calculation is correct
	properties.Property("available connections equals max minus acquired", prop.ForAll(
		func(maxOpen int, acquired int32) bool {
			config := PoolConfig{
				MaxOpenConns:    maxOpen,
				MaxIdleConns:    maxOpen / 4,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			}
			validator := NewPoolBoundsValidator(config)

			stats := PoolStats{
				TotalConns:    acquired, // Assume all acquired are total
				IdleConns:     0,
				AcquiredConns: acquired,
				MaxConns:      int32(maxOpen),
			}

			available := validator.CalculateAvailableConnections(stats)

			expected := int32(maxOpen) - acquired
			if expected < 0 {
				expected = 0
			}

			return available == expected
		},
		gen.IntRange(10, 100),    // maxOpen: 10-100
		gen.Int32Range(0, 150),   // acquired: 0-150
	))

	// Property 6: Queue decision is correct when pool is at capacity
	properties.Property("requests queue when pool is at capacity", prop.ForAll(
		func(maxOpen int, acquired int32) bool {
			config := PoolConfig{
				MaxOpenConns:    maxOpen,
				MaxIdleConns:    maxOpen / 4,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			}
			validator := NewPoolBoundsValidator(config)

			stats := PoolStats{
				TotalConns:    acquired,
				IdleConns:     0,
				AcquiredConns: acquired,
				MaxConns:      int32(maxOpen),
			}

			shouldQueue := validator.ShouldQueueRequest(stats)
			expectedQueue := acquired >= int32(maxOpen)

			return shouldQueue == expectedQueue
		},
		gen.IntRange(10, 100),   // maxOpen: 10-100
		gen.Int32Range(0, 150),  // acquired: 0-150
	))

	// Property 7: Acquire/Release round-trip maintains invariants
	properties.Property("acquire then release maintains pool invariants", prop.ForAll(
		func(maxOpen int, initialAcquired int) bool {
			config := PoolConfig{
				MaxOpenConns:    maxOpen,
				MaxIdleConns:    maxOpen / 4,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			}
			validator := NewPoolBoundsValidator(config)

			// Start with some acquired connections
			stats := PoolStats{
				TotalConns:    int32(initialAcquired),
				IdleConns:     0,
				AcquiredConns: int32(initialAcquired),
				MaxConns:      int32(maxOpen),
			}

			// Acquire a connection
			afterAcquire, err := validator.SimulateAcquire(stats)
			if err != nil {
				// Pool exhausted is valid
				return stats.AcquiredConns >= int32(maxOpen)
			}

			// Release the connection
			afterRelease, err := validator.SimulateRelease(afterAcquire)
			if err != nil {
				return false // Should never fail after successful acquire
			}

			// Verify invariants
			if afterRelease.AcquiredConns != stats.AcquiredConns {
				return false // Should return to original acquired count
			}
			if afterRelease.TotalConns < stats.TotalConns {
				return false // Total should not decrease below original
			}

			return validator.IsWithinBounds(afterRelease)
		},
		gen.IntRange(10, 100), // maxOpen: 10-100
		gen.IntRange(0, 100),  // initialAcquired: 0-100
	))

	properties.TestingRun(t)
}

// TestDefaultPoolConfig tests that the default configuration meets requirements
func TestDefaultPoolConfig(t *testing.T) {
	config := DefaultPoolConfig

	// Requirements 4.1: Maximum 100 connections
	if config.MaxOpenConns != 100 {
		t.Errorf("DefaultPoolConfig.MaxOpenConns = %d, want 100", config.MaxOpenConns)
	}

	// Requirements 4.4: 5 second pool timeout
	if config.PoolTimeout != 5*time.Second {
		t.Errorf("DefaultPoolConfig.PoolTimeout = %v, want 5s", config.PoolTimeout)
	}

	// Validate the default config
	validator := NewPoolBoundsValidator(config)
	if err := validator.ValidateConfig(); err != nil {
		t.Errorf("DefaultPoolConfig validation failed: %v", err)
	}
}

// TestPoolConfigValidation tests configuration validation edge cases
func TestPoolConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  PoolConfig
		wantErr bool
	}{
		{
			name: "valid default config",
			config: PoolConfig{
				MaxOpenConns:    100,
				MaxIdleConns:    25,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "zero max open conns",
			config: PoolConfig{
				MaxOpenConns:    0,
				MaxIdleConns:    0,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "negative max open conns",
			config: PoolConfig{
				MaxOpenConns:    -1,
				MaxIdleConns:    0,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "max idle exceeds max open",
			config: PoolConfig{
				MaxOpenConns:    10,
				MaxIdleConns:    20,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "zero pool timeout",
			config: PoolConfig{
				MaxOpenConns:    100,
				MaxIdleConns:    25,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     0,
				QueryTimeout:    30 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "exceeds maximum allowed connections",
			config: PoolConfig{
				MaxOpenConns:    1001,
				MaxIdleConns:    25,
				ConnMaxLifetime: 30 * time.Minute,
				ConnMaxIdleTime: 5 * time.Minute,
				PoolTimeout:     5 * time.Second,
				QueryTimeout:    30 * time.Second,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewPoolBoundsValidator(tt.config)
			err := validator.ValidateConfig()
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
