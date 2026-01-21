package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/internal/admin/router"
	"live-commerce-admin/internal/admin/service"
	"live-commerce-admin/internal/config"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
	"live-commerce-admin/pkg/metrics"
	"live-commerce-admin/pkg/redis"

	"github.com/labstack/echo/v4"
)

const (
	serviceName    = "admin"
	serviceVersion = "1.0.0"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Determine environment from config
	environment := "development"
	if cfg.Server.Mode == "release" {
		environment = "production"
	}

	// Initialize logger with service name and environment
	zapLogger, err := logger.NewLoggerWithService(cfg.Log, serviceName, environment)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer zapLogger.Sync()

	// Log startup information
	zapLogger.Info("Starting service",
		"service", serviceName,
		"version", serviceVersion,
		"environment", environment,
	)

	// Set system info metric
	metrics.SetSystemInfo(serviceVersion, serviceName)

	// Start runtime metrics collector (updates every 15 seconds)
	metrics.StartRuntimeMetricsCollector(15 * time.Second)

	// Initialize database
	db, err := database.NewPostgresPool(cfg.Database)
	if err != nil {
		zapLogger.Fatal("Failed to connect to database", "error", err)
	}
	defer db.Close()
	zapLogger.Info("Database connection established",
		"host", cfg.Database.Host,
		"port", cfg.Database.Port,
		"database", cfg.Database.DBName,
	)

	// Initialize Redis
	redisClient, err := redis.NewClient(cfg.Redis)
	if err != nil {
		zapLogger.Fatal("Failed to connect to Redis", "error", err)
	}
	defer redisClient.Close()
	zapLogger.Info("Redis connection established",
		"host", cfg.Redis.Host,
		"port", cfg.Redis.Port,
	)

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// Setup routes with service name for metrics
	trafficAutoSyncService := router.SetupAdminRoutes(e, db, redisClient, zapLogger, cfg)

	// Create context for background services
	ctx, cancelBgServices := context.WithCancel(context.Background())

	// Start traffic auto sync service in background (legacy)
	go trafficAutoSyncService.Start(ctx)
	zapLogger.Info("Traffic auto sync service started")

	// Initialize and start TrafficSyncServiceV2 for enhanced traffic monitoring
	// Requirements: 1.2, 3.1, 6.4
	trafficSyncServiceV2 := service.NewTrafficSyncServiceV2(db, zapLogger)
	
	// Initialize the service (loads Aliyun credentials from config)
	if err := trafficSyncServiceV2.Initialize(ctx); err != nil {
		zapLogger.Warn("Failed to initialize TrafficSyncServiceV2, will retry on first sync", "error", err)
	} else {
		zapLogger.Info("TrafficSyncServiceV2 initialized successfully")
	}

	// Start periodic sync for pending push logs (every 5 minutes)
	// Requirements: 6.4 - Record sync log including time range, data count and duration
	go trafficSyncServiceV2.StartPeriodicSync(ctx, 5*time.Minute)
	zapLogger.Info("TrafficSyncServiceV2 periodic sync started", "interval", "5m")

	// Start daily summary sync at 2:00 AM
	// Requirements: 6.3 - Support up to 90 days of historical data sync
	go trafficSyncServiceV2.StartDailySummarySync(ctx, 2)
	zapLogger.Info("TrafficSyncServiceV2 daily summary sync scheduled", "sync_hour", 2)

	// Initialize and start TrafficAlertService for real-time monitoring
	// Requirements: 3.1 - Get real-time traffic data every minute
	trafficAlertService := service.NewTrafficAlertService(db, zapLogger)
	trafficRepoV2 := repository.NewTrafficRepositoryV2(db)
	
	// Start alert monitor (checks every minute)
	go trafficAlertService.StartAlertMonitor(ctx, trafficRepoV2, 1*time.Minute)
	zapLogger.Info("Traffic alert monitor started", "interval", "1m")

	// Start server
	go func() {
		addr := cfg.Server.Host + ":" + cfg.Server.Port
		zapLogger.Info("HTTP server starting",
			"address", addr,
			"mode", cfg.Server.Mode,
		)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			zapLogger.Fatal("Server error", "error", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	sig := <-quit

	zapLogger.Info("Shutdown signal received", "signal", sig.String())

	// Cancel background services
	cancelBgServices()
	zapLogger.Info("Background services stopped")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := e.Shutdown(shutdownCtx); err != nil {
		zapLogger.Error("Server shutdown error", "error", err)
	}

	// Close database connections
	db.Close()
	zapLogger.Info("Database connections closed")

	// Close Redis connections
	redisClient.Close()
	zapLogger.Info("Redis connections closed")

	zapLogger.Info("Admin server stopped gracefully")
}
