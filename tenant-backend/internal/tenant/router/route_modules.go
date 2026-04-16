package router

import (
	"os"
	"strings"

	"live-commerce-tenant/internal/config"
	"live-commerce-tenant/internal/tenant/handler"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/middleware"
	"live-commerce-tenant/pkg/websocket"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"gorm.io/gorm"
)

func registerOperatorUploadRoutes(
	api *echo.Group,
	operator *echo.Group,
	uploadHandler *handler.UploadHandler,
	jwtConfigService *service.JWTConfigService,
	userJWTSecret string,
) {
	upload := operator.Group("/upload")
	upload.Use(echoMiddleware.BodyLimit("120M"))
	upload.Use(middleware.RateLimitMiddleware(2, 10))
	upload.POST("/image", uploadHandler.UploadImage)
	upload.POST("/video", uploadHandler.UploadVideo)
	upload.POST("/file", uploadHandler.UploadFile)
	upload.DELETE("/file", uploadHandler.DeleteFile)
	upload.GET("/images", uploadHandler.ListImages)

	userUpload := api.Group("/upload")
	userUpload.Use(middleware.DynamicUserAuthMiddleware(jwtConfigService, userJWTSecret))
	userUpload.Use(echoMiddleware.BodyLimit("10M"))
	userUpload.Use(middleware.RateLimitMiddleware(1, 5))
	userUpload.POST("/image", uploadHandler.UploadImage)
}

func registerPaymentCallbackRoutes(e *echo.Echo, paymentHandler *handler.PaymentHandler) {
	e.POST("/api/v1/payment/notify", paymentHandler.PaymentNotify, echoMiddleware.BodyLimit("1M"), middleware.RateLimitMiddleware(5, 20))
	e.POST("/api/v1/payment/wechat/notify", paymentHandler.PaymentNotifyPublic, echoMiddleware.BodyLimit("1M"), middleware.RateLimitMiddleware(5, 20))
	e.POST("/api/v1/payment/huifu/notify", paymentHandler.HuifuPaymentNotify, echoMiddleware.BodyLimit("1M"), middleware.RateLimitMiddleware(5, 20))
	e.POST("/api/v1/huifu/notify", paymentHandler.HuifuPaymentNotifyPublic, echoMiddleware.BodyLimit("1M"), middleware.RateLimitMiddleware(5, 20))
}

func registerUserAuthRoutes(api *echo.Group, user *echo.Group, userAuthHandler *handler.UserAuthHandler) {
	auth := api.Group("/auth")
	auth.POST("/login", userAuthHandler.Login, middleware.RateLimitMiddleware(0.5, 5))
	auth.POST("/wx-login", userAuthHandler.WxLogin)
	auth.POST("/send-code", userAuthHandler.SendCode, middleware.RateLimitMiddleware(0.2, 3))

	user.POST("/bind-phone", userAuthHandler.BindPhone)
}

func registerGormFeatureRoutes(operator *echo.Group, user *echo.Group, gormDB *gorm.DB) {
	if gormDB == nil {
		return
	}

	stockHandler := handler.NewStockHandler(service.NewStockService(gormDB))
	stock := operator.Group("/stock")
	stock.POST("/lock", stockHandler.LockStock)
	stock.POST("/:order_id/confirm", stockHandler.ConfirmStock)
	stock.POST("/release", stockHandler.ReleaseStock)

	liveRoomProductHandler := handler.NewLiveRoomProductHandler(service.NewRoomProductServiceV2(gormDB))
	roomProductsV2 := operator.Group("/rooms-v2")
	roomProductsV2.GET("/:room_id/products", liveRoomProductHandler.GetProducts)
	roomProductsV2.POST("/:room_id/products", liveRoomProductHandler.AddProduct)
	roomProductsV2.DELETE("/:room_id/products/:product_id", liveRoomProductHandler.RemoveProduct)
	roomProductsV2.POST("/:room_id/products/:product_id/explain", liveRoomProductHandler.StartExplaining)
	roomProductsV2.DELETE("/:room_id/explain", liveRoomProductHandler.StopExplaining)
	roomProductsV2.GET("/:room_id/explaining", liveRoomProductHandler.GetCurrentExplaining)
	roomProductsV2.GET("/:room_id/explain-logs", liveRoomProductHandler.GetExplainLogs)
	roomProductsV2.POST("/:room_id/products/:product_id/click", liveRoomProductHandler.RecordClick)

	seckillHandler := handler.NewSeckillHandler(service.NewSeckillServiceV2(gormDB))
	seckill := operator.Group("/seckill")
	seckill.GET("/activities", seckillHandler.GetActivities)
	seckill.POST("/activities", seckillHandler.CreateActivity)
	seckill.GET("/activities/:id", seckillHandler.GetActivityDetail)
	seckill.PUT("/activities/:id/status", seckillHandler.UpdateActivityStatus)
	seckill.POST("/activities/:id/products", seckillHandler.AddProduct)

	operator.GET("/seckills", seckillHandler.GetActivities)
	operator.POST("/seckills", seckillHandler.CreateActivity)
	operator.GET("/seckills/:id", seckillHandler.GetActivityDetail)
	operator.PUT("/seckills/:id/status", seckillHandler.UpdateActivityStatus)

	grouponHandler := handler.NewGrouponHandler(service.NewGrouponServiceV2(gormDB))
	groupon := operator.Group("/groupon")
	groupon.GET("/activities", grouponHandler.GetActivities)
	groupon.POST("/activities", grouponHandler.CreateActivity)
	groupon.GET("/activities/:id", grouponHandler.GetActivityDetail)
	groupon.POST("/activities/:id/groups", grouponHandler.CreateGroup)
	groupon.POST("/groups/:group_id/join", grouponHandler.JoinGroup)
	groupon.GET("/groups/:group_id", grouponHandler.GetGroupDetail)

	operator.GET("/combinations", grouponHandler.GetActivities)
	operator.POST("/combinations", grouponHandler.CreateActivity)
	operator.GET("/combinations/:id", grouponHandler.GetActivityDetail)
	operator.PUT("/combinations/:id/status", grouponHandler.UpdateActivityStatus)
	operator.GET("/combinations/:id/groups", grouponHandler.GetGroupsByActivity)

	userSeckill := user.Group("/seckill")
	userSeckill.GET("/activities", seckillHandler.GetActivities)
	userSeckill.GET("/activities/:id", seckillHandler.GetActivityDetail)

	userGroupon := user.Group("/groupon")
	userGroupon.GET("/activities", grouponHandler.GetActivities)
	userGroupon.GET("/activities/:id", grouponHandler.GetActivityDetail)
	userGroupon.POST("/activities/:id/groups", grouponHandler.CreateGroup)
	userGroupon.POST("/groups/:group_id/join", grouponHandler.JoinGroup)
	userGroupon.GET("/groups/:group_id", grouponHandler.GetGroupDetail)
}

