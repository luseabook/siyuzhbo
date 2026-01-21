package logger

import (
	"os"
	"path/filepath"
	"time"

	"live-commerce-tenant/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger wraps zap.SugaredLogger with additional functionality
type Logger struct {
	*zap.SugaredLogger
	serviceName string
	environment string
}

// LogConfig extended configuration for centralized logging
type LogConfigExtended struct {
	config.LogConfig
	ServiceName    string `mapstructure:"service_name"`
	Environment    string `mapstructure:"environment"`
	EnableSampling bool   `mapstructure:"enable_sampling"`
	SamplingRate   int    `mapstructure:"sampling_rate"` // logs per second
}

// NewLogger creates a new logger instance with structured logging support
func NewLogger(cfg config.LogConfig) (*Logger, error) {
	return NewLoggerWithService(cfg, "live-commerce", "development")
}

// NewLoggerWithService creates a new logger with service name and environment
func NewLoggerWithService(cfg config.LogConfig, serviceName, environment string) (*Logger, error) {
	// Parse log level
	level, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		level = zapcore.InfoLevel
	}

	// Configure encoder for structured logging
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.MillisDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Create encoder based on format
	var encoder zapcore.Encoder
	if cfg.Format == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// Configure output with rotation support
	var writeSyncer zapcore.WriteSyncer
	if cfg.OutputPath != "" && cfg.OutputPath != "stdout" {
		// Ensure directory exists
		dir := filepath.Dir(cfg.OutputPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}

		file, err := os.OpenFile(cfg.OutputPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, err
		}
		writeSyncer = zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(file))
	} else {
		writeSyncer = zapcore.AddSync(os.Stdout)
	}

	// Create core with level filtering
	core := zapcore.NewCore(encoder, writeSyncer, level)

	// Create logger with additional options
	zapLogger := zap.New(core,
		zap.AddCaller(),
		zap.AddCallerSkip(1),
		zap.AddStacktrace(zapcore.ErrorLevel),
		zap.Fields(
			zap.String("service", serviceName),
			zap.String("environment", environment),
		),
	)

	return &Logger{
		SugaredLogger: zapLogger.Sugar(),
		serviceName:   serviceName,
		environment:   environment,
	}, nil
}

// WithFields returns a logger with additional fields
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	args := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}
	return &Logger{
		SugaredLogger: l.With(args...),
		serviceName:   l.serviceName,
		environment:   l.environment,
	}
}

// WithRequestID returns a logger with request ID
func (l *Logger) WithRequestID(requestID string) *Logger {
	return &Logger{
		SugaredLogger: l.With("request_id", requestID),
		serviceName:   l.serviceName,
		environment:   l.environment,
	}
}

// WithTenantID returns a logger with tenant ID
func (l *Logger) WithTenantID(tenantID string) *Logger {
	return &Logger{
		SugaredLogger: l.With("tenant_id", tenantID),
		serviceName:   l.serviceName,
		environment:   l.environment,
	}
}

// WithUserID returns a logger with user ID
func (l *Logger) WithUserID(userID string) *Logger {
	return &Logger{
		SugaredLogger: l.With("user_id", userID),
		serviceName:   l.serviceName,
		environment:   l.environment,
	}
}

// WithOperation returns a logger with operation name for tracing
func (l *Logger) WithOperation(operation string) *Logger {
	return &Logger{
		SugaredLogger: l.With("operation", operation),
		serviceName:   l.serviceName,
		environment:   l.environment,
	}
}

// WithComponent returns a logger with component name
func (l *Logger) WithComponent(component string) *Logger {
	return &Logger{
		SugaredLogger: l.With("component", component),
		serviceName:   l.serviceName,
		environment:   l.environment,
	}
}

// WithDuration returns a logger with duration field
func (l *Logger) WithDuration(duration time.Duration) *Logger {
	return &Logger{
		SugaredLogger: l.With("duration_ms", duration.Milliseconds()),
		serviceName:   l.serviceName,
		environment:   l.environment,
	}
}

// WithError returns a logger with error field
func (l *Logger) WithError(err error) *Logger {
	if err == nil {
		return l
	}
	return &Logger{
		SugaredLogger: l.With("error", err.Error()),
		serviceName:   l.serviceName,
		environment:   l.environment,
	}
}

// LogHTTPRequest logs an HTTP request with structured fields
func (l *Logger) LogHTTPRequest(method, path string, status int, latency time.Duration, ip, userAgent string) {
	l.Infow("HTTP Request",
		"http_method", method,
		"http_path", path,
		"http_status", status,
		"latency_ms", latency.Milliseconds(),
		"client_ip", ip,
		"user_agent", userAgent,
	)
}

// LogDatabaseQuery logs a database query with structured fields
func (l *Logger) LogDatabaseQuery(operation, table string, duration time.Duration, err error) {
	fields := []interface{}{
		"db_operation", operation,
		"db_table", table,
		"duration_ms", duration.Milliseconds(),
	}
	if err != nil {
		fields = append(fields, "error", err.Error())
		l.Errorw("Database Query Failed", fields...)
	} else {
		l.Debugw("Database Query", fields...)
	}
}

// LogRedisOperation logs a Redis operation with structured fields
func (l *Logger) LogRedisOperation(operation, key string, duration time.Duration, err error) {
	fields := []interface{}{
		"redis_operation", operation,
		"redis_key", key,
		"duration_ms", duration.Milliseconds(),
	}
	if err != nil {
		fields = append(fields, "error", err.Error())
		l.Errorw("Redis Operation Failed", fields...)
	} else {
		l.Debugw("Redis Operation", fields...)
	}
}

// LogBusinessEvent logs a business event with structured fields
func (l *Logger) LogBusinessEvent(event string, details map[string]interface{}) {
	fields := []interface{}{"event", event}
	for k, v := range details {
		fields = append(fields, k, v)
	}
	l.Infow("Business Event", fields...)
}

// LogSecurityEvent logs a security-related event
func (l *Logger) LogSecurityEvent(event, userID, ip string, details map[string]interface{}) {
	fields := []interface{}{
		"security_event", event,
		"user_id", userID,
		"client_ip", ip,
	}
	for k, v := range details {
		fields = append(fields, k, v)
	}
	l.Warnw("Security Event", fields...)
}

// LogLiveEvent logs a live streaming event
func (l *Logger) LogLiveEvent(event, roomID, tenantID string, details map[string]interface{}) {
	fields := []interface{}{
		"live_event", event,
		"room_id", roomID,
		"tenant_id", tenantID,
	}
	for k, v := range details {
		fields = append(fields, k, v)
	}
	l.Infow("Live Event", fields...)
}

// LogOrderEvent logs an order-related event
func (l *Logger) LogOrderEvent(event, orderID, tenantID string, amount float64, details map[string]interface{}) {
	fields := []interface{}{
		"order_event", event,
		"order_id", orderID,
		"tenant_id", tenantID,
		"amount", amount,
	}
	for k, v := range details {
		fields = append(fields, k, v)
	}
	l.Infow("Order Event", fields...)
}
