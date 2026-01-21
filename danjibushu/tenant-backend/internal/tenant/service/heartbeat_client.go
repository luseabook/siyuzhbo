package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/logger"
)

var (
	ErrHeartbeatFailed     = errors.New("heartbeat failed")
	ErrServiceDegraded     = errors.New("service is in degraded mode")
	ErrServiceStopped      = errors.New("service has been stopped due to heartbeat failures")
	ErrNotAuthenticated    = errors.New("tenant not authenticated")
)

// ServiceStatus represents the current status of the tenant service
type ServiceStatus int32

const (
	StatusNormal   ServiceStatus = iota // Normal operation
	StatusDegraded                      // Degraded mode - no new live/orders
	StatusStopped                       // Service stopped
)

func (s ServiceStatus) String() string {
	switch s {
	case StatusNormal:
		return "normal"
	case StatusDegraded:
		return "degraded"
	case StatusStopped:
		return "stopped"
	default:
		return "unknown"
	}
}

// HeartbeatClientConfig holds configuration for the heartbeat client
type HeartbeatClientConfig struct {
	AdminBaseURL      string        // Base URL of admin system
	TenantID          string        // Tenant ID
	SecretKey         string        // Tenant secret key
	HeartbeatInterval time.Duration // Interval between heartbeats (default 5 minutes)
	DegradeThreshold  int           // Number of consecutive failures before degradation (default 3)
	StopThreshold     int           // Number of consecutive failures before stopping (default 10)
	RequestTimeout    time.Duration // HTTP request timeout (default 30 seconds)
}

// HeartbeatClient manages heartbeat communication with admin system
// Implements Requirements 6.2, 6.3, 6.4:
// - 6.2: WHILE Tenant_System运行中 THEN Tenant_System SHALL 每5分钟向Admin_System发送心跳请求
// - 6.3: WHEN 心跳验证失败连续3次 THEN Tenant_System SHALL 进入降级模式，禁止新的直播和订单操作
// - 6.4: WHEN 心跳验证失败连续10次 THEN Tenant_System SHALL 停止所有服务并展示系统维护提示
type HeartbeatClient struct {
	config           HeartbeatClientConfig
	log              *logger.Logger
	httpClient       *http.Client
	
	// Authentication state
	token            string
	tokenExpiry      time.Time
	authenticated    bool
	
	// Heartbeat state
	consecutiveFailures int32
	status              int32 // ServiceStatus
	lastHeartbeat       time.Time
	lastConfig          *models.TenantServiceConfig
	
	// Control
	stopChan         chan struct{}
	running          bool
	mu               sync.RWMutex
	
	// Callbacks
	onStatusChange   func(oldStatus, newStatus ServiceStatus)
	onConfigUpdate   func(config *models.TenantServiceConfig)
}

// NewHeartbeatClient creates a new HeartbeatClient
func NewHeartbeatClient(config HeartbeatClientConfig, log *logger.Logger) *HeartbeatClient {
	// Set defaults
	if config.HeartbeatInterval == 0 {
		config.HeartbeatInterval = 5 * time.Minute
	}
	if config.DegradeThreshold == 0 {
		config.DegradeThreshold = 3
	}
	if config.StopThreshold == 0 {
		config.StopThreshold = 10
	}
	if config.RequestTimeout == 0 {
		config.RequestTimeout = 30 * time.Second
	}

	return &HeartbeatClient{
		config: config,
		log:    log,
		httpClient: &http.Client{
			Timeout: config.RequestTimeout,
		},
		stopChan: make(chan struct{}),
	}
}

// SetStatusChangeCallback sets a callback for status changes
func (c *HeartbeatClient) SetStatusChangeCallback(callback func(oldStatus, newStatus ServiceStatus)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onStatusChange = callback
}

// SetConfigUpdateCallback sets a callback for config updates
func (c *HeartbeatClient) SetConfigUpdateCallback(callback func(config *models.TenantServiceConfig)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onConfigUpdate = callback
}


// Start starts the heartbeat client
// First authenticates with admin system, then starts periodic heartbeats
func (c *HeartbeatClient) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return nil
	}
	c.running = true
	c.mu.Unlock()

	// Initial authentication (Requirement 6.1)
	if err := c.authenticate(ctx); err != nil {
		c.log.Error("Initial authentication failed", "error", err)
		return fmt.Errorf("authentication failed: %w", err)
	}

	// Start heartbeat loop
	go c.heartbeatLoop(ctx)

	c.log.Info("Heartbeat client started", "tenant_id", c.config.TenantID, "interval", c.config.HeartbeatInterval)
	return nil
}

