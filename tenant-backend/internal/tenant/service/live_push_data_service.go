package service

import (
	"context"
	"fmt"
	"time"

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
// Requirements: 5.1, 9.1 - 推流日志列表展示推流流量、播放流量和同步状态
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
	// 新增流量字段 - Requirements: 5.1, 5.3, 5.4, 9.1, 9.3, 9.4
	PushTrafficBytes    int64  `json:"push_traffic_bytes"`     // 推流流量(字节)
	PlayTrafficBytes    int64  `json:"play_traffic_bytes"`     // 播放流量(字节)
	TrafficSyncStatus   int    `json:"traffic_sync_status"`    // 流量同步状态: 0-待同步 1-同步中 2-已同步 3-同步失败
	TrafficSyncStatusText string `json:"traffic_sync_status_text"` // 流量同步状态文本
	TrafficSyncedAt     *string `json:"traffic_synced_at,omitempty"` // 流量同步时间
}

// PushDataDetail represents detailed push data with protocol breakdown
// Requirements: 5.2, 9.2 - 推流日志详情展示分协议流量
type PushDataDetail struct {
	PushDataItem
	// 分协议流量 - Requirements: 5.2, 9.2
	RtmpTrafficBytes int64   `json:"rtmp_traffic_bytes"` // RTMP协议流量(字节)
	FlvTrafficBytes  int64   `json:"flv_traffic_bytes"`  // FLV协议流量(字节)
	HlsTrafficBytes  int64   `json:"hls_traffic_bytes"`  // HLS协议流量(字节)
	// 协议流量占比
	ProtocolDistribution []ProtocolTraffic `json:"protocol_distribution,omitempty"`
}

// ProtocolTraffic represents traffic for a specific protocol
type ProtocolTraffic struct {
	Protocol   string  `json:"protocol"`
	Bytes      int64   `json:"bytes"`
	Percentage float64 `json:"percentage"`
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
// Requirements: 5.1, 5.3, 5.4, 9.1, 9.3, 9.4 - 展示推流流量、播放流量和同步状态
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
			   p.created_at,
			   COALESCE(p.push_traffic_bytes, 0) as push_traffic_bytes,
			   COALESCE(p.play_traffic_bytes, 0) as play_traffic_bytes,
			   COALESCE(p.traffic_sync_status, 0) as traffic_sync_status,
			   p.traffic_synced_at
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
		var trafficSyncedAt *time.Time
		err := rows.Scan(&item.ID, &item.RoomID, &item.RoomName, &item.GroupID,
			&item.StartTime, &item.EndTime, &item.Duration, &item.PeakViewers,
			&item.TotalViewers, &item.TrafficUsed,
			&item.EstimatedTrafficBytes, &item.ActualTrafficBytes,
			&item.AliyunTrafficBytes, &item.AliyunBandwidthPeak,
			&item.AvgBitrateKbps, &item.Width, &item.Height,
			&item.SyncStatus, &createdAt,
			&item.PushTrafficBytes, &item.PlayTrafficBytes,
			&item.TrafficSyncStatus, &trafficSyncedAt)
		if err != nil {
			s.log.Warn("Failed to scan push data row", "error", err)
			continue
		}
		if t, ok := createdAt.(string); ok {
			item.CreatedAt = t
		}
		// 设置同步状态文本
		item.SyncStatusText = getSyncStatusText(item.SyncStatus)
		// 设置流量同步状态文本
		item.TrafficSyncStatusText = getTrafficSyncStatusText(item.TrafficSyncStatus)
		// 设置流量同步时间
		if trafficSyncedAt != nil {
			syncedAtStr := trafficSyncedAt.Format("2006-01-02 15:04:05")
			item.TrafficSyncedAt = &syncedAtStr
		}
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
			   peak_viewers, total_viewers, traffic_used, created_at,
			   COALESCE(push_traffic_bytes, 0) as push_traffic_bytes,
			   COALESCE(play_traffic_bytes, 0) as play_traffic_bytes,
			   COALESCE(traffic_sync_status, 0) as traffic_sync_status,
			   traffic_synced_at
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
		var trafficSyncedAt *time.Time
		err := rows.Scan(&item.ID, &item.RoomID, &item.GroupID,
			&item.StartTime, &item.EndTime, &item.Duration, &item.PeakViewers,
			&item.TotalViewers, &item.TrafficUsed, &createdAt,
			&item.PushTrafficBytes, &item.PlayTrafficBytes,
			&item.TrafficSyncStatus, &trafficSyncedAt)
		if err != nil {
			continue
		}
		// 设置流量同步状态文本
		item.TrafficSyncStatusText = getTrafficSyncStatusText(item.TrafficSyncStatus)
		// 设置流量同步时间
		if trafficSyncedAt != nil {
			syncedAtStr := trafficSyncedAt.Format("2006-01-02 15:04:05")
			item.TrafficSyncedAt = &syncedAtStr
		}
		list = append(list, &item)
	}

	return list, nil
}

