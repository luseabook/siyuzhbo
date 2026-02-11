package service

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"time"

	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/pkg/aliyun"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
)

// validateTenantID validates tenant ID to prevent SQL injection
func validateTenantID(tenantID string) error {
	if tenantID == "" {
		return fmt.Errorf("tenant ID cannot be empty")
	}
	// Only allow alphanumeric, hyphens, and underscores
	validPattern := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validPattern.MatchString(tenantID) {
		return fmt.Errorf("invalid tenant ID format")
	}
	if len(tenantID) > 36 {
		return fmt.Errorf("tenant ID too long")
	}
	return nil
}

// TrafficAutoSyncService 流量自动同步服务
// 在推流结束后自动从阿里云获取准确的流量数据
type TrafficAutoSyncService struct {
	db         *database.PostgresPool
	configRepo *repository.SystemConfigRepository
	trafficRepo *repository.TrafficRepository
	liveClient *aliyun.LiveTrafficClient
	log        *logger.Logger
	appName    string

	// 待同步任务队列
	pendingTasks map[string]*SyncTask
	taskMu       sync.Mutex

	// 配置
	syncDelay    time.Duration // 推流结束后延迟多久同步（等待阿里云数据生成）
	retryDelay   time.Duration // 重试间隔
	maxRetries   int           // 最大重试次数
}

// SyncTask 同步任务
type SyncTask struct {
	TenantID    string
	RoomID      string
	StreamName  string
	GroupID     string
	StartTime   time.Time
	EndTime     time.Time
	ScheduledAt time.Time // 计划同步时间
	Retries     int
	PushLogID   int64
}

// NewTrafficAutoSyncService creates a new TrafficAutoSyncService
func NewTrafficAutoSyncService(db *database.PostgresPool, log *logger.Logger) *TrafficAutoSyncService {
	return &TrafficAutoSyncService{
		db:           db,
		configRepo:   repository.NewSystemConfigRepository(db),
		trafficRepo:  repository.NewTrafficRepository(db),
		log:          log,
		appName:      "live",
		pendingTasks: make(map[string]*SyncTask),
		syncDelay:    15 * time.Minute, // 阿里云数据延迟约10-15分钟
		retryDelay:   5 * time.Minute,
		maxRetries:   3,
	}
}

// Initialize 初始化阿里云客户端
func (s *TrafficAutoSyncService) Initialize(ctx context.Context) error {
	accessKeyID, err := s.getConfig(ctx, "LIVE", "access_key_id")
	if err != nil {
		return fmt.Errorf("failed to get access_key_id: %w", err)
	}

	accessKeySecret, err := s.getConfig(ctx, "LIVE", "access_key_secret")
	if err != nil {
		return fmt.Errorf("failed to get access_key_secret: %w", err)
	}

	regionID, _ := s.getConfig(ctx, "LIVE", "region_id")
	if regionID == "" {
		regionID = "cn-shanghai"
	}

	// 使用播放域名获取流量数据（观看流量是主要消耗）
	playDomain, err := s.getConfig(ctx, "LIVE", "play_domain")
	if err != nil {
		// 回退到推流域名
		playDomain, err = s.getConfig(ctx, "LIVE", "push_domain")
		if err != nil {
			return fmt.Errorf("failed to get domain: %w", err)
		}
	}

	client, err := aliyun.NewLiveTrafficClient(accessKeyID, accessKeySecret, regionID, playDomain)
	if err != nil {
		return fmt.Errorf("failed to create live client: %w", err)
	}

	s.liveClient = client
	s.log.Info("TrafficAutoSyncService initialized", "domain", playDomain)
	return nil
}

func (s *TrafficAutoSyncService) getConfig(ctx context.Context, category, key string) (string, error) {
	config, err := s.configRepo.GetByKey(ctx, category, key)
	if err != nil {
		return "", err
	}
	return config.Value, nil
}