// Stop stops the heartbeat client
func (c *HeartbeatClient) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if !c.running {
		return
	}
	
	close(c.stopChan)
	c.running = false
	c.log.Info("Heartbeat client stopped", "tenant_id", c.config.TenantID)
}

// GetStatus returns the current service status
func (c *HeartbeatClient) GetStatus() ServiceStatus {
	return ServiceStatus(atomic.LoadInt32(&c.status))
}

// GetConsecutiveFailures returns the number of consecutive heartbeat failures
func (c *HeartbeatClient) GetConsecutiveFailures() int {
	return int(atomic.LoadInt32(&c.consecutiveFailures))
}

// GetLastConfig returns the last received configuration
func (c *HeartbeatClient) GetLastConfig() *models.TenantServiceConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastConfig
}

// IsAuthenticated returns whether the client is authenticated
func (c *HeartbeatClient) IsAuthenticated() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.authenticated && time.Now().Before(c.tokenExpiry)
}

// CanCreateLive checks if new live streams can be created
// Returns false if service is degraded or stopped (Requirement 6.3)
func (c *HeartbeatClient) CanCreateLive() bool {
	status := c.GetStatus()
	return status == StatusNormal
}

// CanCreateOrder checks if new orders can be created
// Returns false if service is degraded or stopped (Requirement 6.3)
func (c *HeartbeatClient) CanCreateOrder() bool {
	status := c.GetStatus()
	return status == StatusNormal
}

// authenticate performs initial authentication with admin system
func (c *HeartbeatClient) authenticate(ctx context.Context) error {
	req := &models.VerifyTenantRequest{
		TenantID:  c.config.TenantID,
		SecretKey: c.config.SecretKey,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/tenant/verify", c.config.AdminBaseURL)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	var verifyResp models.VerifyTenantResponse
	if err := json.NewDecoder(resp.Body).Decode(&verifyResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if !verifyResp.Valid {
		return fmt.Errorf("verification failed: %s", verifyResp.Message)
	}

	c.mu.Lock()
	c.token = verifyResp.Token
	c.tokenExpiry = verifyResp.ExpiresAt
	c.authenticated = true
	c.lastConfig = verifyResp.Config
	c.mu.Unlock()

	// Notify config update
	if c.onConfigUpdate != nil && verifyResp.Config != nil {
		c.onConfigUpdate(verifyResp.Config)
	}

	c.log.Info("Authentication successful", "tenant_id", c.config.TenantID)
	return nil
}

// heartbeatLoop runs the periodic heartbeat
func (c *HeartbeatClient) heartbeatLoop(ctx context.Context) {
	ticker := time.NewTicker(c.config.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stopChan:
			return
		case <-ticker.C:
			c.sendHeartbeat(ctx)
		}
	}
}

// sendHeartbeat sends a single heartbeat to admin system
func (c *HeartbeatClient) sendHeartbeat(ctx context.Context) {
	c.mu.RLock()
	token := c.token
	c.mu.RUnlock()

	if token == "" {
		c.log.Warn("Cannot send heartbeat: not authenticated")
		c.handleHeartbeatFailure()
		return
	}

	req := &models.HeartbeatRequest{
		TenantID: c.config.TenantID,
		Token:    token,
		Status:   c.GetStatus().String(),
	}

	body, err := json.Marshal(req)
	if err != nil {
		c.log.Error("Failed to marshal heartbeat request", "error", err)
		c.handleHeartbeatFailure()
		return
	}

	url := fmt.Sprintf("%s/api/v1/tenant/heartbeat", c.config.AdminBaseURL)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		c.log.Error("Failed to create heartbeat request", "error", err)
		c.handleHeartbeatFailure()
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.log.Warn("Heartbeat request failed", "error", err)
		c.handleHeartbeatFailure()
		return
	}
	defer resp.Body.Close()

	var heartbeatResp models.HeartbeatResponse
	if err := json.NewDecoder(resp.Body).Decode(&heartbeatResp); err != nil {
		c.log.Warn("Failed to decode heartbeat response", "error", err)
		c.handleHeartbeatFailure()
		return
	}

	if !heartbeatResp.Valid {
		c.log.Warn("Heartbeat validation failed", "message", heartbeatResp.Message)
		c.handleHeartbeatFailure()
		return
	}

	// Heartbeat successful
	c.handleHeartbeatSuccess(heartbeatResp.ConfigUpdates)
}


