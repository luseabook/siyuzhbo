package service

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/crypto"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

var (
	ErrPushURLRequestFailed   = errors.New("failed to request push URL from admin system")
	ErrPushURLExpired         = errors.New("push URL has expired")
	ErrPushURLNotFound        = errors.New("push URL not found")
	ErrRoomNotFound           = errors.New("live room not found")
	ErrRoomNotLive            = errors.New("live room is not in live status")
	ErrPushDisabled           = errors.New("push permission is disabled for this tenant")
	ErrInsufficientTraffic    = errors.New("insufficient traffic quota")
	ErrInsufficientBalance    = errors.New("insufficient prepaid balance")
	ErrStreamStatusCheckFailed = errors.New("failed to check stream status")
)

// PushStreamConfig holds configuration for push stream service
type PushStreamConfig struct {
	AdminBaseURL       string        // Base URL of admin system
	RequestTimeout     time.Duration // HTTP request timeout
	ExpiryWarningTime  time.Duration // Time before expiry to warn (default 5 minutes)
	StatusCheckInterval time.Duration // Interval for status checks (default 30 seconds)
	EncryptionKey      string        // Key used to decrypt LIVE config values stored in admin.system_configs
}

// PushStreamService handles push stream management for tenant system
// Implements Requirements 17.1, 17.2, 17.3, 17.4, 17.5
type PushStreamService struct {
	db             *database.PostgresPool
	liveRoomRepo   *repository.LiveRoomRepository
	log            *logger.Logger
	config         PushStreamConfig
	httpClient     *http.Client
	heartbeatClient *HeartbeatClient
	
	// Cache for push URLs
	pushURLCache   map[string]*models.PushURLInfo // roomID -> PushURLInfo
	cacheMu        sync.RWMutex
	
	// Stream status monitoring
	streamStatus   map[string]*models.StreamStatus // roomID -> StreamStatus
	statusMu       sync.RWMutex
	
	// Callbacks
	onExpiryWarning func(roomID string, expireTime time.Time)
	onStreamError   func(roomID string, err error)
}

// NewPushStreamService creates a new PushStreamService
func NewPushStreamService(
	db *database.PostgresPool,
	log *logger.Logger,
	config PushStreamConfig,
	heartbeatClient *HeartbeatClient,
) *PushStreamService {
	// Set defaults
	if config.RequestTimeout == 0 {
		config.RequestTimeout = 30 * time.Second
	}
	if config.ExpiryWarningTime == 0 {
		config.ExpiryWarningTime = 5 * time.Minute
	}
	if config.StatusCheckInterval == 0 {
		config.StatusCheckInterval = 30 * time.Second
	}

	return &PushStreamService{
		db:              db,
		liveRoomRepo:    repository.NewLiveRoomRepository(db),
		log:             log,
		config:          config,
		heartbeatClient: heartbeatClient,
		httpClient: &http.Client{
			Timeout: config.RequestTimeout,
		},
		pushURLCache: make(map[string]*models.PushURLInfo),
		streamStatus: make(map[string]*models.StreamStatus),
	}
}

// SetExpiryWarningCallback sets callback for push URL expiry warnings
func (s *PushStreamService) SetExpiryWarningCallback(callback func(roomID string, expireTime time.Time)) {
	s.onExpiryWarning = callback
}

// SetStreamErrorCallback sets callback for stream errors
func (s *PushStreamService) SetStreamErrorCallback(callback func(roomID string, err error)) {
	s.onStreamError = callback
}