// OnStreamEnded 推流结束时调用，安排流量同步任务
// 这个方法应该在 publish_done 回调中调用
func (s *TrafficAutoSyncService) OnStreamEnded(tenantID, roomID, streamName, groupID string, startTime, endTime time.Time, pushLogID int64) {
	task := &SyncTask{
		TenantID:    tenantID,
		RoomID:      roomID,
		StreamName:  streamName,
		GroupID:     groupID,
		StartTime:   startTime,
		EndTime:     endTime,
		ScheduledAt: time.Now().Add(s.syncDelay),
		PushLogID:   pushLogID,
	}

	taskKey := fmt.Sprintf("%s_%s_%s", tenantID, roomID, groupID)

	s.taskMu.Lock()
	s.pendingTasks[taskKey] = task
	s.taskMu.Unlock()

	s.log.Info("Scheduled traffic sync task",
		"tenant_id", tenantID,
		"room_id", roomID,
		"stream", streamName,
		"scheduled_at", task.ScheduledAt)
}

// Start 启动后台同步处理
func (s *TrafficAutoSyncService) Start(ctx context.Context) {
	// 初始化客户端
	if err := s.Initialize(ctx); err != nil {
		s.log.Error("Failed to initialize TrafficAutoSyncService", "error", err)
		return
	}

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	s.log.Info("TrafficAutoSyncService started")

	for {
		select {
		case <-ctx.Done():
			s.log.Info("TrafficAutoSyncService stopped")
			return
		case <-ticker.C:
			s.processPendingTasks(ctx)
		}
	}
}

// processPendingTasks 处理待同步任务
func (s *TrafficAutoSyncService) processPendingTasks(ctx context.Context) {
	now := time.Now()

	s.taskMu.Lock()
	tasksToProcess := make([]*SyncTask, 0)
	keysToRemove := make([]string, 0)

	for key, task := range s.pendingTasks {
		if now.After(task.ScheduledAt) {
			tasksToProcess = append(tasksToProcess, task)
			keysToRemove = append(keysToRemove, key)
		}
	}

	for _, key := range keysToRemove {
		delete(s.pendingTasks, key)
	}
	s.taskMu.Unlock()

	// 处理任务
	for _, task := range tasksToProcess {
		if err := s.syncTrafficForTask(ctx, task); err != nil {
			s.log.Warn("Failed to sync traffic", 
				"tenant_id", task.TenantID,
				"room_id", task.RoomID,
				"error", err)

			// 重试逻辑
			if task.Retries < s.maxRetries {
				task.Retries++
				task.ScheduledAt = time.Now().Add(s.retryDelay)
				
				taskKey := fmt.Sprintf("%s_%s_%s", task.TenantID, task.RoomID, task.GroupID)
				s.taskMu.Lock()
				s.pendingTasks[taskKey] = task
				s.taskMu.Unlock()

				s.log.Info("Rescheduled traffic sync task",
					"tenant_id", task.TenantID,
					"retry", task.Retries)
			} else {
				// 记录同步失败
				s.markSyncFailed(ctx, task, err.Error())
			}
		}
	}
}

// syncTrafficForTask 执行单个任务的流量同步
func (s *TrafficAutoSyncService) syncTrafficForTask(ctx context.Context, task *SyncTask) error {
	if s.liveClient == nil {
		return fmt.Errorf("live client not initialized")
	}

	// Validate tenant ID to prevent SQL injection
	if err := validateTenantID(task.TenantID); err != nil {
		return fmt.Errorf("invalid tenant ID: %w", err)
	}

	// 从阿里云获取流量数据
	// 扩展时间范围以确保覆盖完整数据
	startTime := task.StartTime.Add(-5 * time.Minute)
	endTime := task.EndTime.Add(5 * time.Minute)

	summary, err := s.liveClient.GetStreamTrafficDetail(ctx, s.appName, task.StreamName, startTime, endTime)
	if err != nil {
		return fmt.Errorf("failed to get traffic from aliyun: %w", err)
	}

	trafficGB := float64(summary.TotalTrafficBytes) / (1024 * 1024 * 1024)

	// 1. 更新 admin.push_url_logs 表的流量数据
	adminUpdateQuery := `
		UPDATE admin.push_url_logs
		SET traffic_consumed = $1
		WHERE stream_name = $2
	`
	_, err = s.db.Pool().Exec(ctx, adminUpdateQuery, trafficGB, task.StreamName)
	if err != nil {
		s.log.Warn("Failed to update admin.push_url_logs", "error", err, "stream", task.StreamName)
	} else {
		s.log.Info("Updated admin.push_url_logs traffic", "stream", task.StreamName, "traffic_gb", trafficGB)
	}

	// 2. 更新租户 schema 的推流记录
	schemaName := "tenant_" + task.TenantID
	updateQuery := fmt.Sprintf(`
		UPDATE %s.room_live_push_data
		SET aliyun_traffic_bytes = $1,
			aliyun_bandwidth_peak = $2,
			actual_traffic_bytes = $1,
			sync_status = 2,
			synced_at = NOW(),
			sync_error = NULL
		WHERE id = $3
	`, schemaName)

	_, err = s.db.Pool().Exec(ctx, updateQuery,
		summary.TotalTrafficBytes,
		summary.PeakBandwidthBps,
		task.PushLogID)
	if err != nil {
		s.log.Warn("Failed to update tenant push data", "error", err)
	}

	// 同时更新流量消耗记录（用于计费）
	if summary.TotalTrafficBytes > 0 {
		err = s.recordTrafficConsumption(ctx, task, summary.TotalTrafficBytes)
		if err != nil {
			s.log.Warn("Failed to record traffic consumption", "error", err)
		}
	}

	s.log.Info("Traffic synced successfully",
		"tenant_id", task.TenantID,
		"room_id", task.RoomID,
		"traffic_bytes", summary.TotalTrafficBytes,
		"traffic_gb", trafficGB,
		"peak_bandwidth", summary.PeakBandwidthBps)

	return nil
}

