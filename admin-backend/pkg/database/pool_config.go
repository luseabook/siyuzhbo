package database

import (
	"errors"
	"time"
)

// PoolConfig represents database connection pool configuration
// This is used for validating pool bounds as per Requirements 4.1, 4.4
type PoolConfig struct {
	MaxOpenConns    int           // Maximum number of open connections (default: 100)
	MaxIdleConns    int           // Maximum number of idle connections
	ConnMaxLifetime time.Duration // Maximum connection lifetime
	ConnMaxIdleTime time.Duration // Maximum idle time for connections
	PoolTimeout     time.Duration // Timeout for acquiring connection from pool (default: 5s)
	QueryTimeout    time.Duration // Default query timeout (default: 30s)
}

// DefaultPoolConfig returns the default pool configuration
// Requirements 4.1: Maximum 100 connections
// Requirements 4.4: 5 second pool timeout
var DefaultPoolConfig = PoolConfig{
	MaxOpenConns:    100,
	MaxIdleConns:    25,
	ConnMaxLifetime: 30 * time.Minute,
	ConnMaxIdleTime: 5 * time.Minute,
	PoolTimeout:     5 * time.Second,
	QueryTimeout:    30 * time.Second,
}

// PoolStats represents connection pool statistics
type PoolStats struct {
	TotalConns      int32 // Total number of connections in the pool
	IdleConns       int32 // Number of idle connections
	AcquiredConns   int32 // Number of currently acquired connections
	MaxConns        int32 // Maximum allowed connections
	AcquireCount    int64 // Total number of successful acquires
	AcquireDuration int64 // Total time spent acquiring connections (nanoseconds)
}

// PoolBoundsValidator validates that pool statistics are within configured bounds
type PoolBoundsValidator struct {
	config PoolConfig
}

// NewPoolBoundsValidator creates a new validator with the given configuration
func NewPoolBoundsValidator(config PoolConfig) *PoolBoundsValidator {
	return &PoolBoundsValidator{config: config}
}

// ValidateConfig validates the pool configuration
func (v *PoolBoundsValidator) ValidateConfig() error {
	if v.config.MaxOpenConns <= 0 {
		return errors.New("MaxOpenConns must be positive")
	}
	if v.config.MaxOpenConns > 1000 {
		return errors.New("MaxOpenConns exceeds maximum allowed (1000)")
	}
	if v.config.MaxIdleConns < 0 {
		return errors.New("MaxIdleConns cannot be negative")
	}
	if v.config.MaxIdleConns > v.config.MaxOpenConns {
		return errors.New("MaxIdleConns cannot exceed MaxOpenConns")
	}
	if v.config.PoolTimeout <= 0 {
		return errors.New("PoolTimeout must be positive")
	}
	if v.config.QueryTimeout <= 0 {
		return errors.New("QueryTimeout must be positive")
	}
	return nil
}

// ValidateStats validates that pool statistics are within configured bounds
// Returns nil if stats are within bounds, error otherwise
func (v *PoolBoundsValidator) ValidateStats(stats PoolStats) error {
	// Total connections should not exceed max
	if stats.TotalConns > int32(v.config.MaxOpenConns) {
		return errors.New("total connections exceed MaxOpenConns")
	}

	// Acquired connections should not exceed total
	if stats.AcquiredConns > stats.TotalConns {
		return errors.New("acquired connections exceed total connections")
	}

	// Idle connections should not exceed total minus acquired
	expectedMaxIdle := stats.TotalConns - stats.AcquiredConns
	if stats.IdleConns > expectedMaxIdle {
		return errors.New("idle connections exceed available idle slots")
	}

	// Idle connections should not be negative
	if stats.IdleConns < 0 {
		return errors.New("idle connections cannot be negative")
	}

	// Total connections should not be negative
	if stats.TotalConns < 0 {
		return errors.New("total connections cannot be negative")
	}

	return nil
}

// IsWithinBounds checks if the current pool state is within configured bounds
func (v *PoolBoundsValidator) IsWithinBounds(stats PoolStats) bool {
	return v.ValidateStats(stats) == nil
}

// CalculateAvailableConnections returns the number of connections available for acquisition
func (v *PoolBoundsValidator) CalculateAvailableConnections(stats PoolStats) int32 {
	available := int32(v.config.MaxOpenConns) - stats.AcquiredConns
	if available < 0 {
		return 0
	}
	return available
}

// ShouldQueueRequest determines if a request should be queued based on pool state
// Returns true if pool is at capacity and request should wait
func (v *PoolBoundsValidator) ShouldQueueRequest(stats PoolStats) bool {
	return stats.AcquiredConns >= int32(v.config.MaxOpenConns)
}

// SimulateAcquire simulates acquiring a connection and returns updated stats
// Returns error if pool is exhausted
func (v *PoolBoundsValidator) SimulateAcquire(stats PoolStats) (PoolStats, error) {
	if stats.AcquiredConns >= int32(v.config.MaxOpenConns) {
		return stats, errors.New("connection pool exhausted")
	}

	newStats := stats
	newStats.AcquiredConns++
	newStats.AcquireCount++

	// If we have idle connections, use one
	if stats.IdleConns > 0 {
		newStats.IdleConns--
	} else {
		// Otherwise, create a new connection if under limit
		if stats.TotalConns < int32(v.config.MaxOpenConns) {
			newStats.TotalConns++
		}
	}

	return newStats, nil
}

// SimulateRelease simulates releasing a connection and returns updated stats
func (v *PoolBoundsValidator) SimulateRelease(stats PoolStats) (PoolStats, error) {
	if stats.AcquiredConns <= 0 {
		return stats, errors.New("no connections to release")
	}

	newStats := stats
	newStats.AcquiredConns--

	// Connection becomes idle
	if newStats.IdleConns < int32(v.config.MaxIdleConns) {
		newStats.IdleConns++
	} else {
		// Close connection if we have too many idle
		newStats.TotalConns--
	}

	return newStats, nil
}
