package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// LiveTrafficService handles live traffic operations
type LiveTrafficService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewLiveTrafficService creates a new LiveTrafficService
func NewLiveTrafficService(db *database.PostgresPool, log *logger.Logger) *LiveTrafficService {
	return &LiveTrafficService{
		db:  db,
		log: log,
	}
}

// TrafficLogItem represents a traffic log record
type TrafficLogItem struct {
	ID        int64  `json:"id"`
	Type      string `json:"type"`
	Traffic   int64  `json:"traffic"`
	Before    int64  `json:"before"`
	After     int64  `json:"after"`
	Memo      string `json:"memo"`
	CreatedAt string `json:"created_at"`
}

// TrafficInfo represents traffic overview
type TrafficInfo struct {
	Total      int64   `json:"total"`
	Used       int64   `json:"used"`
	Remaining  int64   `json:"remaining"`
	Percentage float64 `json:"percentage"`
}

// TrafficFilter represents filter options for traffic list
type TrafficFilter struct {
	Type      string
	StartTime time.Time
	EndTime   time.Time
	Page      int
	PageSize  int
}

// List returns traffic log list with pagination
func (s *LiveTrafficService) List(ctx context.Context, tenantID string, filter *TrafficFilter) ([]*TrafficLogItem, int64, int64, error) {
	if s.db == nil {
		return []*TrafficLogItem{}, 0, 0, nil
	}

	baseQuery := fmt.Sprintf(`
		SELECT id, type, traffic, before_traffic, after_traffic, COALESCE(memo, ''), created_at
		FROM %s.site_traffic_log
		WHERE 1=1
	`, tenantID)

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.site_traffic_log WHERE 1=1`, tenantID)
	totalUsedQuery := fmt.Sprintf(`SELECT COALESCE(ABS(SUM(traffic)), 0) FROM %s.site_traffic_log WHERE traffic < 0`, tenantID)

	args := []interface{}{}
	argIndex := 1

	if filter.Type != "" {
		baseQuery += fmt.Sprintf(" AND type = $%d", argIndex)
		countQuery += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, filter.Type)
		argIndex++
	}
	if !filter.StartTime.IsZero() {
		baseQuery += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		countQuery += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, filter.StartTime)
		argIndex++
	}
	if !filter.EndTime.IsZero() {
		baseQuery += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		countQuery += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, filter.EndTime)
		argIndex++
	}

	var total int64
	err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		s.log.Error("Failed to count traffic logs", "error", err)
		return []*TrafficLogItem{}, 0, 0, nil
	}

	var totalUsed int64
	err = s.db.Pool().QueryRow(ctx, totalUsedQuery).Scan(&totalUsed)
	if err != nil {
		totalUsed = 0
	}

	offset := (filter.Page - 1) * filter.PageSize
	baseQuery += fmt.Sprintf(" ORDER BY id DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, filter.PageSize, offset)

	rows, err := s.db.Pool().Query(ctx, baseQuery, args...)
	if err != nil {
		s.log.Error("Failed to query traffic logs", "error", err)
		return []*TrafficLogItem{}, 0, 0, nil
	}
	defer rows.Close()

	var list []*TrafficLogItem
	for rows.Next() {
		var item TrafficLogItem
		var createdAt time.Time
		err := rows.Scan(&item.ID, &item.Type, &item.Traffic, &item.Before, &item.After, &item.Memo, &createdAt)
		if err != nil {
			continue
		}
		item.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
		list = append(list, &item)
	}

	return list, total, totalUsed, nil
}

// GetTrafficInfo returns traffic overview
func (s *LiveTrafficService) GetTrafficInfo(ctx context.Context, tenantID string) (*TrafficInfo, error) {
	if s.db == nil {
		return &TrafficInfo{}, nil
	}

	// 从 admin.traffic_allocations 表读取租户流量配置
	query := `
		SELECT COALESCE(SUM(amount), 0) as total_quota, COALESCE(SUM(used), 0) as used_traffic
		FROM admin.traffic_allocations
		WHERE tenant_id = $1
	`

	var trafficQuota, usedTraffic float64
	err := s.db.Pool().QueryRow(ctx, query, tenantID).Scan(&trafficQuota, &usedTraffic)
	if err != nil {
		s.log.Error("Failed to get traffic info", "error", err, "tenant_id", tenantID)
		return &TrafficInfo{}, nil
	}

	// 转换为字节 (GB -> bytes)
	totalBytes := int64(trafficQuota * 1024 * 1024 * 1024)
	usedBytes := int64(usedTraffic * 1024 * 1024 * 1024)
	remainingBytes := totalBytes - usedBytes
	if remainingBytes < 0 {
		remainingBytes = 0
	}

	var percentage float64
	if totalBytes > 0 {
		percentage = float64(remainingBytes) / float64(totalBytes) * 100
	}

	return &TrafficInfo{
		Total:      totalBytes,
		Used:       usedBytes,
		Remaining:  remainingBytes,
		Percentage: percentage,
	}, nil
}