// RequestPushURL requests a push URL from admin system for a live room
// Implements Requirements 17.1, 17.2:
// - 17.1: WHEN 运营人员请求推流地址 THEN Tenant_System SHALL 向Admin_System发送请求并获取带签名的推流地址
// - 17.2: WHEN 推流地址获取成功 THEN Tenant_System SHALL 展示推流地址和过期时间
func (s *PushStreamService) RequestPushURL(ctx context.Context, tenantID, roomID string) (*models.PushURLInfo, error) {
	// Check if heartbeat client is authenticated
	if s.heartbeatClient != nil && !s.heartbeatClient.IsAuthenticated() {
		return nil, ErrNotAuthenticated
	}

	// Check service status
	if s.heartbeatClient != nil && !s.heartbeatClient.CanCreateLive() {
		return nil, ErrServiceDegraded
	}

	// Verify room exists
	room, err := s.liveRoomRepo.GetByID(ctx, tenantID, roomID)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return nil, ErrRoomNotFound
		}
		return nil, fmt.Errorf("failed to get room: %w", err)
	}

	// Room should be in pending or live status to request push URL
	if room.Status == models.LiveRoomStatusEnded {
		return nil, fmt.Errorf("cannot request push URL for ended room")
	}

	// Get token from heartbeat client
	// Note: Token is managed internally by heartbeat client
	// The admin system validates based on tenant_id and internal token
	var token string
	// Token would be retrieved from heartbeat client's internal state
	// For now, we pass empty token and let admin system validate by tenant_id

	// Request push URL from admin system
	req := &models.PushURLRequest{
		TenantID: tenantID,
		RoomID:   roomID,
		Token:    token,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/live/push-url", s.config.AdminBaseURL)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		s.log.Error("Failed to request push URL", "error", err, "tenant_id", tenantID, "room_id", roomID)
		return nil, ErrPushURLRequestFailed
	}
	defer resp.Body.Close()

	// Handle error responses. The admin service reports permission and quota
	// failures with 403 or 402, so both statuses must be mapped here; matching
	// on substrings keeps this working when the admin wording changes slightly.
	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Message string `json:"message"`
		}
		json.NewDecoder(resp.Body).Decode(&errResp)

		switch resp.StatusCode {
		case http.StatusForbidden, http.StatusPaymentRequired:
			switch {
			case strings.Contains(errResp.Message, "push permission"):
				return nil, ErrPushDisabled
			case strings.Contains(errResp.Message, "traffic"):
				return nil, ErrInsufficientTraffic
			case strings.Contains(errResp.Message, "balance"):
				return nil, ErrInsufficientBalance
			}
		}
		return nil, fmt.Errorf("admin system returned error: %s", errResp.Message)
	}

	var pushURLResp models.GeneratePushURLResponse
	if err := json.NewDecoder(resp.Body).Decode(&pushURLResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Create PushURLInfo
	pushURLInfo := &models.PushURLInfo{
		RoomID:     roomID,
		PushURL:    pushURLResp.PushURL,
		PlayURL:    pushURLResp.PlayURL,
		RtsURL:     pushURLResp.RtsURL,
		StreamName: pushURLResp.StreamName,
		ExpireTime: pushURLResp.ExpireTime,
		ExpireIn:   pushURLResp.ExpireIn,
		CreatedAt:  time.Now(),
	}

	// Cache the push URL
	s.cacheMu.Lock()
	s.pushURLCache[roomID] = pushURLInfo
	s.cacheMu.Unlock()

	s.log.Info("Push URL obtained",
		"tenant_id", tenantID,
		"room_id", roomID,
		"stream_name", pushURLResp.StreamName,
		"expire_time", pushURLResp.ExpireTime)

	return pushURLInfo, nil
}

// GetCachedPushURL gets the cached push URL for a room
// First checks memory cache, then falls back to database
func (s *PushStreamService) GetCachedPushURL(roomID string) (*models.PushURLInfo, error) {
	// First check memory cache
	s.cacheMu.RLock()
	info, ok := s.pushURLCache[roomID]
	s.cacheMu.RUnlock()

	if ok {
		// Check if expired
		if time.Now().After(info.ExpireTime) {
			return nil, ErrPushURLExpired
		}
		return info, nil
	}

	// Fall back to database - query admin.push_url_logs
	// 只查询已有的字段，play_url 根据 stream_name 动态生成
	query := `
		SELECT push_url, stream_name, expire_time
		FROM admin.push_url_logs 
		WHERE room_id = $1 AND status = 'generated' AND expire_time > NOW()
		ORDER BY created_at DESC
		LIMIT 1
	`

	var pushURL string
	var streamName *string
	var expireTime time.Time

	err := s.db.Pool().QueryRow(context.Background(), query, roomID).Scan(&pushURL, &streamName, &expireTime)
	if err != nil {
		s.log.Error("Failed to get push URL from database", "room_id", roomID, "error", err)
		return nil, ErrPushURLNotFound
	}

	// Create PushURLInfo and cache it
	streamNameStr := ""
	if streamName != nil {
		streamNameStr = *streamName
	}

	// 从 admin.system_configs 获取直播配置
	liveConfig, err := s.getLiveConfig()
	if err != nil {
		s.log.Error("Failed to get live config", "error", err)
		return nil, fmt.Errorf("failed to get live config: %w", err)
	}

	// 根据 stream_name 动态生成带鉴权的播放地址
	playURLStr := ""
	rtsURLStr := ""
	if streamNameStr != "" && liveConfig.PlayDomain != "" && liveConfig.PlayAuthKey != "" {
		timestamp := expireTime.Unix()

		// HLS 播放地址鉴权
		hlsURI := fmt.Sprintf("/%s/%s.m3u8", liveConfig.AppName, streamNameStr)
		hlsAuthString := generateAliyunAuthKey(hlsURI, timestamp, liveConfig.PlayAuthKey)
		playURLStr = fmt.Sprintf("https://%s/%s/%s.m3u8?auth_key=%s", liveConfig.PlayDomain, liveConfig.AppName, streamNameStr, hlsAuthString)

		// RTS 播放地址鉴权
		rtsURI := fmt.Sprintf("/%s/%s", liveConfig.AppName, streamNameStr)
		rtsAuthString := generateAliyunAuthKey(rtsURI, timestamp, liveConfig.PlayAuthKey)
		rtsURLStr = fmt.Sprintf("artc://%s/%s/%s?auth_key=%s", liveConfig.PlayDomain, liveConfig.AppName, streamNameStr, rtsAuthString)
	}

	info = &models.PushURLInfo{
		RoomID:     roomID,
		PushURL:    pushURL,
		PlayURL:    playURLStr,
		RtsURL:     rtsURLStr,
		StreamName: streamNameStr,
		ExpireTime: expireTime,
		ExpireIn:   int(time.Until(expireTime).Seconds()),
		CreatedAt:  time.Now(),
	}

	s.log.Info("Got push URL from database",
		"room_id", roomID,
		"stream_name", streamNameStr,
		"play_url", playURLStr)

	// Cache in memory
	s.cacheMu.Lock()
	s.pushURLCache[roomID] = info
	s.cacheMu.Unlock()

	return info, nil
}

