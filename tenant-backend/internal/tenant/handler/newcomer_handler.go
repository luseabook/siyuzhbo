package handler

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// NewcomerHandler handles newcomer benefit HTTP requests
type NewcomerHandler struct {
	service *service.NewcomerService
}

// NewNewcomerHandler creates
func NewNewcomerHandler(service *service.NewcomerService) *NewcomerHandler {
	return &NewcomerHandler{service: service}
}

// List handles GET /operator/newcomer-benefits
func (h *NewcomerHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	list, err := h.service.List(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, list)
}

// Create handles POST /operator/newcomer-benefits
func (h *NewcomerHandler) Create(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	req := &service.CreateNewcomerBenefitReq{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}
	if req.Name == "" || req.Type == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "名称和类型不能为空"})
	}
	benefit, err := h.service.Create(c.Request().Context(), tenantID, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, benefit)
}

// Update handles PUT /operator/newcomer-benefits/:id
func (h *NewcomerHandler) Update(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	req := &service.CreateNewcomerBenefitReq{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}
	if err := h.service.Update(c.Request().Context(), tenantID, id, req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "已更新"})
}

// UpdateStatus handles PUT /operator/newcomer-benefits/:id/status
func (h *NewcomerHandler) UpdateStatus(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	var req struct {
		IsEnabled bool `json:"is_enabled"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}
	if err := h.service.UpdateStatus(c.Request().Context(), tenantID, id, req.IsEnabled); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "状态已更新"})
}

// Delete handles DELETE /operator/newcomer-benefits/:id
func (h *NewcomerHandler) Delete(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	if err := h.service.Delete(c.Request().Context(), tenantID, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "已删除"})
}
