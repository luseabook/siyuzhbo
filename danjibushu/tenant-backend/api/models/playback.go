package models

import "time"

// PlaybackStatus represents the status of a playback
type PlaybackStatus string

const (
	PlaybackStatusProcessing PlaybackStatus = "processing" // Being generated
	PlaybackStatusReady      PlaybackStatus = "ready"      // Ready to view
	PlaybackStatusFailed     PlaybackStatus = "failed"     // Generation failed
	PlaybackStatusDeleted    PlaybackStatus = "deleted"    // Soft deleted
)

// PlaybackVisibility represents the visibility of a playback
type PlaybackVisibility string

const (
	PlaybackVisibilityPublic    PlaybackVisibility = "public"    // Public to all
	PlaybackVisibilityHidden    PlaybackVisibility = "hidden"    // Hidden from users
	PlaybackVisibilityWhitelist PlaybackVisibility = "whitelist" // Only specified users
)

// Playback represents a live room playback/recording
// Requirements 18.1, 18.2, 18.3, 18.4, 18.5: Playback management
type Playback struct {
	ID           string             `json:"id"`
	RoomID       string             `json:"room_id"`
	RoomName     string             `json:"room_name,omitempty"`
	Title        string             `json:"title"`
	Cover        string             `json:"cover,omitempty"`
	Description  string             `json:"description,omitempty"`
	VideoURL     string             `json:"video_url,omitempty"`
	Duration     int                `json:"duration"` // Duration in seconds
	FileSize     int64              `json:"file_size,omitempty"` // File size in bytes
	Status       PlaybackStatus     `json:"status"`
	Visibility   PlaybackVisibility `json:"visibility"`
	ViewCount    int                `json:"view_count"`
	LiveStartAt  *time.Time         `json:"live_start_at,omitempty"`
	LiveEndAt    *time.Time         `json:"live_end_at,omitempty"`
	ErrorMessage string             `json:"error_message,omitempty"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

// PlaybackFilter represents filter options for listing playbacks
type PlaybackFilter struct {
	RoomID     string             `json:"room_id"`
	Status     PlaybackStatus     `json:"status"`
	Visibility PlaybackVisibility `json:"visibility"`
	StartDate  *time.Time         `json:"start_date"`
	EndDate    *time.Time         `json:"end_date"`
	Keyword    string             `json:"keyword"` // Search in title
	Page       int                `json:"page"`
	PerPage    int                `json:"per_page"`
}

// PlaybackListResponse represents paginated playback list
type PlaybackListResponse struct {
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
	Data    []*Playback `json:"data"`
}

// CreatePlaybackRequest represents request to create a playback
// Requirements 18.1: Auto-generate playback after live ends
type CreatePlaybackRequest struct {
	RoomID      string     `json:"room_id" validate:"required"`
	Title       string     `json:"title"`
	Cover       string     `json:"cover"`
	Description string     `json:"description"`
	VideoURL    string     `json:"video_url"`
	Duration    int        `json:"duration"`
	FileSize    int64      `json:"file_size"`
	LiveStartAt *time.Time `json:"live_start_at"`
	LiveEndAt   *time.Time `json:"live_end_at"`
}

// UpdatePlaybackRequest represents request to update a playback
// Requirements 18.3: Edit playback title, cover, description
type UpdatePlaybackRequest struct {
	Title       *string             `json:"title"`
	Cover       *string             `json:"cover"`
	Description *string             `json:"description"`
	Visibility  *PlaybackVisibility `json:"visibility"`
}

// UpdatePlaybackStatusRequest represents request to update playback status
type UpdatePlaybackStatusRequest struct {
	Status       PlaybackStatus `json:"status" validate:"required"`
	VideoURL     string         `json:"video_url"`
	Duration     int            `json:"duration"`
	FileSize     int64          `json:"file_size"`
	ErrorMessage string         `json:"error_message"`
}

// SetPlaybackVisibilityRequest represents request to set playback visibility
// Requirements 18.5: Set playback visibility (public, hidden, whitelist)
type SetPlaybackVisibilityRequest struct {
	Visibility PlaybackVisibility `json:"visibility" validate:"required,oneof=public hidden whitelist"`
}

// PlaybackStatistics represents playback statistics
type PlaybackStatistics struct {
	TotalCount      int64 `json:"total_count"`
	ReadyCount      int64 `json:"ready_count"`
	ProcessingCount int64 `json:"processing_count"`
	FailedCount     int64 `json:"failed_count"`
	TotalViews      int64 `json:"total_views"`
	TotalDuration   int64 `json:"total_duration"` // Total duration in seconds
}
