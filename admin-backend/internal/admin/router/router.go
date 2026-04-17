package router

import (
	"net/http"
	"os"

	"live-commerce-admin/internal/admin/handler"
	adminMiddleware "live-commerce-admin/internal/admin/middleware"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/internal/admin/service"
	"live-commerce-admin/internal/config"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
	"live-commerce-admin/pkg/metrics"
	"live-commerce-admin/pkg/middleware"
	"live-commerce-admin/pkg/redis"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

// SetupAdminRoutes configures all routes for admin system
func SetupAdminRoutes(e *echo.Echo, db *database.PostgresPool, redisClient *redis.Client, log *logger.Logger, cfg *config.Config) *service.TrafficAutoSyncService {
	// Global middleware
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.RequestID())
	e.Use(middleware.LoggerMiddleware(log))
	e.Use(middleware.CORSMiddleware())
	e.Use(middleware.MetricsMiddlewareWithService("admin"))
	e.Use(echoMiddleware.BodyLimit("10M"))

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	// Prometheus metrics endpoint
	metrics.SetupMetricsRoute(e)

	// Initialize repositories
	userRepo := repository.NewAdminUserRepository(db)
	logRepo := repository.NewLogRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	systemConfigRepo := repository.NewSystemConfigRepository(db)

	// Initialize services
	authService := service.NewAuthServiceWithLogs(userRepo, logRepo, redisClient, cfg.JWT)
	userService := service.NewAdminUserService(userRepo)
	logService := service.NewLogService(logRepo)
	roleService := service.NewRoleService(roleRepo)
	tenantService := service.NewTenantService(db, log)
	tenantVerifyService := service.NewTenantVerifyService(db, redisClient, log, cfg.JWT)
	trafficService := service.NewTrafficService(db, log)
	trafficAutoSyncService := service.NewTrafficAutoSyncService(db, log)
	keyService := service.NewKeyService(db, log, cfg.EncryptionKey)
	operatorService := service.NewOperatorService(db, log)
	systemConfigService := service.NewSystemConfigService(systemConfigRepo, log, cfg.EncryptionKey)
	resourceStatsService := service.NewResourceStatsService(db, log)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewAdminUserHandler(userService)
	logHandler := handler.NewLogHandler(logService)
	roleHandler := handler.NewRoleHandler(roleService)
	tenantHandler := handler.NewTenantHandler(tenantService)
	tenantVerifyHandler := handler.NewTenantVerifyHandler(tenantVerifyService)
	trafficHandler := handler.NewTrafficHandler(trafficService)
	keyHandler := handler.NewKeyHandler(keyService)
	operatorHandler := handler.NewOperatorHandler(operatorService)
	systemConfigHandler := handler.NewSystemConfigHandler(systemConfigService)
	internalConfigHandler := handler.NewInternalConfigHandler(systemConfigService)
	resourceStatsHandler := handler.NewResourceStatsHandler(resourceStatsService)

	// API v1 group
	api := e.Group("/api/v1")
	api.Use(echoMiddleware.BodyLimit("2M"))

	// Public routes (no auth required)
	public := api.Group("/public")
	registerPublicAuthRoutes(public, authHandler)

	// Admin routes (auth required)
	admin := api.Group("/admin")
	admin.Use(AdminJWTMiddleware(authService))
	// Add operation log middleware for write operations
	admin.Use(adminMiddleware.OperationLogMiddleware(logService))

	// Auth routes
	admin.POST("/logout", authHandler.Logout)
	admin.GET("/me", authHandler.GetCurrentUser)

	// Dashboard routes
	dashboard := admin.Group("/dashboard")
	dashboard.GET("/resource-stats", resourceStatsHandler.GetResourceStats) // Get SMS and OSS stats

	// Admin user management routes
	users := admin.Group("/users")
	users.GET("", userHandler.List)
	users.POST("", userHandler.Create)
	users.GET("/:id", userHandler.GetByID)
	users.PUT("/:id", userHandler.Update)
	users.DELETE("/:id", userHandler.Delete)
	users.POST("/:id/change-password", userHandler.ChangePassword)
	users.POST("/:id/roles", userHandler.AssignRoles)

	// Role management routes
	roles := admin.Group("/roles")
	roles.GET("", roleHandler.List)
	roles.POST("", roleHandler.Create)
	roles.GET("/:id", roleHandler.GetByID)
	roles.PUT("/:id", roleHandler.Update)
	roles.DELETE("/:id", roleHandler.Delete)

	// Permissions route
	admin.GET("/permissions", roleHandler.GetAllPermissions)

	// Tenant management routes
	tenants := admin.Group("/tenants")
	tenants.GET("/overview", tenantHandler.GetTenantsOverview)                    // Get tenants overview (must be before /:id)
	tenants.GET("/monitor", tenantHandler.ListMonitorData)                        // List tenant monitor data (must be before /:id)
	tenants.GET("", tenantHandler.List)                                           // List tenants
	tenants.POST("", tenantHandler.Create)                                        // Create tenant
	tenants.GET("/:id", tenantHandler.GetByID)                                    // Get tenant
	tenants.PUT("/:id", tenantHandler.Update)                                     // Update tenant
	tenants.DELETE("/:id", tenantHandler.Delete)                                  // Delete tenant
	tenants.POST("/:id/approve", tenantHandler.Approve)                           // Approve tenant
	tenants.POST("/:id/disable", tenantHandler.Disable)                           // Disable tenant
	tenants.POST("/:id/enable", tenantHandler.Enable)                             // Enable tenant
	tenants.GET("/:id/secret-key", tenantHandler.GetSecretKey)                    // Get secret key
	tenants.POST("/:id/regenerate-secret-key", tenantHandler.RegenerateSecretKey) // Regenerate secret key
	tenants.GET("/:id/heartbeat-status", tenantVerifyHandler.GetHeartbeatStatus)  // Get heartbeat status
	// 任务 4.3: 租户资源配额管理
	tenants.GET("/:id/quota", tenantHandler.GetQuota)                 // Get tenant quota
	tenants.PUT("/:id/quota", tenantHandler.UpdateQuota)              // Update tenant quota
	tenants.GET("/:id/quota-usage", tenantHandler.GetQuotaUsage)      // Get quota usage
	tenants.GET("/:id/quota-check", tenantHandler.CheckQuotaExceeded) // Check quota exceeded
	// 任务 4.4: 租户监控数据查询
	tenants.GET("/:id/monitor", tenantHandler.GetMonitorData) // Get tenant monitor data

	// 租户运营人员管理
	tenants.GET("/:tenant_id/operators", operatorHandler.List)                              // List operators
	tenants.POST("/:tenant_id/operators", operatorHandler.Create)                           // Create operator
	tenants.GET("/:tenant_id/operators/:id", operatorHandler.GetByID)                       // Get operator
	tenants.PUT("/:tenant_id/operators/:id", operatorHandler.Update)                        // Update operator
	tenants.DELETE("/:tenant_id/operators/:id", operatorHandler.Delete)                     // Delete operator
	tenants.POST("/:tenant_id/operators/:id/reset-password", operatorHandler.ResetPassword) // Reset password

	// Tenant verification routes (for tenant system) - No auth required
	// Implements Requirements 6.1, 6.2, 6.5
	verify := api.Group("/tenant")
	verify.POST("/verify", tenantVerifyHandler.VerifyTenant) // Verify tenant identity (Req 6.1)
	verify.POST("/heartbeat", tenantVerifyHandler.Heartbeat) // Heartbeat (Req 6.2, 6.5)

	// Traffic management routes
	traffic := admin.Group("/traffic")
	traffic.GET("/overview", trafficHandler.GetOverview)                            // Get traffic overview
	traffic.POST("/purchase", trafficHandler.Purchase)                              // Purchase traffic
	traffic.GET("/purchase-logs", trafficHandler.ListPurchaseLogs)                  // List purchase logs
	traffic.DELETE("/purchase-logs/:id", trafficHandler.DeletePurchaseLog)          // Delete purchase log
	traffic.POST("/allocate", trafficHandler.Allocate)                              // Allocate traffic to tenant
	traffic.POST("/adjust", trafficHandler.Adjust)                                  // Adjust tenant traffic
	traffic.POST("/consume", trafficHandler.Consume)                                // Record traffic consumption
	traffic.GET("/tenant/:tenant_id", trafficHandler.GetTenantTraffic)              // Get tenant traffic
	traffic.GET("/tenant/:tenant_id/alert", trafficHandler.CheckAlert)              // Check tenant traffic alert
	traffic.GET("/tenant/:tenant_id/consumptions", trafficHandler.ListConsumptions) // List tenant consumptions

	// Prepaid balance management routes
	prepaid := admin.Group("/prepaid")
	prepaid.POST("/recharge", trafficHandler.RechargePrepaid)                      // Recharge prepaid balance
	prepaid.GET("/tenant/:tenant_id", trafficHandler.GetPrepaidBalance)            // Get tenant prepaid balance
	prepaid.GET("/tenant/:tenant_id/alert", trafficHandler.CheckPrepaidAlert)      // Check tenant prepaid alert
	prepaid.GET("/tenant/:tenant_id/logs", trafficHandler.ListPrepaidRechargeLogs) // List recharge logs

	// Key management routes
	keys := admin.Group("/keys")
	keys.GET("", keyHandler.ListKeys)                        // List keys
	keys.POST("", keyHandler.StoreKey)                       // Store key
	keys.GET("/:id", keyHandler.GetKey)                      // Get key
	keys.PUT("/:id", keyHandler.UpdateKey)                   // Update key
	keys.DELETE("/:id", keyHandler.DeleteKey)                // Delete key
	keys.GET("/aliyun-live", keyHandler.GetAliyunLiveConfig) // Get Aliyun Live config
	keys.PUT("/aliyun-live", keyHandler.SetAliyunLiveConfig) // Set Aliyun Live config

	// Push URL logs routes
	admin.GET("/push-url-logs", keyHandler.GetPushURLLogs) // List push URL logs

	// Live push data routes (推流数据统计)
	livePushDataService := service.NewLivePushDataService(db, log)
	livePushDataHandler := handler.NewLivePushDataHandler(livePushDataService)
	pushData := admin.Group("/push-data")
	pushData.GET("", livePushDataHandler.List)           // List push data across all tenants
	pushData.GET("/stats", livePushDataHandler.GetStats) // Get push data statistics

	// Tenant push permission routes (add to tenant routes)
	tenants.GET("/:id/push-permission", keyHandler.GetTenantPushPermission) // Get push permission
	tenants.POST("/:id/disable-push", keyHandler.DisableTenantPush)         // Disable push
	tenants.POST("/:id/enable-push", keyHandler.EnableTenantPush)           // Enable push

	// Push URL routes (for tenant system to call)
	live := api.Group("/live")
	live.POST("/push-url", keyHandler.GeneratePushURL) // Generate push URL

	// Live callback routes (for Aliyun Live to call)
	// Requirements 16.3, 16.4: Handle stream status callbacks
	// Note: Aliyun sends callbacks via GET, so we support both GET and POST
	liveCallbackHandler := handler.NewLiveCallbackHandler(db, log, trafficAutoSyncService)
	live.GET("/callback", liveCallbackHandler.HandleCallback)    // Aliyun uses GET
	live.POST("/callback", liveCallbackHandler.HandleCallback)   // Also support POST
	live.POST("/forbid", liveCallbackHandler.HandleForbidStream) // Stop a live stream

	// Internal API routes (for tenant backend to call)
	// Validates: Requirements 15.1, 15.3, 15.4, 15.5
	// Protected by internal API key authentication
	internal := api.Group("/internal", func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			apiKey := c.Request().Header.Get("X-Internal-API-Key")
			expectedKey := os.Getenv("INTERNAL_API_KEY")
			if expectedKey == "" || apiKey != expectedKey {
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			return next(c)
		}
	})
	internalConfig := internal.Group("/config")
	internalConfig.GET("/oss", internalConfigHandler.GetOSSConfig)                // Get OSS config (Req 15.3)
	internalConfig.GET("/sms", internalConfigHandler.GetSMSConfig)                // Get SMS config (Req 15.4)
	internalConfig.GET("/payment", internalConfigHandler.GetPaymentConfig)        // Get payment config (Req 15.5)
	internalConfig.GET("/aliyun-live", internalConfigHandler.GetAliyunLiveConfig) // Get Aliyun Live config

	// System config routes (Requirement 7.1)
	// /api/v1/admin/system-config
	systemConfig := admin.Group("/system-config")
	systemConfig.GET("", systemConfigHandler.List)                              // List configs with pagination
	systemConfig.POST("", systemConfigHandler.Create)                           // Create config
	systemConfig.GET("/categories", systemConfigHandler.GetCategories)          // Get all categories
	systemConfig.GET("/category/:category", systemConfigHandler.GetByCategory)  // Get configs by category
	systemConfig.GET("/export", systemConfigHandler.Export)                     // Export configs
	systemConfig.POST("/import", systemConfigHandler.Import)                    // Import configs
	systemConfig.POST("/validate", systemConfigHandler.Validate)                // Validate config value
	systemConfig.POST("/initialize", systemConfigHandler.Initialize)            // Initialize default configs
	systemConfig.GET("/histories", systemConfigHandler.ListAllHistories)        // List all histories (Req 10.1, 10.2)
	systemConfig.GET("/:id", systemConfigHandler.GetByID)                       // Get config by ID
	systemConfig.PUT("/:id", systemConfigHandler.Update)                        // Update config
	systemConfig.DELETE("/:id", systemConfigHandler.Delete)                     // Delete config
	systemConfig.GET("/:id/history", systemConfigHandler.GetHistory)            // Get config history
	systemConfig.POST("/:id/rollback/:historyId", systemConfigHandler.Rollback) // Rollback config

	// Traffic statistics routes (V2 - optimized traffic monitoring)
	// Requirements: 7.1, 7.2, 7.3, 7.4, 8.1, 8.2, 8.3
	trafficStatsHandler := handler.NewTrafficStatsHandler(db, log)
	trafficStats := admin.Group("/traffic-stats")
	trafficStats.GET("/dashboard", trafficStatsHandler.GetDashboard)          // Get traffic dashboard (Req 7.1)
	trafficStats.GET("/trend", trafficStatsHandler.GetTrend)                  // Get traffic trend (Req 7.2)
	trafficStats.GET("/distribution", trafficStatsHandler.GetDistribution)    // Get traffic distribution (Req 7.3)
	trafficStats.GET("/tenant-ranking", trafficStatsHandler.GetTenantRanking) // Get tenant ranking (Req 7.4)
	trafficStats.POST("/sync", trafficStatsHandler.ManualSync)                // Manual sync (Req 6.3, 6.4)
	// Alert rules management (Req 8.1, 8.2, 8.3)
	trafficStats.GET("/alert-rules", trafficStatsHandler.GetAlertRules)          // List alert rules (Req 8.1)
	trafficStats.POST("/alert-rules", trafficStatsHandler.CreateAlertRule)       // Create alert rule (Req 8.2)
	trafficStats.GET("/alert-rules/:id", trafficStatsHandler.GetAlertRuleByID)   // Get alert rule by ID
	trafficStats.PUT("/alert-rules/:id", trafficStatsHandler.UpdateAlertRule)    // Update alert rule (Req 8.3)
	trafficStats.DELETE("/alert-rules/:id", trafficStatsHandler.DeleteAlertRule) // Delete alert rule
	// Alerts management
	trafficStats.GET("/alerts", trafficStatsHandler.GetAlerts)                                // List alerts
	trafficStats.GET("/alerts/unresolved-count", trafficStatsHandler.GetUnresolvedAlertCount) // Get unresolved count
	trafficStats.POST("/alerts/:id/resolve", trafficStatsHandler.ResolveAlert)                // Resolve alert

	// Operation logs and login logs
	logs := admin.Group("/logs")
	logs.GET("/operation", logHandler.ListOperationLogs)
	logs.GET("/login", logHandler.ListLoginLogs)

	// Admin users management (alias for users)
	adminUsers := admin.Group("/admin-users")
	adminUsers.GET("", userHandler.List)
	adminUsers.POST("", userHandler.Create)
	adminUsers.GET("/:id", userHandler.GetByID)
	adminUsers.PUT("/:id", userHandler.Update)
	adminUsers.DELETE("/:id", userHandler.Delete)
	adminUsers.POST("/:id/reset-password", userHandler.ResetPassword)

	// Operation logs (alias)
	admin.GET("/operation-logs", logHandler.ListOperationLogs)

	// Permissions tree
	admin.GET("/permissions/tree", roleHandler.GetPermissionsTree)

	// Role permissions
	roles.GET("/:id/permissions", roleHandler.GetRolePermissions)
	roles.PUT("/:id/permissions", roleHandler.UpdateRolePermissions)

	// Return traffic auto sync service for background task
	return trafficAutoSyncService
}

// AdminJWTMiddleware creates a JWT middleware that uses AuthService for validation
func AdminJWTMiddleware(authService *service.AuthService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(401, "missing authorization header")
			}

			// Extract token from "Bearer <token>"
			tokenString := ""
			if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
				tokenString = authHeader[7:]
			} else {
				return echo.NewHTTPError(401, "invalid authorization header format")
			}

			// Validate token using AuthService
			claims, err := authService.ValidateToken(tokenString)
			if err != nil {
				return echo.NewHTTPError(401, "invalid or expired token")
			}

			// Set user info in context
			c.Set("user_id", claims.UserID)
			c.Set("username", claims.Username)
			c.Set("permissions", claims.Permissions)

			return next(c)
		}
	}
}
