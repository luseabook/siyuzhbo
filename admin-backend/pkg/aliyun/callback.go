// Package aliyun provides stream callback handling for Aliyun Live service.
// Validates: Requirements 16.3, 16.4
package aliyun

import (
	"encoding/json"
	"fmt"
	"time"
)

// StreamEventType represents the type of stream event
type StreamEventType string

const (
	// StreamEventPublish is triggered when a stream starts publishing
	StreamEventPublish StreamEventType = "publish"
	// StreamEventPublishDone is triggered when a stream stops publishing
	StreamEventPublishDone StreamEventType = "publish_done"
	// StreamEventRecordDone is triggered when recording is complete
	StreamEventRecordDone StreamEventType = "record_done"
	// StreamEventSnapshotDone is triggered when snapshot is complete
	StreamEventSnapshotDone StreamEventType = "snapshot_done"
)

// StreamCallback represents a stream status callback from Aliyun
// Validates: Requirements 16.3 - receive stream status callback
type StreamCallback struct {
	Action    string `json:"action"`     // Event action: publish, publish_done, record_done
	App       string `json:"app"`        // Application name
	Appname   string `json:"appname"`    // Application name (alternative field)
	ID        string `json:"id"`         // Stream ID
	IP        string `json:"ip"`         // Client IP
	Node      string `json:"node"`       // CDN node
	Stream    string `json:"stream"`     // Stream name
	Time      string `json:"time"`       // Event timestamp
	RecordURL string `json:"record_url"` // Recording URL (for record_done)
	Duration  int    `json:"duration"`   // Recording duration in seconds
	Height    int    `json:"height"`     // Video height
	Width     int    `json:"width"`      // Video width
}

// RoomStatus represents the status of a live room
type RoomStatus string

const (
	RoomStatusIdle    RoomStatus = "idle"    // Room is idle, not streaming
	RoomStatusLive    RoomStatus = "live"    // Room is currently live
	RoomStatusEnded   RoomStatus = "ended"   // Stream has ended
	RoomStatusError   RoomStatus = "error"   // Stream error
)

// RoomStatusUpdate represents a room status update
type RoomStatusUpdate struct {
	RoomID      string     `json:"room_id"`
	TenantID    string     `json:"tenant_id"`
	StreamName  string     `json:"stream_name"`
	Status      RoomStatus `json:"status"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	EndedAt     *time.Time `json:"ended_at,omitempty"`
	RecordURL   string     `json:"record_url,omitempty"`
	Duration    int        `json:"duration,omitempty"`
	ClientIP    string     `json:"client_ip,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CallbackHandler handles stream callbacks
type CallbackHandler struct {
	onPublish     func(*StreamCallback, *RoomStatusUpdate) error
	onPublishDone func(*StreamCallback, *RoomStatusUpdate) error
	onRecordDone  func(*StreamCallback, *RoomStatusUpdate) error
}

// CallbackHandlerOption is a function that configures a CallbackHandler
type CallbackHandlerOption func(*CallbackHandler)

// WithOnPublish sets the handler for publish events
func WithOnPublish(handler func(*StreamCallback, *RoomStatusUpdate) error) CallbackHandlerOption {
	return func(h *CallbackHandler) {
		h.onPublish = handler
	}
}

// WithOnPublishDone sets the handler for publish_done events
func WithOnPublishDone(handler func(*StreamCallback, *RoomStatusUpdate) error) CallbackHandlerOption {
	return func(h *CallbackHandler) {
		h.onPublishDone = handler
	}
}

// WithOnRecordDone sets the handler for record_done events
func WithOnRecordDone(handler func(*StreamCallback, *RoomStatusUpdate) error) CallbackHandlerOption {
	return func(h *CallbackHandler) {
		h.onRecordDone = handler
	}
}

// NewCallbackHandler creates a new callback handler
func NewCallbackHandler(opts ...CallbackHandlerOption) *CallbackHandler {
	h := &CallbackHandler{}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// HandleCallback processes a stream callback
// Validates: Requirements 16.3, 16.4 - handle publish and publish_done events
func (h *CallbackHandler) HandleCallback(callback *StreamCallback) (*RoomStatusUpdate, error) {
	if callback == nil {
		return nil, fmt.Errorf("callback is nil")
	}

	// Parse stream name to get tenant and room IDs
	tenantID, roomID, err := ParseStreamName(callback.Stream)
	if err != nil {
		// If parsing fails, use stream name as room ID
		tenantID = ""
		roomID = callback.Stream
	}

	// Create status update
	update := &RoomStatusUpdate{
		RoomID:     roomID,
		TenantID:   tenantID,
		StreamName: callback.Stream,
		ClientIP:   callback.IP,
		UpdatedAt:  time.Now(),
	}

	// Process based on event type
	eventType := StreamEventType(callback.Action)
	switch eventType {
	case StreamEventPublish:
		// Stream started - update room status to live
		// Validates: Requirements 16.3 - receive stream status callback from Aliyun
		now := time.Now()
		update.Status = RoomStatusLive
		update.StartedAt = &now
		if h.onPublish != nil {
			if err := h.onPublish(callback, update); err != nil {
				return update, err
			}
		}

	case StreamEventPublishDone:
		// Stream ended - update room status to ended
		// Validates: Requirements 16.4 - receive stream disconnect callback and update room status
		now := time.Now()
		update.Status = RoomStatusEnded
		update.EndedAt = &now
		if h.onPublishDone != nil {
			if err := h.onPublishDone(callback, update); err != nil {
				return update, err
			}
		}

	case StreamEventRecordDone:
		// Recording complete
		update.RecordURL = callback.RecordURL
		update.Duration = callback.Duration
		if h.onRecordDone != nil {
			if err := h.onRecordDone(callback, update); err != nil {
				return update, err
			}
		}

	default:
		return update, fmt.Errorf("unknown event type: %s", callback.Action)
	}

	return update, nil
}

// ParseCallbackJSON parses a JSON callback payload
func ParseCallbackJSON(data []byte) (*StreamCallback, error) {
	var callback StreamCallback
	if err := json.Unmarshal(data, &callback); err != nil {
		return nil, fmt.Errorf("failed to parse callback: %w", err)
	}
	return &callback, nil
}

// GetEventType returns the event type from a callback
func GetEventType(callback *StreamCallback) StreamEventType {
	return StreamEventType(callback.Action)
}

// IsPublishEvent checks if the callback is a publish event
func IsPublishEvent(callback *StreamCallback) bool {
	return callback.Action == string(StreamEventPublish)
}

// IsPublishDoneEvent checks if the callback is a publish_done event
func IsPublishDoneEvent(callback *StreamCallback) bool {
	return callback.Action == string(StreamEventPublishDone)
}

// IsRecordDoneEvent checks if the callback is a record_done event
func IsRecordDoneEvent(callback *StreamCallback) bool {
	return callback.Action == string(StreamEventRecordDone)
}

// GetAppName returns the application name from a callback
func GetAppName(callback *StreamCallback) string {
	if callback.App != "" {
		return callback.App
	}
	return callback.Appname
}

// ToJSON converts a RoomStatusUpdate to JSON
func (u *RoomStatusUpdate) ToJSON() ([]byte, error) {
	return json.Marshal(u)
}
