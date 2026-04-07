package handler

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// TradeSettingsHandler 交易设置 Handler
type TradeSettingsHandler struct {
	service *service.TradeSettingsService
}

// NewTradeSettingsHandler 创建交易设置 Handler
func NewTradeSettingsHandler(svc *service.TradeSettingsService) *TradeSettingsHandler {
	return &TradeSettingsHandler{service: svc}
}

// Get 获取交易设置
// GET /api/v1/operator/trade/settings
func (h *TradeSettingsHandler) Get(c echo.Context) error {
	schema := middleware.GetSchema(c)
	settings, err := h.service.Get(c.Request().Context(), schema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "获取交易设置失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": settings})
}

// Update 更新交易设置
// PUT /api/v1/operator/trade/settings
func (h *TradeSettingsHandler) Update(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.UpdateTradeSettingsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误: " + err.Error(),
		})
	}
	if err := h.service.Update(c.Request().Context(), schema, req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "保存失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "保存成功"})
}