// recordTrafficConsumption 记录流量消耗（用于计费调整）
// 注意：预估流量已在推流结束时扣除，这里只处理实际流量与预估流量的差值
func (s *TrafficAutoSyncService) recordTrafficConsumption(ctx context.Context, task *SyncTask, actualTrafficBytes int64) error {
	// Validate tenant ID to prevent SQL injection
	if err := validateTenantID(task.TenantID); err != nil {
		return fmt.Errorf("invalid tenant ID: %w", err)
	}

	schemaName := "tenant_" + task.TenantID
	
	// 获取预估流量
	var estimatedTrafficBytes int64
	estimatedQuery := fmt.Sprintf(`
		SELECT COALESCE(estimated_traffic_bytes, 0) 
		FROM %s.room_live_push_data 
		WHERE id = $1
	`, schemaName)
	err := s.db.Pool().QueryRow(ctx, estimatedQuery, task.PushLogID).Scan(&estimatedTrafficBytes)
	if err != nil {
		s.log.Warn("Failed to get estimated traffic", "error", err)
		estimatedTrafficBytes = 0
	}
	
	// 计算差值（实际 - 预估）
	diffBytes := actualTrafficBytes - estimatedTrafficBytes
	diffGB := float64(diffBytes) / (1024 * 1024 * 1024)
	
	// 只有当差值不为0时才更新
	if diffBytes != 0 {
		// 更新 admin.traffic_allocations 表的 used 字段（调整差值）
		adminUpdateQuery := `
			UPDATE admin.traffic_allocations 
			SET used = used + $1
			WHERE tenant_id = $2
		`
		result, err := s.db.Pool().Exec(ctx, adminUpdateQuery, diffGB, task.TenantID)
		if err != nil {
			s.log.Warn("Failed to update admin.traffic_allocations", "error", err, "tenant_id", task.TenantID)
		} else {
			s.log.Info("Adjusted admin.traffic_allocations", 
				"tenant_id", task.TenantID, 
				"estimated_gb", float64(estimatedTrafficBytes)/(1024*1024*1024),
				"actual_gb", float64(actualTrafficBytes)/(1024*1024*1024),
				"diff_gb", diffGB, 
				"rows", result.RowsAffected())
		}
	}

	// 创建流量消费记录（记录实际流量，用于消费记录查询）
	actualTrafficGB := float64(actualTrafficBytes) / (1024 * 1024 * 1024)
	consumptionQuery := `
		INSERT INTO admin.traffic_consumptions (id, tenant_id, room_id, amount, duration, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, NOW())
	`
	_, err = s.db.Pool().Exec(ctx, consumptionQuery, task.TenantID, task.RoomID, actualTrafficGB, 0)
	if err != nil {
		s.log.Warn("Failed to create traffic consumption record", "error", err)
	}

	// 3. 更新租户 schema 下的流量记录（如果表存在）
	// 获取当前流量余额
	var beforeTraffic int64
	balanceQuery := fmt.Sprintf(`SELECT COALESCE(remaining_traffic, 0) FROM %s.tenant_traffic LIMIT 1`, schemaName)
	err = s.db.Pool().QueryRow(ctx, balanceQuery).Scan(&beforeTraffic)
	if err != nil {
		// 表可能不存在，跳过
		s.log.Debug("tenant_traffic table not found or empty", "schema", schemaName)
		return nil
	}

	afterTraffic := beforeTraffic - actualTrafficBytes
	if afterTraffic < 0 {
		afterTraffic = 0
	}

	// 插入流量日志
	logQuery := fmt.Sprintf(`
		INSERT INTO %s.site_traffic_log (type, traffic, before_traffic, after_traffic, memo, room_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`, schemaName)

	memo := fmt.Sprintf("直播流量消耗 - 场次:%s", task.GroupID)
	_, err = s.db.Pool().Exec(ctx, logQuery, "1", -actualTrafficBytes, beforeTraffic, afterTraffic, memo, task.RoomID)
	if err != nil {
		s.log.Warn("Failed to insert site_traffic_log", "error", err)
	}

	// 更新流量余额
	updateBalanceQuery := fmt.Sprintf(`
		UPDATE %s.tenant_traffic SET remaining_traffic = $1, used_traffic = used_traffic + $2, updated_at = NOW()
	`, schemaName)
	_, err = s.db.Pool().Exec(ctx, updateBalanceQuery, afterTraffic, actualTrafficBytes)
	if err != nil {
		s.log.Warn("Failed to update tenant_traffic balance", "error", err)
	}

	return nil
}