func registerDistributionRoutes(operator *echo.Group, db *database.PostgresPool, log *logger.Logger) (*handler.OperatorHandler, *service.OperatorPermissionService) {
	distributionService := service.NewDistributionService(db, log)
	extractService := service.NewExtractService(db, log)
	agentLevelService := service.NewAgentLevelService(db, log)
	spreadRebindService := service.NewSpreadRebindService(db, log)
	commissionPolicyService := service.NewCommissionPolicyService(db, log)
	operatorPermissionService := service.NewOperatorPermissionService(db, log)

	distributionHandler := handler.NewDistributionHandler(distributionService, extractService, agentLevelService)
	spreadRebindHandler := handler.NewSpreadRebindHandler(spreadRebindService, commissionPolicyService)
	commissionPolicyHandler := handler.NewCommissionPolicyHandler(commissionPolicyService)
	operatorHandler := handler.NewOperatorHandler(operatorPermissionService)
	shareHandlerOp := handler.NewShareHandler(service.NewShareService(db, log))

	distribution := operator.Group("/distribution")
	distribution.GET("/share-records", shareHandlerOp.ListShareRecords)
	distribution.GET("/config", distributionHandler.GetSettings)
	distribution.PUT("/config", distributionHandler.SaveSettings)

	distributionStats := distribution.Group("/stats")
	distributionStats.GET("/overview", distributionHandler.GetDistributionOverview)
	distributionStats.GET("/rank", distributionHandler.GetDistributionRank)
	distributionStats.GET("/trend", distributionHandler.GetDistributionTrend)

	promoters := distribution.Group("/promoters")
	promoters.GET("", distributionHandler.GetPromoterList)
	promoters.GET("/levels", distributionHandler.GetAgentLevelList)
	promoters.POST("/levels", distributionHandler.CreateAgentLevel)
	promoters.GET("/levels/:id", distributionHandler.GetAgentLevel)
	promoters.PUT("/levels/:id", distributionHandler.UpdateAgentLevel)
	promoters.DELETE("/levels/:id", distributionHandler.DeleteAgentLevel)
	promoters.GET("/:id", distributionHandler.GetPromoterDetail)
	promoters.GET("/:id/share-stats", shareHandlerOp.GetPromoterShareStats)
	promoters.POST("/:id/audit", distributionHandler.AuditPromoter)
	promoters.PUT("/:id/level", distributionHandler.UpdatePromoterLevel)
	promoters.POST("/:id/disable", distributionHandler.DisablePromoter)

	distribution.GET("/orders", distributionHandler.GetPromotionOrderList)
	distribution.GET("/brokerages", distributionHandler.GetBrokerageList)
	distribution.GET("/spread-users", distributionHandler.GetSpreadUserList)

	extracts := distribution.Group("/extracts")
	extracts.GET("", distributionHandler.GetExtractList)
	extracts.GET("/statistics", distributionHandler.GetExtractStatistics)
	extracts.POST("/:id/review", distributionHandler.ReviewExtract)

	agentLevels := distribution.Group("/agent-levels")
	agentLevels.GET("", distributionHandler.GetAgentLevelList)
	agentLevels.POST("", distributionHandler.CreateAgentLevel)
	agentLevels.GET("/:id", distributionHandler.GetAgentLevel)
	agentLevels.PUT("/:id", distributionHandler.UpdateAgentLevel)
	agentLevels.DELETE("/:id", distributionHandler.DeleteAgentLevel)
	agentLevels.GET("/:id/tasks", distributionHandler.GetAgentLevelTasks)
	agentLevels.POST("/:id/tasks", distributionHandler.CreateAgentLevelTask)
	agentLevels.DELETE("/:id/tasks/:taskId", distributionHandler.DeleteAgentLevelTask)
	agentLevels.POST("/give", distributionHandler.GiveAgentLevel)

	distribution.GET("/spread-customers", spreadRebindHandler.GetSpreadCustomers)
	distribution.POST("/customers/:id/rebind", spreadRebindHandler.RebindCustomer)
	distribution.POST("/customers/batch-rebind", spreadRebindHandler.BatchRebindCustomers)
	distribution.POST("/customers/:id/clear", spreadRebindHandler.ClearCustomerBinding)
	distribution.POST("/customers/batch-clear", spreadRebindHandler.BatchClearCustomerBindings)
	promoters.PUT("/:id/parent", spreadRebindHandler.RebindPromoterParent)
	promoters.DELETE("/:id/parent", spreadRebindHandler.ClearPromoterParent)

	commissionPolicies := distribution.Group("/commission-policies")
	commissionPolicies.GET("", commissionPolicyHandler.ListPolicies)
	commissionPolicies.GET("/all", commissionPolicyHandler.ListAllPolicies)
	commissionPolicies.POST("", commissionPolicyHandler.CreatePolicy)
	commissionPolicies.GET("/:id", commissionPolicyHandler.GetPolicy)
	commissionPolicies.PUT("/:id", commissionPolicyHandler.UpdatePolicy)
	commissionPolicies.DELETE("/:id", commissionPolicyHandler.DeletePolicy)
	commissionPolicies.POST("/:id/default", commissionPolicyHandler.SetDefaultPolicy)

	promoters.POST("/:id/policy", commissionPolicyHandler.AssociatePromoterPolicy)
	promoters.GET("/:id/policy", commissionPolicyHandler.GetPromoterPolicy)
	distribution.GET("/rebind-logs", spreadRebindHandler.GetRebindLogs)
	distribution.POST("/rebind-logs/export", spreadRebindHandler.ExportRebindLogs)

	return operatorHandler, operatorPermissionService
}

func registerOperatorSettingsRoutes(operator *echo.Group, db *database.PostgresPool, log *logger.Logger) {
	pointsService := service.NewPointsService(db, log)
	pointsHandler := handler.NewPointsHandler(pointsService)
	points := operator.Group("/points")
	points.GET("/settings", pointsHandler.GetSettings)
	points.PUT("/settings", pointsHandler.UpdateSettings)
	points.GET("/transactions", pointsHandler.ListTransactions)
	points.POST("/adjust", pointsHandler.AdminAdjust)
	points.GET("/user/:id/assets", pointsHandler.GetUserAssets)

	tradeSettingsService := service.NewTradeSettingsService(db, log)
	tradeSettingsHandler := handler.NewTradeSettingsHandler(tradeSettingsService)
	trade := operator.Group("/trade")
	trade.GET("/settings", tradeSettingsHandler.Get)
	trade.PUT("/settings", tradeSettingsHandler.Update)

	smsConfigService := service.NewSMSConfigService(db, log)
	smsConfigHandler := handler.NewSMSConfigHandler(smsConfigService)
	sms := operator.Group("/sms")
	sms.GET("/configs", smsConfigHandler.List)
	sms.POST("/configs", smsConfigHandler.Create)
	sms.PUT("/configs/:id", smsConfigHandler.Update)
	sms.DELETE("/configs/:id", smsConfigHandler.Delete)

	signInService := service.NewSignInService(db, log)
	signInHandler := handler.NewSignInHandler(signInService)
	signIn := operator.Group("/sign-in")
	signIn.GET("/config", signInHandler.GetConfig)
	signIn.PUT("/config", signInHandler.UpdateConfig)
	signIn.GET("/records", signInHandler.ListRecords)

	pointsMallService := service.NewPointsMallService(db, log)
	pointsMallHandler := handler.NewPointsMallHandler(pointsMallService)
	mall := operator.Group("/points-mall")
	mall.GET("/goods", pointsMallHandler.ListGoods)
	mall.POST("/goods", pointsMallHandler.CreateGoods)
	mall.PUT("/goods/:id", pointsMallHandler.UpdateGoods)
	mall.DELETE("/goods/:id", pointsMallHandler.DeleteGoods)
	mall.GET("/exchange-records", pointsMallHandler.ListExchangeRecords)

	taskCenterService := service.NewTaskCenterService(db, log)
	taskCenterHandler := handler.NewTaskCenterHandler(taskCenterService)
	task := operator.Group("/task-center")
	task.GET("/configs", taskCenterHandler.ListConfigs)
	task.POST("/configs", taskCenterHandler.CreateConfig)
	task.PUT("/configs/:id", taskCenterHandler.UpdateConfig)
	task.DELETE("/configs/:id", taskCenterHandler.DeleteConfig)
	task.GET("/records", taskCenterHandler.ListRecords)

	storeService := service.NewStoreService(db, log)
	storeHandler := handler.NewStoreHandler(storeService)
	store := operator.Group("/store")
	store.GET("/list", storeHandler.ListStores)
	store.POST("", storeHandler.CreateStore)
	store.PUT("/:id", storeHandler.UpdateStore)
	store.DELETE("/:id", storeHandler.DeleteStore)
	store.GET("/clerks", storeHandler.ListClerks)
	store.POST("/clerks", storeHandler.CreateClerk)
	store.DELETE("/clerks/:id", storeHandler.DeleteClerk)
	store.GET("/verifications", storeHandler.ListVerifications)
}

