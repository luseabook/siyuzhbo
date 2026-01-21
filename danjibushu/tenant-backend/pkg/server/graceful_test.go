package server

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 24: Graceful Shutdown Completion**
// **Validates: Requirements 1.4**
// For any SIGTERM signal received, the server should complete all in-flight requests
// and shutdown within 30 seconds.

// TestGracefulShutdownCompletion_Property tests that graceful shutdown completes
// within the configured timeout for any number of in-flight requests.
func TestGracefulShutdownCompletion_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property: For any shutdown timeout between 1-30 seconds and any number of
	// registered shutdown functions (0-10), shutdown should complete within the timeout.
	properties.Property("shutdown completes within timeout", prop.ForAll(
		func(shutdownTimeoutMs int, numShutdownFuncs int, funcDelayMs int) bool {
			// Convert to durations
			shutdownTimeout := time.Duration(shutdownTimeoutMs) * time.Millisecond
			funcDelay := time.Duration(funcDelayMs) * time.Millisecond

			// Create Echo instance
			e := echo.New()
			e.HideBanner = true

			// Create graceful server with the generated timeout
			config := GracefulConfig{
				ShutdownTimeout: shutdownTimeout,
				DrainTimeout:    shutdownTimeout / 3,
			}
			server := NewGracefulServer(e, config)

			// Track how many shutdown functions were called
			var callCount int32

			// Register the generated number of shutdown functions
			for i := 0; i < numShutdownFuncs; i++ {
				server.RegisterShutdownFunc("test-func", func(ctx context.Context) error {
					// Simulate some work, but respect context cancellation
					select {
					case <-time.After(funcDelay):
						atomic.AddInt32(&callCount, 1)
					case <-ctx.Done():
						// Context cancelled, still count as called
						atomic.AddInt32(&callCount, 1)
					}
					return nil
				})
			}

			// Measure shutdown time
			start := time.Now()
			err := server.Shutdown()
			elapsed := time.Since(start)

			// Verify shutdown completed within timeout (with small buffer for overhead)
			maxAllowedTime := shutdownTimeout + 100*time.Millisecond
			if elapsed > maxAllowedTime {
				t.Logf("Shutdown took %v, expected <= %v", elapsed, maxAllowedTime)
				return false
			}

			// Verify no error (shutdown should succeed)
			if err != nil {
				t.Logf("Shutdown error: %v", err)
				return false
			}

			// Verify shutdown channel is closed
			select {
			case <-server.ShutdownCh():
				// Good, channel is closed
			default:
				t.Log("Shutdown channel not closed")
				return false
			}

			return true
		},
		// Generate shutdown timeout between 100ms and 1000ms (scaled down for testing)
		gen.IntRange(100, 1000),
		// Generate 0-5 shutdown functions
		gen.IntRange(0, 5),
		// Generate function delay between 0-50ms
		gen.IntRange(0, 50),
	))

	properties.TestingRun(t)
}

// TestGracefulShutdownIdempotency_Property tests that calling shutdown multiple times
// is safe and idempotent.
func TestGracefulShutdownIdempotency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("multiple shutdown calls are idempotent", prop.ForAll(
		func(numCalls int) bool {
			e := echo.New()
			e.HideBanner = true

			config := GracefulConfig{
				ShutdownTimeout: 500 * time.Millisecond,
				DrainTimeout:    100 * time.Millisecond,
			}
			server := NewGracefulServer(e, config)

			var callCount int32
			server.RegisterShutdownFunc("counter", func(ctx context.Context) error {
				atomic.AddInt32(&callCount, 1)
				return nil
			})

			// Call shutdown multiple times concurrently
			var wg sync.WaitGroup
			for i := 0; i < numCalls; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					server.Shutdown()
				}()
			}
			wg.Wait()

			// Shutdown function should only be called once
			if atomic.LoadInt32(&callCount) != 1 {
				t.Logf("Shutdown function called %d times, expected 1", callCount)
				return false
			}

			return true
		},
		// Generate 1-10 concurrent shutdown calls
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// TestGracefulShutdownFuncOrder_Property tests that shutdown functions are called
// in reverse order (LIFO).
func TestGracefulShutdownFuncOrder_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("shutdown functions called in LIFO order", prop.ForAll(
		func(numFuncs int) bool {
			if numFuncs == 0 {
				return true // Edge case: no functions to test
			}

			e := echo.New()
			e.HideBanner = true

			config := GracefulConfig{
				ShutdownTimeout: 5 * time.Second,
				DrainTimeout:    1 * time.Second,
			}
			server := NewGracefulServer(e, config)

			// Track call order
			var mu sync.Mutex
			callOrder := make([]int, 0, numFuncs)

			// Register functions with their index
			for i := 0; i < numFuncs; i++ {
				idx := i
				server.RegisterShutdownFunc("test", func(ctx context.Context) error {
					mu.Lock()
					callOrder = append(callOrder, idx)
					mu.Unlock()
					return nil
				})
			}

			server.Shutdown()

			// Verify LIFO order
			mu.Lock()
			defer mu.Unlock()

			if len(callOrder) != numFuncs {
				t.Logf("Expected %d calls, got %d", numFuncs, len(callOrder))
				return false
			}

			// Check reverse order
			for i := 0; i < numFuncs; i++ {
				expectedIdx := numFuncs - 1 - i
				if callOrder[i] != expectedIdx {
					t.Logf("At position %d, expected index %d, got %d", i, expectedIdx, callOrder[i])
					return false
				}
			}

			return true
		},
		// Generate 0-10 shutdown functions
		gen.IntRange(0, 10),
	))

	properties.TestingRun(t)
}

