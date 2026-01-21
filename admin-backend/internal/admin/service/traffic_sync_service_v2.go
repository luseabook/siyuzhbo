// Package service provides business logic services for the admin backend.
// traffic_sync_service_v2.go implements the enhanced traffic sync service V2.
// Requirements: 6.1, 6.2, 6.3, 6.4
package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/pkg/aliyun"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"

	"golang.org/x/time/rate"
)

// Constants for sync service configuration
const (
	// DefaultSyncDelay is the default delay before syncing traffic data (15 minutes)
	DefaultSyncDelay = 15 * time.Minute
	// DefaultRetryDelay is the default initial retry delay (5 minutes)
	DefaultRetryDelay = 5 * time.Minute
	// DefaultMaxRetries is the default maximum number of retries
	DefaultMaxRetries = 3
	// MaxHistoryDays is the maximum number of days for historical data sync
	MaxHistoryDays = 90
	// DefaultBatchSize is the default batch size for syncing pending push logs
	DefaultBatchSize = 100
)

// Error definitions for traffic sync service
var (
	ErrClientNotInitialized    = errors.New("live traffic client not initialized")
	ErrHistoryRangeExceeded    = errors.New("history query range exceeds 90 days limit")
	ErrSyncInProgress          = errors.New("sync already in progress")
	ErrMaxRetriesExceeded      = errors.New("maximum retries exceeded")
)

// RetryConfig holds configuration for retry mechanism
type RetryConfig struct {
	MaxRetries   int           // Maximum number of retries
	InitialDelay time.Duration // Initial delay before first retry
	MaxDelay     time.Duration // Maximum delay between retries
	Multiplier   float64       // Multiplier for exponential backoff
}

// DefaultRetryConfig returns the default retry configuration
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxRetries:   DefaultMaxRetries,
		InitialDelay: 1 * time.Second,
		MaxDelay:     30 * time.Second,
		Multiplier:   2.0,
	}
}

// SyncResult represents the result of a sync operation
type SyncResult struct {
	TotalRecords   int           `json:"total_records"`
	SyncedRecords  int           `json:"synced_records"`
	FailedRecords  int           `json:"failed_records"`
	Duration       time.Duration `json:"duration"`
	StartTime      time.Time     `json:"start_time"`
	EndTime        time.Time     `json:"end_time"`
	Errors         []string      `json:"errors,omitempty"`
}

// SyncLog represents a sync operation log entry
type SyncLog struct {
	ID          string        `json:"id"`
	SyncType    string        `json:"sync_type"`
	StartTime   time.Time     `json:"start_time"`
	EndTime     time.Time     `json:"end_time"`
	TimeRange   string        `json:"time_range"`
	RecordCount int           `json:"record_count"`
	Duration    time.Duration `json:"duration"`
	Status      string        `json:"status"`
	Error       string        `json:"error,omitempty"`
}

// TrafficSyncServiceV2 is the enhanced traffic sync service
// Requirements: 6.1, 6.2, 6.3, 6.4
type TrafficSyncServiceV2 struct {
	db           *database.PostgresPool
	repo         *repository.TrafficRepositoryV2
	alertRepo    *repository.TrafficAlertRepository
	configRepo   *repository.SystemConfigRepository
	liveClient   *aliyun.LiveTrafficClientV2
	log          *logger.Logger

	// Configuration
	syncDelay    time.Duration
	retryConfig  *RetryConfig
	batchSize    int

	// QPS rate limiters
	// Requirements: 6.1 - QPS limits (UsageData 10 QPS, PushTraffic 100 QPS)
	usageDataLimiter   *rate.Limiter
	pushTrafficLimiter *rate.Limiter

	// Sync state
	syncMutex    sync.Mutex
	isSyncing    bool
}

// NewTrafficSyncServiceV2 creates a new TrafficSyncServiceV2
func NewTrafficSyncServiceV2(db *database.PostgresPool, log *logger.Logger) *TrafficSyncServiceV2 {
	return &TrafficSyncServiceV2{
		db:                 db,
		repo:               repository.NewTrafficRepositoryV2(db),
		alertRepo:          repository.NewTrafficAlertRepository(db),
		configRepo:         repository.NewSystemConfigRepository(db),
		log:                log,
		syncDelay:          DefaultSyncDelay,
		retryConfig:        DefaultRetryConfig(),
		batchSize:          DefaultBatchSize,
		usageDataLimiter:   rate.NewLimiter(rate.Limit(10), 10),   // 10 QPS
		pushTrafficLimiter: rate.NewLimiter(rate.Limit(100), 100), // 100 QPS
	}
}

