package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// 数据库连接信息 - 从环境变量读取
	host := getEnv("DB_HOST", "localhost")
	port := getEnvInt("DB_PORT", 5432)
	user := getEnv("DB_USER", "postgres")
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		log.Fatal("DB_PASSWORD environment variable is required")
	}
	dbname := getEnv("DB_NAME", "postgres")

	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer db.Close()

	// 获取所有租户 schema
	rows, err := db.Query(`
		SELECT schema_name FROM information_schema.schemata 
		WHERE schema_name LIKE 'tenant_%'
	`)
	if err != nil {
		log.Fatal("Failed to query schemas:", err)
	}
	defer rows.Close()

	var schemas []string
	for rows.Next() {
		var schema string
		rows.Scan(&schema)
		schemas = append(schemas, schema)
	}

	if len(schemas) == 0 {
		log.Println("No tenant schemas found")
		os.Exit(0)
	}

	fmt.Printf("Found %d tenant schemas: %v\n", len(schemas), schemas)

	// 对每个租户 schema 执行迁移
	for _, schema := range schemas {
		fmt.Printf("\n=== Migrating schema: %s ===\n", schema)
		migrateSchema(db, schema)
	}

	fmt.Println("\n=== Migration completed ===")
}

// getEnv gets environment variable with fallback default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt gets integer environment variable with fallback default
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func migrateSchema(db *sql.DB, schema string) {
	if err := validateTenantSchemaName(schema); err != nil {
		log.Printf("Skip unsafe schema name %q: %v", schema, err)
		return
	}

	// 设置 search_path
	_, err := db.Exec(fmt.Sprintf("SET search_path TO %s", quoteIdentifier(schema)))
	if err != nil {
		log.Printf("Failed to set search_path for %s: %v", schema, err)
		return
	}

	// 创建秒杀活动表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS seckill_activities (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			start_time TIMESTAMP NOT NULL,
			end_time TIMESTAMP NOT NULL,
			status VARCHAR(20) DEFAULT 'pending',
			sort_order INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create seckill_activities: %v", err)
	} else {
		fmt.Println("✓ seckill_activities table ready")
	}

	// 添加 sort_order 列（如果不存在）
	db.Exec(`ALTER TABLE seckill_activities ADD COLUMN IF NOT EXISTS sort_order INT DEFAULT 0`)

	// 创建秒杀商品表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS seckill_products (
			id VARCHAR(36) PRIMARY KEY,
			activity_id VARCHAR(36) NOT NULL,
			product_id VARCHAR(36),
			sku_id VARCHAR(36),
			seckill_price DECIMAL(10,2) NOT NULL,
			original_price DECIMAL(10,2) NOT NULL,
			stock INT NOT NULL DEFAULT 0,
			sold INT DEFAULT 0,
			limit_per_user INT DEFAULT 1,
			sort_order INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create seckill_products: %v", err)
	} else {
		fmt.Println("✓ seckill_products table ready")
	}

	// 创建秒杀订单表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS seckill_orders (
			id VARCHAR(36) PRIMARY KEY,
			activity_id VARCHAR(36) NOT NULL,
			seckill_product_id VARCHAR(36) NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			order_id VARCHAR(36) NOT NULL,
			quantity INT NOT NULL DEFAULT 1,
			created_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create seckill_orders: %v", err)
	} else {
		fmt.Println("✓ seckill_orders table ready")
	}

	// 创建拼团活动表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS groupon_activities (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			product_id VARCHAR(36),
			sku_id VARCHAR(36),
			groupon_price DECIMAL(10,2) NOT NULL DEFAULT 0,
			original_price DECIMAL(10,2) NOT NULL DEFAULT 0,
			group_size INT NOT NULL DEFAULT 2,
			time_limit INT NOT NULL DEFAULT 24,
			stock INT NOT NULL DEFAULT 0,
			sold INT DEFAULT 0,
			limit_per_user INT DEFAULT 1,
			start_time TIMESTAMP NOT NULL DEFAULT NOW(),
			end_time TIMESTAMP NOT NULL DEFAULT NOW(),
			status VARCHAR(20) DEFAULT 'pending',
			sort_order INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create groupon_activities: %v", err)
	} else {
		fmt.Println("✓ groupon_activities table ready")
	}

	// 创建拼团组表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS groupon_groups (
			id VARCHAR(36) PRIMARY KEY,
			activity_id VARCHAR(36) NOT NULL,
			leader_id VARCHAR(36) NOT NULL,
			current_count INT DEFAULT 1,
			target_count INT NOT NULL DEFAULT 2,
			status VARCHAR(20) DEFAULT 'pending',
			expire_at TIMESTAMP NOT NULL DEFAULT NOW(),
			success_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create groupon_groups: %v", err)
	} else {
		fmt.Println("✓ groupon_groups table ready")
	}

	// 创建拼团成员表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS groupon_members (
			id VARCHAR(36) PRIMARY KEY,
			group_id VARCHAR(36) NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			order_id VARCHAR(36) NOT NULL,
			is_leader BOOLEAN DEFAULT false,
			joined_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create groupon_members: %v", err)
	} else {
		fmt.Println("✓ groupon_members table ready")
	}

	// 创建索引
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_seckill_activities_status ON seckill_activities(status)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_seckill_activities_time ON seckill_activities(start_time, end_time)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_seckill_products_activity_id ON seckill_products(activity_id)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_groupon_activities_status ON groupon_activities(status)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_groupon_activities_time ON groupon_activities(start_time, end_time)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_groupon_groups_activity_id ON groupon_groups(activity_id)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_groupon_groups_status ON groupon_groups(status)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_groupon_members_group_id ON groupon_members(group_id)`)

	fmt.Println("✓ Indexes created")

	// ===== P0 模块迁移 =====

	// 操作日志表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS admin_operation_logs (
			id BIGSERIAL PRIMARY KEY,
			operator_id VARCHAR(100) NOT NULL,
			operator_name VARCHAR(100) NOT NULL DEFAULT '',
			action VARCHAR(50) NOT NULL,
			module VARCHAR(50) NOT NULL,
			target_id VARCHAR(100) DEFAULT '',
			target_type VARCHAR(50) DEFAULT '',
			summary VARCHAR(500) DEFAULT '',
			detail JSONB DEFAULT '{}',
			ip VARCHAR(50) DEFAULT '',
			user_agent TEXT DEFAULT '',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create admin_operation_logs: %v", err)
	} else {
		fmt.Println("✓ admin_operation_logs table ready")
	}
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_op_logs_operator ON admin_operation_logs(operator_id)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_op_logs_module ON admin_operation_logs(module)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_op_logs_action ON admin_operation_logs(action)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_op_logs_created ON admin_operation_logs(created_at DESC)`)

	// 促销活动表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS promotions (
			id VARCHAR(36) NOT NULL PRIMARY KEY,
			name VARCHAR(200) NOT NULL,
			type VARCHAR(30) NOT NULL,
			rules JSONB NOT NULL DEFAULT '[]',
			scope VARCHAR(20) DEFAULT 'all',
			scope_ids TEXT[] DEFAULT '{}',
			status VARCHAR(20) DEFAULT 'draft',
			start_time TIMESTAMP WITH TIME ZONE,
			end_time TIMESTAMP WITH TIME ZONE,
			priority INT DEFAULT 0,
			stackable BOOLEAN DEFAULT false,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create promotions: %v", err)
	} else {
		fmt.Println("✓ promotions table ready")
	}
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_promotions_status ON promotions(status, start_time, end_time)`)

	// 促销参与记录
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS promotion_records (
			id BIGSERIAL PRIMARY KEY,
			promotion_id VARCHAR(36) NOT NULL,
			order_id VARCHAR(36),
			member_id VARCHAR(100),
			discount_amount DECIMAL(10,2) DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create promotion_records: %v", err)
	} else {
		fmt.Println("✓ promotion_records table ready")
	}

	// 附件分类
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS attachment_categories (
			id VARCHAR(36) NOT NULL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			parent_id VARCHAR(36),
			sort INT DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create attachment_categories: %v", err)
	} else {
		fmt.Println("✓ attachment_categories table ready")
	}

	// 附件
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS attachments (
			id VARCHAR(36) NOT NULL PRIMARY KEY,
			category_id VARCHAR(36),
			name VARCHAR(200) NOT NULL,
			url TEXT NOT NULL,
			file_type VARCHAR(20) NOT NULL,
			file_size BIGINT DEFAULT 0,
			mime_type VARCHAR(100) DEFAULT '',
			width INT DEFAULT 0,
			height INT DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create attachments: %v", err)
	} else {
		fmt.Println("✓ attachments table ready")
	}
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_attachments_category ON attachments(category_id)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_attachments_type ON attachments(file_type)`)

	// 新人福利
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS newcomer_benefits (
			id VARCHAR(36) NOT NULL PRIMARY KEY,
			type VARCHAR(30) NOT NULL,
			name VARCHAR(200) NOT NULL,
			config JSONB NOT NULL DEFAULT '{}',
			is_enabled BOOLEAN DEFAULT true,
			valid_days INT DEFAULT 7,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Printf("Failed to create newcomer_benefits: %v", err)
	} else {
		fmt.Println("✓ newcomer_benefits table ready")
	}

	// 新人领取记录
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS newcomer_records (
			id BIGSERIAL PRIMARY KEY,
			member_id VARCHAR(100) NOT NULL,
			benefit_id VARCHAR(36) NOT NULL,
			received_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			used_at TIMESTAMP WITH TIME ZONE
		)
	`)
	if err != nil {
		log.Printf("Failed to create newcomer_records: %v", err)
	} else {
		fmt.Println("✓ newcomer_records table ready")
	}
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_newcomer_records_member ON newcomer_records(member_id)`)

	for _, statement := range productCommissionPolicyMigrationStatements(schema) {
		if _, err := db.Exec(statement); err != nil {
			log.Printf("Failed to apply product_commission_policy migration: %v", err)
			return
		}
	}
	fmt.Println("✓ product_commission_policy table ready")

	for _, statement := range shopDIYConfigMigrationStatements(schema) {
		if _, err := db.Exec(statement); err != nil {
			log.Printf("Failed to apply shop_diy_configs migration: %v", err)
			return
		}
	}
	fmt.Println("✓ shop_diy_configs unique key ready")

	for _, statement := range userCartMigrationStatements(schema) {
		if _, err := db.Exec(statement); err != nil {
			log.Printf("Failed to apply cart_items migration: %v", err)
			return
		}
	}
	fmt.Println("✓ cart_items table ready")

	for _, statement := range productReviewMigrationStatements(schema) {
		if _, err := db.Exec(statement); err != nil {
			log.Printf("Failed to apply product_reviews migration: %v", err)
			return
		}
	}
	fmt.Println("✓ product_reviews table ready")
}

