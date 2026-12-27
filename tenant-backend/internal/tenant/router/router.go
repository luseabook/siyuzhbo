package router

import (
	"context"
	"strings"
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

func isLargeUploadRequestPath(path string) bool {
	uploadPrefixes := []string{
		"/api/v1/operator/upload",
		"/api/v1/upload",
	}
	for _, prefix := range uploadPrefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

func skipLargeUploadBodyLimit(c echo.Context) bool {
	if c == nil || c.Request() == nil || c.Request().URL == nil {
		return false
	}
	return isLargeUploadRequestPath(c.Request().URL.Path)
}

func authenticatedPublicLiveGroup(publicLive *echo.Group, provider middleware.JWTSecretProvider, userJWTSecret string) *echo.Group {
	authenticated := publicLive.Group("")
	authenticated.Use(middleware.DynamicUserAuthMiddleware(provider, userJWTSecret))
	return authenticated
}

func resolveDanmakuSenderInfo(cachedNickname, cachedAvatar, dbNickname, dbAvatar string) (string, string) {
	cachedNickname = strings.TrimSpace(cachedNickname)
	cachedAvatar = strings.TrimSpace(cachedAvatar)
	dbNickname = strings.TrimSpace(dbNickname)
	dbAvatar = strings.TrimSpace(dbAvatar)

	nickname := "用户"
	if dbNickname != "" && dbNickname != "用户" {
		nickname = dbNickname
	} else if cachedNickname != "" {
		nickname = cachedNickname
	}

	avatar := cachedAvatar
	if dbAvatar != "" {
		avatar = dbAvatar
	}

	return nickname, avatar
}

func registerPublicShopConfigRoutes(api *echo.Group, public *echo.Group, shopConfigHandler *handler.ShopConfigHandler) {
	public.GET("/shop/config", shopConfigHandler.GetConfig)                          // Get shop config for mini program
	public.GET("/shop/customer-service", shopConfigHandler.GetCustomerServiceConfig) // Get customer service config (21.3)
	public.GET("/agreement/config", shopConfigHandler.GetAgreementConfig)            // Get public user agreement and privacy policy

	// Legacy mini program builds used this public endpoint before /public was added.
	api.GET("/shop/customer-service", shopConfigHandler.GetCustomerServiceConfig)
}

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
	signInService := service.NewSignInService(db, log)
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
		AdminBaseURL:  adminBaseURL,
		EncryptionKey: cfg.EncryptionKey,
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
	signInHandler := handler.NewSignInHandler(signInService)
	userTagHandler := handler.NewUserTagHandler(userTagService)
	userGroupHandler := handler.NewUserGroupHandler(userGroupService)
	operatorAuthHandler := handler.NewOperatorAuthHandler(operatorAuthService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	featureSwitchHandler := handler.NewFeatureSwitchHandler(db)

	// DIY config handler (需要提前初始化，因为公开路由也会用到)
	diyService := service.NewDIYService(db, log)
	// 公开首页也会做功能开关过滤（审核模式/关闭直播），
	// 这里注入带 Redis 缓存的读取器，避免每次请求都查 feature_switch_configs
	if redisClient != nil {
		diyService.SetFeatureSwitchReader(service.NewCachedFeatureSwitchService(db, redisClient, log))
	}
	diyConfigHandler := handler.NewDIYConfigHandler(diyService)
	// DIY handler 需要 shopConfigService 和 db 来获取店铺轮播图
	diyHandler := handler.NewDIYHandler(diyService, shopConfigService, db)

	// Global middleware (applied to all routes)
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.RequestID())
	e.Use(middleware.LoggerMiddleware(log))
	e.Use(middleware.CORSMiddleware())
	e.Use(middleware.MetricsMiddlewareWithService("tenant"))
	e.Use(echoMiddleware.BodyLimitWithConfig(echoMiddleware.BodyLimitConfig{
		Skipper: skipLargeUploadBodyLimit,
		Limit:   "10M",
	}))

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
	api.Use(echoMiddleware.BodyLimitWithConfig(echoMiddleware.BodyLimitConfig{
		Skipper: skipLargeUploadBodyLimit,
		Limit:   "2M",
	}))
	api.Use(middleware.TenantMiddlewareWithConfig(db, cfg.TenantID)) // Multi-tenant schema isolation

	// Public routes (tenant context required, but no auth)
	public := api.Group("/public")
	public.POST("/operator/login", operatorAuthHandler.Login, middleware.RateLimitMiddleware(0.5, 5)) // Operator login

	// Public shop config (for mini program to get shop info)
	publicShopConfigService := service.NewShopConfigService(db, log)
	publicShopConfigHandler := handler.NewShopConfigHandler(publicShopConfigService)
	registerPublicShopConfigRoutes(api, public, publicShopConfigHandler)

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

	// Public live routes expose room cards only; viewing actions below require auth.
	publicLive := public.Group("/live")
	publicLive.GET("/rooms", liveRoomHandler.UserListRooms) // List live rooms
	publicLive.GET("/rooms/:id/external-product", liveRoomHandler.GetExternalProduct)
	publicLive.GET("/playbacks", playbackHandler.UserList)        // List playbacks
	publicLive.GET("/playbacks/:id", playbackHandler.UserGetByID) // Get playback detail

	// Live viewing actions require auth; guests cannot enter/watch live rooms.
	// Using dynamic JWT middleware for SaaS multi-tenant support
	publicLiveAuth := authenticatedPublicLiveGroup(publicLive, jwtConfigService, userJWTSecret)
	publicLiveAuth.GET("/rooms/:id", liveRoomHandler.UserGetRoom)                  // Get live room detail
	publicLiveAuth.GET("/rooms/:id/products", roomProductHandler.UserListProducts) // Get room products
	publicLiveAuth.POST("/rooms/:id/enter", liveRoomHandler.UserEnterRoom)         // Enter room
	publicLiveAuth.POST("/rooms/:id/play-url", liveRoomHandler.UserRenewPlayURL)    // Renew play URL before it expires
	publicLiveAuth.POST("/rooms/:id/leave", liveRoomHandler.UserLeaveRoom)         // Leave room
	publicLiveAuth.POST("/rooms/:id/like", liveRoomHandler.UserLikeRoom)           // Like room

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
	wsHandler.SetJWTSecretProvider(jwtConfigService)

	// Set room product service to WebSocket handler for explaining product sync
	// Requirements 5.8: Sync explaining product to new users
	wsHandler.SetRoomProductService(roomProductService)

	// Set pusher to handlers for real-time WebSocket broadcasting
	liveRoomService.SetPusher(dataPusher)
	liveScreenHandler.SetDataPusher(dataPusher)
	wsHub.SetDanmakuHandler(websocket.DanmakuHandlerFunc(func(ctx context.Context, tenantID, roomID, content, userID, nickname, avatar string) error {
		if userID != "" {
			dbNickname, dbAvatar := liveRoomService.GetUserInfo(ctx, tenantID, userID)
			nickname, avatar = resolveDanmakuSenderInfo(nickname, avatar, dbNickname, dbAvatar)
		}
		_, err := liveRoomService.SendDanmaku(ctx, tenantID, roomID, &models.SendDanmakuRequest{
			Content: content,
		}, userID, nickname, avatar)
		return err
	}))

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

	// Playback management (Requirements 18.1-18.5)
	playbacks := operator.Group("/playbacks")
	playbacks.GET("", playbackHandler.List)                          // List playbacks (18.2)
	playbacks.GET("/statistics", playbackHandler.GetStatistics)      // Get statistics
	playbacks.POST("", playbackHandler.Create)                       // Create playback (18.1)
	playbacks.GET("/:id", playbackHandler.GetByID)                   // Get playback
	playbacks.PUT("/:id", playbackHandler.Update)                    // Update playback (18.3)
	playbacks.DELETE("/:id", playbackHandler.Delete)                 // Delete playback (18.4)
	playbacks.PUT("/:id/status", playbackHandler.UpdateStatus)       // Update status (internal)
	playbacks.POST("/:id/visibility", playbackHandler.SetVisibility) // Set visibility (18.5)

	// Robot management (Requirements 22.1-22.8)
	robotService := service.NewRobotService(db, log)
	robotHandler := handler.NewRobotHandler(robotService)
	robots := operator.Group("/robots")
	robots.GET("", robotHandler.List)                      // List robots
	robots.POST("", robotHandler.Create)                   // Create robot (22.1)
	robots.POST("/import", robotHandler.Import)            // Import robots
	robots.GET("/:id", robotHandler.GetByID)               // Get robot
	robots.PUT("/:id", robotHandler.Update)                // Update robot (22.2)
	robots.DELETE("/:id", robotHandler.Delete)             // Delete robot (22.3)
	robots.PUT("/:id/content", robotHandler.UpdateContent) // Update robot content

	// Live screen (control center) - Requirements 19.1-19.12, 20.1-20.7, 21.1-21.4
	screen := operator.Group("/screen")
	screen.GET("/:roomId", liveScreenHandler.GetScreenInfo)                             // Get screen data (19.1, 19.2, 19.5)
	screen.GET("/:roomId/realtime", liveScreenHandler.GetRealTimeData)                  // Get real-time data (19.5)
	screen.GET("/:roomId/statistics", liveScreenHandler.GetStatistics)                  // Get statistics (19.6-19.11)
	screen.GET("/:roomId/users", liveScreenHandler.ListUsers)                           // Get user list
	screen.POST("/:roomId/message", liveScreenHandler.SendMessage)                      // Send message (21.2, 21.3)
	screen.POST("/:roomId/robot", liveScreenHandler.ControlRobot)                       // Control robot (21.4)
	screen.GET("/:roomId/product-sales", liveScreenHandler.GetProductSalesStats)        // Product sales (19.6)
	screen.GET("/:roomId/region-distribution", liveScreenHandler.GetRegionDistribution) // Region distribution (19.7)
	screen.GET("/:roomId/device-distribution", liveScreenHandler.GetDeviceDistribution) // Device distribution (19.8)
	screen.GET("/:roomId/interaction-stats", liveScreenHandler.GetInteractionStats)     // Interaction stats (19.9)

	// Live screen product management - Requirements 20.1-20.7
	screen.GET("/:roomId/products", liveScreenHandler.ListScreenProducts)                             // List products (20.1)
	screen.POST("/:roomId/products", liveScreenHandler.AddScreenProduct)                              // Add product (20.2)
	screen.DELETE("/:roomId/products/:productId", liveScreenHandler.RemoveScreenProduct)              // Remove product (20.3)
	screen.PUT("/:roomId/products/sort", liveScreenHandler.UpdateScreenProductSort)                   // Update sort (20.4)
	screen.PUT("/:roomId/products/:productId/price", liveScreenHandler.UpdateScreenProductPrice)      // Update price (20.5)
	screen.PUT("/:roomId/products/:productId/stock", liveScreenHandler.UpdateScreenProductStock)      // Update stock (20.6)
	screen.GET("/:roomId/products/:productId", liveScreenHandler.GetScreenProductDetail)              // Get detail (20.7)
	screen.POST("/:roomId/products/:productId/explain", liveScreenHandler.SetScreenProductExplaining) // Set explaining

	// Live screen interaction management - Requirements 21.1-21.3
	screen.GET("/:roomId/danmaku", liveScreenHandler.ListDanmaku)                 // List danmaku (21.1)
	screen.DELETE("/:roomId/danmaku/:danmakuId", liveScreenHandler.DeleteDanmaku) // Delete danmaku
	screen.POST("/:roomId/announcement", liveScreenHandler.SendAnnouncement)      // Send announcement (21.3)
	screen.POST("/:roomId/users/:memberId/mute", liveScreenHandler.MuteUser)      // Mute user
	screen.POST("/:roomId/users/:memberId/unmute", liveScreenHandler.UnmuteUser)  // Unmute user

	// Global mute/ban management - Requirements 8.1, 8.2, 9.1
	screen.POST("/:roomId/users/:memberId/global-mute", liveScreenHandler.GlobalMuteUser)     // Global mute user
	screen.DELETE("/:roomId/users/:memberId/global-mute", liveScreenHandler.GlobalUnmuteUser) // Global unmute user
	screen.GET("/:roomId/global-muted-users", liveScreenHandler.ListGlobalMutedUsers)         // List global muted users
	screen.POST("/:roomId/users/:memberId/global-ban", liveScreenHandler.GlobalBanUser)       // Global ban user
	screen.DELETE("/:roomId/users/:memberId/global-ban", liveScreenHandler.GlobalUnbanUser)   // Global unban user
	screen.GET("/:roomId/global-banned-users", liveScreenHandler.ListGlobalBannedUsers)       // List global banned users
	screen.GET("/:roomId/online-count", liveScreenHandler.GetOnlineCount)                     // Get online count

	// Live screen robot management - Requirements 21.4
	screen.GET("/:roomId/robots", liveScreenHandler.ListScreenRobots)              // List robots (21.4)
	screen.POST("/:roomId/robots", liveScreenHandler.AddScreenRobot)               // Add robot (21.4)
	screen.PUT("/:roomId/robots/:robotId", liveScreenHandler.UpdateScreenRobot)    // Update robot (21.4)
	screen.DELETE("/:roomId/robots/:robotId", liveScreenHandler.RemoveScreenRobot) // Remove robot (21.4)

	// Live screen status - Requirements 19.10, 19.11
	screen.GET("/:roomId/stream-status", liveScreenHandler.GetStreamStatus) // Stream status (19.10)
	screen.GET("/:roomId/anchor-status", liveScreenHandler.GetAnchorStatus) // Anchor status (19.11)

	// WebSocket routes - Requirements 19.12: Real-time data push via WebSocket
	// Note: WebSocket routes don't use JWT middleware as auth is handled during upgrade
	ws := e.Group("/ws")
	ws.Use(middleware.TenantMiddlewareWithConfig(db, cfg.TenantID)) // Multi-tenant schema isolation with configured tenant ID
	ws.GET("/danmaku/:roomId", wsHandler.HandleDanmaku)             // Unified WebSocket for live room (danmaku + screen data)

	// WebSocket stats endpoint (requires auth)
	operator.GET("/ws/stats", wsHandler.GetConnectionStats)

	// Member management (Requirements 25.1-25.8)
	members := operator.Group("/members")
	members.GET("", memberHandler.List)                                     // List members (25.1, 25.2)
	members.GET("/statistics", memberHandler.GetStatistics)                 // Get statistics
	members.GET("/search", memberHandler.Search)                            // Search members (25.2)
	members.GET("/export", memberHandler.Export)                            // Export members (4.1, 4.2)
	members.POST("", memberHandler.Create)                                  // Create member (25.4)
	members.POST("/import", memberHandler.Import)                           // Import members (25.5)
	members.POST("/import/preview", memberHandler.ImportPreview)            // Import preview (4.3, 4.4)
	members.POST("/import/confirm", memberHandler.ImportConfirm)            // Import confirm (4.5)
	members.POST("/recalculate-levels", memberHandler.RecalculateAllLevels) // Recalculate all levels (25.8)
	members.GET("/:id", memberHandler.GetByID)                              // Get member (25.3)
	members.PUT("/:id", memberHandler.Update)                               // Update member (25.6)
	members.DELETE("/:id", memberHandler.Remove)                            // Remove member (25.7)
	members.POST("/:id/calculate-level", memberHandler.CalculateLevel)      // Calculate level (25.8)
	members.POST("/:id/adjust-level", memberHandler.AdjustLevel)            // Adjust level manually
	members.POST("/:id/adjust-points", memberHandler.AdjustPoints)          // Adjust points manually
	members.GET("/:id/tags", userTagHandler.GetMemberTags)                  // Get member tags

	// User tag management (Requirements 48.1-48.10)
	userTags := operator.Group("/user-tags")
	userTags.GET("", userTagHandler.List)                              // List user tags
	userTags.GET("/all", userTagHandler.ListAll)                       // List all user tags (for dropdowns)
	userTags.GET("/statistics", userTagHandler.GetStatistics)          // Get statistics (48.10)
	userTags.POST("", userTagHandler.Create)                           // Create user tag (48.1)
	userTags.GET("/:id", userTagHandler.GetByID)                       // Get user tag by ID
	userTags.PUT("/:id", userTagHandler.Update)                        // Update user tag (48.2)
	userTags.DELETE("/:id", userTagHandler.Delete)                     // Delete user tag (48.3)
	userTags.GET("/:id/members", userTagHandler.ListMembersByTag)      // List members by tag (48.7)
	userTags.POST("/member", userTagHandler.AddMemberTags)             // Add tags to member (48.4)
	userTags.POST("/members/batch", userTagHandler.BatchAddMemberTags) // Batch add tags (48.5)
	userTags.DELETE("/member", userTagHandler.RemoveMemberTag)         // Remove tag from member (48.6)

	// Auto tag rules management (Requirements 48.8, 48.9)
	autoTagRules := operator.Group("/auto-tag-rules")
	autoTagRules.GET("", userTagHandler.ListAutoTagRules)                    // List auto-tag rules
	autoTagRules.POST("", userTagHandler.CreateAutoTagRule)                  // Create auto-tag rule (48.8)
	autoTagRules.POST("/execute-all", userTagHandler.ExecuteAllAutoTagRules) // Execute all rules (48.9)
	autoTagRules.GET("/:id", userTagHandler.GetAutoTagRuleByID)              // Get auto-tag rule by ID
	autoTagRules.PUT("/:id", userTagHandler.UpdateAutoTagRule)               // Update auto-tag rule
	autoTagRules.DELETE("/:id", userTagHandler.DeleteAutoTagRule)            // Delete auto-tag rule
	autoTagRules.POST("/:id/execute", userTagHandler.ExecuteAutoTagRule)     // Execute single rule (48.9)

	// User group management (Requirements 49.1-49.10)
	userGroups := operator.Group("/user-groups")
	userGroups.GET("", userGroupHandler.ListGroups)                                     // List user groups
	userGroups.GET("/all", userGroupHandler.ListAllGroups)                              // List all user groups (for dropdowns)
	userGroups.GET("/statistics", userGroupHandler.GetStatistics)                       // Get statistics
	userGroups.POST("", userGroupHandler.CreateGroup)                                   // Create user group (49.1)
	userGroups.POST("/sync-all", userGroupHandler.SyncAllDynamicGroups)                 // Sync all dynamic groups (49.6)
	userGroups.GET("/:id", userGroupHandler.GetGroup)                                   // Get user group by ID
	userGroups.PUT("/:id", userGroupHandler.UpdateGroup)                                // Update user group
	userGroups.DELETE("/:id", userGroupHandler.DeleteGroup)                             // Delete user group (49.8)
	userGroups.POST("/:id/sync", userGroupHandler.SyncDynamicGroup)                     // Sync dynamic group (49.6)
	userGroups.GET("/:id/members", userGroupHandler.ListGroupMembers)                   // List group members (49.7)
	userGroups.POST("/:id/members", userGroupHandler.AddMember)                         // Add member to group (49.3)
	userGroups.POST("/:id/members/batch", userGroupHandler.BatchAddMembers)             // Batch add members (49.4)
	userGroups.DELETE("/:id/members/:member_id", userGroupHandler.RemoveMember)         // Remove member (49.5)
	userGroups.GET("/:id/activities", userGroupHandler.GetGroupActivities)              // Get group activities
	userGroups.POST("/:id/activities", userGroupHandler.CreateGroupActivity)            // Create group activity (49.10)
	userGroups.POST("/:id/messages", userGroupHandler.SendGroupMessage)                 // Send message to group (49.9)
	userGroups.DELETE("/activities/:activity_id", userGroupHandler.DeleteGroupActivity) // Delete group activity

	// Member groups route
	members.GET("/:id/groups", userGroupHandler.GetMemberGroups) // Get member's groups

	// Coupon management
	coupons := operator.Group("/coupons")
	coupons.GET("", couponHandler.List)                     // List coupons
	coupons.GET("/statistics", couponHandler.GetStatistics) // Get statistics
	coupons.POST("", couponHandler.Create)                  // Create coupon
	coupons.POST("/distribute", couponHandler.Distribute)   // Distribute coupons to users
	coupons.GET("/:id", couponHandler.GetByID)              // Get coupon by ID
	coupons.PUT("/:id", couponHandler.Update)               // Update coupon
	coupons.DELETE("/:id", couponHandler.Delete)            // Delete coupon
	coupons.PUT("/:id/status", couponHandler.UpdateStatus)  // Update coupon status
	coupons.GET("/:id/records", couponHandler.GetRecords)   // Get coupon records

	// Watch reward management (Requirements 13.1-13.6)
	watchRewards := operator.Group("/watch-rewards")
	watchRewards.GET("", watchRewardHandler.List)                              // List watch rewards
	watchRewards.POST("", watchRewardHandler.Create)                           // Create watch reward (13.1)
	watchRewards.GET("/:id", watchRewardHandler.GetByID)                       // Get watch reward
	watchRewards.PUT("/:id", watchRewardHandler.Update)                        // Update watch reward
	watchRewards.DELETE("/:id", watchRewardHandler.Delete)                     // Delete watch reward
	watchRewards.POST("/:id/activate", watchRewardHandler.Activate)            // Activate watch reward
	watchRewards.POST("/:id/pause", watchRewardHandler.Pause)                  // Pause watch reward
	watchRewards.POST("/:id/end", watchRewardHandler.End)                      // End watch reward
	watchRewards.GET("/:id/statistics", watchRewardHandler.GetStatistics)      // Get statistics
	watchRewards.GET("/:id/records", watchRewardHandler.ListRecords)           // List records
	watchRewards.GET("/:id/participants", watchRewardHandler.ListParticipants) // List participants (13.5)
	watchRewards.GET("/:id/claimed", watchRewardHandler.ListClaimed)           // List claimed (13.6)

	// Initialize distribution services
	// ==================== 分销系统 (CRMEB PRO 风格) ====================
	operatorHandler, operatorPermissionService := registerDistributionRoutes(operator, db, log)

	// ==================== 财务管理 ====================
	registerOperatorManagementRoutes(operator, db, log, operatorHandler, operatorPermissionService)
	registerPaymentAndComplaintRoutes(operator, rooms, db, log, cfg, wsHub, paymentService, paymentHandler, shopConfigService)

	registerOperatorContentRoutes(operator, db, log, diyConfigHandler)

	// User routes (for mini program / H5)
	// Using dynamic JWT middleware for SaaS multi-tenant support
	user := api.Group("/user")
	user.Use(middleware.DynamicUserAuthMiddleware(jwtConfigService, userJWTSecret))

	// Initialize user services
	userAddressService := service.NewUserAddressService(db, log)
	userCartService := service.NewUserCartService(db, log)
	userCollectionService := service.NewUserCollectionService(db, log)
	userCouponService := service.NewUserCouponService(db, log)
	userPromoterService := service.NewUserPromoterService(db, log)
	userProfileService := service.NewUserProfileService(db, log)

	// Initialize user handlers
	userAddressHandler := handler.NewUserAddressHandler(userAddressService)
	userCartHandler := handler.NewUserCartHandler(userCartService)
	userProfileHandler := handler.NewUserProfileHandler(userProfileService)

	// User profile (Requirements 1.1, 2.1)
	user.GET("/profile", userProfileHandler.GetProfile)    // Get profile
	user.PUT("/profile", userProfileHandler.UpdateProfile) // Update profile
	user.POST("/sign-in", signInHandler.UserSignIn)        // Daily sign-in

	// Address management
	user.GET("/addresses", userAddressHandler.List)               // Get addresses
	user.GET("/addresses/default", userAddressHandler.GetDefault) // Get default address
	user.POST("/addresses", userAddressHandler.Add)               // Add address
	user.PUT("/addresses/:id", userAddressHandler.Update)         // Update address
	user.DELETE("/addresses/:id", userAddressHandler.Delete)      // Delete address

	// Shopping
	shop := user.Group("/shop")
	shop.GET("/products", productHandler.UserListProducts)      // List products
	shop.GET("/products/:id", productHandler.UserGetProduct)    // Get product detail
	shop.GET("/categories", categoryHandler.UserListCategories) // Get categories for shop
	shop.GET("/brands", brandHandler.UserListBrands)            // Get brands for shop (42.5)
	shop.GET("/cart", userCartHandler.List)                     // Get cart
	shop.GET("/cart/count", userCartHandler.Count)              // Get cart count
	shop.POST("/cart", userCartHandler.Add)                     // Add to cart
	shop.PUT("/cart/:id", userCartHandler.Update)               // Update cart item
	shop.DELETE("/cart/:id", userCartHandler.Delete)            // Remove from cart
	shop.POST("/cart/select-all", userCartHandler.SelectAll)    // Select/deselect all

	// Orders (Requirements 32.1-32.12)
	userOrders := user.Group("/orders")
	userOrders.GET("", orderHandler.UserList)                                  // List orders
	userOrders.GET("/counts", orderHandler.UserGetCounts)                      // Get order counts by status
	userOrders.POST("", orderHandler.UserCreate)                               // Create order (32.1, 32.2, 32.3)
	userOrders.POST("/calculate-freight", freightHandler.UserCalculateFreight) // Calculate freight for user (user-facing API)
	userOrders.GET("/:id", orderHandler.UserGetByID)                           // Get order (32.7)
	userOrders.POST("/:id/pay", paymentHandler.CreatePayment)                  // Pay order (32.4)
	userOrders.GET("/:id/payment", paymentHandler.GetPayment)                  // Get payment info
	userOrders.POST("/:id/confirm", orderHandler.UserConfirm)                  // Confirm receipt (32.8)
	userOrders.POST("/:id/cancel", orderHandler.UserCancel)                    // Cancel order (user)
	userOrders.DELETE("/:id", orderHandler.UserDelete)                         // Delete order (user)
	userOrders.POST("/:id/refund", refundHandler.UserCreate)                   // Apply refund (32.9, 10.11)
	userOrders.GET("/:id/refunds", refundHandler.UserGetRefunds)               // Get refunds for order

	// User refund routes
	userRefunds := user.Group("/refunds")
	userRefunds.POST("/:id/return", refundHandler.UserSubmitReturn) // Submit return tracking
	userRefunds.POST("/:id/cancel", refundHandler.UserCancel)       // Cancel refund

	// User after-sale routes
	userAfterSales := user.Group("/after-sales")
	userAfterSales.GET("", afterSaleHandler.UserList)                     // List user's after-sales
	userAfterSales.POST("", afterSaleHandler.UserCreate)                  // Create after-sale
	userAfterSales.GET("/:id", afterSaleHandler.UserGetByID)              // Get after-sale by ID
	userAfterSales.POST("/:id/return", afterSaleHandler.UserSubmitReturn) // Submit return tracking
	userAfterSales.POST("/:id/cancel", afterSaleHandler.UserCancel)       // Cancel after-sale

	registerPaymentCallbackRoutes(e, paymentHandler)

	// Live (Requirements 30.1-30.12)
	userLive := user.Group("/live")
	userLive.GET("/rooms", liveRoomHandler.UserListRooms)                    // List rooms (30.1)
	userLive.GET("/rooms/:id", liveRoomHandler.UserGetRoom)                  // Get room detail (30.2)
	userLive.GET("/rooms/:id/user-status", commentHandler.UserGetOwnStatus)  // Get current user's status in room
	userLive.POST("/rooms/:id/enter", liveRoomHandler.UserEnterRoom)         // Enter room (30.11, 30.12)
	userLive.POST("/rooms/:id/play-url", liveRoomHandler.UserRenewPlayURL)   // Renew play URL before it expires
	userLive.POST("/rooms/:id/leave", liveRoomHandler.UserLeaveRoom)         // Leave room
	userLive.POST("/rooms/:id/danmaku", liveRoomHandler.UserSendDanmaku)     // Send danmaku
	userLive.POST("/rooms/:id/like", liveRoomHandler.UserLikeRoom)           // Like (30.4)
	userLive.GET("/rooms/:id/products", roomProductHandler.UserListProducts) // List room products for users
	userLive.GET("/rooms/:id/comments", commentHandler.UserListComments)     // List comments for users
	userLive.POST("/rooms/:id/comments", commentHandler.UserSendComment)     // Send comment (30.3)

	// RTC (连麦) for users (Requirements 5.1, 6.1, 7.1, 7.2, 7.3)
	userLive.POST("/rooms/:id/rtc/apply", liveRTCHandler.ApplyRTC)          // Apply for RTC (5.1)
	userLive.POST("/rooms/:id/rtc/join-by-code", liveRTCHandler.JoinByCode) // Join by invite code (6.1)
	userLive.POST("/rooms/:id/rtc/cancel", liveRTCHandler.CancelApply)      // Cancel application (5.3)
	userLive.GET("/rooms/:id/rtc/token", liveRTCHandler.GetRTCToken)        // Get RTC token
	userLive.POST("/rooms/:id/rtc/leave", liveRTCHandler.LeaveRTC)          // Leave RTC (7.3)
	userLive.POST("/rooms/:id/rtc/media", liveRTCHandler.UpdateMedia)       // Update media (7.1, 7.2)
	userLive.GET("/rooms/:id/rtc/status", liveRTCHandler.UserGetRTCStatus)  // Get RTC status

	// Playback viewing (Requirements 30.10)
	userLive.GET("/playbacks", playbackHandler.UserList)        // List playbacks for users
	userLive.GET("/playbacks/:id", playbackHandler.UserGetByID) // Get playback for viewing (30.10)

	// Watch rewards for users (Requirements 13.3, 13.4)
	userLive.GET("/rooms/:id/rewards", watchRewardHandler.UserGetActiveRewards)                        // Get active rewards
	userLive.POST("/rooms/:id/rewards/:rewardId/join", watchRewardHandler.UserJoinReward)              // Join reward (13.3)
	userLive.POST("/rooms/:id/rewards/:rewardId/duration", watchRewardHandler.UserUpdateWatchDuration) // Update watch duration
	userLive.POST("/rooms/:id/rewards/:rewardId/claim", watchRewardHandler.UserClaimReward)            // Claim reward (13.3, 13.4)
	userLive.GET("/rooms/:id/rewards/:rewardId/status", watchRewardHandler.UserGetRewardStatus)        // Get reward status

	redPacketService := service.NewRedPacketService(db, log)
	redPacketHandler := handler.NewRedPacketHandler(redPacketService, wsHub)

	// Red packets for users
	userLive.GET("/rooms/:id/red-packets", redPacketHandler.UserGetActiveRedPackets)             // Get active red packets in room
	userLive.POST("/rooms/:id/red-packets/:packetId/claim", redPacketHandler.UserClaimRedPacket) // Claim red packet

	// User red packet info (public)
	user.GET("/red-packets/balance", redPacketHandler.UserGetBalance)   // Get user red packet balance
	user.GET("/red-packets/records", redPacketHandler.UserGetRecords)   // Get user red packet records
	user.GET("/red-packets/:id", redPacketHandler.UserGetRedPacketInfo) // Get red packet info

	// Initialize user handlers (with services)
	userPromoterHandler := handler.NewUserPromoterHandler(userPromoterService)
	userCouponHandler := handler.NewUserCouponHandler(userCouponService)
	userCollectionHandler := handler.NewUserCollectionHandler(userCollectionService)

	// Initialize user auth service with shop config service for WeChat login
	userAuthService := service.NewUserAuthService(db, log, shopConfigService, userJWTSecret)
	if redisClient != nil {
		userAuthService.SetCodeStore(service.NewVerificationCodeStore(redisClient))
	}
	userAuthHandler := handler.NewUserAuthHandler(userAuthService)

	registerUserAuthRoutes(api, user, userAuthHandler)

	// Promoter routes for users
	promoter := user.Group("/promoter")
	promoter.GET("/info", userPromoterHandler.GetInfo)                    // Get promoter info
	promoter.GET("/user-info", userPromoterHandler.GetUserBasicInfo)      // Get user basic info for apply form
	promoter.POST("/apply", userPromoterHandler.Apply)                    // Apply to become promoter
	promoter.POST("/invite-code", userPromoterHandler.GenerateInviteCode) // Generate invite code
	promoter.GET("/commission", userPromoterHandler.GetCommissionList)    // Get commission list
	promoter.GET("/team", userPromoterHandler.GetTeamList)                // Get team list
	promoter.POST("/withdraw", userPromoterHandler.ApplyWithdraw)         // Apply withdraw
	promoter.GET("/withdraws", userPromoterHandler.GetWithdrawRecords)    // Get withdraw records

	// Share tracking routes for users (Requirements 23.3, 23.4)
	shareService := service.NewShareService(db, log)
	shareHandler := handler.NewShareHandler(shareService)
	user.POST("/share/record", shareHandler.RecordShare)              // Record share (23.3)
	promoter.GET("/share-stats", shareHandler.GetShareStats)          // Get share stats (23.4)
	promoter.GET("/share-records", shareHandler.ListUserShareRecords) // List share records

	// Coupon routes for users
	userCoupons := user.Group("/coupons")
	userCoupons.GET("", userCouponHandler.List)                   // List user coupons
	userCoupons.GET("/stats", userCouponHandler.GetStats)         // Get coupon stats
	userCoupons.GET("/center", userCouponHandler.GetCenter)       // Get coupon center (available coupons)
	userCoupons.GET("/available", userCouponHandler.GetAvailable) // Get available coupons for order
	userCoupons.POST("/:id/receive", userCouponHandler.Receive)   // Receive coupon

	// Collection routes for users
	collections := user.Group("/collections")
	collections.GET("", userCollectionHandler.List)          // List collections
	collections.POST("", userCollectionHandler.Add)          // Add collection
	collections.DELETE("/:id", userCollectionHandler.Remove) // Remove collection

	// Feedback routes for users (Requirements 29.2, 29.3, 29.4, 29.5)
	userFeedbackHandler := handler.NewFeedbackHandler(service.NewFeedbackService(db, log))
	userFeedbacks := user.Group("/feedbacks")
	userFeedbacks.POST("", userFeedbackHandler.UserCreateFeedback) // Submit feedback (29.2)
	userFeedbacks.GET("", userFeedbackHandler.UserListFeedbacks)   // List user's feedbacks (29.4)
	userFeedbacks.GET("/:id", userFeedbackHandler.UserGetFeedback) // Get feedback detail (29.5)

	// ==================== 新增功能路由 ====================
	registerGormFeatureRoutes(operator, user, db.GetGormDB())

	// ==================== 积分体系 ====================
	registerOperatorSettingsRoutes(operator, db, log)

	// ==================== 第四批次：增值功能 ====================
	registerOperatorValueAddRoutes(e, operator, db, log, cfg)
}