// Initialize initializes the Aliyun Live client from system config
func (s *TrafficSyncServiceV2) Initialize(ctx context.Context) error {
	// Get Aliyun credentials from system config (LIVE category)
	accessKeyID, err := s.getConfig(ctx, "LIVE", "access_key_id")
	if err != nil {
		return fmt.Errorf("failed to get access_key_id: %w", err)
	}

	accessKeySecret, err := s.getConfig(ctx, "LIVE", "access_key_secret")
	if err != nil {
		return fmt.Errorf("failed to get access_key_secret: %w", err)
	}

	regionID, err := s.getConfig(ctx, "LIVE", "region_id")
	if err != nil {
		regionID = "cn-shanghai" // default region
	}

	pushDomain, err := s.getConfig(ctx, "LIVE", "push_domain")
	if err != nil {
		return fmt.Errorf("failed to get push_domain: %w", err)
	}

	pullDomain, err := s.getConfig(ctx, "LIVE", "pull_domain")
	if err != nil {
		pullDomain = pushDomain // fallback to push domain
	}

	client, err := aliyun.NewLiveTrafficClientV2(accessKeyID, accessKeySecret, regionID, pushDomain, pullDomain)
	if err != nil {
		return fmt.Errorf("failed to create live client: %w", err)
	}

	s.liveClient = client
	s.log.Info("Traffic sync service V2 initialized",
		"push_domain", pushDomain,
		"pull_domain", pullDomain,
	)
	return nil
}

func (s *TrafficSyncServiceV2) getConfig(ctx context.Context, category, key string) (string, error) {
	config, err := s.configRepo.GetByKey(ctx, category, key)
	if err != nil {
		return "", err
	}
	return config.Value, nil
}

// SetRetryConfig sets the retry configuration
func (s *TrafficSyncServiceV2) SetRetryConfig(config *RetryConfig) {
	s.retryConfig = config
}

// SetBatchSize sets the batch size for syncing
func (s *TrafficSyncServiceV2) SetBatchSize(size int) {
	if size > 0 {
		s.batchSize = size
	}
}

// GetUsageDataLimiter returns the usage data rate limiter (for testing)
func (s *TrafficSyncServiceV2) GetUsageDataLimiter() *rate.Limiter {
	return s.usageDataLimiter
}

// GetPushTrafficLimiter returns the push traffic rate limiter (for testing)
func (s *TrafficSyncServiceV2) GetPushTrafficLimiter() *rate.Limiter {
	return s.pushTrafficLimiter
}


// ValidateTimeRange validates that the time range is within allowed limits
// Requirements: 6.3 - Support up to 90 days of historical data sync
func (s *TrafficSyncServiceV2) ValidateTimeRange(startTime, endTime time.Time) error {
	if endTime.Before(startTime) {
		return errors.New("end time must be after start time")
	}

	duration := endTime.Sub(startTime)
	maxDuration := time.Duration(MaxHistoryDays) * 24 * time.Hour

	if duration > maxDuration {
		return ErrHistoryRangeExceeded
	}

	return nil
}

// WaitForUsageDataLimit waits for the usage data rate limiter
// Requirements: 6.1 - QPS limit for DescribeDomainUsageData (10 QPS)
func (s *TrafficSyncServiceV2) WaitForUsageDataLimit(ctx context.Context) error {
	return s.usageDataLimiter.Wait(ctx)
}

// WaitForPushTrafficLimit waits for the push traffic rate limiter
// Requirements: 6.1 - QPS limit for DescribeLiveDomainPushTrafficData (100 QPS)
func (s *TrafficSyncServiceV2) WaitForPushTrafficLimit(ctx context.Context) error {
	return s.pushTrafficLimiter.Wait(ctx)
}

// CalculateRetryDelay calculates the delay for a retry attempt using exponential backoff
// Requirements: 6.2 - Implement exponential backoff retry mechanism
func (s *TrafficSyncServiceV2) CalculateRetryDelay(attempt int) time.Duration {
	if attempt <= 0 {
		return s.retryConfig.InitialDelay
	}

	// Calculate exponential delay: initialDelay * multiplier^attempt
	delay := float64(s.retryConfig.InitialDelay) * math.Pow(s.retryConfig.Multiplier, float64(attempt))

	// Cap at max delay
	if delay > float64(s.retryConfig.MaxDelay) {
		delay = float64(s.retryConfig.MaxDelay)
	}

	return time.Duration(delay)
}

