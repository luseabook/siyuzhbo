package metrics

import (
	"runtime"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	namespace = "live_commerce"
)

var (
	// ========== HTTP Metrics ==========

	// HTTPRequestsTotal counts total HTTP requests
	HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "http_requests_total",
			Help:      "Total number of HTTP requests",
		},
		[]string{"method", "path", "status", "service"},
	)

	// HTTPRequestDuration measures HTTP request duration
	HTTPRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "http_request_duration_seconds",
			Help:      "HTTP request duration in seconds",
			Buckets:   []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"method", "path", "service"},
	)

	// HTTPRequestSize measures HTTP request size
	HTTPRequestSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "http_request_size_bytes",
			Help:      "HTTP request size in bytes",
			Buckets:   prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"method", "path", "service"},
	)

	// HTTPResponseSize measures HTTP response size
	HTTPResponseSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "http_response_size_bytes",
			Help:      "HTTP response size in bytes",
			Buckets:   prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"method", "path", "service"},
	)

	// ActiveConnections tracks active connections
	ActiveConnections = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "active_connections",
			Help:      "Number of active connections",
		},
		[]string{"service"},
	)

	// ========== Live Streaming Metrics ==========

	// LiveRoomsActive tracks active live rooms
	LiveRoomsActive = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "live_rooms_active",
			Help:      "Number of active live rooms",
		},
		[]string{"tenant_id"},
	)

	// LiveRoomsTotal tracks total live rooms
	LiveRoomsTotal = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "live_rooms_total",
			Help:      "Total number of live rooms",
		},
		[]string{"tenant_id", "status"},
	)

	// LiveViewers tracks live viewers
	LiveViewers = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "live_viewers",
			Help:      "Number of live viewers",
		},
		[]string{"tenant_id", "room_id"},
	)

	// LiveViewersTotal tracks total viewers across all rooms
	LiveViewersTotal = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "live_viewers_total",
			Help:      "Total number of live viewers across all rooms",
		},
		[]string{"tenant_id"},
	)

	// LiveStreamDuration tracks live stream duration
	LiveStreamDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "live_stream_duration_seconds",
			Help:      "Live stream duration in seconds",
			Buckets:   []float64{60, 300, 600, 1800, 3600, 7200, 14400},
		},
		[]string{"tenant_id"},
	)

	// LiveDanmakuTotal counts total danmaku messages
	LiveDanmakuTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "live_danmaku_total",
			Help:      "Total number of danmaku messages",
		},
		[]string{"tenant_id", "room_id"},
	)

	// ========== Order Metrics ==========

	// OrdersTotal counts total orders
	OrdersTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "orders_total",
			Help:      "Total number of orders",
		},
		[]string{"tenant_id", "status"},
	)

	// OrderAmount tracks order amounts
	OrderAmount = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "order_amount_yuan",
			Help:      "Order amount in yuan",
			Buckets:   []float64{10, 50, 100, 200, 500, 1000, 2000, 5000, 10000},
		},
		[]string{"tenant_id"},
	)

	// OrderProcessingDuration tracks order processing time
	OrderProcessingDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "order_processing_duration_seconds",
			Help:      "Order processing duration in seconds",
			Buckets:   []float64{0.1, 0.5, 1, 2, 5, 10, 30},
		},
		[]string{"tenant_id", "operation"},
	)

	// RefundsTotal counts total refunds
	RefundsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "refunds_total",
			Help:      "Total number of refunds",
		},
		[]string{"tenant_id", "status"},
	)

	// ========== Traffic Metrics ==========

	// TrafficConsumed tracks traffic consumption
	TrafficConsumed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "traffic_consumed_bytes",
			Help:      "Total traffic consumed in bytes",
		},
		[]string{"tenant_id"},
	)

	// TrafficRemaining tracks remaining traffic
	TrafficRemaining = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "traffic_remaining_bytes",
			Help:      "Remaining traffic in bytes",
		},
		[]string{"tenant_id"},
	)

	// TrafficPoolTotal tracks total traffic pool
	TrafficPoolTotal = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "traffic_pool_total_bytes",
			Help:      "Total traffic pool in bytes",
		},
	)

	// TrafficPoolAllocated tracks allocated traffic
	TrafficPoolAllocated = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "traffic_pool_allocated_bytes",
			Help:      "Allocated traffic from pool in bytes",
		},
	)

	// ========== Database Metrics ==========

	// DatabaseQueryDuration measures database query duration
	DatabaseQueryDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "database_query_duration_seconds",
			Help:      "Database query duration in seconds",
			Buckets:   []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"operation", "table"},
	)

	// DatabaseQueriesTotal counts total database queries
	DatabaseQueriesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "database_queries_total",
			Help:      "Total number of database queries",
		},
		[]string{"operation", "table", "status"},
	)

	// DatabaseConnectionsActive tracks active database connections
	DatabaseConnectionsActive = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "database_connections_active",
			Help:      "Number of active database connections",
		},
	)

	// DatabaseConnectionsIdle tracks idle database connections
	DatabaseConnectionsIdle = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "database_connections_idle",
			Help:      "Number of idle database connections",
		},
	)

	// ========== Redis Metrics ==========

	// RedisOperationDuration measures Redis operation duration
	RedisOperationDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "redis_operation_duration_seconds",
			Help:      "Redis operation duration in seconds",
			Buckets:   []float64{0.0001, 0.0005, 0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5},
		},
		[]string{"operation"},
	)

	// RedisOperationsTotal counts total Redis operations
	RedisOperationsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "redis_operations_total",
			Help:      "Total number of Redis operations",
		},
		[]string{"operation", "status"},
	)

	// RedisCacheHits tracks cache hits
	RedisCacheHits = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "redis_cache_hits_total",
			Help:      "Total number of cache hits",
		},
		[]string{"cache_type"},
	)

	// RedisCacheMisses tracks cache misses
	RedisCacheMisses = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "redis_cache_misses_total",
			Help:      "Total number of cache misses",
		},
		[]string{"cache_type"},
	)

	// ========== Tenant Metrics ==========

	// TenantsActive tracks active tenants
	TenantsActive = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "tenants_active",
			Help:      "Number of active tenants",
		},
	)

	// TenantsTotal tracks total tenants
	TenantsTotal = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "tenants_total",
			Help:      "Total number of tenants",
		},
		[]string{"status"},
	)

	// TenantHeartbeatLatency tracks tenant heartbeat latency
	TenantHeartbeatLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "tenant_heartbeat_latency_seconds",
			Help:      "Tenant heartbeat latency in seconds",
			Buckets:   []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"tenant_id"},
	)

	// TenantHeartbeatFailures tracks tenant heartbeat failures
	TenantHeartbeatFailures = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "tenant_heartbeat_failures_total",
			Help:      "Total number of tenant heartbeat failures",
		},
		[]string{"tenant_id"},
	)

	// ========== User Metrics ==========

	// UsersOnline tracks online users
	UsersOnline = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "users_online",
			Help:      "Number of online users",
		},
		[]string{"tenant_id"},
	)

	// UsersTotal tracks total users
	UsersTotal = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "users_total",
			Help:      "Total number of users",
		},
		[]string{"tenant_id"},
	)

	// UserRegistrations tracks user registrations
	UserRegistrations = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "user_registrations_total",
			Help:      "Total number of user registrations",
		},
		[]string{"tenant_id"},
	)

	// ========== WebSocket Metrics ==========

	// WebSocketConnections tracks WebSocket connections
	WebSocketConnections = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "websocket_connections",
			Help:      "Number of WebSocket connections",
		},
		[]string{"tenant_id", "room_id"},
	)

	// WebSocketMessagesTotal counts total WebSocket messages
	WebSocketMessagesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "websocket_messages_total",
			Help:      "Total number of WebSocket messages",
		},
		[]string{"tenant_id", "direction"},
	)

	// ========== System Metrics ==========

	// SystemInfo provides system information
	SystemInfo = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "system_info",
			Help:      "System information",
		},
		[]string{"version", "go_version", "service"},
	)

	// GoroutinesCount tracks number of goroutines
	GoroutinesCount = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "goroutines_count",
			Help:      "Number of goroutines",
		},
	)

	// MemoryAllocated tracks allocated memory
	MemoryAllocated = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "memory_allocated_bytes",
			Help:      "Allocated memory in bytes",
		},
	)

	// ========== Business Metrics ==========

	// CommissionTotal tracks total commission
	CommissionTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "commission_total_yuan",
			Help:      "Total commission in yuan",
		},
		[]string{"tenant_id"},
	)

	// ProductsTotal tracks total products
	ProductsTotal = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "products_total",
			Help:      "Total number of products",
		},
		[]string{"tenant_id", "status"},
	)

	// PushURLGenerations tracks push URL generations
	PushURLGenerations = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "push_url_generations_total",
			Help:      "Total number of push URL generations",
		},
		[]string{"tenant_id", "status"},
	)
)