func productCommissionPolicyMigrationStatements(schema string) []string {
	schemaName := quoteIdentifier(schema)
	table := schemaName + ".product_commission_policy"

	return []string{
		fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			product_id VARCHAR(36) NOT NULL,
			enabled BOOLEAN DEFAULT false,
			first_rate DECIMAL(5,2) DEFAULT 0 CHECK (first_rate >= 0 AND first_rate <= 100),
			second_rate DECIMAL(5,2) DEFAULT 0 CHECK (second_rate >= 0 AND second_rate <= 100),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			CONSTRAINT uk_product_commission_product UNIQUE (tenant_id, product_id)
		)
	`, table),
		fmt.Sprintf(`ALTER TABLE %s ALTER COLUMN product_id TYPE VARCHAR(36) USING product_id::text`, table),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS uk_product_commission_product ON %s(tenant_id, product_id)`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_pcp_tenant_id ON %s(tenant_id)`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_pcp_product_id ON %s(product_id)`, table),
		fmt.Sprintf(`COMMENT ON TABLE %s IS '商品独立分佣策略表'`, table),
		fmt.Sprintf(`COMMENT ON COLUMN %s.enabled IS '是否启用独立分佣策略'`, table),
		fmt.Sprintf(`COMMENT ON COLUMN %s.first_rate IS '一级分佣比例(0-100)'`, table),
		fmt.Sprintf(`COMMENT ON COLUMN %s.second_rate IS '二级分佣比例(0-100)'`, table),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA %s TO live_user`, schemaName),
		fmt.Sprintf(`ALTER TABLE %s OWNER TO live_user`, table),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE %s TO live_user`, table),
	}
}

