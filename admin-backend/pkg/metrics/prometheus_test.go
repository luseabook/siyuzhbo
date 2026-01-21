package metrics

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// RequiredMetricType represents a required metric type for validation
type RequiredMetricType struct {
	Name        string
	Type        string // histogram, counter, gauge
	Description string
}

// RequiredMetrics defines all metrics that must be present per Requirements 6.1-6.4
var RequiredMetrics = []RequiredMetricType{
	// Requirement 6.1: HTTP request duration histograms
	{Name: "live_commerce_http_request_duration_seconds", Type: "histogram", Description: "HTTP request duration"},
	
	// Requirement 6.2: Active connection counts
	{Name: "live_commerce_active_connections", Type: "gauge", Description: "Active connections"},
	
	// Requirement 6.3: Database query duration histograms
	{Name: "live_commerce_database_query_duration_seconds", Type: "histogram", Description: "Database query duration"},
	
	// Requirement 6.4: Go runtime metrics (provided by GoCollector)
	{Name: "go_goroutines", Type: "gauge", Description: "Go goroutines"},
	{Name: "go_memstats_alloc_bytes", Type: "gauge", Description: "Go memory allocation"},
	{Name: "go_gc_duration_seconds", Type: "summary", Description: "Go GC duration"},
}

// TestMetricsEndpointReturnsValidResponse tests that the metrics endpoint returns a valid response
func TestMetricsEndpointReturnsValidResponse(t *testing.T) {
	e := echo.New()
	SetupMetricsRoute(e)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	if len(body) == 0 {
		t.Error("Expected non-empty metrics response")
	}
}

// TestMetricsEndpointContainsRequiredMetrics tests that all required metrics are present
func TestMetricsEndpointContainsRequiredMetrics(t *testing.T) {
	// First, record some metrics to ensure they appear in the output
	// Histograms and gauges don't appear until they have been observed/set
	RecordHTTPRequest("GET", "/test", "200", "test", 100*time.Millisecond, 100, 200)
	RecordDatabaseQuery("SELECT", "test", 50*time.Millisecond, nil)
	ActiveConnections.WithLabelValues("test").Set(1)
	UpdateRuntimeMetrics()

	e := echo.New()
	SetupMetricsRoute(e)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	metricsOutput := string(body)

	for _, metric := range RequiredMetrics {
		if !strings.Contains(metricsOutput, metric.Name) {
			t.Errorf("Required metric %s (%s) not found in metrics output", metric.Name, metric.Description)
		}
	}
}

// TestRecordHTTPRequestUpdatesMetrics tests that recording HTTP requests updates metrics
func TestRecordHTTPRequestUpdatesMetrics(t *testing.T) {
	// Record a sample HTTP request
	RecordHTTPRequest("GET", "/api/test", "200", "admin", 100*time.Millisecond, 100, 200)

	e := echo.New()
	SetupMetricsRoute(e)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	metricsOutput := string(body)

	// Check that HTTP request metrics are recorded
	if !strings.Contains(metricsOutput, "live_commerce_http_requests_total") {
		t.Error("HTTP requests total metric not found")
	}
	if !strings.Contains(metricsOutput, "live_commerce_http_request_duration_seconds") {
		t.Error("HTTP request duration metric not found")
	}
}

// TestRecordDatabaseQueryUpdatesMetrics tests that recording database queries updates metrics
func TestRecordDatabaseQueryUpdatesMetrics(t *testing.T) {
	// Record a sample database query
	RecordDatabaseQuery("SELECT", "users", 50*time.Millisecond, nil)

	e := echo.New()
	SetupMetricsRoute(e)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	metricsOutput := string(body)

	// Check that database query metrics are recorded
	if !strings.Contains(metricsOutput, "live_commerce_database_query_duration_seconds") {
		t.Error("Database query duration metric not found")
	}
	if !strings.Contains(metricsOutput, "live_commerce_database_queries_total") {
		t.Error("Database queries total metric not found")
	}
}

// TestUpdateRuntimeMetrics tests that runtime metrics are updated
func TestUpdateRuntimeMetrics(t *testing.T) {
	// Update runtime metrics
	UpdateRuntimeMetrics()

	e := echo.New()
	SetupMetricsRoute(e)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	metricsOutput := string(body)

	// Check that custom runtime metrics are recorded
	if !strings.Contains(metricsOutput, "live_commerce_goroutines_count") {
		t.Error("Goroutines count metric not found")
	}
	if !strings.Contains(metricsOutput, "live_commerce_memory_allocated_bytes") {
		t.Error("Memory allocated metric not found")
	}
}

