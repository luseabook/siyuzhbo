package aliyun

import (
	"encoding/json"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 19: Stream Callback Processing**
// **Validates: Requirements 16.3, 16.4**
// For any stream status callback, the system should update room status correctly based on event type.
func TestStreamCallbackProcessing_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for stream names
	streamNameGen := gen.RegexMatch(`tenant_[a-z0-9]{1,10}_room_[a-z0-9]{1,10}`)

	// Generator for IP addresses
	ipGen := gen.RegexMatch(`192\.168\.\d{1,3}\.\d{1,3}`)

	// Property: Publish event sets status to live
	properties.Property("publish event sets status to live", prop.ForAll(
		func(streamName, ip string) bool {
			handler := NewCallbackHandler()
			callback := &StreamCallback{
				Action: string(StreamEventPublish),
				Stream: streamName,
				IP:     ip,
				App:    "live",
			}
			update, err := handler.HandleCallback(callback)
			if err != nil {
				return false
			}
			return update.Status == RoomStatusLive && update.StartedAt != nil
		},
		streamNameGen,
		ipGen,
	))

	// Property: Publish_done event sets status to ended
	properties.Property("publish_done event sets status to ended", prop.ForAll(
		func(streamName, ip string) bool {
			handler := NewCallbackHandler()
			callback := &StreamCallback{
				Action: string(StreamEventPublishDone),
				Stream: streamName,
				IP:     ip,
				App:    "live",
			}
			update, err := handler.HandleCallback(callback)
			if err != nil {
				return false
			}
			return update.Status == RoomStatusEnded && update.EndedAt != nil
		},
		streamNameGen,
		ipGen,
	))

	// Property: Stream name is preserved in update
	properties.Property("stream name is preserved in update", prop.ForAll(
		func(streamName string) bool {
			handler := NewCallbackHandler()
			callback := &StreamCallback{
				Action: string(StreamEventPublish),
				Stream: streamName,
				App:    "live",
			}
			update, err := handler.HandleCallback(callback)
			if err != nil {
				return false
			}
			return update.StreamName == streamName
		},
		streamNameGen,
	))

	// Property: Client IP is preserved in update
	properties.Property("client IP is preserved in update", prop.ForAll(
		func(streamName, ip string) bool {
			handler := NewCallbackHandler()
			callback := &StreamCallback{
				Action: string(StreamEventPublish),
				Stream: streamName,
				IP:     ip,
				App:    "live",
			}
			update, err := handler.HandleCallback(callback)
			if err != nil {
				return false
			}
			return update.ClientIP == ip
		},
		streamNameGen,
		ipGen,
	))

	// Property: Record URL is preserved for record_done events
	properties.Property("record URL is preserved for record_done events", prop.ForAll(
		func(streamName, recordURL string) bool {
			handler := NewCallbackHandler()
			callback := &StreamCallback{
				Action:    string(StreamEventRecordDone),
				Stream:    streamName,
				RecordURL: recordURL,
				Duration:  3600,
				App:       "live",
			}
			update, err := handler.HandleCallback(callback)
			if err != nil {
				return false
			}
			return update.RecordURL == recordURL && update.Duration == 3600
		},
		streamNameGen,
		gen.RegexMatch(`https://oss\.example\.com/[a-z0-9/]+\.mp4`),
	))

	// Property: UpdatedAt is always set
	properties.Property("UpdatedAt is always set", prop.ForAll(
		func(streamName string, action string) bool {
			handler := NewCallbackHandler()
			callback := &StreamCallback{
				Action: action,
				Stream: streamName,
				App:    "live",
			}
			update, _ := handler.HandleCallback(callback)
			return !update.UpdatedAt.IsZero()
		},
		streamNameGen,
		gen.OneConstOf(string(StreamEventPublish), string(StreamEventPublishDone)),
	))

	// Property: Custom handlers are called
	properties.Property("custom handlers are called", prop.ForAll(
		func(streamName string) bool {
			handlerCalled := false
			handler := NewCallbackHandler(
				WithOnPublish(func(cb *StreamCallback, update *RoomStatusUpdate) error {
					handlerCalled = true
					return nil
				}),
			)
			callback := &StreamCallback{
				Action: string(StreamEventPublish),
				Stream: streamName,
				App:    "live",
			}
			handler.HandleCallback(callback)
			return handlerCalled
		},
		streamNameGen,
	))

	properties.TestingRun(t)
}