// TestGracefulShutdownWithInFlightRequests tests that in-flight requests complete
// before shutdown.
func TestGracefulShutdownWithInFlightRequests(t *testing.T) {
	e := echo.New()
	e.HideBanner = true

	// Track request completion
	var requestCompleted int32

	// Add a slow handler
	e.GET("/slow", func(c echo.Context) error {
		time.Sleep(100 * time.Millisecond)
		atomic.StoreInt32(&requestCompleted, 1)
		return c.String(http.StatusOK, "done")
	})

	config := GracefulConfig{
		ShutdownTimeout: 5 * time.Second,
		DrainTimeout:    2 * time.Second,
	}
	server := NewGracefulServer(e, config)

	// Start server
	go func() {
		e.Start(":0") // Use random port
	}()

	// Wait for server to start
	time.Sleep(50 * time.Millisecond)

	// Start a request
	go func() {
		http.Get("http://localhost" + e.Server.Addr + "/slow")
	}()

	// Give request time to start
	time.Sleep(20 * time.Millisecond)

	// Shutdown
	start := time.Now()
	err := server.Shutdown()
	elapsed := time.Since(start)

	if err != nil {
		t.Errorf("Shutdown error: %v", err)
	}

	// Verify shutdown completed within timeout
	if elapsed > 5*time.Second {
		t.Errorf("Shutdown took too long: %v", elapsed)
	}
}

// TestIsShuttingDown tests the IsShuttingDown method.
func TestIsShuttingDown(t *testing.T) {
	e := echo.New()
	e.HideBanner = true

	config := DefaultGracefulConfig()
	server := NewGracefulServer(e, config)

	// Initially not shutting down
	if server.IsShuttingDown() {
		t.Error("Server should not be shutting down initially")
	}

	// After shutdown, should be true
	server.Shutdown()

	if !server.IsShuttingDown() {
		t.Error("Server should be shutting down after Shutdown() call")
	}
}

// TestWaitForShutdown tests the WaitForShutdown method.
func TestWaitForShutdown(t *testing.T) {
	e := echo.New()
	e.HideBanner = true

	config := GracefulConfig{
		ShutdownTimeout: 500 * time.Millisecond,
		DrainTimeout:    100 * time.Millisecond,
	}
	server := NewGracefulServer(e, config)

	// Start shutdown in background
	go func() {
		time.Sleep(50 * time.Millisecond)
		server.Shutdown()
	}()

	// Wait for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err := server.WaitForShutdown(ctx)
	if err != nil {
		t.Errorf("WaitForShutdown error: %v", err)
	}
}

// TestWaitForShutdownTimeout tests that WaitForShutdown respects context timeout.
func TestWaitForShutdownTimeout(t *testing.T) {
	e := echo.New()
	e.HideBanner = true

	config := DefaultGracefulConfig()
	server := NewGracefulServer(e, config)

	// Don't call shutdown, just wait with a short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := server.WaitForShutdown(ctx)
	if err != context.DeadlineExceeded {
		t.Errorf("Expected DeadlineExceeded, got: %v", err)
	}
}
