package service

import (
	"context"
	"time"

	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
)

// SMSStats 短信统计
type SMSStats struct {
	Total     int64   `json:"total"`      // 总短信条数（配额）
	Used      int64   `json:"used"`       // 已使用
	ThisMonth int64   `json:"this_month"` // 本月使用
	Percent   float64 `json:"percent"`    // 使用百分比
}

// OSSStats OSS存储统计
type OSSStats struct {
	Total   float64 `json:"total"`   // 总存储 GB
	Used    float64 `json:"used"`    // 已使用 GB
	Files   int64   `json:"files"`   // 文件数量
	Percent float64 `json:"percent"` // 使用百分比
}

// ResourceStats 资源统计
type ResourceStats struct {
	SMS SMSStats `json:"sms"`
	OSS OSSStats `json:"oss"`
}

// ResourceStatsService 资源统计服务
type ResourceStatsService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewResourceStatsService 创建资源统计服务
func NewResourceStatsService(db *database.PostgresPool, log *logger.Logger) *ResourceStatsService {
	return &ResourceStatsService{
		db:  db,
		log: log,
	}
}

// GetResourceStats 获取资源统计
func (s *ResourceStatsService) GetResourceStats(ctx context.Context) (*ResourceStats, error) {
	smsStats, err := s.getSMSStats(ctx)
	if err != nil {
		s.log.Error("Failed to get SMS stats", "error", err)
		// 返回默认值而不是错误
		smsStats = &SMSStats{}
	}

	ossStats, err := s.getOSSStats(ctx)
	if err != nil {
		s.log.Error("Failed to get OSS stats", "error", err)
		// 返回默认值而不是错误
		ossStats = &OSSStats{}
	}

	return &ResourceStats{
		SMS: *smsStats,
		OSS: *ossStats,
	}, nil
}

// getSMSStats 获取短信统计
func (s *ResourceStatsService) getSMSStats(ctx context.Context) (*SMSStats, error) {
	stats := &SMSStats{}

	// 从系统配置获取短信配额
	quotaQuery := `
		SELECT COALESCE(value::bigint, 0) 
		FROM admin.system_configs 
		WHERE category = 'sms' AND key = 'quota'
	`
	_ = s.db.Pool().QueryRow(ctx, quotaQuery).Scan(&stats.Total)
	if stats.Total == 0 {
		stats.Total = 100000 // 默认10万条
	}

	// 从短信发送记录表统计已使用数量
	usedQuery := `
		SELECT COUNT(*) FROM public.sms_logs WHERE status = 'sent'
	`
	_ = s.db.Pool().QueryRow(ctx, usedQuery).Scan(&stats.Used)

	// 本月使用量
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	thisMonthQuery := `
		SELECT COUNT(*) FROM public.sms_logs 
		WHERE status = 'sent' AND created_at >= $1
	`
	_ = s.db.Pool().QueryRow(ctx, thisMonthQuery, monthStart).Scan(&stats.ThisMonth)

	// 计算百分比
	if stats.Total > 0 {
		stats.Percent = float64(stats.Used) / float64(stats.Total) * 100
	}

	return stats, nil
}

// getOSSStats 获取OSS存储统计
func (s *ResourceStatsService) getOSSStats(ctx context.Context) (*OSSStats, error) {
	stats := &OSSStats{}

	// 从系统配置获取存储配额
	quotaQuery := `
		SELECT COALESCE(value::numeric, 0) 
		FROM admin.system_configs 
		WHERE category = 'oss' AND key = 'quota_gb'
	`
	_ = s.db.Pool().QueryRow(ctx, quotaQuery).Scan(&stats.Total)
	if stats.Total == 0 {
		stats.Total = 500 // 默认500GB
	}

	// 从文件记录表统计已使用存储和文件数
	usedQuery := `
		SELECT 
			COALESCE(SUM(file_size), 0) / 1073741824.0,
			COUNT(*)
		FROM public.file_uploads 
		WHERE status = 'active'
	`
	_ = s.db.Pool().QueryRow(ctx, usedQuery).Scan(&stats.Used, &stats.Files)

	// 计算百分比
	if stats.Total > 0 {
		stats.Percent = stats.Used / stats.Total * 100
	}

	return stats, nil
}
