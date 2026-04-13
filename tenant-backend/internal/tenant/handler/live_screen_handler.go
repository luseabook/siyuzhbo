package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// LiveScreenHandler handles live screen (control center) HTTP requests
// Requirements 19.1-19.12, 20.1-20.7, 21.1-21.4: Live screen functionality
type LiveScreenHandler struct {
	liveScreenService       *service.LiveScreenService
	dataPusher              *service.LiveScreenDataPusher
	globalUserStatusService *service.GlobalUserStatusService
}

// NewLiveScreenHandler creates a new LiveScreenHandler
func NewLiveScreenHandler(liveScreenService *service.LiveScreenService) *LiveScreenHandler {
	return &LiveScreenHandler{liveScreenService: liveScreenService}
}

// SetDataPusher sets the data pusher for real-time WebSocket broadcasting
func (h *LiveScreenHandler) SetDataPusher(pusher *service.LiveScreenDataPusher) {
	h.dataPusher = pusher
}

// SetGlobalUserStatusService sets the global user status service
func (h *LiveScreenHandler) SetGlobalUserStatusService(svc *service.GlobalUserStatusService) {
	h.globalUserStatusService = svc
}

// GetScreenInfo gets comprehensive live screen information
// GET /api/v1/operator/screen/:roomId
// Requirements 19.1, 19.2, 19.5: Live screen display with real-time data
func (h *LiveScreenHandler) GetScreenInfo(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	info, err := h.liveScreenService.GetScreenInfo(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get screen info")
	}

	return c.JSON(http.StatusOK, info)
}

// GetRealTimeData gets real-time statistics
// GET /api/v1/operator/screen/:roomId/realtime
// Requirements 19.5: Real-time data panel
func (h *LiveScreenHandler) GetRealTimeData(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	data, err := h.liveScreenService.GetRealTimeData(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get real-time data")
	}

	return c.JSON(http.StatusOK, data)
}

// GetStatistics gets comprehensive statistics for live screen
// GET /api/v1/operator/screen/:roomId/statistics
// Requirements 19.6-19.11: Various statistics displays
func (h *LiveScreenHandler) GetStatistics(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	stats, err := h.liveScreenService.GetStatistics(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get statistics")
	}

	return c.JSON(http.StatusOK, stats)
}

// ListUsers lists users in a room
// GET /api/v1/operator/screen/:roomId/users
func (h *LiveScreenHandler) ListUsers(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.LiveScreenUserFilter{
		RoomID:  roomID,
		Status:  c.QueryParam("status"),
		Keyword: c.QueryParam("keyword"),
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.liveScreenService.ListUsers(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list users")
	}

	return c.JSON(http.StatusOK, result)
}

// SendMessage sends a message from live screen
// POST /api/v1/operator/screen/:roomId/message
// Requirements 21.2, 21.3: Send danmaku and announcement
func (h *LiveScreenHandler) SendMessage(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.SendMessageRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "message content is required")
	}

	if req.MessageType == "" {
		req.MessageType = "danmaku"
	}

	response, err := h.liveScreenService.SendMessage(c.Request().Context(), tenantID, roomID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to send message")
	}

	// 注意：不再单独推送 WebSocket，避免中控台显示重复弹幕
	// 中控台前端会通过轮询或 WebSocket 订阅自动获取新弹幕

	return c.JSON(http.StatusOK, response)
}

// ControlRobot controls a robot from live screen
// POST /api/v1/operator/screen/:roomId/robot
// Requirements 21.4: Robot control
func (h *LiveScreenHandler) ControlRobot(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.RobotControlRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.RobotID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "robot ID is required")
	}

	if req.Action == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "action is required")
	}

	response, err := h.liveScreenService.ControlRobot(c.Request().Context(), tenantID, roomID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to control robot")
	}

	// 如果是发送消息动作且成功，广播机器人消息到 WebSocket
	if req.Action == "send" && response.Success && h.dataPusher != nil {
		// 获取机器人信息用于广播
		robotInfo, _ := h.liveScreenService.GetRobotInfo(c.Request().Context(), tenantID, req.RobotID)
		nickname := "机器人"
		avatar := ""
		if robotInfo != nil {
			nickname = robotInfo.Nickname
			avatar = robotInfo.Avatar
		}
		
		robotMsgData := map[string]interface{}{
			"id":         response.MessageID,
			"user_id":    "robot_" + req.RobotID,
			"nickname":   nickname,
			"avatar":     avatar,
			"content":    req.Content,
			"created_at": response.SentAt,
		}
		h.dataPusher.PushRobotMessage(tenantID, roomID, robotMsgData)
	}

	return c.JSON(http.StatusOK, response)
}