// GetDetail returns detailed push data with protocol breakdown
// Requirements: 5.2, 9.2 - 展示分协议流量（RTMP/HLS/FLV）占比
func (s *LivePushDataService) GetDetail(ctx context.Context, tenantID string, pushLogID int64) (*PushDataDetail, error) {
	if s.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	schemaName := "tenant_" + tenantID

	query := fmt.Sprintf(`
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
			   p.created_at,
			   COALESCE(p.push_traffic_bytes, 0) as push_traffic_bytes,
			   COALESCE(p.play_traffic_bytes, 0) as play_traffic_bytes,
			   COALESCE(p.traffic_sync_status, 0) as traffic_sync_status,
			   p.traffic_synced_at,
			   COALESCE(p.rtmp_traffic_bytes, 0) as rtmp_traffic_bytes,
			   COALESCE(p.flv_traffic_bytes, 0) as flv_traffic_bytes,
			   COALESCE(p.hls_traffic_bytes, 0) as hls_traffic_bytes
		FROM %s.room_live_push_data p
		LEFT JOIN %s.live_rooms r ON p.room_id = r.id
		WHERE p.id = $1
	`, schemaName, schemaName)

	var detail PushDataDetail
	var createdAt interface{}
	var trafficSyncedAt *time.Time

	err := s.db.Pool().QueryRow(ctx, query, pushLogID).Scan(
		&detail.ID, &detail.RoomID, &detail.RoomName, &detail.GroupID,
		&detail.StartTime, &detail.EndTime, &detail.Duration, &detail.PeakViewers,
		&detail.TotalViewers, &detail.TrafficUsed,
		&detail.EstimatedTrafficBytes, &detail.ActualTrafficBytes,
		&detail.AliyunTrafficBytes, &detail.AliyunBandwidthPeak,
		&detail.AvgBitrateKbps, &detail.Width, &detail.Height,
		&detail.SyncStatus, &createdAt,
		&detail.PushTrafficBytes, &detail.PlayTrafficBytes,
		&detail.TrafficSyncStatus, &trafficSyncedAt,
		&detail.RtmpTrafficBytes, &detail.FlvTrafficBytes, &detail.HlsTrafficBytes,
	)
	if err != nil {
		s.log.Error("Failed to get push data detail", "error", err, "pushLogID", pushLogID)
		return nil, fmt.Errorf("push log not found")
	}

	if t, ok := createdAt.(string); ok {
		detail.CreatedAt = t
	}
	// 设置同步状态文本
	detail.SyncStatusText = getSyncStatusText(detail.SyncStatus)
	// 设置流量同步状态文本
	detail.TrafficSyncStatusText = getTrafficSyncStatusText(detail.TrafficSyncStatus)
	// 设置流量同步时间
	if trafficSyncedAt != nil {
		syncedAtStr := trafficSyncedAt.Format("2006-01-02 15:04:05")
		detail.TrafficSyncedAt = &syncedAtStr
	}

	// 计算协议流量分布
	detail.ProtocolDistribution = calculateProtocolDistribution(
		detail.RtmpTrafficBytes,
		detail.FlvTrafficBytes,
		detail.HlsTrafficBytes,
	)

	return &detail, nil
}

// calculateProtocolDistribution calculates the percentage distribution of protocol traffic
func calculateProtocolDistribution(rtmp, flv, hls int64) []ProtocolTraffic {
	total := rtmp + flv + hls
	if total == 0 {
		return []ProtocolTraffic{
			{Protocol: "RTMP", Bytes: 0, Percentage: 0},
			{Protocol: "FLV", Bytes: 0, Percentage: 0},
			{Protocol: "HLS", Bytes: 0, Percentage: 0},
		}
	}

	return []ProtocolTraffic{
		{Protocol: "RTMP", Bytes: rtmp, Percentage: float64(rtmp) / float64(total) * 100},
		{Protocol: "FLV", Bytes: flv, Percentage: float64(flv) / float64(total) * 100},
		{Protocol: "HLS", Bytes: hls, Percentage: float64(hls) / float64(total) * 100},
	}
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

// getTrafficSyncStatusText 获取流量同步状态文本
// Requirements: 5.3, 5.4, 9.3, 9.4 - 显示同步状态标签
func getTrafficSyncStatusText(status int) string {
	switch status {
	case 0:
		return "待同步"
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
