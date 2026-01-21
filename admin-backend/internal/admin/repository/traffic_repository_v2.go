package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-admin/pkg/database"

	"github.com/jackc/pgx/v5"
)

// Traffic sync status constants
const (
	TrafficSyncStatusPending   = 0 // 待同步
	TrafficSyncStatusSyncing   = 1 // 同步中
	TrafficSyncStatusSynced    = 2 // 已同步
	TrafficSyncStatusFailed    = 3 // 同步失败
)

var (
	ErrPushLogNotFound       = errors.New("push log not found")
	ErrDailySummaryNotFound  = errors.New("daily summary not found")
	ErrInvalidTimeRange      = errors.New("invalid time range")
	ErrTimeRangeExceeds90Days = errors.New("time range exceeds 90 days limit")
)

// PushLogTrafficData represents traffic data for a push log
type PushLogTrafficData struct {
	PushTrafficBytes int64      `json:"push_traffic_bytes"`
	PlayTrafficBytes int64      `json:"play_traffic_bytes"`
	RtmpTrafficBytes int64      `json:"rtmp_traffic_bytes"`
	FlvTrafficBytes  int64      `json:"flv_traffic_bytes"`
	HlsTrafficBytes  int64      `json:"hls_traffic_bytes"`
	SyncStatus       int        `json:"sync_status"`
	SyncedAt         *time.Time `json:"synced_at,omitempty"`
	SyncError        string     `json:"sync_error,omitempty"`
}

// PushLogRecord represents a push log record for sync
type PushLogRecord struct {
	ID        int64     `json:"id"`
	TenantID  string    `json:"tenant_id"`
	RoomID    int64     `json:"room_id"`
	GroupID   string    `json:"group_id"`
	AppName   string    `json:"app_name"`
	StreamName string   `json:"stream_name"`
	StartTime int64     `json:"start_time"`
	EndTime   int64     `json:"end_time"`
	Schema    string    `json:"schema"`
}

// DailyTrafficSummary represents daily traffic summary
type DailyTrafficSummary struct {
	ID                   int64      `json:"id"`
	Date                 time.Time  `json:"date"`
	TenantID             *string    `json:"tenant_id,omitempty"`
	PushTrafficBytes     int64      `json:"push_traffic_bytes"`
	PlayTrafficBytes     int64      `json:"play_traffic_bytes"`
	TotalTrafficBytes    int64      `json:"total_traffic_bytes"`
	RtmpTrafficBytes     int64      `json:"rtmp_traffic_bytes"`
	FlvTrafficBytes      int64      `json:"flv_traffic_bytes"`
	HlsTrafficBytes      int64      `json:"hls_traffic_bytes"`
	CNTrafficBytes       int64      `json:"cn_traffic_bytes"`
	OverseasTrafficBytes int64      `json:"overseas_traffic_bytes"`
	StreamCount          int        `json:"stream_count"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// TrafficDashboard represents traffic dashboard data
type TrafficDashboard struct {
	TodayPushTraffic      int64   `json:"today_push_traffic"`
	TodayPlayTraffic      int64   `json:"today_play_traffic"`
	TodayTotalTraffic     int64   `json:"today_total_traffic"`
	MonthTotalTraffic     int64   `json:"month_total_traffic"`
	YesterdayTotal        int64   `json:"yesterday_total"`
	DayOverDayChange      float64 `json:"day_over_day_change"`
	MonthOverMonthChange  float64 `json:"month_over_month_change"`
}

// TrafficTrendPoint represents a traffic trend data point
type TrafficTrendPoint struct {
	TimeStamp         time.Time `json:"time_stamp"`
	PushTrafficBytes  int64     `json:"push_traffic_bytes"`
	PlayTrafficBytes  int64     `json:"play_traffic_bytes"`
	TotalTrafficBytes int64     `json:"total_traffic_bytes"`
}

// TenantTrafficRank represents tenant traffic ranking
type TenantTrafficRank struct {
	TenantID          string  `json:"tenant_id"`
	TenantName        string  `json:"tenant_name"`
	TotalTrafficBytes int64   `json:"total_traffic_bytes"`
	Percentage        float64 `json:"percentage"`
}

// TrafficDistribution represents traffic distribution data
type TrafficDistribution struct {
	Name       string  `json:"name"`
	Value      int64   `json:"value"`
	Percentage float64 `json:"percentage"`
}

// TrafficRepositoryV2 handles traffic database operations V2
type TrafficRepositoryV2 struct {
	db *database.PostgresPool
}

// NewTrafficRepositoryV2 creates a new TrafficRepositoryV2
func NewTrafficRepositoryV2(db *database.PostgresPool) *TrafficRepositoryV2 {
	return &TrafficRepositoryV2{db: db}
}


// UpdatePushLogTraffic updates traffic data for a push log
// Requirements: 1.3 - Store traffic data and associate with tenant and live room
func (r *TrafficRepositoryV2) UpdatePushLogTraffic(ctx context.Context, tenantID string, pushLogID int64, data *PushLogTrafficData) error {
	schemaName := database.GetSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		UPDATE %s.room_live_push_data
		SET push_traffic_bytes = $1,
			play_traffic_bytes = $2,
			rtmp_traffic_bytes = $3,
			flv_traffic_bytes = $4,
			hls_traffic_bytes = $5,
			traffic_sync_status = $6,
			traffic_synced_at = $7,
			traffic_sync_error = $8
		WHERE id = $9
	`, schemaName)

	result, err := r.db.Pool().Exec(ctx, query,
		data.PushTrafficBytes,
		data.PlayTrafficBytes,
		data.RtmpTrafficBytes,
		data.FlvTrafficBytes,
		data.HlsTrafficBytes,
		data.SyncStatus,
		data.SyncedAt,
		data.SyncError,
		pushLogID,
	)
	if err != nil {
		return fmt.Errorf("failed to update push log traffic: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrPushLogNotFound
	}
	return nil
}

