package service

import (
	"context"
	"fmt"

	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
)

// LivePushDataService handles live push data operations for admin
type LivePushDataService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewLivePushDataService creates a new LivePushDataService
func NewLivePushDataService(db *database.PostgresPool, log *logger.Logger) *LivePushDataService {
	return &LivePushDataService{
		db:  db,
		log: log,
	}
}

// PushDataItem represents a push data record
type PushDataItem struct {
	ID                    string  `json:"id"`
	TenantID              string  `json:"tenant_id"`
	TenantName            string  `json:"tenant_name"`
	RoomID                string  `json:"room_id"`
	RoomName              string  `json:"room_name"`
	GroupID               string  `json:"group_id"`
	StartTime             int64   `json:"start_time"`
	EndTime               int64   `json:"end_time"`
	Duration              int     `json:"duration"`
	PeakViewers           int     `json:"peak_viewers"`
	TotalViewers          int     `json:"total_viewers"`
	TrafficUsed           int64   `json:"traffic_used"`
	TrafficUsedGB         float64 `json:"traffic_used_gb"`
	EstimatedTrafficBytes int64   `json:"estimated_traffic_bytes"`
	EstimatedTrafficGB    float64 `json:"estimated_traffic_gb"`
	ActualTrafficBytes    int64   `json:"actual_traffic_bytes"`
	ActualTrafficGB       float64 `json:"actual_traffic_gb"`
	AliyunTrafficBytes    int64   `json:"aliyun_traffic_bytes"`
	AliyunBandwidthPeak   int64   `json:"aliyun_bandwidth_peak"`
	AvgBitrateKbps        int     `json:"avg_bitrate_kbps"`
	Width                 int     `json:"width"`
	Height                int     `json:"height"`
	SyncStatus            int     `json:"sync_status"`
	SyncStatusText        string  `json:"sync_status_text"`
	SyncedAt              string  `json:"synced_at,omitempty"`
	SyncError             string  `json:"sync_error,omitempty"`
	CreatedAt             string  `json:"created_at"`
}

// PushDataFilter represents filter options for push data list
type PushDataFilter struct {
	TenantID  string
	RoomName  string
	StartTime int64
	EndTime   int64
	Page      int
	PageSize  int
}

// PushDataStats represents statistics for push data
type PushDataStats struct {
	TotalSessions      int64 `json:"total_sessions"`
	TotalDuration      int64 `json:"total_duration"`
	TotalTraffic       int64 `json:"total_traffic"`
	TotalAliyunTraffic int64 `json:"total_aliyun_traffic"`
	SyncedCount        int64 `json:"synced_count"`
	PendingCount       int64 `json:"pending_count"`
	FailedCount        int64 `json:"failed_count"`
}

