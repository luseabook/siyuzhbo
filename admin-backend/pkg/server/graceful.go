// Package server provides server utilities including graceful shutdown support.
package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
)

// ShutdownFunc is a function that performs cleanup during shutdown.
type ShutdownFunc func(ctx context.Context) error

// GracefulConfig holds configuration for graceful shutdown.
type GracefulConfig struct {
	// ShutdownTimeout is the maximum time to wait for graceful shutdown.
	// Default: 30 seconds
	ShutdownTimeout time.Duration

	// DrainTimeout is the time to wait for in-flight requests to complete.
	// Default: 10 seconds
	DrainTimeout time.Duration
}

// DefaultGracefulConfig returns the default graceful shutdown configuration.
func DefaultGracefulConfig() GracefulConfig {
	return GracefulConfig{
		ShutdownTimeout: 30 * time.Second,
		DrainTimeout:    10 * time.Second,
	}
}

// GracefulServer wraps an Echo server with graceful shutdown support.
type GracefulServer struct {
	echo           *echo.Echo
	config         GracefulConfig
	shutdownFuncs  []ShutdownFunc
	mu             sync.Mutex
	isShuttingDown bool
	shutdownCh     chan struct{}
	logger         Logger
}

// Logger interface for logging during shutdown.
type Logger interface {
	Info(msg string, keysAndValues ...interface{})
	Error(msg string, keysAndValues ...interface{})
}

// defaultLogger is a simple logger that writes to stdout.
type defaultLogger struct{}

func (l *defaultLogger) Info(msg string, keysAndValues ...interface{}) {
	fmt.Printf("[INFO] %s %v\n", msg, keysAndValues)
}

func (l *defaultLogger) Error(msg string, keysAndValues ...interface{}) {
	fmt.Printf("[ERROR] %s %v\n", msg, keysAndValues)
}

// NewGracefulServer creates a new GracefulServer with the given Echo instance.
func NewGracefulServer(e *echo.Echo, config GracefulConfig) *GracefulServer {
	if config.ShutdownTimeout == 0 {
		config.ShutdownTimeout = 30 * time.Second
	}
	if config.DrainTimeout == 0 {
		config.DrainTimeout = 10 * time.Second
	}

	return &GracefulServer{
		echo:          e,
		config:        config,
		shutdownFuncs: make([]ShutdownFunc, 0),
		shutdownCh:    make(chan struct{}),
		logger:        &defaultLogger{},
	}
}

// SetLogger sets a custom logger for the server.
func (g *GracefulServer) SetLogger(logger Logger) {
	g.logger = logger
}

// RegisterShutdownFunc registers a function to be called during shutdown.
// Functions are called in reverse order of registration (LIFO).
func (g *GracefulServer) RegisterShutdownFunc(name string, fn ShutdownFunc) {
	g.mu.Lock()
	defer g.mu.Unlock()

	wrappedFn := func(ctx context.Context) error {
		g.logger.Info("Shutting down component", "component", name)
		if err := fn(ctx); err != nil {
			g.logger.Error("Error shutting down component", "component", name, "error", err)
			return err
		}
		g.logger.Info("Component shutdown complete", "component", name)
		return nil
	}

	g.shutdownFuncs = append(g.shutdownFuncs, wrappedFn)
}

// Start starts the HTTP server and blocks until shutdown signal is received.
// It handles SIGINT and SIGTERM signals for graceful shutdown.
func (g *GracefulServer) Start(addr string) error {
	// Start HTTP server in a goroutine
	serverErr := make(chan error, 1)
	go func() {
		g.logger.Info("Starting HTTP server", "address", addr)
		if err := g.echo.Start(addr); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
		close(serverErr)
	}()

	// Wait for shutdown signal or server error
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return fmt.Errorf("server error: %w", err)
	case sig := <-quit:
		g.logger.Info("Shutdown signal received", "signal", sig.String())
	}

	return g.Shutdown()
}

// Shutdown performs graceful shutdown of the server and all registered components.
func (g *GracefulServer) Shutdown() error {
	g.mu.Lock()
	if g.isShuttingDown {
		g.mu.Unlock()
		return nil
	}
	g.isShuttingDown = true
	g.mu.Unlock()

	g.logger.Info("Starting graceful shutdown", "timeout", g.config.ShutdownTimeout.String())

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), g.config.ShutdownTimeout)
	defer cancel()

	var shutdownErr error

	// Step 1: Stop accepting new requests and drain existing ones
	g.logger.Info("Draining in-flight requests", "timeout", g.config.DrainTimeout.String())
	drainCtx, drainCancel := context.WithTimeout(ctx, g.config.DrainTimeout)
	if err := g.echo.Shutdown(drainCtx); err != nil {
		g.logger.Error("Error draining requests", "error", err)
		shutdownErr = err
	}
	drainCancel()

	// Step 2: Execute shutdown functions in reverse order (LIFO)
	g.mu.Lock()
	funcs := make([]ShutdownFunc, len(g.shutdownFuncs))
	copy(funcs, g.shutdownFuncs)
	g.mu.Unlock()

	for i := len(funcs) - 1; i >= 0; i-- {
		if err := funcs[i](ctx); err != nil {
			if shutdownErr == nil {
				shutdownErr = err
			}
		}
	}

	// Signal shutdown complete
	close(g.shutdownCh)

	if shutdownErr != nil {
		g.logger.Error("Graceful shutdown completed with errors", "error", shutdownErr)
		return shutdownErr
	}

	g.logger.Info("Graceful shutdown completed successfully")
	return nil
}

// ShutdownCh returns a channel that is closed when shutdown is complete.
func (g *GracefulServer) ShutdownCh() <-chan struct{} {
	return g.shutdownCh
}

// IsShuttingDown returns true if the server is in the process of shutting down.
func (g *GracefulServer) IsShuttingDown() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.isShuttingDown
}

// WaitForShutdown blocks until shutdown is complete or context is cancelled.
func (g *GracefulServer) WaitForShutdown(ctx context.Context) error {
	select {
	case <-g.shutdownCh:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ShutdownWithTimeout performs shutdown with a specific timeout.
// This is useful for testing or when you need a different timeout than configured.
func (g *GracefulServer) ShutdownWithTimeout(timeout time.Duration) error {
	originalTimeout := g.config.ShutdownTimeout
	g.config.ShutdownTimeout = timeout
	defer func() {
		g.config.ShutdownTimeout = originalTimeout
	}()
	return g.Shutdown()
}
