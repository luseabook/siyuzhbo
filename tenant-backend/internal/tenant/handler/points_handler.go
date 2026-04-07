package handler

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// PointsHandler 积分管理 Handler
type PointsHandler struct {
	pointsService *service.PointsService
}

// NewPointsHandler 创建积分 Handler
func NewPointsHandler(ps *service.PointsService) *PointsHandler {
	return &PointsHandler{pointsService: ps}
}

// GetSettings 获取积分配置
// GET /api/v1/operator/points/settings
func (h *PointsHandler) GetSettings(c echo.Context) error {
	schema := middleware.GetSchema(c)
	settings, err := h.pointsService.GetSettings(c.Request().Context(), schema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "获取积分配置失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": settings})
}

// UpdateSettings 更新积分配置
// PUT /api/v1/operator/points/settings
func (h *PointsHandler) UpdateSettings(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.UpdatePointsSettingsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误: " + err.Error(),
		})
	}
	if err := h.pointsService.UpdateSettings(c.Request().Context(), schema, req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "保存失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "保存成功"})
}

// ListTransactions 查询资产流水
// GET /api/v1/operator/points/transactions
func (h *PointsHandler) ListTransactions(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.AssetTransactionListRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误: " + err.Error(),
		})
	}
	if req.AssetType == "" {
		req.AssetType = "points"
	}
	resp, err := h.pointsService.ListTransactions(c.Request().Context(), schema, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "查询失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": resp})
}

// AdminAdjust 后台手动调整
// POST /api/v1/operator/points/adjust
func (h *PointsHandler) AdminAdjust(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.AdminAdjustRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误: " + err.Error(),
		})
	}
	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "用户ID不能为空",
		})
	}
	if req.Amount == 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "调整数额不能为0",
		})
	}
	if req.AssetType == "" {
		req.AssetType = "points"
	}
	if err := h.pointsService.AdminAdjust(c.Request().Context(), schema, req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "调整失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "调整成功"})
}

// GetUserAssets 获取用户积分与余额
// GET /api/v1/operator/points/user/:id/assets
func (h *PointsHandler) GetUserAssets(c echo.Context) error {
	schema := middleware.GetSchema(c)
	userID := c.Param("id")
	data, err := h.pointsService.GetUserAssets(c.Request().Context(), schema, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "查询失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": data})
}