// ListScreenRobots lists robots for live screen
// GET /api/v1/operator/screen/:roomId/robots
// Requirements 21.4: Robot list and control
func (h *LiveScreenHandler) ListScreenRobots(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	robots, err := h.liveScreenService.ListScreenRobots(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list robots")
	}

	return c.JSON(http.StatusOK, robots)
}

// AddScreenRobot adds a robot to the live room from screen
// POST /api/v1/operator/screen/:roomId/robots
// Requirements 21.4: Add robot to room
func (h *LiveScreenHandler) AddScreenRobot(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.AddScreenRobotRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.RobotID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "robot_id is required")
	}

	result, err := h.liveScreenService.AddScreenRobot(c.Request().Context(), tenantID, roomID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, result)
}

// RemoveScreenRobot removes a robot from the live room
// DELETE /api/v1/operator/screen/:roomId/robots/:robotId
// Requirements 21.4: Remove robot from room
func (h *LiveScreenHandler) RemoveScreenRobot(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	robotID := c.Param("robotId")
	if robotID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "robot ID is required")
	}

	if err := h.liveScreenService.RemoveScreenRobot(c.Request().Context(), tenantID, roomID, robotID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to remove robot")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "robot removed successfully"})
}

// UpdateScreenRobot updates a robot configuration in the live room
// PUT /api/v1/operator/screen/:roomId/robots/:robotId
// Requirements 21.4: Update robot configuration
func (h *LiveScreenHandler) UpdateScreenRobot(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	robotID := c.Param("robotId")
	if robotID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "robot ID is required")
	}

	var req models.UpdateScreenRobotRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	robot, err := h.liveScreenService.UpdateScreenRobot(c.Request().Context(), tenantID, roomID, robotID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update robot: "+err.Error())
	}

	return c.JSON(http.StatusOK, robot)
}

// GetProductSalesStats gets product sales statistics
// GET /api/v1/operator/screen/:roomId/product-sales
// Requirements 19.6: Product sales ranking
func (h *LiveScreenHandler) GetProductSalesStats(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	stats, err := h.liveScreenService.GetProductSalesStats(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get product sales stats")
	}

	return c.JSON(http.StatusOK, stats)
}

// GetRegionDistribution gets viewer region distribution
// GET /api/v1/operator/screen/:roomId/region-distribution
// Requirements 19.7: Viewer region distribution
func (h *LiveScreenHandler) GetRegionDistribution(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	stats, err := h.liveScreenService.GetRegionDistribution(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get region distribution")
	}

	return c.JSON(http.StatusOK, stats)
}

// GetDeviceDistribution gets viewer device distribution
// GET /api/v1/operator/screen/:roomId/device-distribution
// Requirements 19.8: Viewer device distribution
func (h *LiveScreenHandler) GetDeviceDistribution(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	stats, err := h.liveScreenService.GetDeviceDistribution(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get device distribution")
	}

	return c.JSON(http.StatusOK, stats)
}

// GetInteractionStats gets interaction statistics
// GET /api/v1/operator/screen/:roomId/interaction-stats
// Requirements 19.9: Interaction data
func (h *LiveScreenHandler) GetInteractionStats(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	stats, err := h.liveScreenService.GetInteractionStats(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get interaction stats")
	}

	return c.JSON(http.StatusOK, stats)
}

// ListScreenProducts lists products for live screen with sales data
// GET /api/v1/operator/screen/:roomId/products
// Requirements 20.1: View product list with sales data
func (h *LiveScreenHandler) ListScreenProducts(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 50
	}

	filter := &models.RoomProductFilter{
		ProductName: c.QueryParam("product_name"),
		Page:        page,
		PerPage:     perPage,
	}

	result, err := h.liveScreenService.ListScreenProducts(c.Request().Context(), tenantID, roomID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list screen products")
	}

	return c.JSON(http.StatusOK, result)
}

