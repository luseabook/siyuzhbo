package handler

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// PromotionHandler handles promotion HTTP requests
type PromotionHandler struct {
	service *service.PromotionService
}

// NewPromotionHandler creates
func NewPromotionHandler(service *service.PromotionService) *PromotionHandler {
	return &PromotionHandler{service: service}
}

// List handles GET /operator/promotions/list
func (h *PromotionHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	filter := &service.PromotionFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}
	result, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

// GetByID handles GET /operator/promotions/:id
func (h *PromotionHandler) GetByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	promo, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "促销活动不存在"})
	}
	return c.JSON(http.StatusOK, promo)
}

// Create handles POST /operator/promotions
func (h *PromotionHandler) Create(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	req := &service.CreatePromotionRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}
	if req.Name == "" || req.Type == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "名称和类型不能为空"})
	}
	promo, err := h.service.Create(c.Request().Context(), tenantID, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, promo)
}

// Update handles PUT /operator/promotions/:id
func (h *PromotionHandler) Update(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	req := &service.CreatePromotionRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}
	promo, err := h.service.Update(c.Request().Context(), tenantID, id, req)
	if err != nil {
		if err == service.ErrPromotionNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "促销活动不存在"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, promo)
}

// UpdateStatus handles PUT /operator/promotions/:id/status
func (h *PromotionHandler) UpdateStatus(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	var req struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&req); err != nil || req.Status == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "状态不能为空"})
	}
	if err := h.service.UpdateStatus(c.Request().Context(), tenantID, id, req.Status); err != nil {
		if err == service.ErrPromotionNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "促销活动不存在"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "状态已更新"})
}

// Delete handles DELETE /operator/promotions/:id
func (h *PromotionHandler) Delete(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	if err := h.service.Delete(c.Request().Context(), tenantID, id); err != nil {
		if err == service.ErrPromotionNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "促销活动不存在"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "已删除"})
}
