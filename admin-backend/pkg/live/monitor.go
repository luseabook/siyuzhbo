// Package live provides live stream monitoring functionality.
// Validates: Requirements 17.1, 17.4
package live

import (
	"context"
	"sync"
	"time"
)

// MonitorConfig holds stream monitor configuration
type MonitorConfig struct {
	CheckInterval      time.Duration // Health check interval (default: 30s)
	BitrateThreshold   int64         // Minimum bitrate threshold (bps)
	FrameRateThreshold float64       // Minimum frame rate threshold (fps)
	DisconnectTimeout  time.Duration // Disconnect alert timeout
}

// DefaultMonitorConfig returns default monitor configuration
// Validates: Requirements 17.1 - monitor stream health every 30 seconds
var DefaultMonitorConfig = MonitorConfig{
	CheckInterval:      30 * time.Second,
	BitrateThreshold:   500000,  // 500kbps
	FrameRateThreshold: 15,      // 15fps
	DisconnectTimeout:  60 * time.Second,
}

// StreamHealth represents the health status of a stream
// Validates: Requirements 17.4 - collect metrics including bitrate, frame rate, and viewer count
type StreamHealth struct {
	StreamName   string    `json:"stream_name"`
	TenantID     string    `json:"tenant_id"`
	RoomID       string    `json:"room_id"`
	Status       string    `json:"status"`       // pushing, idle, error
	Bitrate      int64     `json:"bitrate"`      // bps
	FrameRate    float64   `json:"frame_rate"`   // fps
	ViewerCount  int       `json:"viewer_count"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	StartTime    time.Time `json:"start_time"`
	LastCheckAt  time.Time `json:"last_check_at"`
	ErrorMessage string    `json:"error_message,omitempty"`
}

// AlertType represents the type of stream alert
type AlertType string

const (
	AlertLowBitrate      AlertType = "low_bitrate"
	AlertLowFrameRate    AlertType = "low_frame_rate"
	AlertStreamDisconnect AlertType = "stream_disconnect"
	AlertStreamError     AlertType = "stream_error"
)

// StreamAlert represents a stream alert
type StreamAlert struct {
	Type       AlertType `json:"type"`
	StreamName string    `json:"stream_name"`
	TenantID   string    `json:"tenant_id"`
	RoomID     string    `json:"room_id"`
	Message    string    `json:"message"`
	Value      float64   `json:"value,omitempty"`
	Threshold  float64   `json:"threshold,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// AlertHandler is a function that handles stream alerts
type AlertHandler func(*StreamAlert)

// HealthChecker is a function that checks stream health
type HealthChecker func(ctx context.Context, streamName string) (*StreamHealth, error)

// StreamMonitor monitors live stream health
type StreamMonitor struct {
	config       MonitorConfig
	streams      map[string]*monitoredStream
	mu           sync.RWMutex
	healthCheck  HealthChecker
	alertHandler AlertHandler
	stopCh       chan struct{}
	wg           sync.WaitGroup
}

type monitoredStream struct {
	streamName string
	tenantID   string
	roomID     string
	lastHealth *StreamHealth
	cancelFunc context.CancelFunc
}

// NewStreamMonitor creates a new stream monitor
func NewStreamMonitor(config *MonitorConfig, healthCheck HealthChecker, alertHandler AlertHandler) *StreamMonitor {
	if config == nil {
		config = &DefaultMonitorConfig
	}
	return &StreamMonitor{
		config:       *config,
		streams:      make(map[string]*monitoredStream),
		healthCheck:  healthCheck,
		alertHandler: alertHandler,
		stopCh:       make(chan struct{}),
	}
}

// StartMonitoring starts monitoring a stream
// Validates: Requirements 17.1 - monitor stream health via Aliyun API every 30 seconds
func (m *StreamMonitor) StartMonitoring(streamName, tenantID, roomID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if already monitoring
	if _, exists := m.streams[streamName]; exists {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	stream := &monitoredStream{
		streamName: streamName,
		tenantID:   tenantID,
		roomID:     roomID,
		cancelFunc: cancel,
	}
	m.streams[streamName] = stream

	m.wg.Add(1)
	go m.monitorStream(ctx, stream)
}

// StopMonitoring stops monitoring a stream
func (m *StreamMonitor) StopMonitoring(streamName string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if stream, exists := m.streams[streamName]; exists {
		stream.cancelFunc()
		delete(m.streams, streamName)
	}
}

// monitorStream monitors a single stream
func (m *StreamMonitor) monitorStream(ctx context.Context, stream *monitoredStream) {
	defer m.wg.Done()

	ticker := time.NewTicker(m.config.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.checkStreamHealth(ctx, stream)
		}
	}
}

// checkStreamHealth checks the health of a stream
func (m *StreamMonitor) checkStreamHealth(ctx context.Context, stream *monitoredStream) {
	if m.healthCheck == nil {
		return
	}

	health, err := m.healthCheck(ctx, stream.streamName)
	if err != nil {
		m.sendAlert(&StreamAlert{
			Type:       AlertStreamError,
			StreamName: stream.streamName,
			TenantID:   stream.tenantID,
			RoomID:     stream.roomID,
			Message:    err.Error(),
			CreatedAt:  time.Now(),
		})
		return
	}

	stream.lastHealth = health
	m.checkAlertConditions(stream, health)
}

// checkAlertConditions checks if any alert conditions are met
// Validates: Requirements 17.2, 17.3 - bitrate and disconnect alerts
func (m *StreamMonitor) checkAlertConditions(stream *monitoredStream, health *StreamHealth) {
	// Check bitrate
	if health.Bitrate > 0 && health.Bitrate < m.config.BitrateThreshold {
		m.sendAlert(&StreamAlert{
			Type:       AlertLowBitrate,
			StreamName: stream.streamName,
			TenantID:   stream.tenantID,
			RoomID:     stream.roomID,
			Message:    "Stream bitrate is below threshold",
			Value:      float64(health.Bitrate),
			Threshold:  float64(m.config.BitrateThreshold),
			CreatedAt:  time.Now(),
		})
	}

	// Check frame rate
	if health.FrameRate > 0 && health.FrameRate < m.config.FrameRateThreshold {
		m.sendAlert(&StreamAlert{
			Type:       AlertLowFrameRate,
			StreamName: stream.streamName,
			TenantID:   stream.tenantID,
			RoomID:     stream.roomID,
			Message:    "Stream frame rate is below threshold",
			Value:      health.FrameRate,
			Threshold:  m.config.FrameRateThreshold,
			CreatedAt:  time.Now(),
		})
	}

	// Check for disconnect
	if health.Status == "idle" || health.Status == "error" {
		m.sendAlert(&StreamAlert{
			Type:       AlertStreamDisconnect,
			StreamName: stream.streamName,
			TenantID:   stream.tenantID,
			RoomID:     stream.roomID,
			Message:    health.ErrorMessage,
			CreatedAt:  time.Now(),
		})
	}
}

// sendAlert sends an alert to the handler
func (m *StreamMonitor) sendAlert(alert *StreamAlert) {
	if m.alertHandler != nil {
		m.alertHandler(alert)
	}
}

// GetStreamHealth returns the last known health of a stream
func (m *StreamMonitor) GetStreamHealth(streamName string) *StreamHealth {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if stream, exists := m.streams[streamName]; exists {
		return stream.lastHealth
	}
	return nil
}

// GetMonitoredStreams returns a list of monitored stream names
func (m *StreamMonitor) GetMonitoredStreams() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	streams := make([]string, 0, len(m.streams))
	for name := range m.streams {
		streams = append(streams, name)
	}
	return streams
}

// GetConfig returns the monitor configuration
func (m *StreamMonitor) GetConfig() MonitorConfig {
	return m.config
}

// Stop stops all monitoring
func (m *StreamMonitor) Stop() {
	close(m.stopCh)
	m.mu.Lock()
	for _, stream := range m.streams {
		stream.cancelFunc()
	}
	m.streams = make(map[string]*monitoredStream)
	m.mu.Unlock()
	m.wg.Wait()
}

// IsMonitoring checks if a stream is being monitored
func (m *StreamMonitor) IsMonitoring(streamName string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, exists := m.streams[streamName]
	return exists
}

// GetMonitoredStreamCount returns the number of monitored streams
func (m *StreamMonitor) GetMonitoredStreamCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.streams)
}