// AddScreenProduct adds a product to live room from screen
// POST /api/v1/operator/screen/:roomId/products
// Requirements 20.2: Add product from product library
func (h *LiveScreenHandler) AddScreenProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.AddRoomProductRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.ProductID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product_id is required")
	}

	rp, err := h.liveScreenService.AddScreenProduct(c.Request().Context(), tenantID, roomID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// 广播商品添加消息到 WebSocket
	if h.dataPusher != nil && rp != nil {
		productUpdateData := map[string]interface{}{
			"product_id": rp.ID,
			"action":     "add",
			"product": map[string]interface{}{
				"id":            rp.ID,
				"room_id":       rp.RoomID,
				"product_id":    rp.ProductID,
				"product_type":  rp.ProductType,
				"product_name":  rp.ProductName,
				"product_image": rp.ProductImage,
				"product_price": rp.ProductPrice,
				"external_url":  rp.ExternalURL,
				"external_title": rp.ExternalTitle,
				"external_image": rp.ExternalImage,
				"external_price": rp.ExternalPrice,
				"sort":          rp.Sort,
				"is_online":     rp.IsOnline,
				"is_explaining": rp.IsExplaining,
				"sales_count":   rp.SalesCount,
			},
		}
		h.dataPusher.PushProductUpdate(tenantID, roomID, productUpdateData)
	}

	return c.JSON(http.StatusCreated, rp)
}

// RemoveScreenProduct removes a product from live room via screen
// DELETE /api/v1/operator/screen/:roomId/products/:productId
// Requirements 20.3: Remove product from live room
func (h *LiveScreenHandler) RemoveScreenProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("productId")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	if err := h.liveScreenService.RemoveScreenProduct(c.Request().Context(), tenantID, roomID, productID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to remove product")
	}

	// 广播商品移除消息到 WebSocket
	if h.dataPusher != nil {
		productUpdateData := map[string]interface{}{
			"product_id": productID,
			"action":     "remove",
		}
		h.dataPusher.PushProductUpdate(tenantID, roomID, productUpdateData)
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product removed successfully"})
}

// UpdateScreenProductSort updates product sort order via drag and drop
// PUT /api/v1/operator/screen/:roomId/products/sort
// Requirements 20.4: Adjust product order via drag and drop
func (h *LiveScreenHandler) UpdateScreenProductSort(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.UpdateRoomProductSortRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.liveScreenService.UpdateScreenProductSort(c.Request().Context(), tenantID, roomID, &req); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update sort order")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "sort order updated successfully"})
}

// UpdateScreenProductPrice updates product live price
// PUT /api/v1/operator/screen/:roomId/products/:productId/price
// Requirements 20.5: Quick edit product price
func (h *LiveScreenHandler) UpdateScreenProductPrice(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("productId")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	var req models.UpdateScreenProductPriceRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.liveScreenService.UpdateScreenProductPrice(c.Request().Context(), tenantID, roomID, productID, &req); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update price")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "price updated successfully"})
}

// UpdateScreenProductStock updates product stock
// PUT /api/v1/operator/screen/:roomId/products/:productId/stock
// Requirements 20.6: Quick edit product stock
func (h *LiveScreenHandler) UpdateScreenProductStock(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("productId")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	var req models.UpdateScreenProductStockRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.liveScreenService.UpdateScreenProductStock(c.Request().Context(), tenantID, roomID, productID, &req); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update stock")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "stock updated successfully"})
}

// GetScreenProductDetail gets product detail with sales data
// GET /api/v1/operator/screen/:roomId/products/:productId
// Requirements 20.7: View product detail with sales data
func (h *LiveScreenHandler) GetScreenProductDetail(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("productId")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	detail, err := h.liveScreenService.GetScreenProductDetail(c.Request().Context(), tenantID, roomID, productID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get product detail")
	}

	return c.JSON(http.StatusOK, detail)
}