// Property-based test for metrics endpoint completeness
// **Feature: production-deployment, Property 9: Metrics Endpoint Completeness**
// **Validates: Requirements 6.1, 6.2, 6.3, 6.4**
func TestPropertyMetricsEndpointCompleteness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	e := echo.New()
	SetupMetricsRoute(e)

	// Initialize metrics by recording some values first
	// This is necessary because Prometheus metrics don't appear until observed
	RecordHTTPRequest("GET", "/init", "200", "init", 1*time.Millisecond, 1, 1)
	RecordDatabaseQuery("SELECT", "init", 1*time.Millisecond, nil)
	ActiveConnections.WithLabelValues("init").Set(1)
	UpdateRuntimeMetrics()

	// Property: For any valid metrics request, all required metric types should be present
	properties.Property("metrics endpoint contains all required metric types", prop.ForAll(
		func(requestID int) bool {
			req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				return false
			}

			body, err := io.ReadAll(rec.Body)
			if err != nil {
				return false
			}

			metricsOutput := string(body)

			// Check all required metrics are present
			for _, metric := range RequiredMetrics {
				if !strings.Contains(metricsOutput, metric.Name) {
					t.Logf("Missing required metric: %s", metric.Name)
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 1000), // Generate different request IDs to simulate multiple requests
	))

	// Property: For any recorded HTTP request, the metrics should reflect the recording
	properties.Property("HTTP request recording updates metrics correctly", prop.ForAll(
		func(method string, path string, status string, durationMs int) bool {
			duration := time.Duration(durationMs) * time.Millisecond
			RecordHTTPRequest(method, path, status, "test-service", duration, 100, 200)

			req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			body, err := io.ReadAll(rec.Body)
			if err != nil {
				return false
			}

			metricsOutput := string(body)

			// Verify HTTP request metrics are present
			hasRequestsTotal := strings.Contains(metricsOutput, "live_commerce_http_requests_total")
			hasDuration := strings.Contains(metricsOutput, "live_commerce_http_request_duration_seconds")

			return hasRequestsTotal && hasDuration
		},
		gen.OneConstOf("GET", "POST", "PUT", "DELETE"),
		gen.OneConstOf("/api/v1/users", "/api/v1/orders", "/api/v1/products", "/health"),
		gen.OneConstOf("200", "201", "400", "404", "500"),
		gen.IntRange(1, 5000), // Duration in milliseconds
	))

	// Property: For any recorded database query, the metrics should reflect the recording
	properties.Property("database query recording updates metrics correctly", prop.ForAll(
		func(operation string, table string, durationMs int, hasError bool) bool {
			duration := time.Duration(durationMs) * time.Millisecond
			var err error
			if hasError {
				err = io.EOF // Use a simple error for testing
			}
			RecordDatabaseQuery(operation, table, duration, err)

			req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			body, readErr := io.ReadAll(rec.Body)
			if readErr != nil {
				return false
			}

			metricsOutput := string(body)

			// Verify database query metrics are present
			hasQueryDuration := strings.Contains(metricsOutput, "live_commerce_database_query_duration_seconds")
			hasQueriesTotal := strings.Contains(metricsOutput, "live_commerce_database_queries_total")

			return hasQueryDuration && hasQueriesTotal
		},
		gen.OneConstOf("SELECT", "INSERT", "UPDATE", "DELETE"),
		gen.OneConstOf("users", "orders", "products", "tenants", "live_rooms"),
		gen.IntRange(1, 1000), // Duration in milliseconds
		gen.Bool(),           // Whether there's an error
	))

	// Property: Go runtime metrics should always be present
	properties.Property("Go runtime metrics are always present", prop.ForAll(
		func(_ int) bool {
			UpdateRuntimeMetrics()

			req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			body, err := io.ReadAll(rec.Body)
			if err != nil {
				return false
			}

			metricsOutput := string(body)

			// Check Go runtime metrics from GoCollector
			hasGoroutines := strings.Contains(metricsOutput, "go_goroutines")
			hasMemstats := strings.Contains(metricsOutput, "go_memstats_alloc_bytes")
			hasGC := strings.Contains(metricsOutput, "go_gc_duration_seconds")

			return hasGoroutines && hasMemstats && hasGC
		},
		gen.IntRange(1, 100),
	))

	properties.TestingRun(t)
}

// TestMetricsContentType verifies the metrics endpoint returns correct content type
func TestMetricsContentType(t *testing.T) {
	e := echo.New()
	SetupMetricsRoute(e)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	contentType := rec.Header().Get("Content-Type")
	if !strings.Contains(contentType, "text/plain") && !strings.Contains(contentType, "text/plain; version=0.0.4") {
		// Prometheus metrics can return either text/plain or the versioned format
		if !strings.HasPrefix(contentType, "text/") {
			t.Errorf("Expected text content type, got %s", contentType)
		}
	}
}

// TestActiveConnectionsMetric tests the active connections gauge
func TestActiveConnectionsMetric(t *testing.T) {
	// Set active connections
	ActiveConnections.WithLabelValues("admin").Set(10)

	e := echo.New()
	SetupMetricsRoute(e)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	metricsOutput := string(body)

	if !strings.Contains(metricsOutput, "live_commerce_active_connections") {
		t.Error("Active connections metric not found")
	}
}
