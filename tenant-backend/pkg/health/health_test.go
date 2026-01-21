package health

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 2: Health Check Response Time**
// **Validates: Requirements 1.5**
// For any health check request, the response time should be less than 5 seconds
// and return valid health status.

// TestHealthCheckResponseTime_Property tests that health check responses
// are returned within the configured timeout for any number of checkers.
func TestHealthCheckResponseTime_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 20

	properties := gopter.NewProperties(parameters)

	// Property: For any number of health checkers (0-10) with varying delays,
	// the health check should complete within the configured timeout.
	properties.Property("health check completes within timeout", prop.ForAll(
		func(numCheckers int, checkerDelayMs int, timeoutMs int) bool {
			// Ensure timeout is reasonable
			if timeoutMs < 100 {
				timeoutMs = 100
			}
			timeout := time.Duration(timeoutMs) * time.Millisecond
			checkerDelay := time.Duration(checkerDelayMs) * time.Millisecond

			// Create handler with the generated timeout
			cfg := Config{
				Version:      "test",
				CheckTimeout: timeout,
			}
			handler := NewHandlerWithConfig(cfg)

			// Add the generated number of checkers
			for i := 0; i < numCheckers; i++ {
				handler.AddChecker("checker", func(ctx context.Context) ComponentHealth {
					select {
					case <-time.After(checkerDelay):
						return ComponentHealth{Status: StatusUp}
					case <-ctx.Done():
						return ComponentHealth{Status: StatusUp}
					}
				})
			}

			// Create test request
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			// Measure response time
			start := time.Now()
			err := handler.Check(c)
			elapsed := time.Since(start)

			// Verify no error
			if err != nil {
				t.Logf("Health check error: %v", err)
				return false
			}

			// Verify response time is within timeout (with buffer for overhead)
			maxAllowedTime := timeout + 200*time.Millisecond
			if elapsed > maxAllowedTime {
				t.Logf("Health check took %v, expected <= %v", elapsed, maxAllowedTime)
				return false
			}

			// Verify response is valid JSON
			var response HealthResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Logf("Invalid JSON response: %v", err)
				return false
			}

			// Verify response has required fields
			if response.Status != StatusUp && response.Status != StatusDown && response.Status != StatusDegraded {
				t.Logf("Invalid status: %v", response.Status)
				return false
			}

			if response.Timestamp.IsZero() {
				t.Log("Missing timestamp")
				return false
			}

			return true
		},
		// Generate 0-5 checkers
		gen.IntRange(0, 5),
		// Generate checker delay between 0-100ms
		gen.IntRange(0, 100),
		// Generate timeout between 200-1000ms
		gen.IntRange(200, 1000),
	))

	properties.TestingRun(t)
}

// TestHealthCheckStatusConsistency_Property tests that health check status
// correctly reflects the status of all components.
func TestHealthCheckStatusConsistency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: If any checker returns StatusDown, the overall status should be StatusDown.
	// If all checkers return StatusUp, the overall status should be StatusUp.
	properties.Property("status reflects component health", prop.ForAll(
		func(numUp int, numDown int, numDegraded int) bool {
			cfg := Config{
				Version:      "test",
				CheckTimeout: 5 * time.Second,
			}
			handler := NewHandlerWithConfig(cfg)

			// Add up checkers
			for i := 0; i < numUp; i++ {
				handler.AddChecker("up", func(ctx context.Context) ComponentHealth {
					return ComponentHealth{Status: StatusUp}
				})
			}

			// Add down checkers
			for i := 0; i < numDown; i++ {
				handler.AddChecker("down", func(ctx context.Context) ComponentHealth {
					return ComponentHealth{Status: StatusDown}
				})
			}

			// Add degraded checkers
			for i := 0; i < numDegraded; i++ {
				handler.AddChecker("degraded", func(ctx context.Context) ComponentHealth {
					return ComponentHealth{Status: StatusDegraded}
				})
			}

			// Create test request
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			err := handler.Check(c)
			if err != nil {
				t.Logf("Health check error: %v", err)
				return false
			}

			var response HealthResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Logf("Invalid JSON response: %v", err)
				return false
			}

			// Verify status logic
			if numDown > 0 {
				// If any checker is down, overall should be down
				if response.Status != StatusDown {
					t.Logf("Expected StatusDown when %d checkers are down, got %v", numDown, response.Status)
					return false
				}
			} else if numDegraded > 0 {
				// If any checker is degraded (and none down), overall should be degraded
				if response.Status != StatusDegraded {
					t.Logf("Expected StatusDegraded when %d checkers are degraded, got %v", numDegraded, response.Status)
					return false
				}
			} else {
				// All checkers are up (or no checkers), overall should be up
				if response.Status != StatusUp {
					t.Logf("Expected StatusUp when all checkers are up, got %v", response.Status)
					return false
				}
			}

			// Verify HTTP status code
			if numDown > 0 && rec.Code != http.StatusServiceUnavailable {
				t.Logf("Expected 503 when down, got %d", rec.Code)
				return false
			}
			if numDown == 0 && rec.Code != http.StatusOK {
				t.Logf("Expected 200 when not down, got %d", rec.Code)
				return false
			}

			return true
		},
		// Generate 0-3 up checkers
		gen.IntRange(0, 3),
		// Generate 0-2 down checkers
		gen.IntRange(0, 2),
		// Generate 0-2 degraded checkers
		gen.IntRange(0, 2),
	))

	properties.TestingRun(t)
}

