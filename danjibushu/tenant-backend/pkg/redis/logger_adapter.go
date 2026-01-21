package redis

import (
	"live-commerce-tenant/pkg/logger"
)

// LoggerAdapter adapts the application logger to the Redis Logger interface
type LoggerAdapter struct {
	log *logger.Logger
}

// NewLoggerAdapter creates a new LoggerAdapter
func NewLoggerAdapter(log *logger.Logger) *LoggerAdapter {
	return &LoggerAdapter{log: log}
}

// Warn logs a warning message with key-value pairs
func (a *LoggerAdapter) Warn(msg string, args ...interface{}) {
	a.log.Warnw(msg, args...)
}

// Error logs an error message with key-value pairs
func (a *LoggerAdapter) Error(msg string, args ...interface{}) {
	a.log.Errorw(msg, args...)
}
