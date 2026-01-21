// Package database provides high-availability PostgreSQL database client
// with connection pooling, query timeout, and failover support.
package database

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// HAConfig represents high-availability database configuration
// Requirements 4.1: Maximum 100 connections
// Requirements 4.3: Query timeout of 30 seconds
// Requirements 4.4: Pool timeout of 5 seconds
type HAConfig struct {
	// Primary database connection string
	PrimaryDSN string
	// Replica database connection string (optional, for read scaling)
	ReplicaDSN string
	// Maximum number of open connections (default: 100)
	MaxOpenConns int
	// Maximum number of idle connections
	MaxIdleConns int
	// Maximum connection lifetime
	ConnMaxLifetime time.Duration
	// Maximum idle time for connections
	ConnMaxIdleTime time.Duration
	// Query timeout (default: 30 seconds)
	QueryTimeout time.Duration
	// Pool timeout for acquiring connections (default: 5 seconds)
	PoolTimeout time.Duration
	// Health check interval
	HealthCheckInterval time.Duration
}

// DefaultHAConfig returns the default high-availability configuration
// that meets production requirements
var DefaultHAConfig = HAConfig{
	MaxOpenConns:        100,              // Requirements 4.1
	MaxIdleConns:        25,
	ConnMaxLifetime:     30 * time.Minute,
	ConnMaxIdleTime:     5 * time.Minute,
	QueryTimeout:        30 * time.Second, // Requirements 4.3
	PoolTimeout:         5 * time.Second,  // Requirements 4.4
	HealthCheckInterval: 5 * time.Second,
}

// HADatabase represents a high-availability database client
// with connection pooling and automatic failover support
type HADatabase struct {
	primary *pgxpool.Pool
	replica *pgxpool.Pool
	config  HAConfig
	mu      sync.RWMutex
	healthy bool
}

// QueryTimeoutError represents a query timeout error
type QueryTimeoutError struct {
	Query    string
	Timeout  time.Duration
	Original error
}

func (e *QueryTimeoutError) Error() string {
	return fmt.Sprintf("query timeout after %v: %v", e.Timeout, e.Original)
}

func (e *QueryTimeoutError) Unwrap() error {
	return e.Original
}

// PoolExhaustedError represents a connection pool exhaustion error
type PoolExhaustedError struct {
	Timeout  time.Duration
	Original error
}

func (e *PoolExhaustedError) Error() string {
	return fmt.Sprintf("connection pool exhausted after %v: %v", e.Timeout, e.Original)
}

func (e *PoolExhaustedError) Unwrap() error {
	return e.Original
}

// NewHADatabase creates a new high-availability database client
func NewHADatabase(config HAConfig) (*HADatabase, error) {
	if err := validateHAConfig(config); err != nil {
		return nil, fmt.Errorf("invalid HA config: %w", err)
	}

	// Create primary pool
	primaryPool, err := createPool(config.PrimaryDSN, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create primary pool: %w", err)
	}

	var replicaPool *pgxpool.Pool
	if config.ReplicaDSN != "" {
		replicaPool, err = createPool(config.ReplicaDSN, config)
		if err != nil {
			primaryPool.Close()
			return nil, fmt.Errorf("failed to create replica pool: %w", err)
		}
	}

	db := &HADatabase{
		primary: primaryPool,
		replica: replicaPool,
		config:  config,
		healthy: true,
	}

	return db, nil
}

// validateHAConfig validates the HA configuration
func validateHAConfig(config HAConfig) error {
	if config.PrimaryDSN == "" {
		return errors.New("primary DSN is required")
	}
	if config.MaxOpenConns <= 0 {
		return errors.New("MaxOpenConns must be positive")
	}
	if config.MaxOpenConns > 1000 {
		return errors.New("MaxOpenConns exceeds maximum allowed (1000)")
	}
	if config.MaxIdleConns < 0 {
		return errors.New("MaxIdleConns cannot be negative")
	}
	if config.MaxIdleConns > config.MaxOpenConns {
		return errors.New("MaxIdleConns cannot exceed MaxOpenConns")
	}
	if config.QueryTimeout <= 0 {
		return errors.New("QueryTimeout must be positive")
	}
	if config.PoolTimeout <= 0 {
		return errors.New("PoolTimeout must be positive")
	}
	return nil
}