// TestLivenessCheck tests the liveness endpoint.
func TestLivenessCheck(t *testing.T) {
	handler := NewHandler()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handler.Liveness(c)
	if err != nil {
		t.Errorf("Liveness check error: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Errorf("Invalid JSON response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("Expected status 'ok', got %v", response["status"])
	}
}

// TestReadinessCheck tests the readiness endpoint.
func TestReadinessCheck(t *testing.T) {
	handler := NewHandler()

	// Add a healthy checker
	handler.AddChecker("test", func(ctx context.Context) ComponentHealth {
		return ComponentHealth{Status: StatusUp}
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handler.Readiness(c)
	if err != nil {
		t.Errorf("Readiness check error: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	var response ReadinessResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Errorf("Invalid JSON response: %v", err)
	}

	if !response.Ready {
		t.Error("Expected ready to be true")
	}
}

// TestReadinessCheckUnhealthy tests the readiness endpoint when a component is unhealthy.
func TestReadinessCheckUnhealthy(t *testing.T) {
	handler := NewHandler()

	// Add an unhealthy checker
	handler.AddChecker("test", func(ctx context.Context) ComponentHealth {
		return ComponentHealth{Status: StatusDown, Message: "test failure"}
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handler.Readiness(c)
	if err != nil {
		t.Errorf("Readiness check error: %v", err)
	}

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status 503, got %d", rec.Code)
	}

	var response ReadinessResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Errorf("Invalid JSON response: %v", err)
	}

	if response.Ready {
		t.Error("Expected ready to be false")
	}
}

// TestDatabaseChecker tests the database health checker factory.
func TestDatabaseChecker(t *testing.T) {
	// Test successful ping
	successChecker := DatabaseChecker(func(ctx context.Context) error {
		return nil
	})

	health := successChecker(context.Background())
	if health.Status != StatusUp {
		t.Errorf("Expected StatusUp, got %v", health.Status)
	}

	// Test failed ping
	failChecker := DatabaseChecker(func(ctx context.Context) error {
		return context.DeadlineExceeded
	})

	health = failChecker(context.Background())
	if health.Status != StatusDown {
		t.Errorf("Expected StatusDown, got %v", health.Status)
	}
}

// TestRedisChecker tests the Redis health checker factory.
func TestRedisChecker(t *testing.T) {
	// Test successful ping
	successChecker := RedisChecker(func(ctx context.Context) error {
		return nil
	})

	health := successChecker(context.Background())
	if health.Status != StatusUp {
		t.Errorf("Expected StatusUp, got %v", health.Status)
	}

	// Test failed ping
	failChecker := RedisChecker(func(ctx context.Context) error {
		return context.DeadlineExceeded
	})

	health = failChecker(context.Background())
	if health.Status != StatusDown {
		t.Errorf("Expected StatusDown, got %v", health.Status)
	}
}

// TestSetVersion tests the SetVersion method.
func TestSetVersion(t *testing.T) {
	handler := NewHandler()
	handler.SetVersion("1.0.0")

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handler.Check(c)
	if err != nil {
		t.Errorf("Health check error: %v", err)
	}

	var response HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Errorf("Invalid JSON response: %v", err)
	}

	if response.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got %v", response.Version)
	}
}

// TestRemoveChecker tests the RemoveChecker method.
func TestRemoveChecker(t *testing.T) {
	handler := NewHandler()

	handler.AddChecker("test", func(ctx context.Context) ComponentHealth {
		return ComponentHealth{Status: StatusDown}
	})

	// Remove the checker
	handler.RemoveChecker("test")

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handler.Check(c)
	if err != nil {
		t.Errorf("Health check error: %v", err)
	}

	var response HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Errorf("Invalid JSON response: %v", err)
	}

	// Should be up since no checkers
	if response.Status != StatusUp {
		t.Errorf("Expected StatusUp after removing checker, got %v", response.Status)
	}
}

// TestCustomReadinessCheck tests the custom readiness check function.
func TestCustomReadinessCheck(t *testing.T) {
	handler := NewHandler()

	// Set custom readiness check that returns false
	handler.SetReadinessCheck(func(ctx context.Context) bool {
		return false
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handler.Readiness(c)
	if err != nil {
		t.Errorf("Readiness check error: %v", err)
	}

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status 503, got %d", rec.Code)
	}
}