// GetPendingSyncPushLogs gets push logs that need traffic sync
// Requirements: 1.3 - Get pending sync records for batch processing
func (r *TrafficRepositoryV2) GetPendingSyncPushLogs(ctx context.Context, limit int) ([]*PushLogRecord, error) {
	// Get all tenant schemas
	schemasQuery := `
		SELECT schema_name FROM information_schema.schemata 
		WHERE schema_name LIKE 'tenant_%'
	`
	rows, err := r.db.Pool().Query(ctx, schemasQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant schemas: %w", err)
	}
	defer rows.Close()

	var schemas []string
	for rows.Next() {
		var schema string
		if err := rows.Scan(&schema); err != nil {
			return nil, fmt.Errorf("failed to scan schema: %w", err)
		}
		schemas = append(schemas, schema)
	}

	var allRecords []*PushLogRecord
	remaining := limit

	for _, schema := range schemas {
		if remaining <= 0 {
			break
		}

		// Extract tenant ID from schema name (tenant_xxx -> xxx with underscores replaced by hyphens)
		tenantID := strings.TrimPrefix(schema, "tenant_")
		tenantID = strings.ReplaceAll(tenantID, "_", "-")

		query := fmt.Sprintf(`
			SELECT id, room_id, group_id, 
				   COALESCE(app_name, 'live') as app_name,
				   COALESCE(stream_name, group_id) as stream_name,
				   start_time, end_time
			FROM %s.room_live_push_data
			WHERE traffic_sync_status = $1
			  AND end_time > 0
			  AND end_time < $2
			ORDER BY end_time ASC
			LIMIT $3
		`, schema)

		// Only sync records that ended at least 15 minutes ago
		syncThreshold := time.Now().Add(-15 * time.Minute).Unix()

		recordRows, err := r.db.Pool().Query(ctx, query, TrafficSyncStatusPending, syncThreshold, remaining)
		if err != nil {
			// Skip schemas that don't have the required columns
			continue
		}

		for recordRows.Next() {
			record := &PushLogRecord{
				TenantID: tenantID,
				Schema:   schema,
			}
			var appName, streamName sql.NullString
			err := recordRows.Scan(
				&record.ID,
				&record.RoomID,
				&record.GroupID,
				&appName,
				&streamName,
				&record.StartTime,
				&record.EndTime,
			)
			if err != nil {
				recordRows.Close()
				return nil, fmt.Errorf("failed to scan push log record: %w", err)
			}
			if appName.Valid {
				record.AppName = appName.String
			} else {
				record.AppName = "live"
			}
			if streamName.Valid {
				record.StreamName = streamName.String
			} else {
				record.StreamName = record.GroupID
			}
			allRecords = append(allRecords, record)
			remaining--
		}
		recordRows.Close()
	}

	return allRecords, nil
}


