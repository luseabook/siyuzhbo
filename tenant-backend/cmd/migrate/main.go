package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"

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
	// 设置 search_path
	_, err := db.Exec(fmt.Sprintf("SET search_path TO %s", schema))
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
}