func TestParseCallbackJSON(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantErr bool
		check   func(*StreamCallback) bool
	}{
		{
			name: "valid publish callback",
			json: `{"action":"publish","app":"live","stream":"tenant_123_room_456","ip":"192.168.1.1"}`,
			check: func(cb *StreamCallback) bool {
				return cb.Action == "publish" && cb.Stream == "tenant_123_room_456"
			},
		},
		{
			name: "valid publish_done callback",
			json: `{"action":"publish_done","app":"live","stream":"tenant_123_room_456","ip":"192.168.1.1"}`,
			check: func(cb *StreamCallback) bool {
				return cb.Action == "publish_done"
			},
		},
		{
			name: "valid record_done callback",
			json: `{"action":"record_done","app":"live","stream":"tenant_123_room_456","record_url":"https://oss.example.com/record.mp4","duration":3600}`,
			check: func(cb *StreamCallback) bool {
				return cb.Action == "record_done" && cb.RecordURL != "" && cb.Duration == 3600
			},
		},
		{
			name:    "invalid json",
			json:    `{invalid}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			callback, err := ParseCallbackJSON([]byte(tt.json))
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseCallbackJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tt.check != nil && !tt.check(callback) {
				t.Errorf("ParseCallbackJSON() check failed")
			}
		})
	}
}

func TestHandleCallback(t *testing.T) {
	handler := NewCallbackHandler()

	tests := []struct {
		name           string
		callback       *StreamCallback
		expectedStatus RoomStatus
		wantErr        bool
	}{
		{
			name: "publish event",
			callback: &StreamCallback{
				Action: "publish",
				Stream: "tenant_123_room_456",
				IP:     "192.168.1.1",
				App:    "live",
			},
			expectedStatus: RoomStatusLive,
		},
		{
			name: "publish_done event",
			callback: &StreamCallback{
				Action: "publish_done",
				Stream: "tenant_123_room_456",
				IP:     "192.168.1.1",
				App:    "live",
			},
			expectedStatus: RoomStatusEnded,
		},
		{
			name:     "nil callback",
			callback: nil,
			wantErr:  true,
		},
		{
			name: "unknown event",
			callback: &StreamCallback{
				Action: "unknown",
				Stream: "test_stream",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			update, err := handler.HandleCallback(tt.callback)
			if (err != nil) != tt.wantErr {
				t.Errorf("HandleCallback() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && update.Status != tt.expectedStatus {
				t.Errorf("HandleCallback() status = %v, want %v", update.Status, tt.expectedStatus)
			}
		})
	}
}

func TestCallbackHandlerWithOptions(t *testing.T) {
	publishCalled := false
	publishDoneCalled := false
	recordDoneCalled := false

	handler := NewCallbackHandler(
		WithOnPublish(func(cb *StreamCallback, update *RoomStatusUpdate) error {
			publishCalled = true
			return nil
		}),
		WithOnPublishDone(func(cb *StreamCallback, update *RoomStatusUpdate) error {
			publishDoneCalled = true
			return nil
		}),
		WithOnRecordDone(func(cb *StreamCallback, update *RoomStatusUpdate) error {
			recordDoneCalled = true
			return nil
		}),
	)

	// Test publish
	handler.HandleCallback(&StreamCallback{Action: "publish", Stream: "test"})
	if !publishCalled {
		t.Error("OnPublish handler should be called")
	}

	// Test publish_done
	handler.HandleCallback(&StreamCallback{Action: "publish_done", Stream: "test"})
	if !publishDoneCalled {
		t.Error("OnPublishDone handler should be called")
	}

	// Test record_done
	handler.HandleCallback(&StreamCallback{Action: "record_done", Stream: "test"})
	if !recordDoneCalled {
		t.Error("OnRecordDone handler should be called")
	}
}

func TestEventTypeHelpers(t *testing.T) {
	publishCallback := &StreamCallback{Action: "publish"}
	publishDoneCallback := &StreamCallback{Action: "publish_done"}
	recordDoneCallback := &StreamCallback{Action: "record_done"}

	if !IsPublishEvent(publishCallback) {
		t.Error("IsPublishEvent should return true for publish event")
	}
	if IsPublishEvent(publishDoneCallback) {
		t.Error("IsPublishEvent should return false for publish_done event")
	}

	if !IsPublishDoneEvent(publishDoneCallback) {
		t.Error("IsPublishDoneEvent should return true for publish_done event")
	}
	if IsPublishDoneEvent(publishCallback) {
		t.Error("IsPublishDoneEvent should return false for publish event")
	}

	if !IsRecordDoneEvent(recordDoneCallback) {
		t.Error("IsRecordDoneEvent should return true for record_done event")
	}
}

func TestGetAppName(t *testing.T) {
	tests := []struct {
		name     string
		callback *StreamCallback
		want     string
	}{
		{
			name:     "app field set",
			callback: &StreamCallback{App: "live", Appname: "other"},
			want:     "live",
		},
		{
			name:     "only appname field set",
			callback: &StreamCallback{Appname: "live"},
			want:     "live",
		},
		{
			name:     "both empty",
			callback: &StreamCallback{},
			want:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetAppName(tt.callback); got != tt.want {
				t.Errorf("GetAppName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRoomStatusUpdateToJSON(t *testing.T) {
	update := &RoomStatusUpdate{
		RoomID:     "room_123",
		TenantID:   "tenant_456",
		StreamName: "tenant_456_room_123",
		Status:     RoomStatusLive,
	}

	data, err := update.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON() error = %v", err)
	}

	var parsed RoomStatusUpdate
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if parsed.RoomID != update.RoomID {
		t.Errorf("RoomID = %v, want %v", parsed.RoomID, update.RoomID)
	}
	if parsed.Status != update.Status {
		t.Errorf("Status = %v, want %v", parsed.Status, update.Status)
	}
}
