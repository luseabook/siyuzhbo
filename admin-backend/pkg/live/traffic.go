// Package live provides traffic consumption tracking for live streams.
// Validates: Requirements 19.1, 19.2
package live

import (
	"fmt"
	"sync"
	"time"
)

// TrafficConfig holds traffic tracking configuration
type TrafficConfig struct {
	RecordInterval time.Duration // Interval for recording consumption (default: 1 minute)
	AlertThreshold float64       // Alert when quota reaches this percentage (default: 80%)
}

// DefaultTrafficConfig returns default traffic configuration
var DefaultTrafficConfig = TrafficConfig{
	RecordInterval: 1 * time.Minute,
	AlertThreshold: 0.8, // 80%
}

// TrafficConsumption represents a traffic consumption record
type TrafficConsumption struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	RoomID    string    `json:"room_id"`
	Bytes     int64     `json:"bytes"`
	Duration  int       `json:"duration"` // seconds
	CreatedAt time.Time `json:"created_at"`
}

// TrafficQuota represents a tenant's traffic quota
type TrafficQuota struct {
	TenantID   string  `json:"tenant_id"`
	TotalQuota float64 `json:"total_quota"` // GB
	UsedQuota  float64 `json:"used_quota"`  // GB
	AlertAt    float64 `json:"alert_at"`    // Alert threshold percentage
}

// TrafficService manages traffic consumption
type TrafficService struct {
	config TrafficConfig
	quotas map[string]*TrafficQuota
	mu     sync.RWMutex
}

// NewTrafficService creates a new traffic service
func NewTrafficService(config *TrafficConfig) *TrafficService {
	if config == nil {
		config = &DefaultTrafficConfig
	}
	return &TrafficService{
		config: *config,
		quotas: make(map[string]*TrafficQuota),
	}
}

// RecordConsumption records traffic consumption
// Validates: Requirements 19.1 - record traffic consumption per minute
func (s *TrafficService) RecordConsumption(tenantID, roomID string, bytes int64) (*TrafficConsumption, error) {
	record := &TrafficConsumption{
		ID:        fmt.Sprintf("tc_%s_%d", tenantID, time.Now().UnixNano()),
		TenantID:  tenantID,
		RoomID:    roomID,
		Bytes:     bytes,
		Duration:  60, // 1 minute
		CreatedAt: time.Now(),
	}

	// Deduct from quota
	s.mu.Lock()
	defer s.mu.Unlock()

	if quota, exists := s.quotas[tenantID]; exists {
		quota.UsedQuota += float64(bytes) / (1024 * 1024 * 1024) // Convert to GB
	}

	return record, nil
}

// CheckQuota checks the remaining quota for a tenant
// Validates: Requirements 19.2 - deduct from tenant's allocated quota
func (s *TrafficService) CheckQuota(tenantID string) (*TrafficQuota, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	quota, exists := s.quotas[tenantID]
	if !exists {
		return nil, fmt.Errorf("quota not found for tenant: %s", tenantID)
	}
	return quota, nil
}

// SetQuota sets the quota for a tenant
func (s *TrafficService) SetQuota(tenantID string, totalQuota float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.quotas[tenantID] = &TrafficQuota{
		TenantID:   tenantID,
		TotalQuota: totalQuota,
		UsedQuota:  0,
		AlertAt:    s.config.AlertThreshold,
	}
}

// IsQuotaExhausted checks if a tenant's quota is exhausted
// Validates: Requirements 19.4 - prevent new stream creation when quota exhausted
func (s *TrafficService) IsQuotaExhausted(tenantID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	quota, exists := s.quotas[tenantID]
	if !exists {
		return false
	}
	return quota.UsedQuota >= quota.TotalQuota
}

// ShouldAlert checks if a quota alert should be sent
// Validates: Requirements 19.3 - send warning at 80% quota
func (s *TrafficService) ShouldAlert(tenantID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	quota, exists := s.quotas[tenantID]
	if !exists {
		return false
	}
	return quota.UsedQuota/quota.TotalQuota >= quota.AlertAt
}

// GetConfig returns the service configuration
func (s *TrafficService) GetConfig() TrafficConfig {
	return s.config
}
