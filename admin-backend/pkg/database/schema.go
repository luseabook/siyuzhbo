package database

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

// SchemaManager handles multi-tenant schema operations
type SchemaManager struct {
	pool *PostgresPool
}

// NewSchemaManager creates a new SchemaManager
func NewSchemaManager(pool *PostgresPool) *SchemaManager {
	return &SchemaManager{pool: pool}
}

// CreateSchema creates a new schema for a tenant
func (m *SchemaManager) CreateSchema(ctx context.Context, tenantID string) error {
	if err := ValidateTenantID(tenantID); err != nil {
		return err
	}

	schemaName := GetSchemaName(tenantID)

	// Create schema using identifier quoting for safety
	query := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", pgx.Identifier{schemaName}.Sanitize())
	if err := m.pool.Exec(ctx, query); err != nil {
		return fmt.Errorf("failed to create schema %s: %w", schemaName, err)
	}

	return nil
}

// DropSchema drops a tenant's schema
func (m *SchemaManager) DropSchema(ctx context.Context, tenantID string) error {
	if err := ValidateTenantID(tenantID); err != nil {
		return err
	}

	schemaName := GetSchemaName(tenantID)

	query := fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", pgx.Identifier{schemaName}.Sanitize())
	if err := m.pool.Exec(ctx, query); err != nil {
		return fmt.Errorf("failed to drop schema %s: %w", schemaName, err)
	}

	return nil
}

// SchemaExists checks if a schema exists
func (m *SchemaManager) SchemaExists(ctx context.Context, tenantID string) (bool, error) {
	schemaName := GetSchemaName(tenantID)

	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM information_schema.schemata WHERE schema_name = $1)"
	row := m.pool.QueryRow(ctx, query, schemaName)
	if err := row.Scan(&exists); err != nil {
		return false, fmt.Errorf("failed to check schema existence: %w", err)
	}

	return exists, nil
}

// GetSchemaName returns the schema name for a tenant
func GetSchemaName(tenantID string) string {
	return fmt.Sprintf("tenant_%s", tenantID)
}

