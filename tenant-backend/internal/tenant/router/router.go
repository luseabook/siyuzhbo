package router

import (
	"context"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/config"
	"live-commerce-tenant/internal/tenant/handler"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/metrics"
	"live-commerce-tenant/pkg/middleware"
	"live-commerce-tenant/pkg/oss"
	"live-commerce-tenant/pkg/redis"
	"live-commerce-tenant/pkg/websocket"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

// SetupTenantRoutes configures all routes for tenant system
func SetupTenantRoutes(e *echo.Echo, db *database.PostgresPool, redisClient *redis.Client, log *logger.Logger, cfg *config.Config) {
	// Create context for initialization
	ctx := context.Background()

	// Initialize JWT config service for SaaS multi-tenant support
	// This allows each tenant to have their own JWT secrets
	jwtConfigService := service.NewJWTConfigService(db, log, cfg.JWT.Secret)

	// For backward compatibility, also load global config for services that need static secret
	jwtSecret := cfg.JWT.Secret
	userJWTSecret := cfg.JWT.Secret

	sysConfigService := service.NewSystemConfigService(db, log)
	if jwtConfig, err := sysConfigService.GetGlobalJWTConfig(ctx); err == nil && jwtConfig != nil {
		if jwtConfig.OperatorSecret != "" {
			jwtSecret = jwtConfig.OperatorSecret
			log.Info("Using global JWT operator secret from database")
		}
		if jwtConfig.UserSecret != "" {
			userJWTSecret = jwtConfig.UserSecret
		} else {
			userJWTSecret = jwtSecret
		}
	}
	log.Info("JWT config initialized", "saas_mode", "enabled", "fallback_to_config_file", jwtSecret == cfg.JWT.Secret)

	// Initialize WebSocket hub
	// 支持多实例部署：如果配置了 Redis 且启用集群模式，使用 RedisHub
	wsHub := websocket.NewHub(log)
	go wsHub.Run()

	// TODO: 如需启用集群模式（多实例部署），取消下面注释并修改相关服务接受 HubInterface
	// if redisClient != nil && cfg.Server.EnableCluster {
	// 	instanceID := cfg.Server.InstanceID
	// 	if instanceID == "" {
	// 		instanceID = "instance-" + cfg.Server.Port
	// 	}
	// 	wsHub = websocket.NewRedisHub(log, redisClient.Client(), instanceID)
	// 	log.Info("WebSocket hub initialized with Redis Pub/Sub", "instance_id", instanceID)
	// }

	// Initialize services
	categoryService := service.NewCategoryService(db, log)
	shopConfigService := service.NewShopConfigService(db, log)
	productService := service.NewProductService(db, log, shopConfigService)
	freightService := service.NewFreightService(db, log)
	brandService := service.NewBrandService(db, log)
	productLabelService := service.NewProductLabelService(db, log)
	specTemplateService := service.NewSpecTemplateService(db, log)
	orderService := service.NewOrderService(db, log)
	paymentService := service.NewPaymentService(db, log, cfg)
	refundService := service.NewRefundService(db, log, cfg)
	afterSaleService := service.NewAfterSaleService(db, log, cfg)

	// 获取管理端 URL
	adminBaseURL := cfg.Admin.URL
	if adminBaseURL == "" {
		adminBaseURL = "http://localhost:8080"
	}

	liveRoomService := service.NewLiveRoomServiceWithConfig(db, log, adminBaseURL)
	liveRoomExternalProductStateService := service.NewLiveRoomExternalProductStateService(redisClient)
	roomProductService := service.NewRoomProductService(db, log)
	commentService := service.NewCommentService(db, log)
	playbackService := service.NewPlaybackService(db, log)
	memberService := service.NewMemberService(db, log)
	watchRewardService := service.NewWatchRewardService(db, log)
	userTagService := service.NewUserTagService(db, log)
	userGroupService := service.NewUserGroupService(db, log)
	operatorAuthService := service.NewOperatorAuthServiceWithJWTProvider(db, log, jwtConfigService, jwtSecret)
	dashboardService := service.NewDashboardService(db, log)
	couponService := service.NewCouponService(db, log)

	// Initialize handlers
	categoryHandler := handler.NewCategoryHandler(categoryService)
	commissionService := service.NewCommissionService(db, log)
	productHandler := handler.NewProductHandler(productService, commissionService)
	freightHandler := handler.NewFreightHandler(freightService)
	brandHandler := handler.NewBrandHandler(brandService)
	productLabelHandler := handler.NewProductLabelHandler(productLabelService)
	specTemplateHandler := handler.NewSpecTemplateHandler(specTemplateService)
	orderHandler := handler.NewOrderHandler(orderService)
	paymentHandler := handler.NewPaymentHandler(paymentService)
	refundHandler := handler.NewRefundHandler(refundService)
	afterSaleHandler := handler.NewAfterSaleHandler(afterSaleService)
	couponHandler := handler.NewCouponHandler(couponService)

	// Initialize push stream service first (needed by liveRoomHandler)
	pushStreamConfig := service.PushStreamConfig{
		AdminBaseURL: adminBaseURL,
	}
	pushStreamService := service.NewPushStreamService(db, log, pushStreamConfig, nil)

	liveRoomHandler := handler.NewLiveRoomHandler(liveRoomService, pushStreamService, liveRoomExternalProductStateService)

	// Initialize Live RTC service and handler (Requirements 1.1, 2.1, 3.1, 4.1, 4.2, 4.3)
	liveRTCService := service.NewLiveRTCService(db, wsHub, nil, log)
	liveRTCHandler := handler.NewLiveRTCHandler(liveRTCService)

	roomProductHandler := handler.NewRoomProductHandler(roomProductService, wsHub)
	commentHandler := handler.NewCommentHandler(commentService)
	playbackHandler := handler.NewPlaybackHandler(playbackService)
	memberHandler := handler.NewMemberHandler(memberService)
	watchRewardHandler := handler.NewWatchRewardHandler(watchRewardService)
	userTagHandler := handler.NewUserTagHandler(userTagService)
	userGroupHandler := handler.NewUserGroupHandler(userGroupService)
	operatorAuthHandler := handler.NewOperatorAuthHandler(operatorAuthService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	featureSwitchHandler := handler.NewFeatureSwitchHandler(db)

	// DIY config handler (需要提前初始化，因为公开路由也会用到)
	diyService := service.NewDIYService(db, log)
	diyConfigHandler := handler.NewDIYConfigHandler(diyService)
	// DIY handler 需要 shopConfigService 和 db 来获取店铺轮播图
	diyHandler := handler.NewDIYHandler(diyService, shopConfigService, db)

	// Global middleware (applied to all routes)
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.RequestID())
	e.Use(middleware.LoggerMiddleware(log))
	e.Use(middleware.CORSMiddleware())
	e.Use(middleware.MetricsMiddlewareWithService("tenant"))
	e.Use(echoMiddleware.BodyLimit("10M"))

	// Health check (no tenant context required)
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	// Static file serving for uploads (no auth required)
	e.Static("/uploads", "storage/uploads")

	// Prometheus metrics endpoint (no tenant context required)
	metrics.SetupMetricsRoute(e)

	// API v1 group - all API routes require tenant context
	api := e.Group("/api/v1")
	api.Use(echoMiddleware.BodyLimit("2M"))
	api.Use(middleware.TenantMiddlewareWithConfig(db, cfg.TenantID)) // Multi-tenant schema isolation

	// Public routes (tenant context required, but no auth)
	public := api.Group("/public")
	public.POST("/operator/login", operatorAuthHandler.Login, middleware.RateLimitMiddleware(0.5, 5)) // Operator login

	// Public shop config (for mini program to get shop info)
	publicShopConfigService := service.NewShopConfigService(db, log)
	publicShopConfigHandler := handler.NewShopConfigHandler(publicShopConfigService)
	public.GET("/shop/config", publicShopConfigHandler.GetConfig)                          // Get shop config for mini program
	public.GET("/shop/customer-service", publicShopConfigHandler.GetCustomerServiceConfig) // Get customer service config (21.3)

	// Public shop routes (no auth required, for mini program)
	publicShop := public.Group("/shop")
	publicShop.GET("/products", productHandler.UserListProducts)      // List products
	publicShop.GET("/products/:id", productHandler.UserGetProduct)    // Get product detail
	publicShop.GET("/categories", categoryHandler.UserListCategories) // Get categories
	publicShop.GET("/brands", brandHandler.UserListBrands)            // Get brands

	// Product reviews (public)
	reviewService := service.NewReviewService(db, log)
	reviewHandler := handler.NewReviewHandler(reviewService)
	publicShop.GET("/products/:id/reviews", reviewHandler.ListByProduct) // Get product reviews

	// Public live routes (no auth required for GET, optional auth for POST)
	publicLive := public.Group("/live")
	publicLive.GET("/rooms", liveRoomHandler.UserListRooms)   // List live rooms
	publicLive.GET("/rooms/:id", liveRoomHandler.UserGetRoom) // Get live room detail
	publicLive.GET("/rooms/:id/external-product", liveRoomHandler.GetExternalProduct)
	publicLive.GET("/rooms/:id/products", roomProductHandler.UserListProducts) // Get room products
	publicLive.GET("/playbacks", playbackHandler.UserList)                     // List playbacks
	publicLive.GET("/playbacks/:id", playbackHandler.UserGetByID)              // Get playback detail

	// Live routes with optional auth (guests can enter free rooms, auth needed for whitelist)
	// Using dynamic JWT middleware for SaaS multi-tenant support
	publicLiveOptionalAuth := publicLive.Group("")
	publicLiveOptionalAuth.Use(middleware.DynamicUserAuthMiddlewareOptional(jwtConfigService, userJWTSecret))
	publicLiveOptionalAuth.POST("/rooms/:id/enter", liveRoomHandler.UserEnterRoom) // Enter room
	publicLiveOptionalAuth.POST("/rooms/:id/leave", liveRoomHandler.UserLeaveRoom) // Leave room
	publicLiveOptionalAuth.POST("/rooms/:id/like", liveRoomHandler.UserLikeRoom)   // Like room

	// Public DIY routes (no auth required)
	publicDiy := public.Group("/diy")
	publicDiy.GET("/home", diyHandler.GetHomePage)                            // Get home page config
	publicDiy.GET("/theme", diyConfigHandler.GetThemeConfig)                  // Get theme config
	publicDiy.GET("/user-center", diyConfigHandler.GetUserCenterConfig)       // Get user center config
	publicDiy.GET("/category", diyConfigHandler.GetCategoryConfig)            // Get category config
	publicDiy.GET("/product-detail", diyConfigHandler.GetProductDetailConfig) // Get product detail config
	publicDiy.GET("/floating-menu", diyConfigHandler.GetFloatingMenuConfig)   // Get floating menu config

	// Public feature switch (no auth required)
	public.GET("/feature-switch", featureSwitchHandler.GetConfig) // Get feature switch config

	// Public distribution config (no auth required)
	public.GET("/distribution/config", func(c echo.Context) error {
		// Return default distribution config
		return c.JSON(200, map[string]interface{}{
			"code": 0,
			"data": map[string]interface{}{
				"enabled":             true,
				"auto_approve":        false,
				"level1_rate":         10,
				"level2_rate":         5,
				"min_withdraw_amount": 10,
				"withdraw_fee_rate":   0,
			},
		})
	})

	// Operator routes (auth required)
	// Using dynamic JWT middleware for SaaS multi-tenant support
	operator := api.Group("/operator")
	operator.Use(middleware.DynamicJWTMiddleware(jwtConfigService, jwtSecret))
	operator.GET("/me", operatorAuthHandler.GetCurrentOperator)           // Get current operator
	operator.POST("/change-password", operatorAuthHandler.ChangePassword) // Change password

	// Feature switch management (operator)
	operator.GET("/feature-switch", featureSwitchHandler.GetOperatorConfig) // Get feature switch config
	operator.PUT("/feature-switch", featureSwitchHandler.UpdateConfig)      // Update feature switch config

	// Dashboard routes
	dashboard := operator.Group("/dashboard")
	dashboard.GET("/overview", dashboardHandler.GetOverview)
	dashboard.GET("/chart/:type", dashboardHandler.GetChartData)
	dashboard.GET("/sales-trend", dashboardHandler.GetSalesTrend)
	dashboard.GET("/order-trend", dashboardHandler.GetOrderTrend)
	dashboard.GET("/user-growth", dashboardHandler.GetUserGrowth)
	dashboard.GET("/product-rank", dashboardHandler.GetProductRank)

	// Product management (Requirements 9.1-9.26)
	products := operator.Group("/products")
	products.GET("", productHandler.List)                                   // List products
	products.POST("", productHandler.Create)                                // Create product (9.1)
	products.GET("/:id", productHandler.GetByID)                            // Get product
	products.PUT("/:id", productHandler.Update)                             // Update product (9.2)
	products.DELETE("/:id", productHandler.Delete)                          // Delete product (9.3)
	products.POST("/:id/online", productHandler.SetOnline)                  // Set product online (9.4)
	products.POST("/:id/offline", productHandler.SetOffline)                // Set product offline (9.5)
	products.PUT("/:id/stock", productHandler.UpdateStock)                  // Update stock (9.6, 9.18)
	products.GET("/:id/skus", productHandler.GetSKUs)                       // Get SKUs
	products.PUT("/:id/recommend", productHandler.UpdateRecommendFlags)     // Update recommend flags (9.20)
	products.PUT("/:id/limits", productHandler.UpdateLimits)                // Update limits (9.8, 9.22)
	products.PUT("/:id/virtual", productHandler.UpdateVirtualConfig)        // Update virtual config (9.10)
	products.GET("/:id/qrcode", productHandler.GetMiniProgramQRCode)        // Get mini program QR code
	products.POST("/:id/copy", productHandler.CopyProduct)                  // Copy product (1.1)
	products.GET("/:id/commission", productHandler.GetProductCommission)    // Get commission policy (2.1)
	products.PUT("/:id/commission", productHandler.UpdateProductCommission) // Update commission policy (2.2, 2.3)
	products.POST("/generate-skus", productHandler.GenerateSKUs)            // Generate SKUs (9.7)
	products.POST("/batch/status", productHandler.BatchUpdateStatus)        // Batch status update (9.14, 9.15, 9.16)
	products.POST("/batch/labels", productHandler.BatchSetLabels)           // Batch set labels (9.17)

	// Category management (Requirements 8.1, 8.2, 8.3, 8.4)
	categories := operator.Group("/categories")
	categories.GET("", categoryHandler.List)            // List categories with pagination
	categories.GET("/all", categoryHandler.ListAll)     // List all categories (for dropdowns)
	categories.POST("", categoryHandler.Create)         // Create category
	categories.GET("/:id", categoryHandler.GetByID)     // Get category by ID
	categories.PUT("/:id", categoryHandler.Update)      // Update category
	categories.DELETE("/:id", categoryHandler.Delete)   // Delete category
	categories.PUT("/sort", categoryHandler.UpdateSort) // Update category sort order

	// Brand management (Requirements 42.1, 42.2, 42.3, 42.4)
	brands := operator.Group("/brands")
	brands.GET("", brandHandler.List)          // List brands with pagination
	brands.GET("/all", brandHandler.ListAll)   // List all brands (for dropdowns)
	brands.POST("", brandHandler.Create)       // Create brand (42.1)
	brands.GET("/:id", brandHandler.GetByID)   // Get brand by ID
	brands.PUT("/:id", brandHandler.Update)    // Update brand (42.2)
	brands.DELETE("/:id", brandHandler.Delete) // Delete brand (42.3)

	// Product label management (Requirements 43.1, 43.2, 43.3, 43.4)
	productLabels := operator.Group("/product-labels")
	productLabels.GET("", productLabelHandler.List)          // List labels with pagination
	productLabels.GET("/all", productLabelHandler.ListAll)   // List all labels (for dropdowns)
	productLabels.POST("", productLabelHandler.Create)       // Create label (43.1)
	productLabels.GET("/:id", productLabelHandler.GetByID)   // Get label by ID
	productLabels.PUT("/:id", productLabelHandler.Update)    // Update label (43.2)
	productLabels.DELETE("/:id", productLabelHandler.Delete) // Delete label (43.3)

	// Spec template management (Requirements 44.1, 44.2, 44.3, 44.4)
	specTemplates := operator.Group("/spec-templates")
	specTemplates.GET("", specTemplateHandler.List)          // List templates with pagination
	specTemplates.GET("/all", specTemplateHandler.ListAll)   // List all templates (for dropdowns)
	specTemplates.POST("", specTemplateHandler.Create)       // Create template (44.1)
	specTemplates.GET("/:id", specTemplateHandler.GetByID)   // Get template by ID
	specTemplates.PUT("/:id", specTemplateHandler.Update)    // Update template (44.2)
	specTemplates.DELETE("/:id", specTemplateHandler.Delete) // Delete template (44.3)

	// Freight management (Requirements 40.1-40.7, 41.1-41.5)
	freight := operator.Group("/freight")

	// Freight templates (Requirements 40.1-40.7)
	freightTemplates := freight.Group("/templates")
	freightTemplates.GET("", freightHandler.ListTemplates)         // List templates with pagination
	freightTemplates.GET("/all", freightHandler.ListAllTemplates)  // List all templates (for dropdowns)
	freightTemplates.POST("", freightHandler.CreateTemplate)       // Create template (40.1)
	freightTemplates.GET("/:id", freightHandler.GetTemplateByID)   // Get template by ID
	freightTemplates.PUT("/:id", freightHandler.UpdateTemplate)    // Update template (40.5)
	freightTemplates.DELETE("/:id", freightHandler.DeleteTemplate) // Delete template (40.6)
	freight.POST("/calculate", freightHandler.CalculateFreight)    // Calculate freight (40.7)

	// Express companies (Requirements 41.1-41.5)
	express := freight.Group("/express")
	express.GET("", freightHandler.ListExpressCompanies)                  // List companies (41.1)
	express.GET("/enabled", freightHandler.ListEnabledExpressCompanies)   // List enabled companies
	express.POST("", freightHandler.CreateExpressCompany)                 // Create company
	express.GET("/:id", freightHandler.GetExpressCompanyByID)             // Get company by ID
	express.PUT("/:id", freightHandler.UpdateExpressCompany)              // Update company
	express.DELETE("/:id", freightHandler.DeleteExpressCompany)           // Delete company
	express.POST("/:id/enable", freightHandler.EnableExpressCompany)      // Enable company (41.2)
	express.POST("/:id/disable", freightHandler.DisableExpressCompany)    // Disable company (41.3)
	express.POST("/:id/default", freightHandler.SetExpressCompanyDefault) // Set default (41.4)

	// Order management (Requirements 10.1-10.35, 32.1-32.12)
	orders := operator.Group("/orders")
	orders.GET("", orderHandler.List)                                   // List orders (10.1, 10.2)
	orders.GET("/statistics", orderHandler.GetStatistics)               // Get statistics (10.29)
	orders.POST("/export", orderHandler.Export)                         // Export orders (10.25)
	orders.POST("/export/excel", orderHandler.ExportExcel)              // Export to Excel (10.25)
	orders.POST("/batch/ship", orderHandler.BatchShip)                  // Batch ship (10.5)
	orders.POST("/batch/print", orderHandler.BatchPrint)                // Batch print (10.33)
	orders.GET("/batch/pending", orderHandler.GetPendingShipmentOrders) // Get pending orders (10.5)
	orders.POST("/merge-ship", orderHandler.MergeShip)                  // Merge ship (10.7)
	orders.GET("/:id", orderHandler.GetByID)                            // Get order (10.3)
	orders.GET("/:id/print", orderHandler.GetPrintData)                 // Get print data (10.23, 10.24)
	orders.POST("/:id/ship", orderHandler.Ship)                         // Ship order (10.4)
	orders.POST("/:id/split-ship", orderHandler.SplitShip)              // Split ship (10.6)
	orders.GET("/:id/shipments", orderHandler.GetShipments)             // Get shipments
	orders.POST("/:id/shipments", orderHandler.AddShipment)             // Add shipment (multiple packages)
	orders.POST("/:id/complete", orderHandler.Complete)                 // Complete order
	orders.POST("/:id/cancel", orderHandler.Cancel)                     // Cancel order
	orders.PUT("/:id/receiver", orderHandler.UpdateReceiver)            // Update receiver (10.10)
	orders.PUT("/:id/remark", orderHandler.UpdateSellerRemark)          // Update remark (10.22)
	orders.GET("/:id/logs", orderHandler.GetStatusLogs)                 // Get status logs (10.32)
	orders.POST("/:id/partial-refund", orderHandler.PartialRefund)      // Partial refund
	orders.GET("/:id/refunds", refundHandler.GetByOrderID)              // Get refunds for order

	// Refund management (Requirements 10.11-10.16)
	refunds := operator.Group("/refunds")
	refunds.GET("", refundHandler.List)                              // List refunds (10.15)
	refunds.GET("/statistics", refundHandler.GetStatistics)          // Get statistics (10.16)
	refunds.GET("/:id", refundHandler.GetByID)                       // Get refund by ID
	refunds.POST("/:id/review", refundHandler.Review)                // Review refund (10.11, 10.12)
	refunds.POST("/:id/confirm-return", refundHandler.ConfirmReturn) // Confirm return received

	// After-sale management (Requirements 45.1-45.9)
	afterSales := operator.Group("/after-sales")
	afterSales.GET("", afterSaleHandler.List)                              // List after-sales (45.1)
	afterSales.GET("/statistics", afterSaleHandler.GetStatistics)          // Get statistics (45.9)
	afterSales.GET("/:id", afterSaleHandler.GetByID)                       // Get after-sale details (45.2)
	afterSales.GET("/:id/logs", afterSaleHandler.GetLogs)                  // Get after-sale logs
	afterSales.POST("/:id/process", afterSaleHandler.Process)              // Process after-sale (45.3, 45.4, 45.5)
	afterSales.POST("/:id/confirm-return", afterSaleHandler.ConfirmReturn) // Confirm return (45.6)
	afterSales.POST("/:id/ship-exchange", afterSaleHandler.ShipExchange)   // Ship exchange (45.7)

	// Initialize push stream handler (service already initialized above)
	pushStreamHandler := handler.NewPushStreamHandler(pushStreamService)

	// Live room management (Requirements 11.1-11.14, 33.1-33.2)
	rooms := operator.Group("/rooms")
	rooms.GET("", liveRoomHandler.List)                 // List rooms
	rooms.POST("", liveRoomHandler.Create)              // Create room (11.1)
	rooms.GET("/:id", liveRoomHandler.GetByID)          // Get room
	rooms.PUT("/:id", liveRoomHandler.Update)           // Update room (11.2)
	rooms.DELETE("/:id", liveRoomHandler.Delete)        // Delete room
	rooms.POST("/:id/copy", liveRoomHandler.Copy)       // Copy room (11.2)
	rooms.POST("/:id/start", liveRoomHandler.StartLive) // Start live
	rooms.POST("/:id/end", liveRoomHandler.EndLive)     // End live
	rooms.GET("/:id/external-product", liveRoomHandler.GetExternalProduct)
	rooms.PUT("/:id/external-product", liveRoomHandler.SetExternalProduct)
	rooms.DELETE("/:id/external-product", liveRoomHandler.ClearExternalProduct)
	rooms.PUT("/:id/features", liveRoomHandler.UpdateFeatures)              // Update features (11.6, 11.7, 11.8)
	rooms.PUT("/:id/marquee", liveRoomHandler.UpdateMarquee)                // Update marquee (11.9)
	rooms.PUT("/:id/sign-in", liveRoomHandler.UpdateSignIn)                 // Update sign-in (11.10)
	rooms.PUT("/:id/sensitive-words", liveRoomHandler.UpdateSensitiveWords) // Update sensitive words (11.13)
	rooms.GET("/:id/scheme", liveRoomHandler.GetURLScheme)                  // Get URL scheme (33.1, 33.2)
	rooms.POST("/:id/scheme", liveRoomHandler.GenerateURLScheme)            // Generate URL scheme (33.1, 33.2)
	rooms.POST("/:id/visibility", liveRoomHandler.SetVisibility)            // Set visibility
	rooms.POST("/:id/rts", liveRoomHandler.SetRts)                          // Set RTS mode

	// RTC (连麦) management (Requirements 1.1, 2.1, 3.1, 4.1, 4.2, 4.3)
	rooms.POST("/:id/rtc/enable", liveRTCHandler.EnableRTC)                           // Enable RTC (1.1)
	rooms.POST("/:id/rtc/disable", liveRTCHandler.DisableRTC)                         // Disable RTC (1.2)
	rooms.POST("/:id/rtc/invite-code", liveRTCHandler.GenerateInviteCode)             // Generate invite code (2.1)
	rooms.GET("/:id/rtc/requests", liveRTCHandler.GetRTCRequests)                     // Get RTC requests (3.1)
	rooms.POST("/:id/rtc/requests/:requestId/process", liveRTCHandler.ProcessRequest) // Process request (3.2, 3.3)
	rooms.POST("/:id/rtc/kick", liveRTCHandler.KickUser)                              // Kick user (4.2)
	rooms.POST("/:id/rtc/mute", liveRTCHandler.MuteUser)                              // Mute user (4.1)
	rooms.POST("/:id/rtc/end", liveRTCHandler.EndRTC)                                 // End RTC (4.3)
	rooms.GET("/:id/rtc/status", liveRTCHandler.GetRTCStatus)                         // Get RTC status

	// Push stream management (Requirements 17.1-17.5)
	rooms.GET("/:id/push-url", pushStreamHandler.GetPushURL)                // Get cached push URL (17.2)
	rooms.POST("/:id/push-url", pushStreamHandler.RequestPushURL)           // Request push URL (17.1, 17.2)
	rooms.POST("/:id/push-url/refresh", pushStreamHandler.RefreshPushURL)   // Refresh push URL (17.3)
	rooms.GET("/:id/push-url/expiry", pushStreamHandler.CheckPushURLExpiry) // Check expiry status (17.3)
	rooms.GET("/:id/push-url/logs", pushStreamHandler.GetPushURLLogs)       // Get push URL logs (17.5)

	// Stream monitoring (Requirements 17.4)
	rooms.POST("/:id/stream/monitor/start", pushStreamHandler.StartStreamMonitoring) // Start monitoring
	rooms.POST("/:id/stream/monitor/stop", pushStreamHandler.StopStreamMonitoring)   // Stop monitoring
	rooms.GET("/:id/stream/status", pushStreamHandler.GetStreamStatus)               // Get stream status
	rooms.POST("/:id/stream/metrics", pushStreamHandler.ReportStreamMetrics)         // Report metrics

	// Room product management (Requirements 14.1-14.9)
	rooms.GET("/:id/products", roomProductHandler.List)                             // List room products (14.9)
	rooms.POST("/:id/products", roomProductHandler.Add)                             // Add product to room (14.1)
	rooms.POST("/:id/products/batch", roomProductHandler.BatchAdd)                  // Batch add products
	rooms.PUT("/:id/products/sort", roomProductHandler.UpdateSort)                  // Update sort order (14.3)
	rooms.GET("/:id/products/explaining", roomProductHandler.GetExplaining)         // Get explaining product
	rooms.DELETE("/:id/products/:pid", roomProductHandler.Remove)                   // Remove product (14.2)
	rooms.PUT("/:id/products/:pid/status", roomProductHandler.UpdateStatus)         // Update status (14.4-14.8)
	rooms.POST("/:id/products/:pid/explain", roomProductHandler.SetExplaining)      // Set explaining (14.4)
	rooms.DELETE("/:id/products/:pid/explain", roomProductHandler.CancelExplaining) // Cancel explaining (14.5)
	rooms.POST("/:id/products/:pid/sold-out", roomProductHandler.SetSoldOut)        // Set sold out (14.6)
	rooms.POST("/:id/products/:pid/hide", roomProductHandler.HideProduct)           // Hide product (14.7)
	rooms.POST("/:id/products/:pid/show", roomProductHandler.ShowProduct)           // Show product (14.8)
	rooms.POST("/:id/products/:pid/cart", roomProductHandler.AddToCart)             // Add to cart (show in mini program)
	rooms.DELETE("/:id/products/:pid/cart", roomProductHandler.RemoveFromCart)      // Remove from cart (hide in mini program)

	// Playback management for rooms (Requirements 18.1)
	rooms.GET("/:id/playback", playbackHandler.GetByRoomID)               // Get playback for room
	rooms.POST("/:id/playback/generate", playbackHandler.GenerateForRoom) // Generate playback (18.1)

	// Watch rewards for rooms (Requirements 13.1-13.6)
	rooms.GET("/:id/watch-rewards", watchRewardHandler.GetByRoomID) // Get watch rewards for room

	// Comment management (Requirements 12.1-12.7)
	rooms.GET("/:id/comments", commentHandler.ListComments)               // List comments (12.1)
	rooms.GET("/:id/comments/pinned", commentHandler.GetPinnedComment)    // Get pinned comment
	rooms.GET("/:id/comments/:cid", commentHandler.GetComment)            // Get comment by ID
	rooms.DELETE("/:id/comments/:cid", commentHandler.DeleteComment)      // Delete comment (12.2)
	rooms.POST("/:id/comments/:cid/pin", commentHandler.PinComment)       // Pin/unpin comment (12.3)
	rooms.POST("/:id/comments/:cid/reply", commentHandler.ReplyToComment) // Reply to comment (12.6)

	// User status management (Requirements 12.4, 12.5)
	rooms.GET("/:id/users/statuses", commentHandler.ListUserStatuses) // List user statuses
	rooms.GET("/:id/users/:mid/status", commentHandler.GetUserStatus) // Get user status
	rooms.POST("/:id/users/mute", commentHandler.MuteUser)            // Mute user (12.4)
	rooms.POST("/:id/users/:mid/unmute", commentHandler.UnmuteUser)   // Unmute user
	rooms.POST("/:id/users/ban", commentHandler.BanUser)              // Ban user (12.5)
	rooms.POST("/:id/users/:mid/unban", commentHandler.UnbanUser)     // Unban user

	// Sensitive word management (Requirements 12.7)
	sensitiveWords := operator.Group("/sensitive-words")
	sensitiveWords.GET("", commentHandler.ListSensitiveWords)               // List sensitive words
	sensitiveWords.POST("", commentHandler.CreateSensitiveWord)             // Create sensitive word
	sensitiveWords.POST("/batch", commentHandler.BatchCreateSensitiveWords) // Batch create
	sensitiveWords.POST("/check", commentHandler.CheckSensitiveWords)       // Check content
	sensitiveWords.DELETE("/:id", commentHandler.DeleteSensitiveWord)       // Delete sensitive word

	// Initialize live push data and traffic services and handlers
	livePushDataService := service.NewLivePushDataService(db, log)
	liveTrafficService := service.NewLiveTrafficService(db, log)
	livePushDataHandler := handler.NewLivePushDataHandler(livePushDataService)
	liveTrafficHandler := handler.NewLiveTrafficHandler(liveTrafficService)

	// Live push data routes
	live := operator.Group("/live")
	live.GET("/push-data", livePushDataHandler.List)                   // List push data (Requirements: 5.1, 9.1)
	live.GET("/push-data/:id/detail", livePushDataHandler.GetDetail)   // Get push data detail with protocol breakdown (Requirements: 5.2, 9.2)
	live.GET("/push-data/room/:roomId", livePushDataHandler.GetByRoom) // Get push data by room
	live.GET("/traffic", liveTrafficHandler.List)                      // List traffic logs
	live.GET("/traffic/info", liveTrafficHandler.GetTrafficInfo)       // Get traffic info

	// Push URL logs routes (from admin.push_url_logs)
	pushURLLogHandler := handler.NewPushURLLogHandler(db, log)
	live.GET("/push-url-logs", pushURLLogHandler.List)           // List push URL logs
	live.GET("/push-url-logs/stats", pushURLLogHandler.GetStats) // Get push URL log stats

	// After-sale counts route
	afterSales.GET("/counts", afterSaleHandler.GetCounts) // Get after-sale status counts

	// Initialize OSS client - try database config first, then fall back to config file
	var ossClient *oss.Client
	// Note: sysConfigService is already initialized above for JWT config

	// Try to get OSS config from database (admin.system_configs)
	dbOSSConfig, err := sysConfigService.GetOSSConfig(ctx)
	if err != nil {
		log.Warn("Failed to get OSS config from database", "error", err)
	}

	if dbOSSConfig != nil {
		// Use database config
		ossClient, err = oss.NewClient(*dbOSSConfig)
		if err != nil {
			log.Error("Failed to initialize OSS client from database config", "error", err)
		} else {
			log.Info("OSS client initialized from database config")
		}
	} else if cfg.OSS.Enabled {
		// Fall back to config file
		ossCfg := oss.Config{
			Endpoint:        cfg.OSS.Endpoint,
			AccessKeyID:     cfg.OSS.AccessKeyID,
			AccessKeySecret: cfg.OSS.AccessKeySecret,
			BucketName:      cfg.OSS.BucketName,
		}
		ossClient, err = oss.NewClient(ossCfg)
		if err != nil {
			log.Error("Failed to initialize OSS client from config file", "error", err)
		} else {
			log.Info("OSS client initialized from config file")
		}
	}

	// Initialize upload handler
	uploadHandler := handler.NewUploadHandler(ossClient)
	registerOperatorUploadRoutes(api, operator, uploadHandler, jwtConfigService, userJWTSecret)

	// Initialize live screen service and handler
	liveScreenService := service.NewLiveScreenService(db, log)
	liveScreenHandler := handler.NewLiveScreenHandler(liveScreenService)

	// Initialize global user status service and repository
	// Requirements 8.1, 9.1: Global mute and ban management
	globalUserStatusRepo := repository.NewGlobalUserStatusRepository(db)
	globalUserStatusService := service.NewGlobalUserStatusService(globalUserStatusRepo, wsHub, log)

	// Set global user status service to handlers
	liveScreenHandler.SetGlobalUserStatusService(globalUserStatusService)

	// Set global status checker to comment service for mute/ban checks
	// Requirements 8.4, 9.3: Check global mute/ban status before sending message or entering room
	commentService.SetGlobalStatusChecker(globalUserStatusService)

	// Set user status checker to WebSocket hub for connection checks
	// Requirements 9.3: Banned users cannot enter any live room
	wsHub.SetUserStatusChecker(globalUserStatusService)

	// Set user connection callback for database sync
	// Requirements 6.1, 6.2: Record user connection/disconnection to database
	wsHub.SetUserConnectionCallback(func(tenantID, roomID, userID, nickname, avatar string, isConnect bool) {
		if isConnect {
			globalUserStatusService.OnUserConnect(tenantID, roomID, userID, nickname, avatar)
		} else {
			globalUserStatusService.OnUserDisconnect(tenantID, roomID, userID)
		}
	})

	// Initialize WebSocket data pusher and handler
	// Requirements 19.12: WebSocket real-time data push with <3s delay
	dataPusher := service.NewLiveScreenDataPusher(wsHub, liveScreenService, log)
	wsHandler := handler.NewWebSocketHandler(wsHub, liveScreenService, dataPusher, userJWTSecret, db.Pool())

	// Set room product service to WebSocket handler for explaining product sync
	// Requirements 5.8: Sync explaining product to new users
	wsHandler.SetRoomProductService(roomProductService)

	// Set pusher to handlers for real-time WebSocket broadcasting
	liveRoomService.SetPusher(dataPusher)
	liveScreenHandler.SetDataPusher(dataPusher)

	// Set payment success callback for sales data push and order broadcast
	// Requirements 2.2: Push sales data update via WebSocket after payment
	paymentService.SetPaymentSuccessCallback(func(tenantID, roomID string, salesAmount float64, orderCount int, order *models.Order, nickname, avatar string) {
		// Update global sales stats
		dataPusher.PushSalesUpdate(tenantID, roomID, map[string]interface{}{
			"sales_amount": salesAmount,
			"order_count":  orderCount,
			"timestamp":    time.Now().Format(time.RFC3339),
		})

		// Broadcast order message as danmaku to the room
		if order != nil && len(order.Items) > 0 {
			orderMsg := map[string]interface{}{
				"type":         "order",
				"nickname":     nickname,
				"avatar":       avatar,
				"product_name": order.Items[0].ProductName,
			}
			// Push as a special chat message using MsgTypeDanmaku so frontend receives it
			dataPusher.PushDanmaku(tenantID, roomID, orderMsg)
		}
	})

	registerOperatorEngagementRoutes(
		e,
		operator,
		rooms,
		db,
		log,
		cfg,
		playbackHandler,
		commentHandler,
		liveScreenHandler,
		memberHandler,
		userTagHandler,
		userGroupHandler,
		couponHandler,
		watchRewardHandler,
		wsHandler,
	)

	// Initialize distribution services
	// ==================== 分销系统 (CRMEB PRO 风格) ====================
	operatorHandler, operatorPermissionService := registerDistributionRoutes(operator, db, log)

	// ==================== 财务管理 ====================
	registerOperatorManagementRoutes(operator, db, log, operatorHandler, operatorPermissionService)
	registerPaymentAndComplaintRoutes(operator, rooms, db, log, cfg, wsHub, paymentService, paymentHandler, shopConfigService)

	registerOperatorContentRoutes(operator, db, log, diyConfigHandler)

	registerUserAppRoutes(
		e,
		api,
		db,
		log,
		jwtConfigService,
		userJWTSecret,
		shopConfigService,
		productHandler,
		categoryHandler,
		brandHandler,
		freightHandler,
		orderHandler,
		paymentHandler,
		refundHandler,
		afterSaleHandler,
		roomProductHandler,
		commentHandler,
		liveRoomHandler,
		liveRTCHandler,
		watchRewardHandler,
		playbackHandler,
		wsHub,
	)

	// ==================== 新增功能路由 ====================
	userGorm := api.Group("/user")
	userGorm.Use(middleware.DynamicUserAuthMiddleware(jwtConfigService, userJWTSecret))
	registerGormFeatureRoutes(operator, userGorm, db.GetGormDB())

	// ==================== 积分体系 ====================
	registerOperatorSettingsRoutes(operator, db, log)

	// ==================== 第四批次：增值功能 ====================
	registerOperatorValueAddRoutes(e, operator, db, log, cfg)
}
