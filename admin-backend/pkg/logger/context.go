package logger

import (
	"context"
	"time"
)

type contextKey string

const (
	loggerKey    contextKey = "logger"
	requestIDKey contextKey = "request_id"
	tenantIDKey  contextKey = "tenant_id"
	userIDKey    contextKey = "user_id"
	traceIDKey   contextKey = "trace_id"
)

// WithContext returns a new context with the logger
func WithContext(ctx context.Context, log *Logger) context.Context {
	return context.WithValue(ctx, loggerKey, log)
}

// FromContext returns the logger from context
func FromContext(ctx context.Context) *Logger {
	if log, ok := ctx.Value(loggerKey).(*Logger); ok {
		return log
	}
	return nil
}

// FromContextOrDefault returns the logger from context or a default logger
func FromContextOrDefault(ctx context.Context, defaultLog *Logger) *Logger {
	if log := FromContext(ctx); log != nil {
		return log
	}
	return defaultLog
}

// WithRequestID adds request ID to context
func WithRequestIDCtx(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// GetRequestID gets request ID from context
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

// WithTenantIDCtx adds tenant ID to context
func WithTenantIDCtx(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantIDKey, tenantID)
}

// GetTenantIDFromCtx gets tenant ID from context
func GetTenantIDFromCtx(ctx context.Context) string {
	if id, ok := ctx.Value(tenantIDKey).(string); ok {
		return id
	}
	return ""
}

// WithUserIDCtx adds user ID to context
func WithUserIDCtx(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// GetUserIDFromCtx gets user ID from context
func GetUserIDFromCtx(ctx context.Context) string {
	if id, ok := ctx.Value(userIDKey).(string); ok {
		return id
	}
	return ""
}

// WithTraceID adds trace ID to context for distributed tracing
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

// GetTraceID gets trace ID from context
func GetTraceID(ctx context.Context) string {
	if id, ok := ctx.Value(traceIDKey).(string); ok {
		return id
	}
	return ""
}

// LogFields represents structured log fields
type LogFields map[string]interface{}

// Info logs an info message with context
func Info(ctx context.Context, msg string, fields ...interface{}) {
	if log := FromContext(ctx); log != nil {
		log.Infow(msg, enrichFields(ctx, fields)...)
	}
}

// Error logs an error message with context
func Error(ctx context.Context, msg string, fields ...interface{}) {
	if log := FromContext(ctx); log != nil {
		log.Errorw(msg, enrichFields(ctx, fields)...)
	}
}

// Warn logs a warning message with context
func Warn(ctx context.Context, msg string, fields ...interface{}) {
	if log := FromContext(ctx); log != nil {
		log.Warnw(msg, enrichFields(ctx, fields)...)
	}
}

// Debug logs a debug message with context
func Debug(ctx context.Context, msg string, fields ...interface{}) {
	if log := FromContext(ctx); log != nil {
		log.Debugw(msg, enrichFields(ctx, fields)...)
	}
}

// Fatal logs a fatal message with context and exits
func Fatal(ctx context.Context, msg string, fields ...interface{}) {
	if log := FromContext(ctx); log != nil {
		log.Fatalw(msg, enrichFields(ctx, fields)...)
	}
}

// enrichFields adds context values to log fields
func enrichFields(ctx context.Context, fields []interface{}) []interface{} {
	enriched := make([]interface{}, 0, len(fields)+8)

	// Add context values if present
	if requestID := GetRequestID(ctx); requestID != "" {
		enriched = append(enriched, "request_id", requestID)
	}
	if tenantID := GetTenantIDFromCtx(ctx); tenantID != "" {
		enriched = append(enriched, "tenant_id", tenantID)
	}
	if userID := GetUserIDFromCtx(ctx); userID != "" {
		enriched = append(enriched, "user_id", userID)
	}
	if traceID := GetTraceID(ctx); traceID != "" {
		enriched = append(enriched, "trace_id", traceID)
	}

	// Add original fields
	enriched = append(enriched, fields...)
	return enriched
}

// LogOperation logs an operation with timing
type LogOperation struct {
	ctx       context.Context
	operation string
	startTime time.Time
	fields    []interface{}
}

// StartOperation starts a new operation log
func StartOperation(ctx context.Context, operation string) *LogOperation {
	return &LogOperation{
		ctx:       ctx,
		operation: operation,
		startTime: time.Now(),
		fields:    make([]interface{}, 0),
	}
}

// WithField adds a field to the operation log
func (op *LogOperation) WithField(key string, value interface{}) *LogOperation {
	op.fields = append(op.fields, key, value)
	return op
}

// End logs the operation completion
func (op *LogOperation) End(err error) {
	duration := time.Since(op.startTime)
	fields := append(op.fields,
		"operation", op.operation,
		"duration_ms", duration.Milliseconds(),
	)

	if err != nil {
		fields = append(fields, "error", err.Error())
		Error(op.ctx, "Operation failed", fields...)
	} else {
		Info(op.ctx, "Operation completed", fields...)
	}
}

// EndWithResult logs the operation completion with a result
func (op *LogOperation) EndWithResult(result interface{}, err error) {
	duration := time.Since(op.startTime)
	fields := append(op.fields,
		"operation", op.operation,
		"duration_ms", duration.Milliseconds(),
	)

	if err != nil {
		fields = append(fields, "error", err.Error())
		Error(op.ctx, "Operation failed", fields...)
	} else {
		fields = append(fields, "result", result)
		Info(op.ctx, "Operation completed", fields...)
	}
}