// SetScreenProductExplaining sets a product as explaining from screen
// POST /api/v1/operator/screen/:roomId/products/:productId/explain
// Requirements 20.1: Set product as explaining
func (h *LiveScreenHandler) SetScreenProductExplaining(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	productID := c.Param("productId")
	if productID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "product ID is required")
	}

	// 解析请求体，获取 hot_sales 参数（中控台自定义的热卖数字）
	var req struct {
		HotSales string `json:"hot_sales"` // 热卖数字，用于营销刺激，中控台自定义填写
	}
	c.Bind(&req) // 忽略错误，hot_sales 是可选的

	product, err := h.liveScreenService.SetScreenProductExplaining(c.Request().Context(), tenantID, roomID, productID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to set explaining")
	}

	// 广播商品讲解消息到 WebSocket
	if h.dataPusher != nil && product != nil {
		productUpdateData := map[string]interface{}{
			"product_id": product.ID,
			"action":     "explain",
			"product": map[string]interface{}{
				"id":            product.ID,
				"room_id":       product.RoomID,
				"product_id":    product.ProductID,
				"product_type":  product.ProductType,
				"product_name":  product.ProductName,
				"product_image": product.ProductImage,
				"product_price": product.ProductPrice,
				"external_url":  product.ExternalURL,
				"external_title": product.ExternalTitle,
				"external_image": product.ExternalImage,
				"external_price": product.ExternalPrice,
				"sort":          product.Sort,
				"is_online":     product.IsOnline,
				"is_explaining": true,
				"sales_count":   product.SalesCount,
				"hot_sales":     req.HotSales, // 中控台自定义的热卖数字
			},
		}
		h.dataPusher.PushProductUpdate(tenantID, roomID, productUpdateData)
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "product set as explaining"})
}

// ListDanmaku lists danmaku/comments for live screen
// GET /api/v1/operator/screen/:roomId/danmaku
// Requirements 21.1: View danmaku in real-time
func (h *LiveScreenHandler) ListDanmaku(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 50
	}

	filter := &models.DanmakuFilter{
		RoomID:  roomID,
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.liveScreenService.ListDanmaku(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list danmaku")
	}

	return c.JSON(http.StatusOK, result)
}

// SendAnnouncement sends an announcement to the live room
// POST /api/v1/operator/screen/:roomId/announcement
// Requirements 21.3: Publish announcement
func (h *LiveScreenHandler) SendAnnouncement(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.SendAnnouncementRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "content is required")
	}

	response, err := h.liveScreenService.SendAnnouncement(c.Request().Context(), tenantID, roomID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to send announcement")
	}

	return c.JSON(http.StatusOK, response)
}

// GetStreamStatus gets stream status for live screen
// GET /api/v1/operator/screen/:roomId/stream-status
// Requirements 19.10: Stream status display (delay, bandwidth, frame rate)
func (h *LiveScreenHandler) GetStreamStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	status, err := h.liveScreenService.GetStreamStatus(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get stream status")
	}

	return c.JSON(http.StatusOK, status)
}

// GetAnchorStatus gets anchor status for live screen
// GET /api/v1/operator/screen/:roomId/anchor-status
// Requirements 19.11: Anchor status display (online status, live duration)
func (h *LiveScreenHandler) GetAnchorStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	status, err := h.liveScreenService.GetAnchorStatus(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get anchor status")
	}

	return c.JSON(http.StatusOK, status)
}

// DeleteDanmaku deletes a danmaku message
// DELETE /api/v1/operator/screen/:roomId/danmaku/:danmakuId
func (h *LiveScreenHandler) DeleteDanmaku(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	danmakuID := c.Param("danmakuId")
	if danmakuID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "danmaku ID is required")
	}

	err := h.liveScreenService.DeleteDanmaku(c.Request().Context(), tenantID, roomID, danmakuID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete danmaku")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "danmaku deleted"})
}

// MuteUser mutes a user in the live room
// POST /api/v1/operator/screen/:roomId/users/:memberId/mute
func (h *LiveScreenHandler) MuteUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	memberID := c.Param("memberId")
	if memberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	err := h.liveScreenService.MuteUser(c.Request().Context(), tenantID, roomID, memberID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to mute user")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user muted"})
}

// UnmuteUser unmutes a user in the live room
// POST /api/v1/operator/screen/:roomId/users/:memberId/unmute
func (h *LiveScreenHandler) UnmuteUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	memberID := c.Param("memberId")
	if memberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	err := h.liveScreenService.UnmuteUser(c.Request().Context(), tenantID, roomID, memberID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to unmute user")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user unmuted"})
}

