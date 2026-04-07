package handler

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// SMSConfigHandler 短信配置 Handler
type SMSConfigHandler struct {
	service *service.SMSConfigService
}

// NewSMSConfigHandler 创建短信配置 Handler
func NewSMSConfigHandler(svc *service.SMSConfigService) *SMSConfigHandler {
	return &SMSConfigHandler{service: svc}
}

// List 获取所有短信配置
// GET /api/v1/operator/sms/configs
func (h *SMSConfigHandler) List(c echo.Context) error {
	schema := middleware.GetSchema(c)
	items, err := h.service.List(c.Request().Context(), schema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "获取短信配置失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": items})
}

// Create 创建短信配置
// POST /api/v1/operator/sms/configs
func (h *SMSConfigHandler) Create(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.CreateSMSConfigRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误: " + err.Error(),
		})
	}
	if req.Provider == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "服务商不能为空",
		})
	}
	item, err := h.service.Create(c.Request().Context(), schema, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "创建失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": 0, "data": item})
}

// Update 更新短信配置
// PUT /api/v1/operator/sms/configs/:id
func (h *SMSConfigHandler) Update(c echo.Context) error {
	schema := middleware.GetSchema(c)
	id := c.Param("id")
	var req service.UpdateSMSConfigRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误: " + err.Error(),
		})
	}
	if err := h.service.Update(c.Request().Context(), schema, id, req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "更新失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "保存成功"})
}

// Delete 删除短信配置
// DELETE /api/v1/operator/sms/configs/:id
func (h *SMSConfigHandler) Delete(c echo.Context) error {
	schema := middleware.GetSchema(c)
	id := c.Param("id")
	if err := h.service.Delete(c.Request().Context(), schema, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "删除失败: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}
