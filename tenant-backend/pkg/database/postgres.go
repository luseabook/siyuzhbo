package database

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/internal/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresPool wraps pgxpool.Pool with additional functionality for multi-tenant support
type PostgresPool struct {
	pool   *pgxpool.Pool
	config config.DatabaseConfig
}

// TenantConn represents a connection with tenant schema context
type TenantConn struct {
	conn     *pgxpool.Conn
	schema   string
	tenantID string
}

// NewPostgresPool creates a new PostgreSQL connection pool with optimized settings
func NewPostgresPool(cfg config.DatabaseConfig) (*PostgresPool, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName, cfg.SSLMode,
	)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Configure pool settings for optimal performance
	poolConfig.MaxConns = int32(cfg.MaxOpenConns)
	poolConfig.MinConns = int32(cfg.MaxIdleConns)
	poolConfig.MaxConnLifetime = time.Duration(cfg.MaxLifetime) * time.Second
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.HealthCheckPeriod = 30 * time.Second

	// Connection configuration callback for setting default options
	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		// Set default statement timeout to prevent long-running queries
		_, err := conn.Exec(ctx, "SET statement_timeout = '30s'")
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresPool{pool: pool, config: cfg}, nil
}

// Close closes the connection pool
func (p *PostgresPool) Close() {
	p.pool.Close()
}

// Ping checks if the database connection is alive
func (p *PostgresPool) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}

// Pool returns the underlying pgxpool.Pool
func (p *PostgresPool) Pool() *pgxpool.Pool {
	return p.pool
}

// Stats returns pool statistics for monitoring
func (p *PostgresPool) Stats() *pgxpool.Stat {
	return p.pool.Stat()
}

// WithTenant returns a TenantConn with the schema set for the given tenant
func (p *PostgresPool) WithTenant(ctx context.Context, tenantID string) (*TenantConn, error) {
	if tenantID == "" {
		return nil, fmt.Errorf("tenant ID cannot be empty")
	}

	schemaName := GetSchemaName(tenantID)
	if err := ValidateSchemaName(schemaName); err != nil {
		return nil, fmt.Errorf("invalid schema name for tenant %s: %w", tenantID, err)
	}

	conn, err := p.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire connection: %w", err)
	}

	// Set search_path to tenant schema with public as fallback
	_, err = conn.Exec(ctx, fmt.Sprintf("SET search_path TO %s, public", pgx.Identifier{schemaName}.Sanitize()))
	if err != nil {
		conn.Release()
		return nil, fmt.Errorf("failed to set schema for tenant %s: %w", tenantID, err)
	}

	return &TenantConn{
		conn:     conn,
		schema:   schemaName,
		tenantID: tenantID,
	}, nil
}

// WithSchema returns a connection with schema set (legacy method, use WithTenant instead)
func (p *PostgresPool) WithSchema(ctx context.Context, schema string) (*pgxpool.Conn, error) {
	if err := ValidateSchemaName(schema); err != nil {
		return nil, fmt.Errorf("invalid schema: %w", err)
	}

	conn, err := p.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire connection: %w", err)
	}

	// Set search_path to tenant schema
	_, err = conn.Exec(ctx, fmt.Sprintf("SET search_path TO %s, public", pgx.Identifier{schema}.Sanitize()))
	if err != nil {
		conn.Release()
		return nil, fmt.Errorf("failed to set schema: %w", err)
	}

	return conn, nil
}

// WithAdmin returns a connection with admin schema set
func (p *PostgresPool) WithAdmin(ctx context.Context) (*pgxpool.Conn, error) {
	conn, err := p.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire connection: %w", err)
	}

	// Set search_path to admin schema
	_, err = conn.Exec(ctx, "SET search_path TO admin, public")
	if err != nil {
		conn.Release()
		return nil, fmt.Errorf("failed to set admin schema: %w", err)
	}

	return conn, nil
}

