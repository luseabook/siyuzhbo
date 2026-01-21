package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	
	connStr := "postgres://live_user:***REMOVED***@pgm-bp1srt41c0ppoe1k.pg.rds.aliyuncs.com:5432/live_commerce"
	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}
	defer conn.Close(ctx)
	
	fmt.Println("=== 查询 tenant_69947e17bf10cf53de12a6082a1fe610.diy_pages ===")
	
	rows, err := conn.Query(ctx, `
		SELECT id, name, type, is_published, is_home 
		FROM tenant_69947e17bf10cf53de12a6082a1fe610.diy_pages
		ORDER BY is_home DESC, updated_at DESC
	`)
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
	
	fmt.Printf("\n共 %d 条记录\n", count)
}
