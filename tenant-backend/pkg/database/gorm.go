package database

import (
	"fmt"

	"live-commerce-tenant/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var gormDB *gorm.DB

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

// WithTenantSchema 设置 GORM 使用指定租户的 schema
func WithTenantSchema(db *gorm.DB, tenantID string) *gorm.DB {
	schemaName := GetSchemaName(tenantID)
	return db.Exec(fmt.Sprintf("SET search_path TO %s, public", schemaName))
}

// TenantGormDB 租户专用的 GORM 封装
type TenantGormDB struct {
	db       *gorm.DB
	tenantID string
}

// NewTenantGormDB 创建租户专用的 GORM 实例
func NewTenantGormDB(tenantID string) *TenantGormDB {
	return &TenantGormDB{
		db:       gormDB,
		tenantID: tenantID,
	}
}

// DB 获取设置了租户 schema 的 GORM 实例
func (t *TenantGormDB) DB() *gorm.DB {
	schemaName := GetSchemaName(t.tenantID)
	return t.db.Session(&gorm.Session{}).
		Exec(fmt.Sprintf("SET search_path TO %s, public", schemaName))
}

// Transaction 在租户上下文中执行事务
func (t *TenantGormDB) Transaction(fn func(tx *gorm.DB) error) error {
	return t.DB().Transaction(fn)
}