// SaveDailyTrafficSummary saves or updates daily traffic summary
// Requirements: 1.3 - Store aggregated traffic data
func (r *TrafficRepositoryV2) SaveDailyTrafficSummary(ctx context.Context, summary *DailyTrafficSummary) error {
	query := `
		INSERT INTO admin.traffic_daily_summary (
			date, tenant_id, push_traffic_bytes, play_traffic_bytes, total_traffic_bytes,
			rtmp_traffic_bytes, flv_traffic_bytes, hls_traffic_bytes,
			cn_traffic_bytes, overseas_traffic_bytes, stream_count,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (date, tenant_id) DO UPDATE SET
			push_traffic_bytes = EXCLUDED.push_traffic_bytes,
			play_traffic_bytes = EXCLUDED.play_traffic_bytes,
			total_traffic_bytes = EXCLUDED.total_traffic_bytes,
			rtmp_traffic_bytes = EXCLUDED.rtmp_traffic_bytes,
			flv_traffic_bytes = EXCLUDED.flv_traffic_bytes,
			hls_traffic_bytes = EXCLUDED.hls_traffic_bytes,
			cn_traffic_bytes = EXCLUDED.cn_traffic_bytes,
			overseas_traffic_bytes = EXCLUDED.overseas_traffic_bytes,
			stream_count = EXCLUDED.stream_count,
			updated_at = EXCLUDED.updated_at
	`

	now := time.Now()
	_, err := r.db.Pool().Exec(ctx, query,
		summary.Date,
		summary.TenantID,
		summary.PushTrafficBytes,
		summary.PlayTrafficBytes,
		summary.TotalTrafficBytes,
		summary.RtmpTrafficBytes,
		summary.FlvTrafficBytes,
		summary.HlsTrafficBytes,
		summary.CNTrafficBytes,
		summary.OverseasTrafficBytes,
		summary.StreamCount,
		now,
		now,
	)
	if err != nil {
		return fmt.Errorf("failed to save daily traffic summary: %w", err)
	}
	return nil
}