// CreateTenantSchema creates a new schema for a tenant
func (p *PostgresPool) CreateTenantSchema(ctx context.Context, tenantID string) error {
	schemaName := GetSchemaName(tenantID)

	// Create schema using identifier quoting for safety
	_, err := p.pool.Exec(ctx, fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", pgx.Identifier{schemaName}.Sanitize()))
	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	return nil
}

// DropTenantSchema drops a tenant's schema
func (p *PostgresPool) DropTenantSchema(ctx context.Context, tenantID string) error {
	schemaName := GetSchemaName(tenantID)

	_, err := p.pool.Exec(ctx, fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", pgx.Identifier{schemaName}.Sanitize()))
	if err != nil {
		return fmt.Errorf("failed to drop schema: %w", err)
	}

	return nil
}

// Exec executes a query without returning rows
func (p *PostgresPool) Exec(ctx context.Context, sql string, args ...interface{}) error {
	_, err := p.pool.Exec(ctx, sql, args...)
	return err
}

// ExecWithResult executes a query and returns the command tag
func (p *PostgresPool) ExecWithResult(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	return p.pool.Exec(ctx, sql, args...)
}

// Query executes a query that returns rows
func (p *PostgresPool) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return p.pool.Query(ctx, sql, args...)
}

// QueryRow executes a query that returns a single row
func (p *PostgresPool) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return p.pool.QueryRow(ctx, sql, args...)
}

// BeginTx starts a transaction
func (p *PostgresPool) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	return p.pool.BeginTx(ctx, opts)
}

// Transaction executes a callback inside a pgx transaction.
func (p *PostgresPool) Transaction(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("tx error: %v, rollback error: %w", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

// TenantConn methods

// Release releases the connection back to the pool
func (tc *TenantConn) Release() {
	if tc.conn != nil {
		tc.conn.Release()
	}
}

// Schema returns the current schema name
func (tc *TenantConn) Schema() string {
	return tc.schema
}

// TenantID returns the tenant ID
func (tc *TenantConn) TenantID() string {
	return tc.tenantID
}

// Exec executes a query without returning rows
func (tc *TenantConn) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	return tc.conn.Exec(ctx, sql, args...)
}

// Query executes a query that returns rows
func (tc *TenantConn) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return tc.conn.Query(ctx, sql, args...)
}

// QueryRow executes a query that returns a single row
func (tc *TenantConn) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return tc.conn.QueryRow(ctx, sql, args...)
}

// BeginTx starts a transaction within the tenant context
func (tc *TenantConn) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	return tc.conn.BeginTx(ctx, opts)
}

// Conn returns the underlying connection
func (tc *TenantConn) Conn() *pgxpool.Conn {
	return tc.conn
}

// TenantDB provides a helper for executing database operations within a tenant context
// It automatically acquires and releases connections from the pool
type TenantDB struct {
	pool     *PostgresPool
	tenantID string
}

// NewTenantDB creates a new TenantDB helper
func NewTenantDB(pool *PostgresPool, tenantID string) *TenantDB {
	return &TenantDB{
		pool:     pool,
		tenantID: tenantID,
	}
}

// Exec executes a query without returning rows within tenant context
func (tdb *TenantDB) Exec(ctx context.Context, sql string, args ...interface{}) error {
	conn, err := tdb.pool.WithTenant(ctx, tdb.tenantID)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, sql, args...)
	return err
}

// Query executes a query that returns rows within tenant context
func (tdb *TenantDB) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	conn, err := tdb.pool.WithTenant(ctx, tdb.tenantID)
	if err != nil {
		return nil, err
	}
	// Note: caller must call rows.Close() which will release the connection
	// For safety, consider using QueryFunc instead
	return conn.Query(ctx, sql, args...)
}

// QueryRow executes a query that returns a single row within tenant context
func (tdb *TenantDB) QueryRow(ctx context.Context, sql string, args ...interface{}) (pgx.Row, error) {
	conn, err := tdb.pool.WithTenant(ctx, tdb.tenantID)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	return conn.QueryRow(ctx, sql, args...), nil
}

// QueryFunc executes a query and processes rows with a callback function
// This is the recommended way to query multiple rows as it handles connection release properly
func (tdb *TenantDB) QueryFunc(ctx context.Context, sql string, args []interface{}, fn func(pgx.Rows) error) error {
	conn, err := tdb.pool.WithTenant(ctx, tdb.tenantID)
	if err != nil {
		return err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	return fn(rows)
}

// Transaction executes a function within a transaction in tenant context
func (tdb *TenantDB) Transaction(ctx context.Context, fn func(tx pgx.Tx) error) error {
	conn, err := tdb.pool.WithTenant(ctx, tdb.tenantID)
	if err != nil {
		return err
	}
	defer conn.Release()

	tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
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

// TenantID returns the tenant ID
func (tdb *TenantDB) TenantID() string {
	return tdb.tenantID
}

// Schema returns the schema name for this tenant
func (tdb *TenantDB) Schema() string {
	return GetSchemaName(tdb.tenantID)
}