// liveConfigCache 直播配置缓存
type liveConfigCache struct {
	PlayDomain  string
	PlayAuthKey string
	AppName     string
}

// getLiveConfig 从数据库获取直播配置
func (s *PushStreamService) getLiveConfig() (*liveConfigCache, error) {
	query := `
		SELECT key, value FROM admin.system_configs 
		WHERE category = 'LIVE' AND key IN ('pull_domain', 'pull_auth_key', 'app_name')
	`

	rows, err := s.db.Pool().Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	config := &liveConfigCache{
		AppName: "live", // 默认值
	}

		for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			continue
		}
		switch key {
		case "pull_domain":
			config.PlayDomain = value
		case "pull_auth_key":
			config.PlayAuthKey = s.decryptIfPossible(value)
		case "app_name":
			config.AppName = value
		}
	}

	return config, nil
}

// decryptIfPossible returns the plaintext for a value that may be stored
// AES-encrypted. Plain values fail the auth tag check and are returned as-is,
// so this is safe for both encrypted and legacy plaintext configs.
func (s *PushStreamService) decryptIfPossible(value string) string {
	if value == "" || s.config.EncryptionKey == "" {
		return value
	}
	encryptor, err := crypto.NewEncryptor(s.config.EncryptionKey)
	if err != nil {
		return value
	}
	plain, err := encryptor.Decrypt(value)
	if err != nil {
		return value
	}
	return plain
}

// generateAliyunAuthKey generates Aliyun A-type authentication key
// Format: timestamp-rand-uid-md5hash
// md5hash = md5(URI-timestamp-rand-uid-key)
func generateAliyunAuthKey(uri string, timestamp int64, key string) string {
	rand := "0"
	uid := "0"
	// md5(URI-timestamp-rand-uid-key)
	hashStr := fmt.Sprintf("%s-%d-%s-%s-%s", uri, timestamp, rand, uid, key)
	hash := md5.Sum([]byte(hashStr))
	md5Str := hex.EncodeToString(hash[:])
	return fmt.Sprintf("%d-%s-%s-%s", timestamp, rand, uid, md5Str)
}

// RefreshPushURL refreshes the push URL for a room
// Implements Requirement 17.3:
// WHEN 推流地址即将过期 THEN Tenant_System SHALL 提前5分钟提醒并支持刷新获取新地址
func (s *PushStreamService) RefreshPushURL(ctx context.Context, tenantID, roomID string) (*models.PushURLInfo, error) {
	// Remove from cache first
	s.cacheMu.Lock()
	delete(s.pushURLCache, roomID)
	s.cacheMu.Unlock()

	// Request new push URL
	return s.RequestPushURL(ctx, tenantID, roomID)
}