// GetTrafficDashboard gets traffic dashboard data
// Requirements: 7.1 - Display traffic overview cards
func (r *TrafficRepositoryV2) GetTrafficDashboard(ctx context.Context) (*TrafficDashboard, error) {
	dashboard := &TrafficDashboard{}
	today := time.Now().Truncate(24 * time.Hour)
	yesterday := today.AddDate(0, 0, -1)
	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
	lastMonthStart := monthStart.AddDate(0, -1, 0)
	lastMonthEnd := monthStart.AddDate(0, 0, -1)

	// Get today's traffic
	todayQuery := `
		SELECT COALESCE(SUM(push_traffic_bytes), 0),
			   COALESCE(SUM(play_traffic_bytes), 0),
			   COALESCE(SUM(total_traffic_bytes), 0)
		FROM admin.traffic_daily_summary
		WHERE date = $1 AND tenant_id IS NULL
	`
	err := r.db.Pool().QueryRow(ctx, todayQuery, today).Scan(
		&dashboard.TodayPushTraffic,
		&dashboard.TodayPlayTraffic,
		&dashboard.TodayTotalTraffic,
	)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to get today's traffic: %w", err)
	}

	// Get yesterday's traffic
	yesterdayQuery := `
		SELECT COALESCE(SUM(total_traffic_bytes), 0)
		FROM admin.traffic_daily_summary
		WHERE date = $1 AND tenant_id IS NULL
	`
	err = r.db.Pool().QueryRow(ctx, yesterdayQuery, yesterday).Scan(&dashboard.YesterdayTotal)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to get yesterday's traffic: %w", err)
	}

	// Get this month's traffic
	monthQuery := `
		SELECT COALESCE(SUM(total_traffic_bytes), 0)
		FROM admin.traffic_daily_summary
		WHERE date >= $1 AND date <= $2 AND tenant_id IS NULL
	`
	err = r.db.Pool().QueryRow(ctx, monthQuery, monthStart, today).Scan(&dashboard.MonthTotalTraffic)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to get month's traffic: %w", err)
	}

	// Calculate day-over-day change
	if dashboard.YesterdayTotal > 0 {
		dashboard.DayOverDayChange = float64(dashboard.TodayTotalTraffic-dashboard.YesterdayTotal) / float64(dashboard.YesterdayTotal) * 100
	}

	// Get last month's traffic for month-over-month comparison
	var lastMonthTotal int64
	err = r.db.Pool().QueryRow(ctx, monthQuery, lastMonthStart, lastMonthEnd).Scan(&lastMonthTotal)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to get last month's traffic: %w", err)
	}

	// Calculate month-over-month change
	if lastMonthTotal > 0 {
		dashboard.MonthOverMonthChange = float64(dashboard.MonthTotalTraffic-lastMonthTotal) / float64(lastMonthTotal) * 100
	}

	return dashboard, nil
}


// GetTrafficTrend gets traffic trend data
// Requirements: 7.2 - Display traffic trend with switchable granularity
func (r *TrafficRepositoryV2) GetTrafficTrend(ctx context.Context, startTime, endTime time.Time, granularity string) ([]*TrafficTrendPoint, error) {
	// Validate time range (max 90 days)
	if endTime.Sub(startTime) > 90*24*time.Hour {
		return nil, ErrTimeRangeExceeds90Days
	}

	if startTime.After(endTime) {
		return nil, ErrInvalidTimeRange
	}

	var query string
	var dateFormat string

	switch granularity {
	case "hour":
		// For hourly data, we need to aggregate from push logs directly
		// This is a simplified version - in production, you might want hourly summary tables
		dateFormat = "YYYY-MM-DD HH24:00:00"
		query = `
			SELECT date_trunc('hour', date) as time_stamp,
				   COALESCE(SUM(push_traffic_bytes), 0) as push_traffic,
				   COALESCE(SUM(play_traffic_bytes), 0) as play_traffic,
				   COALESCE(SUM(total_traffic_bytes), 0) as total_traffic
			FROM admin.traffic_daily_summary
			WHERE date >= $1 AND date <= $2 AND tenant_id IS NULL
			GROUP BY date_trunc('hour', date)
			ORDER BY time_stamp ASC
		`
	case "week":
		dateFormat = "IYYY-IW"
		query = `
			SELECT date_trunc('week', date) as time_stamp,
				   COALESCE(SUM(push_traffic_bytes), 0) as push_traffic,
				   COALESCE(SUM(play_traffic_bytes), 0) as play_traffic,
				   COALESCE(SUM(total_traffic_bytes), 0) as total_traffic
			FROM admin.traffic_daily_summary
			WHERE date >= $1 AND date <= $2 AND tenant_id IS NULL
			GROUP BY date_trunc('week', date)
			ORDER BY time_stamp ASC
		`
	case "month":
		dateFormat = "YYYY-MM"
		query = `
			SELECT date_trunc('month', date) as time_stamp,
				   COALESCE(SUM(push_traffic_bytes), 0) as push_traffic,
				   COALESCE(SUM(play_traffic_bytes), 0) as play_traffic,
				   COALESCE(SUM(total_traffic_bytes), 0) as total_traffic
			FROM admin.traffic_daily_summary
			WHERE date >= $1 AND date <= $2 AND tenant_id IS NULL
			GROUP BY date_trunc('month', date)
			ORDER BY time_stamp ASC
		`
	default: // day
		dateFormat = "YYYY-MM-DD"
		query = `
			SELECT date as time_stamp,
				   COALESCE(push_traffic_bytes, 0) as push_traffic,
				   COALESCE(play_traffic_bytes, 0) as play_traffic,
				   COALESCE(total_traffic_bytes, 0) as total_traffic
			FROM admin.traffic_daily_summary
			WHERE date >= $1 AND date <= $2 AND tenant_id IS NULL
			ORDER BY date ASC
		`
	}

	_ = dateFormat // Used for documentation purposes

	rows, err := r.db.Pool().Query(ctx, query, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get traffic trend: %w", err)
	}
	defer rows.Close()

	var points []*TrafficTrendPoint
	for rows.Next() {
		point := &TrafficTrendPoint{}
		err := rows.Scan(
			&point.TimeStamp,
			&point.PushTrafficBytes,
			&point.PlayTrafficBytes,
			&point.TotalTrafficBytes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan traffic trend point: %w", err)
		}
		points = append(points, point)
	}

	return points, nil
}