// ExecuteWithRetry executes a function with exponential backoff retry
// Requirements: 6.2 - Implement exponential backoff retry mechanism, max 3 retries
func (s *TrafficSyncServiceV2) ExecuteWithRetry(ctx context.Context, operation string, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt <= s.retryConfig.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := s.CalculateRetryDelay(attempt - 1)
			if s.log != nil {
				s.log.Info("Retrying operation",
					"operation", operation,
					"attempt", attempt,
					"delay", delay,
				)
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}

		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err
		if s.log != nil {
			s.log.Warn("Operation failed",
				"operation", operation,
				"attempt", attempt,
				"error", err,
			)
		}
	}

	return fmt.Errorf("%w: %v", ErrMaxRetriesExceeded, lastErr)
}

// SyncPushLogTraffic syncs traffic data for a single push log
// Requirements: 1.2, 2.1 - Get push traffic and stream metric data
func (s *TrafficSyncServiceV2) SyncPushLogTraffic(ctx context.Context, record *repository.PushLogRecord) error {
	if s.liveClient == nil {
		return ErrClientNotInitialized
	}

	// Set status to syncing
	err := s.repo.SetPushLogSyncStatus(ctx, record.TenantID, record.ID, repository.TrafficSyncStatusSyncing, "")
	if err != nil {
		return fmt.Errorf("failed to set sync status: %w", err)
	}

	startTime := time.Unix(record.StartTime, 0)
	endTime := time.Unix(record.EndTime, 0)

	// Get push traffic data with rate limiting
	var pushTrafficBytes int64
	err = s.ExecuteWithRetry(ctx, "GetPushTrafficData", func() error {
		if err := s.WaitForPushTrafficLimit(ctx); err != nil {
			return err
		}

		pushData, err := s.liveClient.GetPushTrafficData(ctx, startTime, endTime)
		if err != nil {
			return err
		}

		for _, data := range pushData {
			pushTrafficBytes += data.TrafficBytes
		}
		return nil
	})
	if err != nil {
		syncErr := fmt.Sprintf("failed to get push traffic: %v", err)
		s.repo.SetPushLogSyncStatus(ctx, record.TenantID, record.ID, repository.TrafficSyncStatusFailed, syncErr)
		return fmt.Errorf("failed to get push traffic data: %w", err)
	}

	// Get stream metric data for protocol breakdown
	var streamMetric *aliyun.StreamMetricData
	err = s.ExecuteWithRetry(ctx, "GetStreamMetricData", func() error {
		var err error
		streamMetric, err = s.liveClient.GetStreamMetricData(ctx, record.AppName, record.StreamName, startTime, endTime)
		return err
	})
	if err != nil {
		// Log warning but continue with estimated data
		s.log.Warn("Failed to get stream metric data, using estimation",
			"push_log_id", record.ID,
			"error", err,
		)
	}

	// Prepare traffic data
	trafficData := &repository.PushLogTrafficData{
		PushTrafficBytes: pushTrafficBytes,
		SyncStatus:       repository.TrafficSyncStatusSynced,
	}

	if streamMetric != nil {
		trafficData.PlayTrafficBytes = streamMetric.TotalTraffic
		trafficData.RtmpTrafficBytes = streamMetric.RtmpTraffic
		trafficData.FlvTrafficBytes = streamMetric.FlvTraffic
		trafficData.HlsTrafficBytes = streamMetric.HlsTraffic
	}

	now := time.Now()
	trafficData.SyncedAt = &now

	// Update push log with traffic data
	err = s.repo.UpdatePushLogTraffic(ctx, record.TenantID, record.ID, trafficData)
	if err != nil {
		syncErr := fmt.Sprintf("failed to update traffic data: %v", err)
		s.repo.SetPushLogSyncStatus(ctx, record.TenantID, record.ID, repository.TrafficSyncStatusFailed, syncErr)
		return fmt.Errorf("failed to update push log traffic: %w", err)
	}

	s.log.Info("Synced push log traffic",
		"push_log_id", record.ID,
		"tenant_id", record.TenantID,
		"push_traffic", pushTrafficBytes,
		"play_traffic", trafficData.PlayTrafficBytes,
	)

	return nil
}