// markSyncFailed 标记同步失败
func (s *TrafficAutoSyncService) markSyncFailed(ctx context.Context, task *SyncTask, errMsg string) {
	// Validate tenant ID to prevent SQL injection
	if err := validateTenantID(task.TenantID); err != nil {
		s.log.Error("Invalid tenant ID in markSyncFailed", "error", err)
		return
	}

	schemaName := "tenant_" + task.TenantID
	updateQuery := fmt.Sprintf(`
		UPDATE %s.room_live_push_data
		SET sync_status = 3, sync_error = $1, synced_at = NOW()
		WHERE id = $2
	`, schemaName)

	_, err := s.db.Pool().Exec(ctx, updateQuery, errMsg, task.PushLogID)
	if err != nil {
		s.log.Error("Failed to mark sync failed", "error", err)
	}
}

// SyncHistoricalData 同步历史数据（用于补数据）
func (s *TrafficAutoSyncService) SyncHistoricalData(ctx context.Context, tenantID string, startDate, endDate time.Time) (int, error) {
	// Validate tenant ID to prevent SQL injection
	if err := validateTenantID(tenantID); err != nil {
		return 0, fmt.Errorf("invalid tenant ID: %w", err)
	}

	if s.liveClient == nil {
		if err := s.Initialize(ctx); err != nil {
			return 0, err
		}
	}

	schemaName := "tenant_" + tenantID

	// 查询未同步的历史记录
	query := fmt.Sprintf(`
		SELECT id, room_id, group_id, start_time, end_time
		FROM %s.room_live_push_data
		WHERE (sync_status IS NULL OR sync_status IN (0, 3))
		AND end_time > 0
		AND start_time >= $1 AND start_time <= $2
		ORDER BY id
	`, schemaName)

	rows, err := s.db.Pool().Query(ctx, query, startDate.Unix(), endDate.Unix())
	if err != nil {
		return 0, fmt.Errorf("failed to query historical data: %w", err)
	}
	defer rows.Close()

	synced := 0
	for rows.Next() {
		var id, roomID int64
		var groupID string
		var startTime, endTime int64

		if err := rows.Scan(&id, &roomID, &groupID, &startTime, &endTime); err != nil {
			continue
		}

		task := &SyncTask{
			TenantID:   tenantID,
			RoomID:     fmt.Sprintf("%d", roomID),
			StreamName: fmt.Sprintf("%s_%d", tenantID, roomID),
			GroupID:    groupID,
			StartTime:  time.Unix(startTime, 0),
			EndTime:    time.Unix(endTime, 0),
			PushLogID:  id,
		}

		if err := s.syncTrafficForTask(ctx, task); err != nil {
			s.log.Warn("Failed to sync historical record", "id", id, "error", err)
			continue
		}
		synced++

		// 避免请求过快
		time.Sleep(100 * time.Millisecond)
	}

	return synced, nil
}