// ValidateTenantID validates the tenant ID format
func ValidateTenantID(tenantID string) error {
	if tenantID == "" {
		return fmt.Errorf("tenant ID cannot be empty")
	}
	if len(tenantID) > 36 {
		return fmt.Errorf("tenant ID too long (max 36 characters)")
	}
	// Only allow alphanumeric characters, hyphens, and underscores
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_-]+$`, tenantID)
	if !matched {
		return fmt.Errorf("tenant ID contains invalid characters")
	}
	return nil
}

// ValidateSchemaName validates a PostgreSQL schema name.
func ValidateSchemaName(schemaName string) error {
	if schemaName == "" {
		return fmt.Errorf("schema name cannot be empty")
	}
	matched, _ := regexp.MatchString(`^[a-zA-Z_][a-zA-Z0-9_]*$`, schemaName)
	if !matched {
		return fmt.Errorf("schema name contains invalid characters")
	}
	if len(schemaName) > 63 {
		return fmt.Errorf("schema name too long (max 63 characters)")
	}
	return nil
}

// InitializeTenantSchema creates all required tables in a tenant schema
// 优先使用模板 SQL 文件，如果不存在则使用代码定义的表结构
func (m *SchemaManager) InitializeTenantSchema(ctx context.Context, tenantID string) error {
	if err := ValidateTenantID(tenantID); err != nil {
		return err
	}

	schemaName := GetSchemaName(tenantID)

	// 尝试使用模板 SQL 文件
	templatePath := os.Getenv("TENANT_TEMPLATE_PATH")
	if templatePath == "" {
		templatePath = "/app/migrations/tenant_template.sql"
	}

	if _, err := os.Stat(templatePath); err == nil {
		// 模板文件存在，使用模板初始化
		return m.initializeFromTemplate(ctx, tenantID, templatePath)
	}

	// 模板文件不存在，使用代码定义的表结构
	return m.initializeFromCode(ctx, tenantID, schemaName)
}

// initializeFromTemplate 使用模板 SQL 文件初始化租户 schema
func (m *SchemaManager) initializeFromTemplate(ctx context.Context, tenantID, templatePath string) error {
	schemaName := GetSchemaName(tenantID)

	// 读取模板文件
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read template file: %w", err)
	}

	// 先创建 schema，再清洗模板中与目标环境不兼容或重复的语句
	if err := m.CreateSchema(ctx, tenantID); err != nil {
		return err
	}

	sql := normalizeTemplateSQL(string(content), schemaName)

	// 执行 SQL
	if err := m.pool.Exec(ctx, sql); err != nil {
		return fmt.Errorf("failed to execute template SQL: %w", err)
	}

	return nil
}

func normalizeTemplateSQL(input, schemaName string) string {
	replaced := strings.ReplaceAll(input, "TENANT_SCHEMA_PLACEHOLDER", schemaName)
	lines := strings.Split(replaced, "\n")
	filtered := make([]string, 0, len(lines))

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, `\restrict`):
			continue
		case strings.HasPrefix(trimmed, `\unrestrict`):
			continue
		case trimmed == "SET transaction_timeout = 0;":
			continue
		case trimmed == fmt.Sprintf("CREATE SCHEMA %s;", schemaName):
			continue
		case trimmed == fmt.Sprintf("ALTER SCHEMA %s OWNER TO live_user;", schemaName):
			continue
		}
		filtered = append(filtered, line)
	}

	return strings.Join(filtered, "\n")
}

// initializeFromCode 使用代码定义的表结构初始化租户 schema（备用方案）
func (m *SchemaManager) initializeFromCode(ctx context.Context, tenantID, schemaName string) error {
	// Create schema first
	if err := m.CreateSchema(ctx, tenantID); err != nil {
		return err
	}

	// Create tables in a transaction
	tx, err := m.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Create tables
	tables := getTenantTables(schemaName)
	for _, table := range tables {
		if _, err := tx.Exec(ctx, table); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// ListTenantSchemas returns all tenant schemas in the database
func (m *SchemaManager) ListTenantSchemas(ctx context.Context) ([]string, error) {
	query := `
		SELECT schema_name 
		FROM information_schema.schemata 
		WHERE schema_name LIKE 'tenant_%'
		ORDER BY schema_name
	`

	rows, err := m.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list schemas: %w", err)
	}
	defer rows.Close()

	var schemas []string
	for rows.Next() {
		var schema string
		if err := rows.Scan(&schema); err != nil {
			return nil, fmt.Errorf("failed to scan schema: %w", err)
		}
		schemas = append(schemas, schema)
	}

	return schemas, nil
}

// GetSchemaSize returns the size of a tenant schema in bytes
func (m *SchemaManager) GetSchemaSize(ctx context.Context, tenantID string) (int64, error) {
	schemaName := GetSchemaName(tenantID)

	var size int64
	query := `
		SELECT COALESCE(SUM(pg_total_relation_size(quote_ident(schemaname) || '.' || quote_ident(tablename))), 0)
		FROM pg_tables
		WHERE schemaname = $1
	`
	row := m.pool.QueryRow(ctx, query, schemaName)
	if err := row.Scan(&size); err != nil {
		return 0, fmt.Errorf("failed to get schema size: %w", err)
	}

	return size, nil
}

// GetSchemaTableCount returns the number of tables in a tenant schema
func (m *SchemaManager) GetSchemaTableCount(ctx context.Context, tenantID string) (int, error) {
	schemaName := GetSchemaName(tenantID)

	var count int
	query := `
		SELECT COUNT(*)
		FROM pg_tables
		WHERE schemaname = $1
	`
	row := m.pool.QueryRow(ctx, query, schemaName)
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to get table count: %w", err)
	}

	return count, nil
}