// GetTenantTrafficRanking gets tenant traffic ranking
// Requirements: 7.4 - Display top 10 tenants by traffic consumption
func (r *TrafficRepositoryV2) GetTenantTrafficRanking(ctx context.Context, limit int) ([]*TenantTrafficRank, error) {
	if limit <= 0 {
		limit = 10
	}

	// Get current month's traffic by tenant
	monthStart := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.Now().Location())
	
	query := `
		SELECT s.tenant_id, 
			   COALESCE(t.name, s.tenant_id) as tenant_name,
			   COALESCE(SUM(s.total_traffic_bytes), 0) as total_traffic
		FROM admin.traffic_daily_summary s
		LEFT JOIN public.tenants t ON s.tenant_id = t.id
		WHERE s.date >= $1 AND s.tenant_id IS NOT NULL
		GROUP BY s.tenant_id, t.name
		ORDER BY total_traffic DESC
		LIMIT $2
	`

	rows, err := r.db.Pool().Query(ctx, query, monthStart, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant traffic ranking: %w", err)
	}
	defer rows.Close()

	var rankings []*TenantTrafficRank
	var totalTraffic int64

	for rows.Next() {
		rank := &TenantTrafficRank{}
		err := rows.Scan(&rank.TenantID, &rank.TenantName, &rank.TotalTrafficBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tenant traffic rank: %w", err)
		}
		rankings = append(rankings, rank)
		totalTraffic += rank.TotalTrafficBytes
	}

	// Calculate percentages
	for _, rank := range rankings {
		if totalTraffic > 0 {
			rank.Percentage = float64(rank.TotalTrafficBytes) / float64(totalTraffic) * 100
		}
	}

	return rankings, nil
}


// GetTrafficDistributionByRegion gets traffic distribution by region
// Requirements: 7.3 - Display traffic distribution by region
func (r *TrafficRepositoryV2) GetTrafficDistributionByRegion(ctx context.Context, startTime, endTime time.Time) ([]*TrafficDistribution, error) {
	query := `
		SELECT COALESCE(SUM(cn_traffic_bytes), 0) as cn_traffic,
			   COALESCE(SUM(overseas_traffic_bytes), 0) as overseas_traffic
		FROM admin.traffic_daily_summary
		WHERE date >= $1 AND date <= $2 AND tenant_id IS NULL
	`

	var cnTraffic, overseasTraffic int64
	err := r.db.Pool().QueryRow(ctx, query, startTime, endTime).Scan(&cnTraffic, &overseasTraffic)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to get traffic distribution by region: %w", err)
	}

	total := cnTraffic + overseasTraffic
	distributions := []*TrafficDistribution{
		{
			Name:  "CN",
			Value: cnTraffic,
		},
		{
			Name:  "OverSeas",
			Value: overseasTraffic,
		},
	}

	// Calculate percentages
	for _, d := range distributions {
		if total > 0 {
			d.Percentage = float64(d.Value) / float64(total) * 100
		}
	}

	return distributions, nil
}

