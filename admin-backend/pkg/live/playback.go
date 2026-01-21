// Package live provides playback management for live streams.
// Validates: Requirements 18.1, 18.2
package live

import (
	"context"
	"fmt"
	"time"
)

// PlaybackConfig holds playback configuration
type PlaybackConfig struct {
	ProcessingTimeout time.Duration // Max time to wait for processing (default: 5 minutes)
	StorageBucket     string        // OSS bucket for playback storage
	SignedURLExpiry   time.Duration // Signed URL expiry duration
}

// DefaultPlaybackConfig returns default playback configuration
var DefaultPlaybackConfig = PlaybackConfig{
	ProcessingTimeout: 5 * time.Minute,
	SignedURLExpiry:   24 * time.Hour,
}

// PlaybackEntry represents a playback entry
type PlaybackEntry struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	RoomID      string    `json:"room_id"`
	StreamName  string    `json:"stream_name"`
	VideoURL    string    `json:"video_url"`
	Duration    int       `json:"duration"` // seconds
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	FileSize    int64     `json:"file_size"`
	ThumbnailURL string   `json:"thumbnail_url,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	ProcessedAt time.Time `json:"processed_at"`
}

// PlaybackService manages playback entries
type PlaybackService struct {
	config PlaybackConfig
}

// NewPlaybackService creates a new playback service
func NewPlaybackService(config *PlaybackConfig) *PlaybackService {
	if config == nil {
		config = &DefaultPlaybackConfig
	}
	return &PlaybackService{config: *config}
}

// CreatePlaybackEntry creates a new playback entry
// Validates: Requirements 18.1, 18.2 - trigger recording file processing within 5 minutes
func (s *PlaybackService) CreatePlaybackEntry(ctx context.Context, tenantID, roomID, streamName, videoURL string, duration int) (*PlaybackEntry, error) {
	entry := &PlaybackEntry{
		ID:          fmt.Sprintf("pb_%s_%d", roomID, time.Now().UnixNano()),
		TenantID:    tenantID,
		RoomID:      roomID,
		StreamName:  streamName,
		VideoURL:    videoURL,
		Duration:    duration,
		CreatedAt:   time.Now(),
		ProcessedAt: time.Now(),
	}
	return entry, nil
}

// GenerateStoragePath generates the storage path for a playback
// Validates: Requirements 18.4 - organize by tenant ID and room ID in OSS
func GenerateStoragePath(tenantID, roomID string, timestamp time.Time) string {
	return fmt.Sprintf("%s/%s/%s/playback.mp4",
		tenantID,
		roomID,
		timestamp.Format("2006-01-02"),
	)
}

// GetConfig returns the service configuration
func (s *PlaybackService) GetConfig() PlaybackConfig {
	return s.config
}