// List returns push data list with pagination across all tenants
func (s *LivePushDataService) List(ctx context.Context, filter *PushDataFilter) ([]*PushDataItem, int64, error) {
	// 直接从 admin.push_url_logs 表读取数据
	baseQuery := `
		SELECT p.id, p.tenant_id, COALESCE(t.name, '') as tenant_name, 
			   COALESCE(p.room_id, '') as room_id, COALESCE(p.stream_name, '') as room_name, 
			   COALESCE(p.stream_name, '') as group_id,
			   EXTRACT(EPOCH FROM p.created_at)::bigint as start_time,
			   EXTRACT(EPOCH FROM COALESCE(p.used_at, p.created_at))::bigint as end_time,
			   0 as duration, 0 as peak_viewers, 0 as total_viewers,
			   COALESCE(p.traffic_consumed, 0) as traffic_gb,
			   COALESCE(p.estimated_traffic, 0) as estimated_traffic_gb,
			   COALESCE(p.actual_traffic, 0) as actual_traffic_gb,
			   COALESCE(p.avg_bitrate_kbps, 0) as avg_bitrate_kbps,
			   COALESCE(p.width, 0) as width,
			   COALESCE(p.height, 0) as height,
			   CASE WHEN p.actual_traffic > 0 THEN 2 WHEN p.estimated_traffic > 0 THEN 1 ELSE 0 END as sync_status,
			   to_char(p.created_at, 'YYYY-MM-DD HH24:MI:SS') as created_at
		FROM admin.push_url_logs p
		LEFT JOIN public.tenants t ON p.tenant_id = t.id
		WHERE 1=1
	`

	countQuery := `
		SELECT COUNT(*)
		FROM admin.push_url_logs p
		WHERE 1=1
	`

	args := []interface{}{}
	argIndex := 1

	if filter.TenantID != "" {
		baseQuery += fmt.Sprintf(" AND p.tenant_id = $%d", argIndex)
		countQuery += fmt.Sprintf(" AND p.tenant_id = $%d", argIndex)
		args = append(args, filter.TenantID)
		argIndex++
	}
	if filter.RoomName != "" {
		baseQuery += fmt.Sprintf(" AND (p.stream_name ILIKE $%d OR p.room_id ILIKE $%d)", argIndex, argIndex)
		countQuery += fmt.Sprintf(" AND (p.stream_name ILIKE $%d OR p.room_id ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+filter.RoomName+"%")
		argIndex++
	}
	if filter.StartTime > 0 {
		baseQuery += fmt.Sprintf(" AND p.created_at >= to_timestamp($%d)", argIndex)
		countQuery += fmt.Sprintf(" AND p.created_at >= to_timestamp($%d)", argIndex)
		args = append(args, filter.StartTime)
		argIndex++
	}
	if filter.EndTime > 0 {
		baseQuery += fmt.Sprintf(" AND p.created_at <= to_timestamp($%d)", argIndex)
		countQuery += fmt.Sprintf(" AND p.created_at <= to_timestamp($%d)", argIndex)
		args = append(args, filter.EndTime)
		argIndex++
	}

	var total int64
	err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		s.log.Error("Failed to count push data", "error", err)
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	baseQuery += fmt.Sprintf(" ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, filter.PageSize, offset)

	rows, err := s.db.Pool().Query(ctx, baseQuery, args...)
	if err != nil {
		s.log.Error("Failed to query push data", "error", err)
		return nil, 0, err
	}
	defer rows.Close()

	var list []*PushDataItem
	for rows.Next() {
		var item PushDataItem
		var trafficGB, estimatedGB, actualGB float64
		err := rows.Scan(&item.ID, &item.TenantID, &item.TenantName, &item.RoomID, &item.RoomName, &item.GroupID,
			&item.StartTime, &item.EndTime, &item.Duration, &item.PeakViewers,
			&item.TotalViewers, &trafficGB, &estimatedGB, &actualGB,
			&item.AvgBitrateKbps, &item.Width, &item.Height,
			&item.SyncStatus, &item.CreatedAt)
		if err != nil {
			s.log.Error("Failed to scan push data row", "error", err)
			continue
		}
		item.TrafficUsedGB = trafficGB
		item.TrafficUsed = int64(trafficGB * 1073741824)
		item.EstimatedTrafficGB = estimatedGB
		item.EstimatedTrafficBytes = int64(estimatedGB * 1073741824)
		item.ActualTrafficGB = actualGB
		item.ActualTrafficBytes = int64(actualGB * 1073741824)
		item.AliyunTrafficBytes = item.ActualTrafficBytes
		item.SyncStatusText = getSyncStatusText(item.SyncStatus)
		list = append(list, &item)
	}

	s.log.Info("Push data list query completed", "total", total, "returned", len(list))
	return list, total, nil
}

// GetStats returns statistics for push data
func (svc *LivePushDataService) GetStats(ctx context.Context, tenantID string) (*PushDataStats, error) {
	// 直接从 admin.push_url_logs 表统计数据
	query := `
		SELECT 
			COUNT(*) as total_sessions,
			0::bigint as total_duration,
			(COALESCE(SUM(traffic_consumed), 0) * 1073741824)::bigint as total_traffic,
			(COALESCE(SUM(traffic_consumed), 0) * 1073741824)::bigint as total_aliyun_traffic,
			COUNT(CASE WHEN traffic_consumed > 0 THEN 1 END) as synced_count,
			COUNT(CASE WHEN traffic_consumed = 0 OR traffic_consumed IS NULL THEN 1 END) as pending_count,
			0::bigint as failed_count
		FROM admin.push_url_logs
		WHERE 1=1
	`
	args := []interface{}{}

	if tenantID != "" {
		query += " AND tenant_id = $1"
		args = append(args, tenantID)
	}

	stats := &PushDataStats{}
	err := svc.db.Pool().QueryRow(ctx, query, args...).Scan(
		&stats.TotalSessions, &stats.TotalDuration, &stats.TotalTraffic,
		&stats.TotalAliyunTraffic, &stats.SyncedCount, &stats.PendingCount, &stats.FailedCount)
	if err != nil {
		svc.log.Error("Failed to get push data stats", "error", err)
		return nil, err
	}

	return stats, nil
}

type tenantInfo struct {
	ID     string
	Name   string
	Schema string
}

func (s *LivePushDataService) getTenantSchemas(ctx context.Context, filterTenantID string) ([]tenantInfo, error) {
	query := `SELECT id, name FROM public.tenants WHERE status = 'active'`
	args := []interface{}{}

	if filterTenantID != "" {
		query += " AND id = $1"
		args = append(args, filterTenantID)
	}

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []tenantInfo
	for rows.Next() {
		var t tenantInfo
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			continue
		}
		t.Schema = "tenant_" + t.ID
		tenants = append(tenants, t)
	}

	return tenants, nil
}

func getSyncStatusText(status int) string {
	switch status {
	case 0:
		return "未同步"
	case 1:
		return "同步中"
	case 2:
		return "已同步"
	case 3:
		return "同步失败"
	default:
		return "未知"
	}
}