// GetTrafficDistributionByProtocol gets traffic distribution by protocol
// Requirements: 7.3 - Display traffic distribution by protocol
func (r *TrafficRepositoryV2) GetTrafficDistributionByProtocol(ctx context.Context, startTime, endTime time.Time) ([]*TrafficDistribution, error) {
	query := `
		SELECT COALESCE(SUM(rtmp_traffic_bytes), 0) as rtmp_traffic,
			   COALESCE(SUM(flv_traffic_bytes), 0) as flv_traffic,
			   COALESCE(SUM(hls_traffic_bytes), 0) as hls_traffic
		FROM admin.traffic_daily_summary
		WHERE date >= $1 AND date <= $2 AND tenant_id IS NULL
	`

	var rtmpTraffic, flvTraffic, hlsTraffic int64
	err := r.db.Pool().QueryRow(ctx, query, startTime, endTime).Scan(&rtmpTraffic, &flvTraffic, &hlsTraffic)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to get traffic distribution by protocol: %w", err)
	}

	total := rtmpTraffic + flvTraffic + hlsTraffic
	distributions := []*TrafficDistribution{
		{
			Name:  "RTMP",
			Value: rtmpTraffic,
		},
		{
			Name:  "FLV",
			Value: flvTraffic,
		},
		{
			Name:  "HLS",
			Value: hlsTraffic,
		},
	}

	// Calculate percentages
	for _, d := range distributions {
		if total > 0 {
			d.Percentage = float64(d.Value) / float64(total) * 100
		}
	}

	return distributions, nil
}