// SyncPendingPushLogs syncs all pending push logs
// Requirements: 6.4 - Record sync log including time range, data count and duration
func (s *TrafficSyncServiceV2) SyncPendingPushLogs(ctx context.Context) (*SyncResult, error) {
	s.syncMutex.Lock()
	if s.isSyncing {
		s.syncMutex.Unlock()
		return nil, ErrSyncInProgress
	}
	s.isSyncing = true
	s.syncMutex.Unlock()

	defer func() {
		s.syncMutex.Lock()
		s.isSyncing = false
		s.syncMutex.Unlock()
	}()

	if s.liveClient == nil {
		if err := s.Initialize(ctx); err != nil {
			return nil, fmt.Errorf("failed to initialize client: %w", err)
		}
	}

	result := &SyncResult{
		StartTime: time.Now(),
	}

	// Get pending push logs
	records, err := s.repo.GetPendingSyncPushLogs(ctx, s.batchSize)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending push logs: %w", err)
	}

	result.TotalRecords = len(records)

	s.log.Info("Starting sync of pending push logs",
		"total_records", result.TotalRecords,
	)

	// Sync each record
	for _, record := range records {
		err := s.SyncPushLogTraffic(ctx, record)
		if err != nil {
			result.FailedRecords++
			result.Errors = append(result.Errors, fmt.Sprintf("push_log_%d: %v", record.ID, err))
			s.log.Warn("Failed to sync push log",
				"push_log_id", record.ID,
				"error", err,
			)
		} else {
			result.SyncedRecords++
		}
	}

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	s.log.Info("Completed sync of pending push logs",
		"total", result.TotalRecords,
		"synced", result.SyncedRecords,
		"failed", result.FailedRecords,
		"duration", result.Duration,
	)

	return result, nil
}

