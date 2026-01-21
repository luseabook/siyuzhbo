// Package logger provides structured JSON logging for production environments.
// Validates: Requirements 12.1, 12.2
package logger

import (
	"encoding/json"
	"fmt"
	"time"
)

// StructuredLogEntry represents a structured log entry in JSON format
// Validates: Requirements 12.1 - structured JSON format
type StructuredLogEntry struct {
	Timestamp   string                 `json:"timestamp"`            // ISO8601 timestamp
	Level       string                 `json:"level"`                // Log level
	Message     string                 `json:"message"`              // Log message
	Service     string                 `json:"service,omitempty"`    // Service name
	Environment string                 `json:"environment,omitempty"` // Environment
	RequestID   string                 `json:"request_id,omitempty"` // Request ID for tracing
	TenantID    string                 `json:"tenant_id,omitempty"`  // Tenant ID
	Duration    int64                  `json:"duration_ms,omitempty"` // Duration in milliseconds
	UserID      string                 `json:"user_id,omitempty"`    // User ID
	Component   string                 `json:"component,omitempty"`  // Component name
	Operation   string                 `json:"operation,omitempty"`  // Operation name
	Error       string                 `json:"error,omitempty"`      // Error message
	Extra       map[string]interface{} `json:"extra,omitempty"`      // Additional fields
}

// NewStructuredLogEntry creates a new structured log entry
func NewStructuredLogEntry(level, message string) *StructuredLogEntry {
	return &StructuredLogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Level:     level,
		Message:   message,
		Extra:     make(map[string]interface{}),
	}
}

// WithRequestID adds request ID to the log entry
// Validates: Requirements 12.2 - include request_id
func (e *StructuredLogEntry) WithRequestID(requestID string) *StructuredLogEntry {
	e.RequestID = requestID
	return e
}

// WithTenantID adds tenant ID to the log entry
// Validates: Requirements 12.2 - include tenant_id
func (e *StructuredLogEntry) WithTenantID(tenantID string) *StructuredLogEntry {
	e.TenantID = tenantID
	return e
}

// WithDuration adds duration to the log entry
// Validates: Requirements 12.2 - include duration
func (e *StructuredLogEntry) WithDuration(duration time.Duration) *StructuredLogEntry {
	e.Duration = duration.Milliseconds()
	return e
}

// WithService adds service name to the log entry
func (e *StructuredLogEntry) WithService(service string) *StructuredLogEntry {
	e.Service = service
	return e
}

// WithEnvironment adds environment to the log entry
func (e *StructuredLogEntry) WithEnvironment(env string) *StructuredLogEntry {
	e.Environment = env
	return e
}

// WithUserID adds user ID to the log entry
func (e *StructuredLogEntry) WithUserID(userID string) *StructuredLogEntry {
	e.UserID = userID
	return e
}

// WithComponent adds component name to the log entry
func (e *StructuredLogEntry) WithComponent(component string) *StructuredLogEntry {
	e.Component = component
	return e
}

// WithOperation adds operation name to the log entry
func (e *StructuredLogEntry) WithOperation(operation string) *StructuredLogEntry {
	e.Operation = operation
	return e
}

// WithError adds error message to the log entry
func (e *StructuredLogEntry) WithError(err error) *StructuredLogEntry {
	if err != nil {
		e.Error = err.Error()
	}
	return e
}

// WithExtra adds extra fields to the log entry
func (e *StructuredLogEntry) WithExtra(key string, value interface{}) *StructuredLogEntry {
	if e.Extra == nil {
		e.Extra = make(map[string]interface{})
	}
	e.Extra[key] = value
	return e
}

// ToJSON converts the log entry to JSON string
func (e *StructuredLogEntry) ToJSON() (string, error) {
	data, err := json.Marshal(e)
	if err != nil {
		return "", fmt.Errorf("failed to marshal log entry: %w", err)
	}
	return string(data), nil
}

// MustToJSON converts the log entry to JSON string, panics on error
func (e *StructuredLogEntry) MustToJSON() string {
	data, err := e.ToJSON()
	if err != nil {
		panic(err)
	}
	return data
}

// IsValid checks if the log entry has required fields
// Validates: Requirements 12.1 - timestamp, level, message are required
func (e *StructuredLogEntry) IsValid() bool {
	return e.Timestamp != "" && e.Level != "" && e.Message != ""
}

// HasRequestContext checks if the log entry has request context
// Validates: Requirements 12.2 - request_id, tenant_id, duration
func (e *StructuredLogEntry) HasRequestContext() bool {
	return e.RequestID != "" || e.TenantID != "" || e.Duration > 0
}

// HTTPRequestLogEntry creates a structured log entry for HTTP requests
func HTTPRequestLogEntry(method, path string, status int, duration time.Duration, requestID, tenantID, clientIP string) *StructuredLogEntry {
	entry := NewStructuredLogEntry("info", "HTTP Request")
	entry.WithRequestID(requestID)
	entry.WithTenantID(tenantID)
	entry.WithDuration(duration)
	entry.WithExtra("http_method", method)
	entry.WithExtra("http_path", path)
	entry.WithExtra("http_status", status)
	entry.WithExtra("client_ip", clientIP)
	return entry
}

// DatabaseQueryLogEntry creates a structured log entry for database queries
func DatabaseQueryLogEntry(operation, table string, duration time.Duration, requestID, tenantID string, err error) *StructuredLogEntry {
	level := "debug"
	message := "Database Query"
	if err != nil {
		level = "error"
		message = "Database Query Failed"
	}

	entry := NewStructuredLogEntry(level, message)
	entry.WithRequestID(requestID)
	entry.WithTenantID(tenantID)
	entry.WithDuration(duration)
	entry.WithExtra("db_operation", operation)
	entry.WithExtra("db_table", table)
	if err != nil {
		entry.WithError(err)
	}
	return entry
}

// RedisOperationLogEntry creates a structured log entry for Redis operations
func RedisOperationLogEntry(operation, key string, duration time.Duration, requestID string, err error) *StructuredLogEntry {
	level := "debug"
	message := "Redis Operation"
	if err != nil {
		level = "error"
		message = "Redis Operation Failed"
	}

	entry := NewStructuredLogEntry(level, message)
	entry.WithRequestID(requestID)
	entry.WithDuration(duration)
	entry.WithExtra("redis_operation", operation)
	entry.WithExtra("redis_key", key)
	if err != nil {
		entry.WithError(err)
	}
	return entry
}

// SecurityEventLogEntry creates a structured log entry for security events
func SecurityEventLogEntry(event, userID, clientIP, requestID string) *StructuredLogEntry {
	entry := NewStructuredLogEntry("warn", "Security Event")
	entry.WithRequestID(requestID)
	entry.WithUserID(userID)
	entry.WithExtra("security_event", event)
	entry.WithExtra("client_ip", clientIP)
	return entry
}

// BusinessEventLogEntry creates a structured log entry for business events
func BusinessEventLogEntry(event, tenantID, requestID string, details map[string]interface{}) *StructuredLogEntry {
	entry := NewStructuredLogEntry("info", "Business Event")
	entry.WithRequestID(requestID)
	entry.WithTenantID(tenantID)
	entry.WithExtra("event", event)
	for k, v := range details {
		entry.WithExtra(k, v)
	}
	return entry
}