func registerOperatorValueAddRoutes(e *echo.Echo, operator *echo.Group, db *database.PostgresPool, log *logger.Logger, cfg *config.Config) {
	bargainSvc := service.NewBargainService(db, log)
	bargainH := handler.NewBargainHandler(bargainSvc)
	bargain := operator.Group("/bargain")
	bargain.GET("/list", bargainH.List)
	bargain.POST("", bargainH.Create)
	bargain.PUT("/:id", bargainH.Update)
	bargain.DELETE("/:id", bargainH.Delete)

	presaleSvc := service.NewPresaleService(db, log)
	presaleH := handler.NewPresaleHandler(presaleSvc)
	presale := operator.Group("/presale")
	presale.GET("/list", presaleH.List)
	presale.POST("", presaleH.Create)
	presale.PUT("/:id", presaleH.Update)
	presale.DELETE("/:id", presaleH.Delete)

	lotterySvc := service.NewLotteryService(db, log)
	lotteryH := handler.NewLotteryHandler(lotterySvc)
	lottery := operator.Group("/lottery")
	lottery.GET("/list", lotteryH.List)
	lottery.POST("", lotteryH.Create)
	lottery.PUT("/:id", lotteryH.Update)
	lottery.DELETE("/:id", lotteryH.Delete)

	waybillSvc := service.NewWaybillService(db, log)
	waybillH := handler.NewWaybillHandler(waybillSvc)
	waybill := operator.Group("/waybill")
	waybill.GET("/list", waybillH.List)
	waybill.POST("", waybillH.Save)
	waybill.DELETE("/:id", waybillH.Delete)

	formSvc := service.NewFormService(db, log)
	formH := handler.NewFormHandler(formSvc)
	formGroup := operator.Group("/form")
	formGroup.GET("/templates", formH.ListTemplates)
	formGroup.POST("/templates", formH.CreateTemplate)
	formGroup.PUT("/templates/:id", formH.UpdateTemplate)
	formGroup.DELETE("/templates/:id", formH.DeleteTemplate)
	formGroup.GET("/templates/:id/submissions", formH.ListSubmissions)

	opLogService := service.NewOperationLogService(db, log)
	opLogHandler := handler.NewOperationLogHandler(opLogService)
	operator.GET("/operation-logs", opLogHandler.List)
	operator.GET("/operation-logs/modules", opLogHandler.GetModules)

	exportService := service.NewExportService(db, log)
	exportHandler := handler.NewExportHandler(exportService)
	operator.POST("/export/orders", exportHandler.ExportOrders)
	operator.POST("/export/users", exportHandler.ExportUsers)
	operator.POST("/export/products", exportHandler.ExportProducts)
	operator.POST("/export/commissions", exportHandler.ExportCommissions)

	promotionService := service.NewPromotionService(db, log)
	promotionHandler := handler.NewPromotionHandler(promotionService)
	promoGroup := operator.Group("/promotions")
	promoGroup.GET("/list", promotionHandler.List)
	promoGroup.GET("/:id", promotionHandler.GetByID)
	promoGroup.POST("", promotionHandler.Create)
	promoGroup.PUT("/:id", promotionHandler.Update)
	promoGroup.PUT("/:id/status", promotionHandler.UpdateStatus)
	promoGroup.DELETE("/:id", promotionHandler.Delete)

	attachmentService := service.NewAttachmentService(db, log)
	attachmentHandler := handler.NewAttachmentHandler(attachmentService)
	operator.GET("/attachment-categories", attachmentHandler.ListCategories)
	operator.POST("/attachment-categories", attachmentHandler.CreateCategory)
	operator.DELETE("/attachment-categories/:id", attachmentHandler.DeleteCategory)
	operator.GET("/attachments", attachmentHandler.ListAttachments)
	operator.POST("/attachments", attachmentHandler.CreateAttachment)
	operator.DELETE("/attachments/:id", attachmentHandler.DeleteAttachment)
	operator.PUT("/attachments/:id/move", attachmentHandler.MoveAttachment)

	newcomerService := service.NewNewcomerService(db, log)
	newcomerHandler := handler.NewNewcomerHandler(newcomerService)
	operator.GET("/newcomer-benefits", newcomerHandler.List)
	operator.POST("/newcomer-benefits", newcomerHandler.Create)
	operator.PUT("/newcomer-benefits/:id", newcomerHandler.Update)
	operator.PUT("/newcomer-benefits/:id/status", newcomerHandler.UpdateStatus)
	operator.DELETE("/newcomer-benefits/:id", newcomerHandler.Delete)

	SetupCRMEBRoutes(e, db, log, cfg)
}