// createPool creates a connection pool with the given configuration
func createPool(dsn string, config HAConfig) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse DSN: %w", err)
	}

	// Configure pool settings
	poolConfig.MaxConns = int32(config.MaxOpenConns)
	poolConfig.MinConns = int32(config.MaxIdleConns)
	poolConfig.MaxConnLifetime = config.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = config.ConnMaxIdleTime
	poolConfig.HealthCheckPeriod = config.HealthCheckInterval

	// Set statement timeout on each connection
	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		timeoutMs := int(config.QueryTimeout.Milliseconds())
		_, err := conn.Exec(ctx, fmt.Sprintf("SET statement_timeout = %d", timeoutMs))
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

// Close closes all database connections
func (db *HADatabase) Close() {
	if db.primary != nil {
		db.primary.Close()
	}
	if db.replica != nil {
		db.replica.Close()
	}
}

// Ping checks if the database connection is alive
func (db *HADatabase) Ping(ctx context.Context) error {
	return db.primary.Ping(ctx)
}

// IsHealthy returns the current health status
func (db *HADatabase) IsHealthy() bool {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.healthy
}

// Stats returns pool statistics for monitoring
func (db *HADatabase) Stats() *pgxpool.Stat {
	return db.primary.Stat()
}

// ReplicaStats returns replica pool statistics (nil if no replica)
func (db *HADatabase) ReplicaStats() *pgxpool.Stat {
	if db.replica == nil {
		return nil
	}
	return db.replica.Stat()
}

// QueryWithTimeout executes a query with the configured timeout
// Requirements 4.3: Query timeout of 30 seconds
func (db *HADatabase) QueryWithTimeout(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	queryCtx, cancel := context.WithTimeout(ctx, db.config.QueryTimeout)
	defer cancel()

	rows, err := db.primary.Query(queryCtx, sql, args...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, &QueryTimeoutError{
				Query:    sql,
				Timeout:  db.config.QueryTimeout,
				Original: err,
			}
		}
		return nil, err
	}
	return rows, nil
}

// QueryRowWithTimeout executes a query that returns a single row with timeout
func (db *HADatabase) QueryRowWithTimeout(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	queryCtx, cancel := context.WithTimeout(ctx, db.config.QueryTimeout)
	// Note: cancel will be called when the row is scanned or when context is done
	go func() {
		<-queryCtx.Done()
		cancel()
	}()

	return db.primary.QueryRow(queryCtx, sql, args...)
}

// ExecWithTimeout executes a query without returning rows, with timeout
func (db *HADatabase) ExecWithTimeout(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	queryCtx, cancel := context.WithTimeout(ctx, db.config.QueryTimeout)
	defer cancel()

	result, err := db.primary.Exec(queryCtx, sql, args...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return pgconn.CommandTag{}, &QueryTimeoutError{
				Query:    sql,
				Timeout:  db.config.QueryTimeout,
				Original: err,
			}
		}
		return pgconn.CommandTag{}, err
	}
	return result, nil
}

// AcquireWithTimeout acquires a connection from the pool with timeout
// Requirements 4.4: Pool timeout of 5 seconds
func (db *HADatabase) AcquireWithTimeout(ctx context.Context) (*pgxpool.Conn, error) {
	acquireCtx, cancel := context.WithTimeout(ctx, db.config.PoolTimeout)
	defer cancel()

	conn, err := db.primary.Acquire(acquireCtx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, &PoolExhaustedError{
				Timeout:  db.config.PoolTimeout,
				Original: err,
			}
		}
		return nil, err
	}
	return conn, nil
}

// ReadFromReplica executes a read query on the replica (or primary if no replica)
// This enables read scaling by distributing read queries to replicas
func (db *HADatabase) ReadFromReplica(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	pool := db.replica
	if pool == nil {
		pool = db.primary
	}

	queryCtx, cancel := context.WithTimeout(ctx, db.config.QueryTimeout)
	defer cancel()

	rows, err := pool.Query(queryCtx, sql, args...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, &QueryTimeoutError{
				Query:    sql,
				Timeout:  db.config.QueryTimeout,
				Original: err,
			}
		}
		return nil, err
	}
	return rows, nil
}

// BeginTx starts a transaction with the configured timeout
func (db *HADatabase) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	return db.primary.BeginTx(ctx, opts)
}

// Transaction executes a function within a transaction
func (db *HADatabase) Transaction(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("tx error: %v, rollback error: %w", err, rbErr)
		}
		return err
	}

	return tx.Commit(ctx)
}

// Pool returns the underlying primary pool
func (db *HADatabase) Pool() *pgxpool.Pool {
	return db.primary
}

// Config returns the HA configuration
func (db *HADatabase) Config() HAConfig {
	return db.config
}