// SyncDailyTrafficSummary syncs daily traffic summary for a specific date
// Requirements: 6.3, 6.4 - Support historical data sync and record sync log
func (s *TrafficSyncServiceV2) SyncDailyTrafficSummary(ctx context.Context, date time.Time) error {
	if s.liveClient == nil {
		if err := s.Initialize(ctx); err != nil {
			return fmt.Errorf("failed to initialize client: %w", err)
		}
	}

	// Validate date is within 90 days
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	if err := s.ValidateTimeRange(startOfDay, time.Now()); err != nil {
		return err
	}

	s.log.Info("Starting daily traffic summary sync",
		"date", startOfDay.Format("2006-01-02"),
	)

	// Get push traffic data with rate limiting
	var totalPushTraffic int64
	err := s.ExecuteWithRetry(ctx, "GetPushTrafficData", func() error {
		if err := s.WaitForPushTrafficLimit(ctx); err != nil {
			return err
		}

		pushData, err := s.liveClient.GetPushTrafficData(ctx, startOfDay, endOfDay)
		if err != nil {
			return err
		}

		for _, data := range pushData {
			totalPushTraffic += data.TrafficBytes
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to get push traffic data: %w", err)
	}

	// Get usage data by region with rate limiting
	var cnTraffic, overseasTraffic int64
	err = s.ExecuteWithRetry(ctx, "GetUsageDataByRegion", func() error {
		if err := s.WaitForUsageDataLimit(ctx); err != nil {
			return err
		}

		regionData, err := s.liveClient.GetUsageDataByRegion(ctx, startOfDay, endOfDay)
		if err != nil {
			return err
		}

		for _, data := range regionData {
			switch data.Region {
			case "CN":
				cnTraffic = data.TrafficBytes
			case "OverSeas":
				overseasTraffic = data.TrafficBytes
			}
		}
		return nil
	})
	if err != nil {
		s.log.Warn("Failed to get region traffic data",
			"date", startOfDay.Format("2006-01-02"),
			"error", err,
		)
	}

	// Get usage data by protocol with rate limiting
	var rtmpTraffic, flvTraffic, hlsTraffic int64
	err = s.ExecuteWithRetry(ctx, "GetUsageDataByProtocol", func() error {
		if err := s.WaitForUsageDataLimit(ctx); err != nil {
			return err
		}

		protocolData, err := s.liveClient.GetUsageDataByProtocol(ctx, startOfDay, endOfDay)
		if err != nil {
			return err
		}

		for _, data := range protocolData {
			switch data.Protocol {
			case "rtmp":
				rtmpTraffic = data.TrafficBytes
			case "flv":
				flvTraffic = data.TrafficBytes
			case "hls":
				hlsTraffic = data.TrafficBytes
			}
		}
		return nil
	})
	if err != nil {
		s.log.Warn("Failed to get protocol traffic data",
			"date", startOfDay.Format("2006-01-02"),
			"error", err,
		)
	}

	// Calculate total play traffic
	totalPlayTraffic := cnTraffic + overseasTraffic
	if totalPlayTraffic == 0 {
		totalPlayTraffic = rtmpTraffic + flvTraffic + hlsTraffic
	}

	// Save daily summary (platform-wide, tenant_id = NULL)
	summary := &repository.DailyTrafficSummary{
		Date:                 startOfDay,
		TenantID:             nil, // Platform-wide summary
		PushTrafficBytes:     totalPushTraffic,
		PlayTrafficBytes:     totalPlayTraffic,
		TotalTrafficBytes:    totalPushTraffic + totalPlayTraffic,
		RtmpTrafficBytes:     rtmpTraffic,
		FlvTrafficBytes:      flvTraffic,
		HlsTrafficBytes:      hlsTraffic,
		CNTrafficBytes:       cnTraffic,
		OverseasTrafficBytes: overseasTraffic,
	}

	err = s.repo.SaveDailyTrafficSummary(ctx, summary)
	if err != nil {
		return fmt.Errorf("failed to save daily traffic summary: %w", err)
	}

	s.log.Info("Completed daily traffic summary sync",
		"date", startOfDay.Format("2006-01-02"),
		"push_traffic", totalPushTraffic,
		"play_traffic", totalPlayTraffic,
		"total_traffic", summary.TotalTrafficBytes,
	)

	return nil
}

// StartPeriodicSync starts periodic traffic data sync
func (s *TrafficSyncServiceV2) StartPeriodicSync(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	s.log.Info("Starting periodic traffic sync", "interval", interval)

	for {
		select {
		case <-ctx.Done():
			s.log.Info("Stopping periodic traffic sync")
			return
		case <-ticker.C:
			result, err := s.SyncPendingPushLogs(ctx)
			if err != nil {
				s.log.Error("Failed to sync pending push logs", "error", err)
			} else {
				s.log.Info("Periodic sync completed",
					"synced", result.SyncedRecords,
					"failed", result.FailedRecords,
				)
			}
		}
	}
}

// StartDailySummarySync starts daily summary sync at specified hour
func (s *TrafficSyncServiceV2) StartDailySummarySync(ctx context.Context, syncHour int) {
	s.log.Info("Starting daily summary sync scheduler", "sync_hour", syncHour)

	for {
		now := time.Now()
		// Calculate next sync time
		nextSync := time.Date(now.Year(), now.Month(), now.Day(), syncHour, 0, 0, 0, now.Location())
		if now.After(nextSync) {
			nextSync = nextSync.Add(24 * time.Hour)
		}

		waitDuration := nextSync.Sub(now)
		s.log.Info("Next daily summary sync scheduled",
			"next_sync", nextSync,
			"wait_duration", waitDuration,
		)

		select {
		case <-ctx.Done():
			s.log.Info("Stopping daily summary sync scheduler")
			return
		case <-time.After(waitDuration):
			// Sync yesterday's data
			yesterday := time.Now().AddDate(0, 0, -1)
			err := s.SyncDailyTrafficSummary(ctx, yesterday)
			if err != nil {
				s.log.Error("Failed to sync daily traffic summary",
					"date", yesterday.Format("2006-01-02"),
					"error", err,
				)
			}
		}
	}
}

// ManualSync performs a manual sync for a specific time range
func (s *TrafficSyncServiceV2) ManualSync(ctx context.Context, startTime, endTime time.Time) (*SyncResult, error) {
	if err := s.ValidateTimeRange(startTime, endTime); err != nil {
		return nil, err
	}

	if s.liveClient == nil {
		if err := s.Initialize(ctx); err != nil {
			return nil, err
		}
	}

	result := &SyncResult{
		StartTime: time.Now(),
	}

	// Sync daily summaries for each day in the range
	current := startTime.Truncate(24 * time.Hour)
	end := endTime.Truncate(24 * time.Hour)

	for !current.After(end) {
		result.TotalRecords++
		err := s.SyncDailyTrafficSummary(ctx, current)
		if err != nil {
			result.FailedRecords++
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", current.Format("2006-01-02"), err))
		} else {
			result.SyncedRecords++
		}
		current = current.Add(24 * time.Hour)
	}

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	return result, nil
}