// handleHeartbeatSuccess handles a successful heartbeat
func (c *HeartbeatClient) handleHeartbeatSuccess(config *models.TenantServiceConfig) {
	// Reset failure counter
	atomic.StoreInt32(&c.consecutiveFailures, 0)
	
	// Update last heartbeat time
	c.mu.Lock()
	c.lastHeartbeat = time.Now()
	if config != nil {
		c.lastConfig = config
	}
	c.mu.Unlock()

	// If we were degraded, restore to normal
	oldStatus := ServiceStatus(atomic.LoadInt32(&c.status))
	if oldStatus == StatusDegraded {
		c.setStatus(StatusNormal)
		c.log.Info("Service restored to normal after successful heartbeat")
	}

	// Notify config update
	if c.onConfigUpdate != nil && config != nil {
		c.onConfigUpdate(config)
	}

	c.log.Debug("Heartbeat successful", "tenant_id", c.config.TenantID)
}

// handleHeartbeatFailure handles a failed heartbeat
// Implements Requirements 6.3 and 6.4
func (c *HeartbeatClient) handleHeartbeatFailure() {
	failures := atomic.AddInt32(&c.consecutiveFailures, 1)
	
	c.log.Warn("Heartbeat failed", 
		"tenant_id", c.config.TenantID,
		"consecutive_failures", failures,
		"degrade_threshold", c.config.DegradeThreshold,
		"stop_threshold", c.config.StopThreshold,
	)

	// Check if we should degrade (Requirement 6.3)
	// WHEN 心跳验证失败连续3次 THEN Tenant_System SHALL 进入降级模式，禁止新的直播和订单操作
	if int(failures) >= c.config.DegradeThreshold && int(failures) < c.config.StopThreshold {
		currentStatus := ServiceStatus(atomic.LoadInt32(&c.status))
		if currentStatus == StatusNormal {
			c.setStatus(StatusDegraded)
			c.log.Warn("Service entering degraded mode - new live streams and orders are disabled",
				"consecutive_failures", failures,
			)
		}
	}

	// Check if we should stop (Requirement 6.4)
	// WHEN 心跳验证失败连续10次 THEN Tenant_System SHALL 停止所有服务并展示系统维护提示
	if int(failures) >= c.config.StopThreshold {
		currentStatus := ServiceStatus(atomic.LoadInt32(&c.status))
		if currentStatus != StatusStopped {
			c.setStatus(StatusStopped)
			c.log.Error("Service stopped due to heartbeat failures - displaying maintenance message",
				"consecutive_failures", failures,
			)
		}
	}
}

// setStatus updates the service status and triggers callback
func (c *HeartbeatClient) setStatus(newStatus ServiceStatus) {
	oldStatus := ServiceStatus(atomic.SwapInt32(&c.status, int32(newStatus)))
	
	if oldStatus != newStatus && c.onStatusChange != nil {
		c.onStatusChange(oldStatus, newStatus)
	}
}

// ForceReauthenticate forces re-authentication with admin system
// Useful when token is about to expire or after recovering from failures
func (c *HeartbeatClient) ForceReauthenticate(ctx context.Context) error {
	c.mu.Lock()
	c.authenticated = false
	c.token = ""
	c.mu.Unlock()

	return c.authenticate(ctx)
}

// GetStatusMessage returns a user-friendly message for the current status
func (c *HeartbeatClient) GetStatusMessage() string {
	status := c.GetStatus()
	switch status {
	case StatusNormal:
		return "服务正常运行"
	case StatusDegraded:
		return "服务降级中，暂时无法创建新的直播和订单"
	case StatusStopped:
		return "系统维护中，请稍后再试"
	default:
		return "未知状态"
	}
}

// HealthCheck returns health information about the heartbeat client
func (c *HeartbeatClient) HealthCheck() map[string]interface{} {
	c.mu.RLock()
	lastHeartbeat := c.lastHeartbeat
	authenticated := c.authenticated
	tokenExpiry := c.tokenExpiry
	c.mu.RUnlock()

	return map[string]interface{}{
		"tenant_id":            c.config.TenantID,
		"status":               c.GetStatus().String(),
		"consecutive_failures": c.GetConsecutiveFailures(),
		"authenticated":        authenticated,
		"token_expires_at":     tokenExpiry,
		"last_heartbeat":       lastHeartbeat,
		"can_create_live":      c.CanCreateLive(),
		"can_create_order":     c.CanCreateOrder(),
	}
}