func registerOperatorManagementRoutes(operator *echo.Group, db *database.PostgresPool, log *logger.Logger, operatorHandler *handler.OperatorHandler, operatorPermissionService *service.OperatorPermissionService) {
	financeWithdrawService := service.NewFinanceWithdrawService(db, log)
	financeWithdrawHandler := handler.NewFinanceWithdrawHandler(financeWithdrawService)
	finance := operator.Group("/finance")
	withdraws := finance.Group("/withdraws")
	withdraws.GET("", financeWithdrawHandler.GetWithdrawList)
	withdraws.GET("/statistics", financeWithdrawHandler.GetWithdrawStatistics)
	withdraws.GET("/export", financeWithdrawHandler.ExportWithdraws)
	withdraws.POST("/batch-approve", financeWithdrawHandler.BatchApproveWithdraws)
	withdraws.GET("/:id", financeWithdrawHandler.GetWithdrawByID)
	withdraws.POST("/:id/approve", financeWithdrawHandler.ApproveWithdraw)
	withdraws.POST("/:id/reject", financeWithdrawHandler.RejectWithdraw)
	withdraws.POST("/:id/pay", financeWithdrawHandler.PayWithdraw)

	operators := operator.Group("/operators")
	operators.GET("", operatorHandler.ListOperators, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:operator", "*"))
	operators.POST("", operatorHandler.CreateOperator, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:operator", "*"))
	operators.GET("/:id", operatorHandler.GetOperator, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:operator", "*"))
	operators.PUT("/:id", operatorHandler.UpdateOperator, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:operator", "*"))
	operators.DELETE("/:id", operatorHandler.DeleteOperator, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:operator", "*"))
	operators.POST("/:id/permissions", operatorHandler.AssignPermissions, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:role", "*"))
	operators.GET("/:id/permissions", operatorHandler.GetOperatorPermissions, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:role", "*"))
	operators.POST("/:id/disable", operatorHandler.DisableOperator, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:operator", "*"))
	operators.POST("/:id/enable", operatorHandler.EnableOperator, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:operator", "*"))
	operators.POST("/:id/reset-password", operatorHandler.ResetPassword, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:operator", "*"))

	roles := operator.Group("/roles")
	roles.GET("", operatorHandler.ListRoles, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:role", "*"))
	roles.POST("", operatorHandler.CreateRole, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:role", "*"))
	roles.GET("/:id", operatorHandler.GetRole, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:role", "*"))
	roles.PUT("/:id", operatorHandler.UpdateRole, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:role", "*"))
	roles.DELETE("/:id", operatorHandler.DeleteRole, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:role", "*"))

	operator.GET("/permissions", operatorHandler.GetAllPermissions, middleware.PermissionMiddlewareMultiple(operatorPermissionService, "settings:role", "*"))

	invoiceHandler := handler.NewInvoiceHandler(service.NewInvoiceService(db, log))
	invoices := operator.Group("/invoices")
	invoices.GET("", invoiceHandler.List)
	invoices.GET("/:id", invoiceHandler.GetByID)
	invoices.POST("/:id/issue", invoiceHandler.Issue)
	invoices.POST("/:id/cancel", invoiceHandler.Cancel)

	anchorHandler := handler.NewAnchorHandler(service.NewAnchorService(db, log))
	anchors := operator.Group("/anchors")
	anchors.GET("", anchorHandler.List)
	anchors.GET("/all", anchorHandler.ListAll)
	anchors.POST("", anchorHandler.Create)
	anchors.GET("/:id", anchorHandler.GetByID)
	anchors.PUT("/:id", anchorHandler.Update)
	anchors.DELETE("/:id", anchorHandler.Delete)
	anchors.GET("/:id/live-rooms", anchorHandler.GetLiveRooms)

	messageHandler := handler.NewMessageHandler(service.NewMessageService(db, log))
	siteMessages := operator.Group("/site-messages")
	siteMessages.GET("", messageHandler.ListSiteMessages)
	siteMessages.POST("", messageHandler.CreateSiteMessage)
	siteMessages.POST("/:id/send", messageHandler.SendSiteMessage)
	siteMessages.DELETE("/:id", messageHandler.DeleteSiteMessage)

	subscribeTemplates := operator.Group("/subscribe-templates")
	subscribeTemplates.GET("", messageHandler.GetSubscribeTemplates)
	subscribeTemplates.PUT("", messageHandler.UpdateSubscribeTemplates)

	subscribeLogs := operator.Group("/subscribe-messages")
	subscribeLogs.GET("/logs", messageHandler.ListSubscribeLogs)

	smsConfig := operator.Group("/sms")
	smsConfig.GET("/config", messageHandler.GetSMSConfig)
	smsConfig.PUT("/config", messageHandler.UpdateSMSConfig)
	smsConfig.GET("/templates", messageHandler.ListSMSTemplates)
	smsConfig.POST("/templates", messageHandler.CreateSMSTemplate)
	smsConfig.PUT("/templates/:id", messageHandler.UpdateSMSTemplate)
	smsConfig.DELETE("/templates/:id", messageHandler.DeleteSMSTemplate)
	smsConfig.GET("/logs", messageHandler.ListSMSLogs)

	statisticHandler := handler.NewStatisticHandler(service.NewStatisticService(db, log))
	stats := operator.Group("/statistics")
	stats.GET("/product", statisticHandler.GetProductStatistics)
	stats.GET("/user", statisticHandler.GetUserStatistics)
	stats.GET("/live", statisticHandler.GetLiveStatistics)

	statistic := operator.Group("/statistic")
	statistic.GET("/product/basic", statisticHandler.GetProductBasicStats)
	statistic.GET("/product/trend", statisticHandler.GetProductTrendData)
	statistic.GET("/product/ranking", statisticHandler.GetProductRankingList)
	statistic.GET("/product/export", statisticHandler.GetProductExport)
	statistic.GET("/trade/top", statisticHandler.GetTradeTopData)
	statistic.GET("/trade/bottom", statisticHandler.GetTradeBottomData)
	statistic.GET("/order/basic", statisticHandler.GetOrderBasicStats)
	statistic.GET("/order/trend", statisticHandler.GetOrderTrendData)
	statistic.GET("/order/channel", statisticHandler.GetOrderChannelData)
	statistic.GET("/order/type", statisticHandler.GetOrderTypeData)
	statistic.GET("/sales", statisticHandler.GetSalesStatistics)
	statistic.GET("/users", statisticHandler.GetUserStatistics)
	statistic.GET("/products/rank", statisticHandler.GetProductSalesRank)
}

func registerPaymentAndComplaintRoutes(operator *echo.Group, rooms *echo.Group, db *database.PostgresPool, log *logger.Logger, cfg *config.Config, wsHub *websocket.Hub, paymentService *service.PaymentService, paymentHandler *handler.PaymentHandler, shopConfigService *service.ShopConfigService) {
	redPacketService := service.NewRedPacketService(db, log)
	redPacketHandler := handler.NewRedPacketHandler(redPacketService, wsHub)
	redPackets := operator.Group("/red-packets")
	redPackets.GET("", redPacketHandler.List)
	redPackets.GET("/statistics", redPacketHandler.GetStatistics)
	redPackets.POST("", redPacketHandler.Create)
	redPackets.GET("/:id", redPacketHandler.GetByID)
	redPackets.DELETE("/:id", redPacketHandler.Delete)
	redPackets.GET("/:id/claims", redPacketHandler.GetClaimHistory)
	redPackets.GET("/:id/records", redPacketHandler.GetClaimHistory)
	rooms.POST("/:id/red-packets/:packetId/send", redPacketHandler.Send)
	rooms.POST("/:id/red-packets/:packetId/schedule", redPacketHandler.ScheduleSend)

	financeHandler := handler.NewFinanceHandler(service.NewFinanceService(db, log))
	finance := operator.Group("/finance")
	finance.GET("/capital-flows", financeHandler.GetCapitalFlowList)
	finance.GET("/capital-flows/statistics", financeHandler.GetCapitalFlowStatistics)
	finance.GET("/commissions", financeHandler.GetCommissionList)
	finance.GET("/commissions/statistics", financeHandler.GetCommissionStatistics)
	finance.POST("/commissions/:id/settle", financeHandler.SettleCommission)
	finance.POST("/commissions/batch-settle", financeHandler.BatchSettleCommissions)

	complaintHandler := handler.NewComplaintHandler(service.NewComplaintService(db, log), log)
	complaints := operator.Group("/complaints")
	complaints.GET("", complaintHandler.List)
	complaints.GET("/statistics", complaintHandler.GetStatistics)
	complaints.GET("/unread-count", complaintHandler.GetUnreadCount)
	complaints.GET("/notifications", complaintHandler.GetNotifications)
	complaints.POST("/notifications/read-all", complaintHandler.MarkAllNotificationsAsRead)
	complaints.POST("/notifications/:id/read", complaintHandler.MarkNotificationAsRead)
	complaints.POST("/export", complaintHandler.Export)
	complaints.POST("/batch/response", complaintHandler.BatchResponse)
	complaints.POST("/batch/complete", complaintHandler.BatchComplete)
	complaints.GET("/image", complaintHandler.DownloadImage)
	complaints.GET("/:id", complaintHandler.GetByID)
	complaints.GET("/:id/history", complaintHandler.GetHistory)
	complaints.POST("/:id/response", complaintHandler.Response)
	complaints.POST("/:id/complete", complaintHandler.Complete)
	complaints.POST("/:id/assign", complaintHandler.Assign)
	complaints.POST("/:id/refund", complaintHandler.InitiateRefund)
	complaints.POST("/:id/read", complaintHandler.MarkAsRead)

	paymentConfigHandler := handler.NewPaymentConfigHandler(service.NewPaymentConfigService(db, log, cfg))
	paymentConfig := operator.Group("/payment")
	paymentConfig.GET("/config", paymentConfigHandler.GetConfig)
	paymentConfig.PUT("/config", paymentConfigHandler.UpdatePaymentConfig)
	paymentConfig.PUT("/config/wechat", paymentConfigHandler.UpdateWechatConfig)
	paymentConfig.PUT("/config/alipay", paymentConfigHandler.UpdateAlipayConfig)
	paymentConfig.PUT("/config/huifu", paymentConfigHandler.UpdateHuifuConfig)
	paymentConfig.POST("/wechat/test", paymentConfigHandler.TestWechatConnection)
	paymentConfig.POST("/alipay/test", paymentConfigHandler.TestAlipayConnection)
	paymentConfig.POST("/huifu/test", paymentConfigHandler.TestHuifuConnection)

	var merchantAccountRepo *repository.MerchantAccountRepository
	var huifuMerchantRepo *repository.HuifuMerchantAccountRepository
	var err error
	if cfg.EncryptionKey == "" {
		log.Error("Encryption key not configured, skipping multi-merchant payment repository initialization")
	} else {
		merchantAccountRepo, err = repository.NewMerchantAccountRepository(db, cfg.EncryptionKey)
		if err != nil {
			log.Error("Failed to create merchant account repository", "error", err)
		}
		huifuMerchantRepo, err = repository.NewHuifuMerchantAccountRepository(db, cfg.EncryptionKey)
		if err != nil {
			log.Error("Failed to create huifu merchant account repository", "error", err)
		}
	}

	if merchantAccountRepo != nil {
		merchantAuditService := service.NewMerchantAuditService(db, log)
		merchantAccountService := service.NewMerchantAccountService(merchantAccountRepo, merchantAuditService, log)
		routerConfigRepo := repository.NewPaymentRouterConfigRepository(db)
		merchantStatsRepo := repository.NewMerchantPaymentStatsRepository(db)

		var huifuMerchantAccountService *service.HuifuMerchantAccountService
		if huifuMerchantRepo != nil {
			huifuMerchantAccountService = service.NewHuifuMerchantAccountService(huifuMerchantRepo, merchantAuditService, log)
		}

		randomAmountService := service.NewRandomAmountService(routerConfigRepo, log)
		userBehaviorRepo := repository.NewUserPaymentBehaviorRepository(db)
		riskControlService := service.NewRiskControlService(userBehaviorRepo, routerConfigRepo, merchantStatsRepo, log)
		paymentRouterService := service.NewPaymentRouterService(merchantAccountService, huifuMerchantAccountService, routerConfigRepo, merchantStatsRepo, log)
		merchantMonitorService := service.NewMerchantMonitorService(merchantStatsRepo, merchantAccountService, routerConfigRepo, merchantAuditService, log)
		merchantHandler := handler.NewMerchantHandler(merchantAccountService, paymentRouterService, merchantMonitorService)

		paymentService.SetMultiMerchantServices(
			merchantAccountService,
			paymentRouterService,
			randomAmountService,
			riskControlService,
			merchantMonitorService,
		)

		paymentCallbackService := service.NewPaymentCallbackService(db, merchantAccountService, merchantMonitorService, log)
		paymentHandler.SetCallbackService(paymentCallbackService)

		paymentConfig.GET("/merchants", merchantHandler.List)
		paymentConfig.POST("/merchants", merchantHandler.Create)
		paymentConfig.GET("/merchants/:id", merchantHandler.GetByID)
		paymentConfig.PUT("/merchants/:id", merchantHandler.Update)
		paymentConfig.DELETE("/merchants/:id", merchantHandler.Delete)
		paymentConfig.PUT("/merchants/:id/enable", merchantHandler.SetEnabled)
		paymentConfig.POST("/merchants/:id/test", merchantHandler.TestConnection)
		paymentConfig.GET("/merchants/:id/stats", merchantHandler.GetMerchantStats)
		paymentConfig.GET("/router/config", merchantHandler.GetRouterConfig)
		paymentConfig.PUT("/router/config", merchantHandler.UpdateRouterConfig)
		paymentConfig.GET("/stats/summary", merchantHandler.GetStatsSummary)

		if huifuMerchantAccountService != nil {
			huifuMerchantHandler := handler.NewHuifuMerchantHandler(huifuMerchantAccountService)
			huifuGroup := paymentConfig.Group("/huifu_merchants")
			huifuGroup.GET("", huifuMerchantHandler.List)
			huifuGroup.POST("", huifuMerchantHandler.Create)
			huifuGroup.GET("/:id", huifuMerchantHandler.GetByID)
			huifuGroup.PUT("/:id", huifuMerchantHandler.Update)
			huifuGroup.DELETE("/:id", huifuMerchantHandler.Delete)
			huifuGroup.PUT("/:id/enable", huifuMerchantHandler.SetEnabled)
			huifuGroup.POST("/:id/test", huifuMerchantHandler.TestConnection)
		}
	}

	shopConfigHandler := handler.NewShopConfigHandler(shopConfigService)
	miniProgramReleaseProvider := buildMiniProgramReleaseProvider(db, log)
	miniProgramReleaseHandler := handler.NewMiniProgramReleaseHandler(service.NewMiniProgramReleaseServiceWithProvider(db, log, miniProgramReleaseProvider))
	agreementConfig := operator.Group("/agreement")
	agreementConfig.GET("/config", shopConfigHandler.GetAgreementConfig)
	agreementConfig.PUT("/config", shopConfigHandler.UpdateAgreementConfig)
	shopConfig := operator.Group("/shop")
	shopConfig.GET("/config", shopConfigHandler.GetConfig)
	shopConfig.PUT("/config", shopConfigHandler.UpdateConfig)
	shopConfig.POST("/miniprogram/test", shopConfigHandler.TestMiniProgramConfig)

	miniProgram := operator.Group("/miniprogram")
	miniProgram.GET("/app", shopConfigHandler.GetMiniProgramApp)
	miniProgram.PUT("/app", shopConfigHandler.UpdateMiniProgramApp)
	miniProgram.GET("/audit-items", shopConfigHandler.GetMiniProgramAuditItems)
	miniProgram.PUT("/audit-items", shopConfigHandler.UpdateMiniProgramAuditItems)
	miniProgram.GET("/build-config", shopConfigHandler.GetMiniProgramBuildConfig)
	miniProgram.POST("/test", shopConfigHandler.TestMiniProgramConfig)
	miniProgram.GET("/version-history", miniProgramReleaseHandler.ListVersionHistory)
	miniProgram.GET("/publish-records", miniProgramReleaseHandler.ListPublishRecords)
	miniProgram.POST("/upload-experience", miniProgramReleaseHandler.UploadExperience)
	miniProgram.POST("/submit-audit", miniProgramReleaseHandler.SubmitAudit)
	miniProgram.POST("/release", miniProgramReleaseHandler.Release)
	miniProgram.GET("/audit-status", miniProgramReleaseHandler.GetAuditStatus)
}

func buildMiniProgramReleaseProvider(db *database.PostgresPool, log *logger.Logger) service.MiniProgramReleaseProvider {
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("MINIPROGRAM_RELEASE_PROVIDER")))
	if provider == "wechat" {
		return service.NewWechatMiniProgramReleaseProvider(db, log)
	}
	return service.NewStubMiniProgramReleaseProvider()
}

func registerOperatorContentRoutes(operator *echo.Group, db *database.PostgresPool, log *logger.Logger, diyConfigHandler *handler.DIYConfigHandler) {
	feedbackHandler := handler.NewFeedbackHandler(service.NewFeedbackService(db, log))
	contentHandler := handler.NewContentHandler(service.NewContentService(db, log))

	feedbacks := operator.Group("/feedbacks")
	feedbacks.GET("", feedbackHandler.ListFeedbacks)
	feedbacks.GET("/:id", feedbackHandler.GetFeedback)
	feedbacks.POST("/:id/reply", feedbackHandler.ReplyFeedback)
	feedbacks.PUT("/:id/status", feedbackHandler.UpdateFeedbackStatus)
	feedbacks.POST("/:id/close", feedbackHandler.CloseFeedback)
	feedbacks.DELETE("/:id", feedbackHandler.DeleteFeedback)

	articles := operator.Group("/articles")
	articles.GET("", contentHandler.ListArticles)
	articles.GET("/statistics", contentHandler.GetArticleStatistics)
	articles.POST("", contentHandler.CreateArticle)
	articles.GET("/:id", contentHandler.GetArticle)
	articles.PUT("/:id", contentHandler.UpdateArticle)
	articles.DELETE("/:id", contentHandler.DeleteArticle)
	articles.PUT("/:id/status", contentHandler.UpdateArticleStatus)

	articleCategories := operator.Group("/article-categories")
	articleCategories.GET("", contentHandler.ListCategories)
	articleCategories.GET("/all", contentHandler.ListAllCategories)
	articleCategories.POST("", contentHandler.CreateCategory)
	articleCategories.GET("/:id", contentHandler.GetCategory)
	articleCategories.PUT("/:id", contentHandler.UpdateCategory)
	articleCategories.DELETE("/:id", contentHandler.DeleteCategory)

	diyConfig := operator.Group("/diy")
	diyConfig.GET("/theme", diyConfigHandler.GetThemeConfig)
	diyConfig.POST("/theme", diyConfigHandler.SaveThemeConfig)
	diyConfig.GET("/floating-menu", diyConfigHandler.GetFloatingMenuConfig)
	diyConfig.POST("/floating-menu", diyConfigHandler.SaveFloatingMenuConfig)
	diyConfig.GET("/user-center", diyConfigHandler.GetUserCenterConfig)
	diyConfig.POST("/user-center", diyConfigHandler.SaveUserCenterConfig)
	diyConfig.GET("/category", diyConfigHandler.GetCategoryConfig)
	diyConfig.POST("/category", diyConfigHandler.SaveCategoryConfig)
	diyConfig.GET("/product-detail", diyConfigHandler.GetProductDetailConfig)
	diyConfig.POST("/product-detail", diyConfigHandler.SaveProductDetailConfig)
	diyConfig.GET("/pages", diyConfigHandler.ListDiyPages)
	diyConfig.POST("/pages", diyConfigHandler.CreateDiyPage)
	diyConfig.GET("/pages/:id", diyConfigHandler.GetDiyPage)
	diyConfig.PUT("/pages/:id", diyConfigHandler.UpdateDiyPage)
	diyConfig.DELETE("/pages/:id", diyConfigHandler.DeleteDiyPage)
	diyConfig.POST("/pages/:id/publish", diyConfigHandler.PublishDiyPage)
	diyConfig.POST("/pages/:id/set-home", diyConfigHandler.SetHomePage)
	diyConfig.POST("/pages/:id/copy", diyConfigHandler.CopyDiyPage)
	diyConfig.GET("/home", diyConfigHandler.GetHomePage)

	diyTemplateHandler := handler.NewDiyTemplateHandler(service.NewDiyTemplateService(db, log))
	diyConfig.GET("/templates", diyTemplateHandler.ListTemplates)
	diyConfig.GET("/templates/:id", diyTemplateHandler.GetTemplate)
	diyConfig.POST("/templates", diyTemplateHandler.CreateTemplate)
	diyConfig.DELETE("/templates/:id", diyTemplateHandler.DeleteTemplate)
	diyConfig.POST("/pages/:id/apply-template", diyTemplateHandler.ApplyTemplate)
	diyConfig.POST("/pages/:id/save-as-template", diyTemplateHandler.SavePageAsTemplate)
}

func registerUserAppRoutes(
	e *echo.Echo,
	api *echo.Group,
	db *database.PostgresPool,
	log *logger.Logger,
	jwtConfigService *service.JWTConfigService,
	userJWTSecret string,
	shopConfigService *service.ShopConfigService,
	productHandler *handler.ProductHandler,
	categoryHandler *handler.CategoryHandler,
	brandHandler *handler.BrandHandler,
	freightHandler *handler.FreightHandler,
	orderHandler *handler.OrderHandler,
	paymentHandler *handler.PaymentHandler,
	refundHandler *handler.RefundHandler,
	afterSaleHandler *handler.AfterSaleHandler,
	roomProductHandler *handler.RoomProductHandler,
	commentHandler *handler.CommentHandler,
	liveRoomHandler *handler.LiveRoomHandler,
	liveRTCHandler *handler.LiveRTCHandler,
	watchRewardHandler *handler.WatchRewardHandler,
	playbackHandler *handler.PlaybackHandler,
	wsHub *websocket.Hub,
) {
	user := api.Group("/user")
	user.Use(middleware.DynamicUserAuthMiddleware(jwtConfigService, userJWTSecret))

	userAddressHandler := handler.NewUserAddressHandler(service.NewUserAddressService(db, log))
	userCartHandler := handler.NewUserCartHandler(service.NewUserCartService(db, log))
	userCollectionHandler := handler.NewUserCollectionHandler(service.NewUserCollectionService(db, log))
	userCouponHandler := handler.NewUserCouponHandler(service.NewUserCouponService(db, log))
	userPromoterHandler := handler.NewUserPromoterHandler(service.NewUserPromoterService(db, log))
	userProfileHandler := handler.NewUserProfileHandler(service.NewUserProfileService(db, log))
	userAuthHandler := handler.NewUserAuthHandler(service.NewUserAuthService(db, log, shopConfigService, userJWTSecret))
	userFeedbackHandler := handler.NewFeedbackHandler(service.NewFeedbackService(db, log))
	redPacketHandler := handler.NewRedPacketHandler(service.NewRedPacketService(db, log), wsHub)

	user.GET("/profile", userProfileHandler.GetProfile)
	user.PUT("/profile", userProfileHandler.UpdateProfile)

	user.GET("/addresses", userAddressHandler.List)
	user.GET("/addresses/default", userAddressHandler.GetDefault)
	user.POST("/addresses", userAddressHandler.Add)
	user.PUT("/addresses/:id", userAddressHandler.Update)
	user.DELETE("/addresses/:id", userAddressHandler.Delete)

	shop := user.Group("/shop")
	shop.GET("/products", productHandler.UserListProducts)
	shop.GET("/products/:id", productHandler.UserGetProduct)
	shop.GET("/categories", categoryHandler.UserListCategories)
	shop.GET("/brands", brandHandler.UserListBrands)
	shop.GET("/cart", userCartHandler.List)
	shop.GET("/cart/count", userCartHandler.Count)
	shop.POST("/cart", userCartHandler.Add)
	shop.PUT("/cart/:id", userCartHandler.Update)
	shop.DELETE("/cart/:id", userCartHandler.Delete)
	shop.POST("/cart/select-all", userCartHandler.SelectAll)

	userOrders := user.Group("/orders")
	userOrders.GET("", orderHandler.UserList)
	userOrders.GET("/counts", orderHandler.UserGetCounts)
	userOrders.POST("", orderHandler.UserCreate)
	userOrders.POST("/calculate-freight", freightHandler.UserCalculateFreight)
	userOrders.GET("/:id", orderHandler.UserGetByID)
	userOrders.POST("/:id/pay", paymentHandler.CreatePayment)
	userOrders.GET("/:id/payment", paymentHandler.GetPayment)
	userOrders.POST("/:id/confirm", orderHandler.UserConfirm)
	userOrders.POST("/:id/cancel", orderHandler.UserCancel)
	userOrders.DELETE("/:id", orderHandler.UserDelete)
	userOrders.POST("/:id/refund", refundHandler.UserCreate)
	userOrders.GET("/:id/refunds", refundHandler.UserGetRefunds)

	userRefunds := user.Group("/refunds")
	userRefunds.POST("/:id/return", refundHandler.UserSubmitReturn)
	userRefunds.POST("/:id/cancel", refundHandler.UserCancel)

	userAfterSales := user.Group("/after-sales")
	userAfterSales.GET("", afterSaleHandler.UserList)
	userAfterSales.POST("", afterSaleHandler.UserCreate)
	userAfterSales.GET("/:id", afterSaleHandler.UserGetByID)
	userAfterSales.POST("/:id/return", afterSaleHandler.UserSubmitReturn)
	userAfterSales.POST("/:id/cancel", afterSaleHandler.UserCancel)

	registerPaymentCallbackRoutes(e, paymentHandler)

	userLive := user.Group("/live")
	userLive.GET("/rooms", liveRoomHandler.UserListRooms)
	userLive.GET("/rooms/:id", liveRoomHandler.UserGetRoom)
	userLive.GET("/rooms/:id/user-status", commentHandler.UserGetOwnStatus)
	userLive.POST("/rooms/:id/enter", liveRoomHandler.UserEnterRoom)
	userLive.POST("/rooms/:id/leave", liveRoomHandler.UserLeaveRoom)
	userLive.POST("/rooms/:id/danmaku", liveRoomHandler.UserSendDanmaku)
	userLive.POST("/rooms/:id/like", liveRoomHandler.UserLikeRoom)
	userLive.GET("/rooms/:id/products", roomProductHandler.UserListProducts)
	userLive.GET("/rooms/:id/comments", commentHandler.UserListComments)
	userLive.POST("/rooms/:id/comments", commentHandler.UserSendComment)
	userLive.POST("/rooms/:id/rtc/apply", liveRTCHandler.ApplyRTC)
	userLive.POST("/rooms/:id/rtc/join-by-code", liveRTCHandler.JoinByCode)
	userLive.POST("/rooms/:id/rtc/cancel", liveRTCHandler.CancelApply)
	userLive.GET("/rooms/:id/rtc/token", liveRTCHandler.GetRTCToken)
	userLive.POST("/rooms/:id/rtc/leave", liveRTCHandler.LeaveRTC)
	userLive.POST("/rooms/:id/rtc/media", liveRTCHandler.UpdateMedia)
	userLive.GET("/rooms/:id/rtc/status", liveRTCHandler.UserGetRTCStatus)
	userLive.GET("/playbacks", playbackHandler.UserList)
	userLive.GET("/playbacks/:id", playbackHandler.UserGetByID)
	userLive.GET("/rooms/:id/rewards", watchRewardHandler.UserGetActiveRewards)
	userLive.POST("/rooms/:id/rewards/:rewardId/join", watchRewardHandler.UserJoinReward)
	userLive.POST("/rooms/:id/rewards/:rewardId/duration", watchRewardHandler.UserUpdateWatchDuration)
	userLive.POST("/rooms/:id/rewards/:rewardId/claim", watchRewardHandler.UserClaimReward)
	userLive.GET("/rooms/:id/rewards/:rewardId/status", watchRewardHandler.UserGetRewardStatus)
	userLive.GET("/rooms/:id/red-packets", redPacketHandler.UserGetActiveRedPackets)
	userLive.POST("/rooms/:id/red-packets/:packetId/claim", redPacketHandler.UserClaimRedPacket)

	user.GET("/red-packets/balance", redPacketHandler.UserGetBalance)
	user.GET("/red-packets/records", redPacketHandler.UserGetRecords)
	user.GET("/red-packets/:id", redPacketHandler.UserGetRedPacketInfo)

	promoter := user.Group("/promoter")
	promoter.GET("/info", userPromoterHandler.GetInfo)
	promoter.GET("/user-info", userPromoterHandler.GetUserBasicInfo)
	promoter.POST("/apply", userPromoterHandler.Apply)
	promoter.POST("/invite-code", userPromoterHandler.GenerateInviteCode)
	promoter.GET("/commission", userPromoterHandler.GetCommissionList)
	promoter.GET("/team", userPromoterHandler.GetTeamList)
	promoter.POST("/withdraw", userPromoterHandler.ApplyWithdraw)
	promoter.GET("/withdraws", userPromoterHandler.GetWithdrawRecords)

	userCoupons := user.Group("/coupons")
	userCoupons.GET("", userCouponHandler.List)
	userCoupons.GET("/stats", userCouponHandler.GetStats)
	userCoupons.GET("/center", userCouponHandler.GetCenter)
	userCoupons.GET("/available", userCouponHandler.GetAvailable)
	userCoupons.POST("/:id/receive", userCouponHandler.Receive)

	collections := user.Group("/collections")
	collections.GET("", userCollectionHandler.List)
	collections.POST("", userCollectionHandler.Add)
	collections.DELETE("/:id", userCollectionHandler.Remove)

	userFeedbacks := user.Group("/feedbacks")
	userFeedbacks.POST("", userFeedbackHandler.UserCreateFeedback)
	userFeedbacks.GET("", userFeedbackHandler.UserListFeedbacks)
	userFeedbacks.GET("/:id", userFeedbackHandler.UserGetFeedback)

	registerUserAuthRoutes(api, user, userAuthHandler)
}

func registerOperatorEngagementRoutes(
	e *echo.Echo,
	operator *echo.Group,
	rooms *echo.Group,
	db *database.PostgresPool,
	log *logger.Logger,
	cfg *config.Config,
	playbackHandler *handler.PlaybackHandler,
	commentHandler *handler.CommentHandler,
	liveScreenHandler *handler.LiveScreenHandler,
	memberHandler *handler.MemberHandler,
	userTagHandler *handler.UserTagHandler,
	userGroupHandler *handler.UserGroupHandler,
	couponHandler *handler.CouponHandler,
	watchRewardHandler *handler.WatchRewardHandler,
	wsHandler *handler.WebSocketHandler,
) {
	playbacks := operator.Group("/playbacks")
	playbacks.GET("", playbackHandler.List)
	playbacks.GET("/statistics", playbackHandler.GetStatistics)
	playbacks.POST("", playbackHandler.Create)
	playbacks.GET("/:id", playbackHandler.GetByID)
	playbacks.PUT("/:id", playbackHandler.Update)
	playbacks.DELETE("/:id", playbackHandler.Delete)
	playbacks.PUT("/:id/status", playbackHandler.UpdateStatus)
	playbacks.POST("/:id/visibility", playbackHandler.SetVisibility)

	robotHandler := handler.NewRobotHandler(service.NewRobotService(db, log))
	robots := operator.Group("/robots")
	robots.GET("", robotHandler.List)
	robots.POST("", robotHandler.Create)
	robots.POST("/import", robotHandler.Import)
	robots.GET("/:id", robotHandler.GetByID)
	robots.PUT("/:id", robotHandler.Update)
	robots.DELETE("/:id", robotHandler.Delete)
	robots.PUT("/:id/content", robotHandler.UpdateContent)

	screen := operator.Group("/screen")
	screen.GET("/:roomId", liveScreenHandler.GetScreenInfo)
	screen.GET("/:roomId/realtime", liveScreenHandler.GetRealTimeData)
	screen.GET("/:roomId/statistics", liveScreenHandler.GetStatistics)
	screen.GET("/:roomId/users", liveScreenHandler.ListUsers)
	screen.POST("/:roomId/message", liveScreenHandler.SendMessage)
	screen.POST("/:roomId/robot", liveScreenHandler.ControlRobot)
	screen.GET("/:roomId/product-sales", liveScreenHandler.GetProductSalesStats)
	screen.GET("/:roomId/region-distribution", liveScreenHandler.GetRegionDistribution)
	screen.GET("/:roomId/device-distribution", liveScreenHandler.GetDeviceDistribution)
	screen.GET("/:roomId/interaction-stats", liveScreenHandler.GetInteractionStats)
	screen.GET("/:roomId/products", liveScreenHandler.ListScreenProducts)
	screen.POST("/:roomId/products", liveScreenHandler.AddScreenProduct)
	screen.DELETE("/:roomId/products/:productId", liveScreenHandler.RemoveScreenProduct)
	screen.PUT("/:roomId/products/sort", liveScreenHandler.UpdateScreenProductSort)
	screen.PUT("/:roomId/products/:productId/price", liveScreenHandler.UpdateScreenProductPrice)
	screen.PUT("/:roomId/products/:productId/stock", liveScreenHandler.UpdateScreenProductStock)
	screen.GET("/:roomId/products/:productId", liveScreenHandler.GetScreenProductDetail)
	screen.POST("/:roomId/products/:productId/explain", liveScreenHandler.SetScreenProductExplaining)
	screen.GET("/:roomId/danmaku", liveScreenHandler.ListDanmaku)
	screen.DELETE("/:roomId/danmaku/:danmakuId", liveScreenHandler.DeleteDanmaku)
	screen.POST("/:roomId/announcement", liveScreenHandler.SendAnnouncement)
	screen.POST("/:roomId/users/:memberId/mute", liveScreenHandler.MuteUser)
	screen.POST("/:roomId/users/:memberId/unmute", liveScreenHandler.UnmuteUser)
	screen.POST("/:roomId/users/:memberId/global-mute", liveScreenHandler.GlobalMuteUser)
	screen.DELETE("/:roomId/users/:memberId/global-mute", liveScreenHandler.GlobalUnmuteUser)
	screen.GET("/:roomId/global-muted-users", liveScreenHandler.ListGlobalMutedUsers)
	screen.POST("/:roomId/users/:memberId/global-ban", liveScreenHandler.GlobalBanUser)
	screen.DELETE("/:roomId/users/:memberId/global-ban", liveScreenHandler.GlobalUnbanUser)
	screen.GET("/:roomId/global-banned-users", liveScreenHandler.ListGlobalBannedUsers)
	screen.GET("/:roomId/online-count", liveScreenHandler.GetOnlineCount)
	screen.GET("/:roomId/robots", liveScreenHandler.ListScreenRobots)
	screen.POST("/:roomId/robots", liveScreenHandler.AddScreenRobot)
	screen.PUT("/:roomId/robots/:robotId", liveScreenHandler.UpdateScreenRobot)
	screen.DELETE("/:roomId/robots/:robotId", liveScreenHandler.RemoveScreenRobot)
	screen.GET("/:roomId/stream-status", liveScreenHandler.GetStreamStatus)
	screen.GET("/:roomId/anchor-status", liveScreenHandler.GetAnchorStatus)

	ws := e.Group("/ws")
	ws.Use(middleware.TenantMiddlewareWithConfig(db, cfg.TenantID))
	ws.GET("/danmaku/:roomId", wsHandler.HandleDanmaku)
	operator.GET("/ws/stats", wsHandler.GetConnectionStats)

	members := operator.Group("/members")
	members.GET("", memberHandler.List)
	members.GET("/statistics", memberHandler.GetStatistics)
	members.GET("/search", memberHandler.Search)
	members.GET("/export", memberHandler.Export)
	members.POST("", memberHandler.Create)
	members.POST("/import", memberHandler.Import)
	members.POST("/import/preview", memberHandler.ImportPreview)
	members.POST("/import/confirm", memberHandler.ImportConfirm)
	members.POST("/recalculate-levels", memberHandler.RecalculateAllLevels)
	members.GET("/:id", memberHandler.GetByID)
	members.PUT("/:id", memberHandler.Update)
	members.DELETE("/:id", memberHandler.Remove)
	members.POST("/:id/calculate-level", memberHandler.CalculateLevel)
	members.POST("/:id/adjust-level", memberHandler.AdjustLevel)
	members.POST("/:id/adjust-points", memberHandler.AdjustPoints)
	members.GET("/:id/tags", userTagHandler.GetMemberTags)

	userTags := operator.Group("/user-tags")
	userTags.GET("", userTagHandler.List)
	userTags.GET("/all", userTagHandler.ListAll)
	userTags.GET("/statistics", userTagHandler.GetStatistics)
	userTags.POST("", userTagHandler.Create)
	userTags.GET("/:id", userTagHandler.GetByID)
	userTags.PUT("/:id", userTagHandler.Update)
	userTags.DELETE("/:id", userTagHandler.Delete)
	userTags.GET("/:id/members", userTagHandler.ListMembersByTag)
	userTags.POST("/member", userTagHandler.AddMemberTags)
	userTags.POST("/members/batch", userTagHandler.BatchAddMemberTags)
	userTags.DELETE("/member", userTagHandler.RemoveMemberTag)

	autoTagRules := operator.Group("/auto-tag-rules")
	autoTagRules.GET("", userTagHandler.ListAutoTagRules)
	autoTagRules.POST("", userTagHandler.CreateAutoTagRule)
	autoTagRules.POST("/execute-all", userTagHandler.ExecuteAllAutoTagRules)
	autoTagRules.GET("/:id", userTagHandler.GetAutoTagRuleByID)
	autoTagRules.PUT("/:id", userTagHandler.UpdateAutoTagRule)
	autoTagRules.DELETE("/:id", userTagHandler.DeleteAutoTagRule)
	autoTagRules.POST("/:id/execute", userTagHandler.ExecuteAutoTagRule)

	userGroups := operator.Group("/user-groups")
	userGroups.GET("", userGroupHandler.ListGroups)
	userGroups.GET("/all", userGroupHandler.ListAllGroups)
	userGroups.GET("/statistics", userGroupHandler.GetStatistics)
	userGroups.POST("", userGroupHandler.CreateGroup)
	userGroups.POST("/sync-all", userGroupHandler.SyncAllDynamicGroups)
	userGroups.GET("/:id", userGroupHandler.GetGroup)
	userGroups.PUT("/:id", userGroupHandler.UpdateGroup)
	userGroups.DELETE("/:id", userGroupHandler.DeleteGroup)
	userGroups.POST("/:id/sync", userGroupHandler.SyncDynamicGroup)
	userGroups.GET("/:id/members", userGroupHandler.ListGroupMembers)
	userGroups.POST("/:id/members", userGroupHandler.AddMember)
	userGroups.POST("/:id/members/batch", userGroupHandler.BatchAddMembers)
	userGroups.DELETE("/:id/members/:member_id", userGroupHandler.RemoveMember)
	userGroups.GET("/:id/activities", userGroupHandler.GetGroupActivities)
	userGroups.POST("/:id/activities", userGroupHandler.CreateGroupActivity)
	userGroups.POST("/:id/messages", userGroupHandler.SendGroupMessage)
	userGroups.DELETE("/activities/:activity_id", userGroupHandler.DeleteGroupActivity)
	members.GET("/:id/groups", userGroupHandler.GetMemberGroups)

	coupons := operator.Group("/coupons")
	coupons.GET("", couponHandler.List)
	coupons.GET("/statistics", couponHandler.GetStatistics)
	coupons.POST("", couponHandler.Create)
	coupons.POST("/distribute", couponHandler.Distribute)
	coupons.GET("/:id", couponHandler.GetByID)
	coupons.PUT("/:id", couponHandler.Update)
	coupons.DELETE("/:id", couponHandler.Delete)
	coupons.PUT("/:id/status", couponHandler.UpdateStatus)
	coupons.GET("/:id/records", couponHandler.GetRecords)

	watchRewards := operator.Group("/watch-rewards")
	watchRewards.GET("", watchRewardHandler.List)
	watchRewards.POST("", watchRewardHandler.Create)
	watchRewards.GET("/:id", watchRewardHandler.GetByID)
	watchRewards.PUT("/:id", watchRewardHandler.Update)
	watchRewards.DELETE("/:id", watchRewardHandler.Delete)
	watchRewards.POST("/:id/activate", watchRewardHandler.Activate)
	watchRewards.POST("/:id/pause", watchRewardHandler.Pause)
	watchRewards.POST("/:id/end", watchRewardHandler.End)
	watchRewards.GET("/:id/statistics", watchRewardHandler.GetStatistics)
	watchRewards.GET("/:id/records", watchRewardHandler.ListRecords)
	watchRewards.GET("/:id/participants", watchRewardHandler.ListParticipants)
	watchRewards.GET("/:id/claimed", watchRewardHandler.ListClaimed)
}
