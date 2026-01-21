package logger

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 13: Structured Log Format**
// **Validates: Requirements 12.1, 12.2**
// For any log entry, the output should be valid JSON with required fields (timestamp, level, message, request_id).
func TestStructuredLogFormat_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for log levels
	levelGen := gen.OneConstOf("debug", "info", "warn", "error")

	// Generator for messages
	messageGen := gen.RegexMatch(`[a-zA-Z0-9 ]{1,100}`)

	// Generator for request IDs
	requestIDGen := gen.RegexMatch(`[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}`)

	// Generator for tenant IDs
	tenantIDGen := gen.RegexMatch(`tenant_[a-z0-9]{1,10}`)

	// Generator for durations (1ms to 10s)
	durationGen := gen.Int64Range(1, 10000).Map(func(ms int64) time.Duration {
		return time.Duration(ms) * time.Millisecond
	})

	// Property: Log entry produces valid JSON
	properties.Property("log entry produces valid JSON", prop.ForAll(
		func(level, message string) bool {
			entry := NewStructuredLogEntry(level, message)
			jsonStr, err := entry.ToJSON()
			if err != nil {
				return false
			}
			// Verify it's valid JSON
			var parsed map[string]interface{}
			return json.Unmarshal([]byte(jsonStr), &parsed) == nil
		},
		levelGen,
		messageGen,
	))

	// Property: Log entry contains timestamp field
	properties.Property("log entry contains timestamp field", prop.ForAll(
		func(level, message string) bool {
			entry := NewStructuredLogEntry(level, message)
			jsonStr, _ := entry.ToJSON()
			var parsed map[string]interface{}
			json.Unmarshal([]byte(jsonStr), &parsed)
			_, hasTimestamp := parsed["timestamp"]
			return hasTimestamp
		},
		levelGen,
		messageGen,
	))

	// Property: Log entry contains level field
	properties.Property("log entry contains level field", prop.ForAll(
		func(level, message string) bool {
			entry := NewStructuredLogEntry(level, message)
			jsonStr, _ := entry.ToJSON()
			var parsed map[string]interface{}
			json.Unmarshal([]byte(jsonStr), &parsed)
			parsedLevel, hasLevel := parsed["level"]
			return hasLevel && parsedLevel == level
		},
		levelGen,
		messageGen,
	))

	// Property: Log entry contains message field
	properties.Property("log entry contains message field", prop.ForAll(
		func(level, message string) bool {
			entry := NewStructuredLogEntry(level, message)
			jsonStr, _ := entry.ToJSON()
			var parsed map[string]interface{}
			json.Unmarshal([]byte(jsonStr), &parsed)
			parsedMessage, hasMessage := parsed["message"]
			return hasMessage && parsedMessage == message
		},
		levelGen,
		messageGen,
	))

	// Property: Request ID is included when set
	properties.Property("request_id is included when set", prop.ForAll(
		func(level, message, requestID string) bool {
			entry := NewStructuredLogEntry(level, message).WithRequestID(requestID)
			jsonStr, _ := entry.ToJSON()
			var parsed map[string]interface{}
			json.Unmarshal([]byte(jsonStr), &parsed)
			parsedRequestID, hasRequestID := parsed["request_id"]
			return hasRequestID && parsedRequestID == requestID
		},
		levelGen,
		messageGen,
		requestIDGen,
	))

	// Property: Tenant ID is included when set
	properties.Property("tenant_id is included when set", prop.ForAll(
		func(level, message, tenantID string) bool {
			entry := NewStructuredLogEntry(level, message).WithTenantID(tenantID)
			jsonStr, _ := entry.ToJSON()
			var parsed map[string]interface{}
			json.Unmarshal([]byte(jsonStr), &parsed)
			parsedTenantID, hasTenantID := parsed["tenant_id"]
			return hasTenantID && parsedTenantID == tenantID
		},
		levelGen,
		messageGen,
		tenantIDGen,
	))

	// Property: Duration is included when set
	properties.Property("duration_ms is included when set", prop.ForAll(
		func(level, message string, duration time.Duration) bool {
			entry := NewStructuredLogEntry(level, message).WithDuration(duration)
			jsonStr, _ := entry.ToJSON()
			var parsed map[string]interface{}
			json.Unmarshal([]byte(jsonStr), &parsed)
			parsedDuration, hasDuration := parsed["duration_ms"]
			if !hasDuration {
				return false
			}
			// JSON numbers are float64
			return int64(parsedDuration.(float64)) == duration.Milliseconds()
		},
		levelGen,
		messageGen,
		durationGen,
	))

	// Property: IsValid returns true for valid entries
	properties.Property("IsValid returns true for valid entries", prop.ForAll(
		func(level, message string) bool {
			entry := NewStructuredLogEntry(level, message)
			return entry.IsValid()
		},
		levelGen,
		messageGen,
	))

	// Property: HasRequestContext returns true when context is set
	properties.Property("HasRequestContext returns true when context is set", prop.ForAll(
		func(level, message, requestID string) bool {
			entry := NewStructuredLogEntry(level, message).WithRequestID(requestID)
			return entry.HasRequestContext()
		},
		levelGen,
		messageGen,
		requestIDGen,
	))

	// Property: Extra fields are included in JSON
	properties.Property("extra fields are included in JSON", prop.ForAll(
		func(level, message, extraKey, extraValue string) bool {
			entry := NewStructuredLogEntry(level, message).WithExtra(extraKey, extraValue)
			jsonStr, _ := entry.ToJSON()
			var parsed map[string]interface{}
			json.Unmarshal([]byte(jsonStr), &parsed)
			extra, hasExtra := parsed["extra"].(map[string]interface{})
			if !hasExtra {
				return false
			}
			return extra[extraKey] == extraValue
		},
		levelGen,
		messageGen,
		gen.RegexMatch(`[a-z_]{1,20}`),
		gen.RegexMatch(`[a-zA-Z0-9]{1,50}`),
	))

	properties.TestingRun(t)
}

