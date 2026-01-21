package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// LivePushDataService handles live push data operations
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
	ID                    int64   `json:"id"`
	RoomID                string  `json:"room_id"`
	RoomName              string  `json:"room_name"`
	GroupID               string  `json:"group_id"`
	StartTime             int64   `json:"start_time"`
	EndTime               int64   `json:"end_time"`
	Duration              int     `json:"duration"`
	PeakViewers           int     `json:"peak_viewers"`
	TotalViewers          int     `json:"total_viewers"`
	TrafficUsed           int64   `json:"traffic_used"`
	EstimatedTrafficBytes int64   `json:"estimated_traffic_bytes"`
	ActualTrafficBytes    int64   `json:"actual_traffic_bytes"`
	AliyunTrafficBytes    int64   `json:"aliyun_traffic_bytes"`
	AliyunBandwidthPeak   int64   `json:"aliyun_bandwidth_peak"`
	AvgBitrateKbps        int     `json:"avg_bitrate_kbps"`
	Width                 int     `json:"width"`
	Height                int     `json:"height"`
	SyncStatus            int     `json:"sync_status"`
	SyncStatusText        string  `json:"sync_status_text"`
	CreatedAt             string  `json:"created_at"`
}

// PushDataFilter represents filter options for push data list
type PushDataFilter struct {
	RoomName  string
	StartTime int64
	EndTime   int64
	Page      int
	PageSize  int
}

// List returns push data list with pagination
func (s *LivePushDataService) List(ctx context.Context, tenantID string, filter *PushDataFilter) ([]*PushDataItem, int64, error) {
	if s.db == nil {
		return []*PushDataItem{}, 0, nil
	}

	schemaName := "tenant_" + tenantID

	baseQuery := fmt.Sprintf(`
		SELECT p.id, p.room_id, COALESCE(r.name, '') as room_name, p.group_id,
			   p.start_time, p.end_time, p.duration, p.peak_viewers,
			   p.total_viewers, p.traffic_used,
			   COALESCE(p.estimated_traffic_bytes, 0) as estimated_traffic_bytes,
			   COALESCE(p.actual_traffic_bytes, 0) as actual_traffic_bytes,
			   COALESCE(p.aliyun_traffic_bytes, 0) as aliyun_traffic_bytes,
			   COALESCE(p.aliyun_bandwidth_peak, 0) as aliyun_bandwidth_peak,
			   COALESCE(p.avg_bitrate_kbps, 0) as avg_bitrate_kbps,
			   COALESCE(p.width, 0) as width,
			   COALESCE(p.height, 0) as height,
			   COALESCE(p.sync_status, 0) as sync_status,
			   p.created_at
		FROM %s.room_live_push_data p
		LEFT JOIN %s.live_rooms r ON p.room_id = r.id
		WHERE 1=1
	`, schemaName, schemaName)

	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_live_push_data p
		LEFT JOIN %s.live_rooms r ON p.room_id = r.id
		WHERE 1=1
	`, schemaName, schemaName)

	args := []interface{}{}
	argIndex := 1

	if filter.RoomName != "" {
		baseQuery += fmt.Sprintf(" AND r.name ILIKE $%d", argIndex)
		countQuery += fmt.Sprintf(" AND r.name ILIKE $%d", argIndex)
		args = append(args, "%"+filter.RoomName+"%")
		argIndex++
	}
	if filter.StartTime > 0 {
		baseQuery += fmt.Sprintf(" AND p.start_time >= $%d", argIndex)
		countQuery += fmt.Sprintf(" AND p.start_time >= $%d", argIndex)
		args = append(args, filter.StartTime)
		argIndex++
	}
	if filter.EndTime > 0 {
		baseQuery += fmt.Sprintf(" AND p.start_time <= $%d", argIndex)
		countQuery += fmt.Sprintf(" AND p.start_time <= $%d", argIndex)
		args = append(args, filter.EndTime)
		argIndex++
	}

	var total int64
	err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		s.log.Error("Failed to count push data", "error", err)
		return []*PushDataItem{}, 0, nil
	}

	offset := (filter.Page - 1) * filter.PageSize
	baseQuery += fmt.Sprintf(" ORDER BY p.id DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, filter.PageSize, offset)

	rows, err := s.db.Pool().Query(ctx, baseQuery, args...)
	if err != nil {
		s.log.Error("Failed to query push data", "error", err)
		return []*PushDataItem{}, 0, nil
	}
	defer rows.Close()

	var list []*PushDataItem
	for rows.Next() {
		var item PushDataItem
		var createdAt interface{}
		err := rows.Scan(&item.ID, &item.RoomID, &item.RoomName, &item.GroupID,
			&item.StartTime, &item.EndTime, &item.Duration, &item.PeakViewers,
			&item.TotalViewers, &item.TrafficUsed,
			&item.EstimatedTrafficBytes, &item.ActualTrafficBytes,
			&item.AliyunTrafficBytes, &item.AliyunBandwidthPeak,
			&item.AvgBitrateKbps, &item.Width, &item.Height,
			&item.SyncStatus, &createdAt)
		if err != nil {
			s.log.Warn("Failed to scan push data row", "error", err)
			continue
		}
		if t, ok := createdAt.(string); ok {
			item.CreatedAt = t
		}
		// 设置同步状态文本
		item.SyncStatusText = getSyncStatusText(item.SyncStatus)
		list = append(list, &item)
	}

	return list, total, nil
}

// GetByRoomID returns push data for a specific room
func (s *LivePushDataService) GetByRoomID(ctx context.Context, tenantID string, roomID string) ([]*PushDataItem, error) {
	if s.db == nil {
		return []*PushDataItem{}, nil
	}

	schemaName := "tenant_" + tenantID

	query := fmt.Sprintf(`
		SELECT id, room_id, group_id, start_time, end_time, duration,
			   peak_viewers, total_viewers, traffic_used, created_at
		FROM %s.room_live_push_data
		WHERE room_id = $1
		ORDER BY id DESC
	`, schemaName)

	rows, err := s.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		return []*PushDataItem{}, nil
	}
	defer rows.Close()

	var list []*PushDataItem
	for rows.Next() {
		var item PushDataItem
		var createdAt interface{}
		err := rows.Scan(&item.ID, &item.RoomID, &item.GroupID,
			&item.StartTime, &item.EndTime, &item.Duration, &item.PeakViewers,
			&item.TotalViewers, &item.TrafficUsed, &createdAt)
		if err != nil {
			continue
		}
		list = append(list, &item)
	}

	return list, nil
}

// getSyncStatusText 获取同步状态文本
func getSyncStatusText(status int) string {
	switch status {
	case 0:
		return "未计算"
	case 1:
		return "已预估"
	case 2:
		return "已同步"
	case 3:
		return "同步失败"
	default:
		return "未知"
	}
}
