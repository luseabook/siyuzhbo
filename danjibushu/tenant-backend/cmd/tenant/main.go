package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"live-commerce-tenant/internal/config"
	"live-commerce-tenant/internal/tenant/router"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/metrics"
	"live-commerce-tenant/pkg/mq"
	"live-commerce-tenant/pkg/redis"

	"github.com/labstack/echo/v4"
)

const (
	serviceName    = "tenant"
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

	// Initialize GORM for new services
	gormDB, err := database.InitGorm(cfg.Database)
	if err != nil {
		zapLogger.Warn("Failed to initialize GORM, some features may not work", "error", err)
	} else {
		zapLogger.Info("GORM initialized successfully")
	}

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

	// Initialize RabbitMQ (optional, graceful degradation if not available)
	var mqConsumerManager *mq.ConsumerManager
	if err := mq.Init(); err != nil {
		zapLogger.Warn("Failed to connect to RabbitMQ, running without message queue", "error", err)
	} else {
		zapLogger.Info("RabbitMQ connection established")
		
		// Setup MQ handlers
		if gormDB != nil {
			mqConsumerManager = mq.NewConsumerManager()
			mqHandlerService := service.NewMQHandlerService(gormDB)
			mqHandlerService.RegisterHandlers(mqConsumerManager)
			
			if err := mqConsumerManager.StartConsumers(); err != nil {
				zapLogger.Error("Failed to start MQ consumers", "error", err)
			} else {
				zapLogger.Info("MQ consumers started")
			}
		}
	}

	// Start scheduled tasks
	var scheduledTaskService *service.ScheduledTaskService
	if gormDB != nil {
		scheduledTaskService = service.NewScheduledTaskService(gormDB)
		
		// Configure complaint sync task
		// Requirements: 7.1, 7.2, 7.3, 9.2 - Sync complaints every 5 minutes
		scheduledTaskService.SetPostgresPool(db)
		scheduledTaskService.SetLogger(zapLogger)
		
		// Create complaint service for scheduled sync
		complaintService := service.NewComplaintService(db, zapLogger)
		// Create notification service for SLA warnings
		notificationService := service.NewComplaintNotificationService(db, zapLogger)
		complaintService.SetNotificationService(notificationService)
		scheduledTaskService.SetComplaintService(complaintService)
		
		scheduledTaskService.Start()
		zapLogger.Info("Scheduled tasks started (including complaint sync)")
	}

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// Setup routes with service name for metrics
	router.SetupTenantRoutes(e, db, redisClient, zapLogger, cfg)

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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := e.Shutdown(ctx); err != nil {
		zapLogger.Error("Server shutdown error", "error", err)
	}

	// Close database connections
	db.Close()
	zapLogger.Info("Database connections closed")

	// Close Redis connections
	redisClient.Close()
	zapLogger.Info("Redis connections closed")

	// Stop scheduled tasks
	if scheduledTaskService != nil {
		scheduledTaskService.Stop()
		zapLogger.Info("Scheduled tasks stopped")
	}

	// Close RabbitMQ connections
	mq.Close()
	zapLogger.Info("RabbitMQ connections closed")

	zapLogger.Info("Tenant server stopped gracefully")
}