func TestNewStructuredLogEntry(t *testing.T) {
	entry := NewStructuredLogEntry("info", "test message")

	if entry.Level != "info" {
		t.Errorf("Level = %v, want info", entry.Level)
	}
	if entry.Message != "test message" {
		t.Errorf("Message = %v, want test message", entry.Message)
	}
	if entry.Timestamp == "" {
		t.Error("Timestamp should not be empty")
	}
}

func TestStructuredLogEntryChaining(t *testing.T) {
	entry := NewStructuredLogEntry("info", "test").
		WithRequestID("req-123").
		WithTenantID("tenant-456").
		WithDuration(100 * time.Millisecond).
		WithUserID("user-789").
		WithComponent("api").
		WithOperation("create").
		WithService("admin-backend").
		WithEnvironment("production")

	if entry.RequestID != "req-123" {
		t.Errorf("RequestID = %v, want req-123", entry.RequestID)
	}
	if entry.TenantID != "tenant-456" {
		t.Errorf("TenantID = %v, want tenant-456", entry.TenantID)
	}
	if entry.Duration != 100 {
		t.Errorf("Duration = %v, want 100", entry.Duration)
	}
	if entry.UserID != "user-789" {
		t.Errorf("UserID = %v, want user-789", entry.UserID)
	}
	if entry.Component != "api" {
		t.Errorf("Component = %v, want api", entry.Component)
	}
	if entry.Operation != "create" {
		t.Errorf("Operation = %v, want create", entry.Operation)
	}
	if entry.Service != "admin-backend" {
		t.Errorf("Service = %v, want admin-backend", entry.Service)
	}
	if entry.Environment != "production" {
		t.Errorf("Environment = %v, want production", entry.Environment)
	}
}

func TestStructuredLogEntryWithError(t *testing.T) {
	err := errors.New("test error")
	entry := NewStructuredLogEntry("error", "operation failed").WithError(err)

	if entry.Error != "test error" {
		t.Errorf("Error = %v, want test error", entry.Error)
	}

	// Test with nil error
	entry2 := NewStructuredLogEntry("info", "success").WithError(nil)
	if entry2.Error != "" {
		t.Errorf("Error should be empty for nil error, got %v", entry2.Error)
	}
}

func TestHTTPRequestLogEntry(t *testing.T) {
	entry := HTTPRequestLogEntry("GET", "/api/users", 200, 50*time.Millisecond, "req-123", "tenant-456", "192.168.1.1")

	if entry.Level != "info" {
		t.Errorf("Level = %v, want info", entry.Level)
	}
	if entry.RequestID != "req-123" {
		t.Errorf("RequestID = %v, want req-123", entry.RequestID)
	}
	if entry.TenantID != "tenant-456" {
		t.Errorf("TenantID = %v, want tenant-456", entry.TenantID)
	}
	if entry.Duration != 50 {
		t.Errorf("Duration = %v, want 50", entry.Duration)
	}
	if entry.Extra["http_method"] != "GET" {
		t.Errorf("http_method = %v, want GET", entry.Extra["http_method"])
	}
	if entry.Extra["http_status"] != 200 {
		t.Errorf("http_status = %v, want 200", entry.Extra["http_status"])
	}
}

func TestDatabaseQueryLogEntry(t *testing.T) {
	// Test successful query
	entry := DatabaseQueryLogEntry("SELECT", "users", 10*time.Millisecond, "req-123", "tenant-456", nil)
	if entry.Level != "debug" {
		t.Errorf("Level = %v, want debug", entry.Level)
	}

	// Test failed query
	err := errors.New("connection refused")
	entry2 := DatabaseQueryLogEntry("INSERT", "orders", 5*time.Millisecond, "req-123", "tenant-456", err)
	if entry2.Level != "error" {
		t.Errorf("Level = %v, want error", entry2.Level)
	}
	if entry2.Error != "connection refused" {
		t.Errorf("Error = %v, want connection refused", entry2.Error)
	}
}

func TestIsValid(t *testing.T) {
	tests := []struct {
		name  string
		entry *StructuredLogEntry
		want  bool
	}{
		{
			name:  "valid entry",
			entry: NewStructuredLogEntry("info", "test"),
			want:  true,
		},
		{
			name:  "empty level",
			entry: &StructuredLogEntry{Timestamp: "2024-01-01", Message: "test"},
			want:  false,
		},
		{
			name:  "empty message",
			entry: &StructuredLogEntry{Timestamp: "2024-01-01", Level: "info"},
			want:  false,
		},
		{
			name:  "empty timestamp",
			entry: &StructuredLogEntry{Level: "info", Message: "test"},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.entry.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
