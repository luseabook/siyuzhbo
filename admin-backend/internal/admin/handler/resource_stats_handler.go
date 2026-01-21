package handler

import (
	"net/http"

	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// ResourceStatsHandler 资源统计处理器
type ResourceStatsHandler struct {
	resourceService *service.ResourceStatsService
}

// NewResourceStatsHandler 创建资源统计处理器
func NewResourceStatsHandler(resourceService *service.ResourceStatsService) *ResourceStatsHandler {
	return &ResourceStatsHandler{
		resourceService: resourceService,
	}
}

// GetResourceStats 获取资源统计
// GET /api/v1/admin/dashboard/resource-stats
func (h *ResourceStatsHandler) GetResourceStats(c echo.Context) error {
	stats, err := h.resourceService.GetResourceStats(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get resource stats")
	}
	return c.JSON(http.StatusOK, stats)
}
