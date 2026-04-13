package database

import (
	"fmt"
	"regexp"
	"strings"

	"live-commerce-tenant/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var gormDB *gorm.DB
var gormTableNamePattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// InitGorm 初始化 GORM 连接
func InitGorm(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database with GORM: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// 配置连接池
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)

	gormDB = db
	return db, nil
}

// GetGormDB 获取全局 GORM 实例
func GetGormDB() *gorm.DB {
	return gormDB
}

// GetGormDB 从 PostgresPool 获取 GORM 实例
func (p *PostgresPool) GetGormDB() *gorm.DB {
	if gormDB != nil {
		return gormDB
	}

	// 如果还没初始化，则初始化
	db, err := InitGorm(p.config)
	if err != nil {
		return nil
	}
	return db
}

func quoteSQLIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func validateGormTableName(tableName string) error {
	if !gormTableNamePattern.MatchString(tableName) {
		return fmt.Errorf("invalid table name: %s", tableName)
	}
	return nil
}

// TenantGormTableName returns a schema-qualified table name for GORM queries.
// It avoids mutable search_path state by always using an explicit schema prefix.
func TenantGormTableName(tenantID, tableName string) (string, error) {
	schemaName, err := GetSafeSchemaName(tenantID)
	if err != nil {
		return "", err
	}
	if err := validateGormTableName(tableName); err != nil {
		return "", err
	}
	return quoteSQLIdentifier(schemaName) + "." + quoteSQLIdentifier(tableName), nil
}
