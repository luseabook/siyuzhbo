package middleware

import (
	"strconv"
	"time"

	"live-commerce-tenant/pkg/metrics"

	"github.com/labstack/echo/v4"
)

// MetricsMiddleware creates a middleware that records HTTP metrics
func MetricsMiddleware() echo.MiddlewareFunc {
	return MetricsMiddlewareWithService("default")
}

// MetricsMiddlewareWithService creates a middleware that records HTTP metrics with service name
func MetricsMiddlewareWithService(serviceName string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Increment active connections
			metrics.ActiveConnections.WithLabelValues(serviceName).Inc()
			defer metrics.ActiveConnections.WithLabelValues(serviceName).Dec()

			// Get request size
			requestSize := c.Request().ContentLength

			// Process request
			err := next(c)

			// Record metrics
			duration := time.Since(start)
			status := strconv.Itoa(c.Response().Status)
			path := c.Path()
			method := c.Request().Method
			responseSize := c.Response().Size

			// Use the enhanced metrics recording function
			metrics.RecordHTTPRequest(method, path, status, serviceName, duration, requestSize, responseSize)

			return err
		}
	}
}

// RecordLiveRoomActive records active live room count
func RecordLiveRoomActive(tenantID string, count float64) {
	metrics.LiveRoomsActive.WithLabelValues(tenantID).Set(count)
}

// RecordLiveViewers records live viewers count
func RecordLiveViewers(tenantID, roomID string, count float64) {
	metrics.RecordLiveViewers(tenantID, roomID, count)
}

// RecordOrder records order creation
func RecordOrder(tenantID, status string, amount float64) {
	metrics.RecordOrder(tenantID, status, amount)
}

// RecordTrafficConsumed records traffic consumption
func RecordTrafficConsumed(tenantID string, bytes float64) {
	metrics.RecordTrafficConsumption(tenantID, bytes)
}

// RecordDatabaseQuery records database query duration
func RecordDatabaseQuery(operation, table string, duration time.Duration, err error) {
	metrics.RecordDatabaseQuery(operation, table, duration, err)
}

// RecordRedisOperation records Redis operation duration
func RecordRedisOperation(operation string, duration time.Duration, err error) {
	metrics.RecordRedisOperation(operation, duration, err)
}

// RecordCacheHit records a cache hit
func RecordCacheHit(cacheType string) {
	metrics.RecordCacheHit(cacheType)
}

// RecordCacheMiss records a cache miss
func RecordCacheMiss(cacheType string) {
	metrics.RecordCacheMiss(cacheType)
}

// RecordTenantHeartbeat records tenant heartbeat metrics
func RecordTenantHeartbeat(tenantID string, latency time.Duration, success bool) {
	metrics.RecordTenantHeartbeat(tenantID, latency, success)
}

// RecordWebSocketConnection records WebSocket connection change
func RecordWebSocketConnection(tenantID, roomID string, connected bool) {
	if connected {
		metrics.RecordWebSocketConnection(tenantID, roomID, 1)
	} else {
		metrics.RecordWebSocketConnection(tenantID, roomID, -1)
	}
}

// RecordWebSocketMessage records WebSocket message
func RecordWebSocketMessage(tenantID string, incoming bool) {
	direction := "outgoing"
	if incoming {
		direction = "incoming"
	}
	metrics.RecordWebSocketMessage(tenantID, direction)
}

// RecordPushURLGeneration records push URL generation
func RecordPushURLGeneration(tenantID string, success bool) {
	metrics.RecordPushURLGeneration(tenantID, success)
}
