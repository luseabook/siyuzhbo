package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// 数据库连接信息
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://postgres:postgres@localhost:5432/live_commerce?sslmode=disable"
		log.Println("警告: 未设置 DATABASE_URL 环境变量，使用本地默认连接")
	}
	
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("无法连接数据库: %v", err)
	}
	defer pool.Close()

	// 查询所有租户 schema
	rows, err := pool.Query(ctx, "SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 'tenant_%'")
	if err != nil {
		log.Fatalf("查询 schema 失败: %v", err)
	}
	defer rows.Close()

	var schemas []string
	for rows.Next() {
		var schema string
		if err := rows.Scan(&schema); err != nil {
			log.Printf("扫描行失败: %v", err)
			continue
		}
		schemas = append(schemas, schema)
	}

	if len(schemas) == 0 {
		log.Println("未找到租户 schema")
		os.Exit(0)
	}

	fmt.Printf("找到 %d 个租户 schema: %v\n", len(schemas), schemas)

	// 为每个 schema 执行迁移
	for _, schema := range schemas {
		fmt.Printf("\n正在迁移 schema: %s\n", schema)
		
		// 创建 diy_pages 表
		_, err := pool.Exec(ctx, fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS %s.diy_pages (
				id VARCHAR(64) PRIMARY KEY,
				name VARCHAR(100) NOT NULL,
				type VARCHAR(20) NOT NULL DEFAULT 'home',
				config JSONB NOT NULL DEFAULT '{}',
				is_published BOOLEAN NOT NULL DEFAULT false,
				is_home BOOLEAN NOT NULL DEFAULT false,
				created_at TIMESTAMP DEFAULT NOW(),
				updated_at TIMESTAMP DEFAULT NOW()
			)
		`, schema))
		if err != nil {
			log.Printf("创建 diy_pages 表失败: %v", err)
		} else {
			fmt.Println("  ✓ diy_pages 表已创建")
		}

		// 创建索引
		pool.Exec(ctx, fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_diy_pages_type ON %s.diy_pages(type)`, schema))
		pool.Exec(ctx, fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_diy_pages_is_home ON %s.diy_pages(is_home)`, schema))
		pool.Exec(ctx, fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_diy_pages_is_published ON %s.diy_pages(is_published)`, schema))
		fmt.Println("  ✓ diy_pages 索引已创建")

		// 创建 shop_diy_configs 表
		_, err = pool.Exec(ctx, fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS %s.shop_diy_configs (
				id SERIAL PRIMARY KEY,
				tenant_id VARCHAR(64) NOT NULL DEFAULT 'default',
				config_type VARCHAR(50) NOT NULL,
				config JSONB NOT NULL DEFAULT '{}',
				created_at TIMESTAMP DEFAULT NOW(),
				updated_at TIMESTAMP DEFAULT NOW(),
				UNIQUE(tenant_id, config_type)
			)
		`, schema))
		if err != nil {
			log.Printf("创建 shop_diy_configs 表失败: %v", err)
		} else {
			fmt.Println("  ✓ shop_diy_configs 表已创建")
		}

		// 创建索引
		pool.Exec(ctx, fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_shop_diy_configs_type ON %s.shop_diy_configs(config_type)`, schema))
		fmt.Println("  ✓ shop_diy_configs 索引已创建")
	}

	fmt.Println("\n迁移完成!")
}