var (
	// Custom registry to avoid conflicts with default registry during tests
	Registry = prometheus.NewRegistry()
	
	// metricsRegistered tracks if metrics have been registered
	metricsRegistered = false
)

func init() {
	registerMetrics()
}

// registerMetrics registers all metrics with the custom registry
// This function is safe to call multiple times
func registerMetrics() {
	if metricsRegistered {
		return
	}
	
	// Register all metrics with custom registry
	Registry.MustRegister(
		// HTTP metrics
		HTTPRequestsTotal,
		HTTPRequestDuration,
		HTTPRequestSize,
		HTTPResponseSize,
		ActiveConnections,

		// Live streaming metrics
		LiveRoomsActive,
		LiveRoomsTotal,
		LiveViewers,
		LiveViewersTotal,
		LiveStreamDuration,
		LiveDanmakuTotal,

		// Order metrics
		OrdersTotal,
		OrderAmount,
		OrderProcessingDuration,
		RefundsTotal,

		// Traffic metrics
		TrafficConsumed,
		TrafficRemaining,
		TrafficPoolTotal,
		TrafficPoolAllocated,

		// Database metrics
		DatabaseQueryDuration,
		DatabaseQueriesTotal,
		DatabaseConnectionsActive,
		DatabaseConnectionsIdle,

		// Redis metrics
		RedisOperationDuration,
		RedisOperationsTotal,
		RedisCacheHits,
		RedisCacheMisses,

		// Tenant metrics
		TenantsActive,
		TenantsTotal,
		TenantHeartbeatLatency,
		TenantHeartbeatFailures,

		// User metrics
		UsersOnline,
		UsersTotal,
		UserRegistrations,

		// WebSocket metrics
		WebSocketConnections,
		WebSocketMessagesTotal,

		// System metrics
		SystemInfo,
		GoroutinesCount,
		MemoryAllocated,

		// Business metrics
		CommissionTotal,
		ProductsTotal,
		PushURLGenerations,
	)

	// Register Go runtime metrics with custom registry
	Registry.MustRegister(collectors.NewGoCollector())
	Registry.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	
	metricsRegistered = true
}