func shopDIYConfigMigrationStatements(schema string) []string {
	schemaName := quoteIdentifier(schema)
	table := schemaName + ".shop_diy_configs"

	return []string{
		fmt.Sprintf(`
		DELETE FROM %s
		WHERE id IN (
			SELECT id
			FROM (
				SELECT
					id,
					ROW_NUMBER() OVER (
						PARTITION BY tenant_id, config_type
						ORDER BY updated_at DESC NULLS LAST, id DESC
					) AS row_num
				FROM %s
			) duplicated
			WHERE duplicated.row_num > 1
		)
	`, table, table),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_shop_diy_configs_tenant_type_unique ON %s(tenant_id, config_type)`, table),
	}
}

func userCartMigrationStatements(schema string) []string {
	schemaName := quoteIdentifier(schema)
	table := schemaName + ".cart_items"

	return []string{
		fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id VARCHAR(36) PRIMARY KEY,
			user_id VARCHAR(36) NOT NULL,
			product_id VARCHAR(36) NOT NULL,
			sku_id VARCHAR(36),
			quantity INT NOT NULL DEFAULT 1,
			selected BOOLEAN DEFAULT true,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_cart_items_user_id ON %s(user_id)`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_cart_items_product_id ON %s(product_id)`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_cart_items_user_product_sku ON %s(user_id, product_id, sku_id)`, table),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA %s TO live_user`, schemaName),
		fmt.Sprintf(`ALTER TABLE %s OWNER TO live_user`, table),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE %s TO live_user`, table),
	}
}