// RenewPlayURL returns a playable URL for a live room, requesting a fresh
// signed URL from the admin service when the cached one has expired or is
// about to. Viewers stay in the room for longer than a single signed URL
// lives, so the client refreshes through this path before playback breaks.
func (s *PushStreamService) RenewPlayURL(ctx context.Context, tenantID, roomID string) (*models.PushURLInfo, error) {
	info, err := s.GetCachedPushURL(roomID)
	if err == nil && info != nil && info.PlayURL != "" {
		if time.Until(info.ExpireTime) > s.config.ExpiryWarningTime {
			return info, nil
		}
	}

	refreshed, err := s.RefreshPushURL(ctx, tenantID, roomID)
	if err != nil {
		if info != nil && info.PlayURL != "" {
			// Renewal failed but the previous signature is still valid.
			return info, nil
		}
		return nil, err
	}
	return refreshed, nil
}

// CheckPushURLExpiry checks if push URL is about to expire and triggers warning
// Implements Requirement 17.3
func (s *PushStreamService) CheckPushURLExpiry(roomID string) *models.PushURLExpiryStatus {
	s.cacheMu.RLock()
	info, ok := s.pushURLCache[roomID]
	s.cacheMu.RUnlock()

	if !ok {
		return &models.PushURLExpiryStatus{
			RoomID:    roomID,
			HasURL:    false,
			IsExpired: true,
		}
	}

	now := time.Now()
	timeUntilExpiry := info.ExpireTime.Sub(now)
	isExpired := timeUntilExpiry <= 0
	isExpiringSoon := timeUntilExpiry > 0 && timeUntilExpiry <= s.config.ExpiryWarningTime

	status := &models.PushURLExpiryStatus{
		RoomID:         roomID,
		HasURL:         true,
		ExpireTime:     info.ExpireTime,
		TimeRemaining:  int(timeUntilExpiry.Seconds()),
		IsExpired:      isExpired,
		IsExpiringSoon: isExpiringSoon,
	}

	// Trigger warning callback if expiring soon
	if isExpiringSoon && s.onExpiryWarning != nil {
		s.onExpiryWarning(roomID, info.ExpireTime)
	}

	return status
}

// GetPushURLLogs gets push URL logs for a room
// Implements Requirement 17.5:
// WHEN 运营人员查看推流日志 THEN Tenant_System SHALL 展示推流地址生成记录、使用记录、流量消耗
func (s *PushStreamService) GetPushURLLogs(ctx context.Context, tenantID, roomID string, page, perPage int) (*models.PushURLLogListResponse, error) {
	// This would typically query from local storage or request from admin system
	// For now, we'll request from admin system
	
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	// In a real implementation, this would call admin API to get logs
	// For now, return empty response
	return &models.PushURLLogListResponse{
		Total:   0,
		Page:    page,
		PerPage: perPage,
		Data:    []*models.PushURLLog{},
	}, nil
}


// StartStreamMonitoring starts monitoring stream status for a room
// Implements Requirement 17.4:
// WHILE 直播进行中 THEN Tenant_System SHALL 每30秒检查推流状态，异常时发送告警
func (s *PushStreamService) StartStreamMonitoring(ctx context.Context, tenantID, roomID string) error {
	// Initialize stream status
	s.statusMu.Lock()
	s.streamStatus[roomID] = &models.StreamStatus{
		RoomID:      roomID,
		IsStreaming: false,
		LastCheck:   time.Now(),
	}
	s.statusMu.Unlock()

	// Start monitoring goroutine
	go s.monitorStream(ctx, tenantID, roomID)

	s.log.Info("Stream monitoring started", "tenant_id", tenantID, "room_id", roomID)
	return nil
}

// StopStreamMonitoring stops monitoring stream status for a room
func (s *PushStreamService) StopStreamMonitoring(roomID string) {
	s.statusMu.Lock()
	delete(s.streamStatus, roomID)
	s.statusMu.Unlock()

	s.log.Info("Stream monitoring stopped", "room_id", roomID)
}