// GlobalMuteUser globally mutes a user (across all live rooms)
// POST /api/v1/operator/screen/:roomId/users/:memberId/global-mute
// Requirements 8.1, 8.2: Global mute with duration options
func (h *LiveScreenHandler) GlobalMuteUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	memberID := c.Param("memberId")
	if memberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	if h.globalUserStatusService == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "global user status service not configured")
	}

	var req models.GlobalMuteUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	req.MemberID = memberID

	// Get operator ID from context
	operatorID := middleware.GetOperatorID(c)

	// Get user info for nickname and avatar
	nickname, avatar := h.liveScreenService.GetUserInfo(c.Request().Context(), tenantID, memberID)

	record, err := h.globalUserStatusService.GlobalMuteUser(c.Request().Context(), tenantID, &req, operatorID, nickname, avatar)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to mute user: "+err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":           "user globally muted",
		"mute_record":       record,
		"remaining_seconds": record.GetRemainingSeconds(),
	})
}

// GlobalUnmuteUser removes global mute from a user
// DELETE /api/v1/operator/screen/:roomId/users/:memberId/global-mute
// Requirements 8.8: Unmute user
func (h *LiveScreenHandler) GlobalUnmuteUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	memberID := c.Param("memberId")
	if memberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	if h.globalUserStatusService == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "global user status service not configured")
	}

	err := h.globalUserStatusService.GlobalUnmuteUser(c.Request().Context(), tenantID, memberID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to unmute user: "+err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user globally unmuted"})
}

// ListGlobalMutedUsers lists all globally muted users
// GET /api/v1/operator/screen/:roomId/global-muted-users
// Requirements 8.7: Display muted user list
func (h *LiveScreenHandler) ListGlobalMutedUsers(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	if h.globalUserStatusService == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "global user status service not configured")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.GlobalMuteListFilter{
		TenantID: tenantID,
		Page:     page,
		PerPage:  perPage,
	}

	result, err := h.globalUserStatusService.ListGlobalMutedUsers(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list muted users: "+err.Error())
	}

	return c.JSON(http.StatusOK, result)
}

// GlobalBanUser globally bans a user (across all live rooms)
// POST /api/v1/operator/screen/:roomId/users/:memberId/global-ban
// Requirements 9.1, 9.2: Global ban and kick from all rooms
func (h *LiveScreenHandler) GlobalBanUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	memberID := c.Param("memberId")
	if memberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	if h.globalUserStatusService == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "global user status service not configured")
	}

	var req models.GlobalBanUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	req.MemberID = memberID

	// Get operator ID from context
	operatorID := middleware.GetOperatorID(c)

	// Get user info for nickname and avatar
	nickname, avatar := h.liveScreenService.GetUserInfo(c.Request().Context(), tenantID, memberID)

	record, err := h.globalUserStatusService.GlobalBanUser(c.Request().Context(), tenantID, &req, operatorID, nickname, avatar)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to ban user: "+err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":    "user globally banned",
		"ban_record": record,
	})
}

// GlobalUnbanUser removes global ban from a user
// DELETE /api/v1/operator/screen/:roomId/users/:memberId/global-ban
// Requirements 9.5: Unban user
func (h *LiveScreenHandler) GlobalUnbanUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	memberID := c.Param("memberId")
	if memberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	if h.globalUserStatusService == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "global user status service not configured")
	}

	err := h.globalUserStatusService.GlobalUnbanUser(c.Request().Context(), tenantID, memberID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to unban user: "+err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user globally unbanned"})
}

// ListGlobalBannedUsers lists all globally banned users
// GET /api/v1/operator/screen/:roomId/global-banned-users
// Requirements 9.4: Display banned user list
func (h *LiveScreenHandler) ListGlobalBannedUsers(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	if h.globalUserStatusService == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "global user status service not configured")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.GlobalBanListFilter{
		TenantID: tenantID,
		Page:     page,
		PerPage:  perPage,
	}

	result, err := h.globalUserStatusService.ListGlobalBannedUsers(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list banned users: "+err.Error())
	}

	return c.JSON(http.StatusOK, result)
}

// GetOnlineCount gets real-time online count for a room
// GET /api/v1/operator/screen/:roomId/online-count
// Requirements 1.1, 1.2: Display real-time online count
func (h *LiveScreenHandler) GetOnlineCount(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	count, err := h.liveScreenService.GetOnlineCount(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get online count: "+err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"online_count": count,
		"room_id":      roomID,
	})
}