func productReviewMigrationStatements(schema string) []string {
	schemaName := quoteIdentifier(schema)
	table := schemaName + ".product_reviews"

	return []string{
		fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id VARCHAR(36) PRIMARY KEY,
			product_id VARCHAR(36) NOT NULL,
			order_id VARCHAR(36),
			order_item_id VARCHAR(36),
			member_id VARCHAR(36) NOT NULL,
			member_nickname VARCHAR(100),
			member_avatar VARCHAR(500),
			rating INT NOT NULL DEFAULT 5,
			content TEXT,
			images JSONB DEFAULT '[]',
			spec_text VARCHAR(200),
			is_anonymous BOOLEAN DEFAULT false,
			reply_content TEXT,
			reply_at TIMESTAMP,
			status VARCHAR(20) DEFAULT 'approved',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS order_id VARCHAR(36)`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS order_item_id VARCHAR(36)`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS member_nickname VARCHAR(100)`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS member_avatar VARCHAR(500)`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS images JSONB DEFAULT '[]'`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS spec_text VARCHAR(200)`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS is_anonymous BOOLEAN DEFAULT false`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS reply_content TEXT`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS reply_at TIMESTAMP`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS status VARCHAR(20) DEFAULT 'approved'`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS created_at TIMESTAMP DEFAULT NOW()`, table),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT NOW()`, table),
		fmt.Sprintf(`ALTER TABLE %s ALTER COLUMN product_id TYPE VARCHAR(36) USING product_id::text`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_product_id ON %s(product_id)`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_member_id ON %s(member_id)`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_order_id ON %s(order_id)`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_status ON %s(status)`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_created_at ON %s(created_at DESC)`, table),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA %s TO live_user`, schemaName),
		fmt.Sprintf(`ALTER TABLE %s OWNER TO live_user`, table),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE %s TO live_user`, table),
	}
}

func validateTenantSchemaName(schema string) error {
	if schema == "" {
		return fmt.Errorf("schema name cannot be empty")
	}
	if len(schema) > 63 {
		return fmt.Errorf("schema name too long")
	}
	matched, _ := regexp.MatchString(`^tenant_[a-zA-Z0-9_]+$`, schema)
	if !matched {
		return fmt.Errorf("invalid schema pattern")
	}
	return nil
}

func quoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