// GetStreamStatus gets the current stream status for a room.
// The room row lives in the tenant schema, not in an admin schema.
func (s *PushStreamService) GetStreamStatus(ctx context.Context, tenantID, roomID string) (*models.StreamStatus, error) {
	// 首先检查内存中的监控状态
	s.statusMu.RLock()
	status, ok := s.streamStatus[roomID]
	s.statusMu.RUnlock()

	if ok && status != nil {
		return status, nil
	}

	// 在租户 schema 的连接上查询，避免自行拼接标识符
	conn, err := s.db.WithSchema(ctx, database.GetSchemaName(tenantID))
	if err != nil {
		return &models.StreamStatus{RoomID: roomID, LastCheck: time.Now()}, nil
	}
	defer conn.Release()

	var roomStatus string
	var startedAt *time.Time
	err = conn.QueryRow(ctx, `SELECT status, started_at AT TIME ZONE current_setting('TimeZone') FROM live_rooms WHERE id = $1`, roomID).Scan(&roomStatus, &startedAt)
	if err != nil {
		// 直播间不存在，返回默认状态
		return &models.StreamStatus{
			RoomID:      roomID,
			IsStreaming: false,
			LastCheck:   time.Now(),
		}, nil
	}

	isStreaming := roomStatus == "live" || roomStatus == "pushing"
	result := &models.StreamStatus{
		RoomID:      roomID,
		IsStreaming: isStreaming,
		StartTime:   startedAt,
		LastCheck:   time.Now(),
	}
	if startedAt != nil && isStreaming {
		if d := int(time.Since(*startedAt).Seconds()); d > 0 {
			result.Duration = d
		}
	}

	return result, nil
}

// monitorStream monitors stream status periodically
func (s *PushStreamService) monitorStream(ctx context.Context, tenantID, roomID string) {
	ticker := time.NewTicker(s.config.StatusCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Check if still monitoring
			s.statusMu.RLock()
			_, monitoring := s.streamStatus[roomID]
			s.statusMu.RUnlock()
			if !monitoring {
				return
			}

			// Check stream status
			s.checkStreamStatus(ctx, tenantID, roomID)

			// Also check push URL expiry
			expiryStatus := s.CheckPushURLExpiry(roomID)
			if expiryStatus.IsExpiringSoon {
				s.log.Warn("Push URL expiring soon",
					"room_id", roomID,
					"expire_time", expiryStatus.ExpireTime,
					"time_remaining", expiryStatus.TimeRemaining)
			}
		}
	}
}

// checkStreamStatus checks the current stream status
func (s *PushStreamService) checkStreamStatus(ctx context.Context, tenantID, roomID string) {
	// In a real implementation, this would:
	// 1. Call Aliyun Live API to check stream status
	// 2. Check stream health metrics (bitrate, frame rate, etc.)
	// For now, we'll simulate by checking if push URL exists and is valid

	s.cacheMu.RLock()
	pushInfo, hasPushURL := s.pushURLCache[roomID]
	s.cacheMu.RUnlock()

	now := time.Now()
	status := &models.StreamStatus{
		RoomID:    roomID,
		LastCheck: now,
	}

	if !hasPushURL {
		status.IsStreaming = false
		status.Error = "no push URL configured"
	} else if now.After(pushInfo.ExpireTime) {
		status.IsStreaming = false
		status.Error = "push URL expired"
	} else {
		// In production, would check actual stream status from Aliyun
		// For now, assume streaming if push URL is valid
		status.IsStreaming = true
		status.StreamName = pushInfo.StreamName
	}

	// Update status
	s.statusMu.Lock()
	oldStatus := s.streamStatus[roomID]
	s.streamStatus[roomID] = status
	s.statusMu.Unlock()

	// Check for status changes and trigger alerts
	if oldStatus != nil && oldStatus.IsStreaming && !status.IsStreaming {
		s.log.Warn("Stream stopped",
			"room_id", roomID,
			"error", status.Error)
		
		if s.onStreamError != nil {
			s.onStreamError(roomID, fmt.Errorf("stream stopped: %s", status.Error))
		}
	}
}

// ReportStreamMetrics reports stream metrics (called by external monitoring)
func (s *PushStreamService) ReportStreamMetrics(roomID string, metrics *models.StreamMetrics) {
	s.statusMu.Lock()
	defer s.statusMu.Unlock()

	status, ok := s.streamStatus[roomID]
	if !ok {
		return
	}

	status.Metrics = metrics
	status.LastCheck = time.Now()

	// Check for anomalies
	if metrics.Bitrate < 100 { // Very low bitrate
		s.log.Warn("Low stream bitrate detected",
			"room_id", roomID,
			"bitrate", metrics.Bitrate)
	}
	if metrics.FrameRate < 10 { // Very low frame rate
		s.log.Warn("Low stream frame rate detected",
			"room_id", roomID,
			"frame_rate", metrics.FrameRate)
	}
}

// ClearCache clears the push URL cache for a room
func (s *PushStreamService) ClearCache(roomID string) {
	s.cacheMu.Lock()
	delete(s.pushURLCache, roomID)
	s.cacheMu.Unlock()
}

// ClearAllCache clears all push URL cache
func (s *PushStreamService) ClearAllCache() {
	s.cacheMu.Lock()
	s.pushURLCache = make(map[string]*models.PushURLInfo)
	s.cacheMu.Unlock()
}