// MetricsHandler returns the Prometheus metrics handler
func MetricsHandler() echo.HandlerFunc {
	h := promhttp.HandlerFor(Registry, promhttp.HandlerOpts{})
	return func(c echo.Context) error {
		h.ServeHTTP(c.Response(), c.Request())
		return nil
	}
}

// SetupMetricsRoute sets up the /metrics endpoint
func SetupMetricsRoute(e *echo.Echo) {
	e.GET("/metrics", MetricsHandler())
}

// SetSystemInfo sets system information metric
func SetSystemInfo(version, service string) {
	SystemInfo.WithLabelValues(version, runtime.Version(), service).Set(1)
}

// UpdateRuntimeMetrics updates runtime metrics (call periodically)
func UpdateRuntimeMetrics() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	GoroutinesCount.Set(float64(runtime.NumGoroutine()))
	MemoryAllocated.Set(float64(m.Alloc))
}

// StartRuntimeMetricsCollector starts a goroutine to collect runtime metrics
func StartRuntimeMetricsCollector(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			UpdateRuntimeMetrics()
		}
	}()
}

// RecordHTTPRequest records HTTP request metrics
func RecordHTTPRequest(method, path, status, service string, duration time.Duration, requestSize, responseSize int64) {
	HTTPRequestsTotal.WithLabelValues(method, path, status, service).Inc()
	HTTPRequestDuration.WithLabelValues(method, path, service).Observe(duration.Seconds())
	if requestSize > 0 {
		HTTPRequestSize.WithLabelValues(method, path, service).Observe(float64(requestSize))
	}
	if responseSize > 0 {
		HTTPResponseSize.WithLabelValues(method, path, service).Observe(float64(responseSize))
	}
}

