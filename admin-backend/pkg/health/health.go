// Package health provides health check functionality for the application.
package health

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

// Status represents the health status of a component
type Status string

const (
	StatusUp      Status = "up"
	StatusDown    Status = "down"
	StatusDegraded Status = "degraded"
)

// ComponentHealth represents the health of a single component
type ComponentHealth struct {
	Status   Status        `json:"status"`
	Message  string        `json:"message,omitempty"`
	Duration time.Duration `json:"duration_ms,omitempty"`
}

// HealthResponse represents the overall health response
type HealthResponse struct {
	Status     Status                     `json:"status"`
	Timestamp  time.Time                  `json:"timestamp"`
	Version    string                     `json:"version,omitempty"`
	Components map[string]ComponentHealth `json:"components,omitempty"`
}

// ReadinessResponse represents the readiness check response
type ReadinessResponse struct {
	Status    Status    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Ready     bool      `json:"ready"`
}

// Checker is a function that checks the health of a component
type Checker func(ctx context.Context) ComponentHealth

// Handler handles health check requests
type Handler struct {
	checkers       map[string]Checker
	mu             sync.RWMutex
	version        string
	checkTimeout   time.Duration
	readinessCheck func(ctx context.Context) bool
}

// Config holds configuration for the health handler
type Config struct {
	Version      string
	CheckTimeout time.Duration
}

// DefaultConfig returns the default health handler configuration
func DefaultConfig() Config {
	return Config{
		Version:      "unknown",
		CheckTimeout: 5 * time.Second,
	}
}

// NewHandler creates a new health handler
func NewHandler() *Handler {
	return NewHandlerWithConfig(DefaultConfig())
}

// NewHandlerWithConfig creates a new health handler with custom configuration
func NewHandlerWithConfig(cfg Config) *Handler {
	if cfg.CheckTimeout == 0 {
		cfg.CheckTimeout = 5 * time.Second
	}
	return &Handler{
		checkers:     make(map[string]Checker),
		version:      cfg.Version,
		checkTimeout: cfg.CheckTimeout,
	}
}

// SetVersion sets the application version
func (h *Handler) SetVersion(version string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.version = version
}

// SetReadinessCheck sets a custom readiness check function
func (h *Handler) SetReadinessCheck(check func(ctx context.Context) bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.readinessCheck = check
}

// AddChecker adds a health checker for a component
func (h *Handler) AddChecker(name string, checker Checker) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checkers[name] = checker
}

// RemoveChecker removes a health checker
func (h *Handler) RemoveChecker(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.checkers, name)
}

// Check performs health checks on all components
// This is the /health endpoint handler
func (h *Handler) Check(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), h.checkTimeout)
	defer cancel()

	h.mu.RLock()
	checkers := make(map[string]Checker, len(h.checkers))
	for k, v := range h.checkers {
		checkers[k] = v
	}
	version := h.version
	h.mu.RUnlock()

	response := HealthResponse{
		Status:     StatusUp,
		Timestamp:  time.Now(),
		Version:    version,
		Components: make(map[string]ComponentHealth),
	}

	// Run all health checks concurrently
	var wg sync.WaitGroup
	var mu sync.Mutex
	
	for name, checker := range checkers {
		wg.Add(1)
		go func(name string, checker Checker) {
			defer wg.Done()
			
			start := time.Now()
			health := checker(ctx)
			health.Duration = time.Since(start)
			
			mu.Lock()
			response.Components[name] = health
			if health.Status == StatusDown {
				response.Status = StatusDown
			} else if health.Status == StatusDegraded && response.Status != StatusDown {
				response.Status = StatusDegraded
			}
			mu.Unlock()
		}(name, checker)
	}
	
	wg.Wait()

	statusCode := http.StatusOK
	if response.Status == StatusDown {
		statusCode = http.StatusServiceUnavailable
	}

	return c.JSON(statusCode, response)
}

// Liveness returns a simple liveness check handler
// This is the /health/live endpoint handler
func (h *Handler) Liveness(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now(),
	})
}

// Readiness returns a readiness check handler
// This is the /health/ready endpoint handler
func (h *Handler) Readiness(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), h.checkTimeout)
	defer cancel()

	h.mu.RLock()
	checkers := make(map[string]Checker, len(h.checkers))
	for k, v := range h.checkers {
		checkers[k] = v
	}
	readinessCheck := h.readinessCheck
	h.mu.RUnlock()

	// If custom readiness check is set, use it
	if readinessCheck != nil {
		ready := readinessCheck(ctx)
		status := StatusUp
		statusCode := http.StatusOK
		if !ready {
			status = StatusDown
			statusCode = http.StatusServiceUnavailable
		}
		return c.JSON(statusCode, ReadinessResponse{
			Status:    status,
			Timestamp: time.Now(),
			Ready:     ready,
		})
	}

	// Otherwise, check all components
	ready := true
	for _, checker := range checkers {
		health := checker(ctx)
		if health.Status == StatusDown {
			ready = false
			break
		}
	}

	status := StatusUp
	statusCode := http.StatusOK
	if !ready {
		status = StatusDown
		statusCode = http.StatusServiceUnavailable
	}

	return c.JSON(statusCode, ReadinessResponse{
		Status:    status,
		Timestamp: time.Now(),
		Ready:     ready,
	})
}

// LivenessCheck returns a simple liveness check handler (standalone function)
func LivenessCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now(),
	})
}

// ReadinessCheck returns a readiness check handler (standalone function)
func ReadinessCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":    "ready",
		"timestamp": time.Now(),
	})
}

// DatabaseChecker creates a health checker for database connections
func DatabaseChecker(pingFunc func(ctx context.Context) error) Checker {
	return func(ctx context.Context) ComponentHealth {
		if err := pingFunc(ctx); err != nil {
			return ComponentHealth{
				Status:  StatusDown,
				Message: err.Error(),
			}
		}
		return ComponentHealth{
			Status: StatusUp,
		}
	}
}

// RedisChecker creates a health checker for Redis connections
func RedisChecker(pingFunc func(ctx context.Context) error) Checker {
	return func(ctx context.Context) ComponentHealth {
		if err := pingFunc(ctx); err != nil {
			return ComponentHealth{
				Status:  StatusDown,
				Message: err.Error(),
			}
		}
		return ComponentHealth{
			Status: StatusUp,
		}
	}
}

// SetupHealthRoutes sets up health check routes on the Echo instance
func SetupHealthRoutes(e *echo.Echo, handler *Handler) {
	e.GET("/health", handler.Check)
	e.GET("/health/live", handler.Liveness)
	e.GET("/health/ready", handler.Readiness)
	// Kubernetes-style endpoints
	e.GET("/healthz", handler.Liveness)
	e.GET("/readyz", handler.Readiness)
}