// GetPushLogTrafficData gets traffic data for a specific push log
func (r *TrafficRepositoryV2) GetPushLogTrafficData(ctx context.Context, tenantID string, pushLogID int64) (*PushLogTrafficData, error) {
	schemaName := database.GetSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT push_traffic_bytes, play_traffic_bytes, 
			   rtmp_traffic_bytes, flv_traffic_bytes, hls_traffic_bytes,
			   traffic_sync_status, traffic_synced_at, traffic_sync_error
		FROM %s.room_live_push_data
		WHERE id = $1
	`, schemaName)

	data := &PushLogTrafficData{}
	var syncedAt sql.NullTime
	var syncError sql.NullString

	err := r.db.Pool().QueryRow(ctx, query, pushLogID).Scan(
		&data.PushTrafficBytes,
		&data.PlayTrafficBytes,
		&data.RtmpTrafficBytes,
		&data.FlvTrafficBytes,
		&data.HlsTrafficBytes,
		&data.SyncStatus,
		&syncedAt,
		&syncError,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPushLogNotFound
		}
		return nil, fmt.Errorf("failed to get push log traffic data: %w", err)
	}

	if syncedAt.Valid {
		data.SyncedAt = &syncedAt.Time
	}
	if syncError.Valid {
		data.SyncError = syncError.String
	}

	return data, nil
}

// SetPushLogSyncStatus sets the sync status for a push log
func (r *TrafficRepositoryV2) SetPushLogSyncStatus(ctx context.Context, tenantID string, pushLogID int64, status int, syncError string) error {
	schemaName := database.GetSchemaName(tenantID)
	
	var query string
	var args []interface{}

	if status == TrafficSyncStatusSynced {
		query = fmt.Sprintf(`
			UPDATE %s.room_live_push_data
			SET traffic_sync_status = $1, traffic_synced_at = $2, traffic_sync_error = NULL
			WHERE id = $3
		`, schemaName)
		args = []interface{}{status, time.Now(), pushLogID}
	} else {
		query = fmt.Sprintf(`
			UPDATE %s.room_live_push_data
			SET traffic_sync_status = $1, traffic_sync_error = $2
			WHERE id = $3
		`, schemaName)
		args = []interface{}{status, syncError, pushLogID}
	}

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to set push log sync status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrPushLogNotFound
	}
	return nil
}

// GetDailySummary gets daily traffic summary for a specific date
func (r *TrafficRepositoryV2) GetDailySummary(ctx context.Context, date time.Time, tenantID *string) (*DailyTrafficSummary, error) {
	query := `
		SELECT id, date, tenant_id, push_traffic_bytes, play_traffic_bytes, total_traffic_bytes,
			   rtmp_traffic_bytes, flv_traffic_bytes, hls_traffic_bytes,
			   cn_traffic_bytes, overseas_traffic_bytes, stream_count,
			   created_at, updated_at
		FROM admin.traffic_daily_summary
		WHERE date = $1 AND tenant_id IS NOT DISTINCT FROM $2
	`

	summary := &DailyTrafficSummary{}
	var tid sql.NullString

	err := r.db.Pool().QueryRow(ctx, query, date, tenantID).Scan(
		&summary.ID,
		&summary.Date,
		&tid,
		&summary.PushTrafficBytes,
		&summary.PlayTrafficBytes,
		&summary.TotalTrafficBytes,
		&summary.RtmpTrafficBytes,
		&summary.FlvTrafficBytes,
		&summary.HlsTrafficBytes,
		&summary.CNTrafficBytes,
		&summary.OverseasTrafficBytes,
		&summary.StreamCount,
		&summary.CreatedAt,
		&summary.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDailySummaryNotFound
		}
		return nil, fmt.Errorf("failed to get daily summary: %w", err)
	}

	if tid.Valid {
		summary.TenantID = &tid.String
	}

	return summary, nil
}

// ValidateTrafficDataIntegrity validates that traffic data is complete
// Property 1: 流量数据完整性 - total play traffic equals sum of protocol traffic
func (r *TrafficRepositoryV2) ValidateTrafficDataIntegrity(data *PushLogTrafficData) bool {
	if data.SyncStatus != TrafficSyncStatusSynced {
		return true // Only validate synced data
	}
	
	// Total play traffic should equal sum of protocol traffic
	protocolSum := data.RtmpTrafficBytes + data.FlvTrafficBytes + data.HlsTrafficBytes
	return data.PlayTrafficBytes == protocolSum
}

// ValidateSyncStatusConsistency validates sync status consistency
// Property 10: 同步状态一致性 - synced status must have synced_at, pending must not
func (r *TrafficRepositoryV2) ValidateSyncStatusConsistency(data *PushLogTrafficData) bool {
	switch data.SyncStatus {
	case TrafficSyncStatusSynced:
		return data.SyncedAt != nil
	case TrafficSyncStatusPending:
		return data.SyncedAt == nil
	default:
		return true // Other statuses don't have strict requirements
	}
}

// TrafficAlertRule represents a traffic alert rule
type TrafficAlertRule struct {
	ID                  int64           `json:"id"`
	Name                string          `json:"name"`
	RuleType            string          `json:"rule_type"`
	ThresholdBytes      *int64          `json:"threshold_bytes,omitempty"`
	ThresholdPercentage *float64        `json:"threshold_percentage,omitempty"`
	TimeWindowMinutes   int             `json:"time_window_minutes"`
	AlertLevel          string          `json:"alert_level"`
	NotifyChannels      json.RawMessage `json:"notify_channels"`
	IsEnabled           bool            `json:"is_enabled"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// TrafficAlertRecord represents a traffic alert record
type TrafficAlertRecord struct {
	ID             int64      `json:"id"`
	RuleID         *int64     `json:"rule_id,omitempty"`
	AlertLevel     string     `json:"alert_level"`
	Message        string     `json:"message"`
	CurrentValue   int64      `json:"current_value"`
	ThresholdValue int64      `json:"threshold_value"`
	IsResolved     bool       `json:"is_resolved"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
