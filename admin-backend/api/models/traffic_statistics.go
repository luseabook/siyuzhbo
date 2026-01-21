package models

import "time"

// TrafficStatistics 流量统计概览
type TrafficStatistics struct {
	TotalSessions     int64 `json:"total_sessions"`      // 总场次
	TotalDuration     int64 `json:"total_duration"`      // 总时长(秒)
	LocalTrafficTotal int64 `json:"local_traffic_total"` // 本地统计流量(字节)
	AliyunTrafficTotal int64 `json:"aliyun_traffic_total"` // 阿里云统计流量(字节)
	PeakBandwidth     int64 `json:"peak_bandwidth"`      // 峰值带宽(bps)
	TotalViewers      int64 `json:"total_viewers"`       // 总观看人次
}

// PushLogTrafficListRequest 推流日志流量列表请求
type PushLogTrafficListRequest struct {
	TenantID   string `query:"tenant_id"`
	RoomName   string `query:"room_name"`
	StartDate  string `query:"start_date"`
	EndDate    string `query:"end_date"`
	SyncStatus *int   `query:"sync_status"`
	Page       int    `query:"page"`
	PageSize   int    `query:"page_size"`
}

// PushLogTrafficItem 推流日志流量项
type PushLogTrafficItem struct {
	ID                  int64      `json:"id"`
	TenantID            string     `json:"tenant_id"`
	TenantName          string     `json:"tenant_name"`
	RoomID              int64      `json:"room_id"`
	RoomName            string     `json:"room_name"`
	GroupID             string     `json:"group_id"`
	StartTime           int64      `json:"start_time"`
	EndTime             int64      `json:"end_time"`
	Duration            int        `json:"duration"`
	PeakViewers         int        `json:"peak_viewers"`
	TotalViewers        int        `json:"total_viewers"`
	LocalTrafficBytes   int64      `json:"local_traffic_bytes"`
	AliyunTrafficBytes  int64      `json:"aliyun_traffic_bytes"`
	AliyunBandwidthPeak int64      `json:"aliyun_bandwidth_peak"`
	TrafficDiff         int64      `json:"traffic_diff"`         // 流量差异
	TrafficDiffPercent  float64    `json:"traffic_diff_percent"` // 差异百分比
	SyncStatus          int        `json:"sync_status"`
	SyncStatusText      string     `json:"sync_status_text"`
	SyncedAt            *time.Time `json:"synced_at"`
	CreatedAt           time.Time  `json:"created_at"`
}

// PushLogTrafficListResponse 推流日志流量列表响应
type PushLogTrafficListResponse struct {
	List       []*PushLogTrafficItem `json:"list"`
	Total      int64                 `json:"total"`
	Statistics *TrafficStatistics    `json:"statistics,omitempty"`
}

// SyncPushLogTrafficRequest 同步推流日志流量请求
type SyncPushLogTrafficRequest struct {
	TenantID  string  `json:"tenant_id" validate:"required"`
	PushLogID int64   `json:"push_log_id"` // 为空则批量同步
	Limit     int     `json:"limit"`       // 批量同步数量限制
}

// SyncPushLogTrafficResponse 同步推流日志流量响应
type SyncPushLogTrafficResponse struct {
	SyncedCount int    `json:"synced_count"`
	Message     string `json:"message"`
}

// TrafficComparisonReport 流量对比报告
type TrafficComparisonReport struct {
	TenantID           string  `json:"tenant_id"`
	TenantName         string  `json:"tenant_name"`
	Period             string  `json:"period"`
	LocalTrafficGB     float64 `json:"local_traffic_gb"`
	AliyunTrafficGB    float64 `json:"aliyun_traffic_gb"`
	DifferenceGB       float64 `json:"difference_gb"`
	DifferencePercent  float64 `json:"difference_percent"`
	SessionCount       int     `json:"session_count"`
	SyncedSessionCount int     `json:"synced_session_count"`
}
