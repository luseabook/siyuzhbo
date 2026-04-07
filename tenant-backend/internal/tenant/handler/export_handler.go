package handler

import (
	"fmt"
	"net/http"
	"time"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// ExportHandler handles data export HTTP requests
type ExportHandler struct {
	service *service.ExportService
}

// NewExportHandler creates a new handler
func NewExportHandler(service *service.ExportService) *ExportHandler {
	return &ExportHandler{service: service}
}

// ExportOrders handles POST /operator/export/orders
func (h *ExportHandler) ExportOrders(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	filter := &service.ExportFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}

	f, err := h.service.ExportOrders(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer f.Close()

	filename := fmt.Sprintf("订单导出_%s.xlsx", time.Now().Format("20060102150405"))
	c.Response().Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	return f.Write(c.Response().Writer)
}

// ExportUsers handles POST /operator/export/users
func (h *ExportHandler) ExportUsers(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	filter := &service.ExportFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}

	f, err := h.service.ExportUsers(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer f.Close()

	filename := fmt.Sprintf("用户导出_%s.xlsx", time.Now().Format("20060102150405"))
	c.Response().Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	return f.Write(c.Response().Writer)
}

// ExportProducts handles POST /operator/export/products
func (h *ExportHandler) ExportProducts(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	filter := &service.ExportFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}

	f, err := h.service.ExportProducts(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer f.Close()

	filename := fmt.Sprintf("商品导出_%s.xlsx", time.Now().Format("20060102150405"))
	c.Response().Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	return f.Write(c.Response().Writer)
}

// ExportCommissions handles POST /operator/export/commissions
func (h *ExportHandler) ExportCommissions(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	filter := &service.ExportFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}

	f, err := h.service.ExportCommissions(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer f.Close()

	filename := fmt.Sprintf("佣金导出_%s.xlsx", time.Now().Format("20060102150405"))
	c.Response().Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	return f.Write(c.Response().Writer)
}
