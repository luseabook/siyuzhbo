package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}
	schema := os.Getenv("TENANT_SCHEMA")
	if schema == "" {
		log.Fatal("TENANT_SCHEMA environment variable is required")
	}

	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}
	defer conn.Close(ctx)

	tableName := pgx.Identifier{schema, "diy_pages"}.Sanitize()
	fmt.Printf("=== 查询 %s ===\n", tableName)

	rows, err := conn.Query(ctx, fmt.Sprintf(`
		SELECT id, name, type, is_published, is_home 
		FROM %s
		ORDER BY is_home DESC, updated_at DESC
	`, tableName))
	if err != nil {
		log.Fatal("查询失败:", err)
	}
	defer rows.Close()

	fmt.Printf("%-40s %-20s %-10s %-12s %-10s\n", "ID", "Name", "Type", "IsPublished", "IsHome")
	fmt.Println("--------------------------------------------------------------------------------------------------------")

	count := 0
	for rows.Next() {
		var id, name, pageType string
		var isPublished, isHome bool
		if err := rows.Scan(&id, &name, &pageType, &isPublished, &isHome); err != nil {
			log.Println("扫描行失败:", err)
			continue
		}
		fmt.Printf("%-40s %-20s %-10s %-12v %-10v\n", id, name, pageType, isPublished, isHome)
		count++
	}
	if err := rows.Err(); err != nil {
		log.Fatal("读取结果失败:", err)
	}

	fmt.Printf("\n共 %d 条记录\n", count)
}