// RecordDatabaseQuery records database query metrics
func RecordDatabaseQuery(operation, table string, duration time.Duration, err error) {
	status := "success"
	if err != nil {
		status = "error"
	}
	DatabaseQueryDuration.WithLabelValues(operation, table).Observe(duration.Seconds())
	DatabaseQueriesTotal.WithLabelValues(operation, table, status).Inc()
}

// RecordRedisOperation records Redis operation metrics
func RecordRedisOperation(operation string, duration time.Duration, err error) {
	status := "success"
	if err != nil {
		status = "error"
	}
	RedisOperationDuration.WithLabelValues(operation).Observe(duration.Seconds())
	RedisOperationsTotal.WithLabelValues(operation, status).Inc()
}

// RecordCacheHit records a cache hit
func RecordCacheHit(cacheType string) {
	RedisCacheHits.WithLabelValues(cacheType).Inc()
}

// RecordCacheMiss records a cache miss
func RecordCacheMiss(cacheType string) {
	RedisCacheMisses.WithLabelValues(cacheType).Inc()
}

// RecordOrder records order metrics
func RecordOrder(tenantID, status string, amount float64) {
	OrdersTotal.WithLabelValues(tenantID, status).Inc()
	OrderAmount.WithLabelValues(tenantID).Observe(amount)
}

// RecordLiveRoom records live room metrics
func RecordLiveRoom(tenantID, status string, count float64) {
	LiveRoomsTotal.WithLabelValues(tenantID, status).Set(count)
}

// RecordLiveViewers records live viewers metrics
func RecordLiveViewers(tenantID, roomID string, count float64) {
	LiveViewers.WithLabelValues(tenantID, roomID).Set(count)
}

// RecordTrafficConsumption records traffic consumption
func RecordTrafficConsumption(tenantID string, bytes float64) {
	TrafficConsumed.WithLabelValues(tenantID).Add(bytes)
}

// RecordTenantHeartbeat records tenant heartbeat metrics
func RecordTenantHeartbeat(tenantID string, latency time.Duration, success bool) {
	TenantHeartbeatLatency.WithLabelValues(tenantID).Observe(latency.Seconds())
	if !success {
		TenantHeartbeatFailures.WithLabelValues(tenantID).Inc()
	}
}

// RecordWebSocketConnection records WebSocket connection metrics
func RecordWebSocketConnection(tenantID, roomID string, delta float64) {
	WebSocketConnections.WithLabelValues(tenantID, roomID).Add(delta)
}

// RecordWebSocketMessage records WebSocket message metrics
func RecordWebSocketMessage(tenantID, direction string) {
	WebSocketMessagesTotal.WithLabelValues(tenantID, direction).Inc()
}

// RecordPushURLGeneration records push URL generation metrics
func RecordPushURLGeneration(tenantID string, success bool) {
	status := "success"
	if !success {
		status = "error"
	}
	PushURLGenerations.WithLabelValues(tenantID, status).Inc()
}
