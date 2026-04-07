package handler

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// OperationLogHandler handles operation log HTTP requests
type OperationLogHandler struct {
	service *service.OperationLogService
}

// NewOperationLogHandler creates a new handler
func NewOperationLogHandler(service *service.OperationLogService) *OperationLogHandler {
	return &OperationLogHandler{service: service}
}

// List handles GET /operator/operation-logs
func (h *OperationLogHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	filter := &service.OperationLogFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数格式错误"})
	}

	result, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// GetModules handles GET /operator/operation-logs/modules
func (h *OperationLogHandler) GetModules(c echo.Context) error {
	return c.JSON(http.StatusOK, h.service.GetModules())
}
