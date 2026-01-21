package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// DashboardHandler handles dashboard HTTP requests
type DashboardHandler struct {
	service *service.DashboardService
}

// NewDashboardHandler creates a new DashboardHandler
func NewDashboardHandler(service *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{service: service}
}

// GetOverview gets dashboard overview data
// GET /operator/dashboard/overview
func (h *DashboardHandler) GetOverview(c echo.Context) error {
	schema := middleware.GetSchema(c)
	if schema == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4001,
			"message": "tenant context required",
		})
	}

	result, err := h.service.GetOverview(c.Request().Context(), schema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to get overview: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, result)
}

// GetChartData gets chart data
// GET /operator/dashboard/chart/:type
func (h *DashboardHandler) GetChartData(c echo.Context) error {
	schema := middleware.GetSchema(c)
	if schema == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4001,
			"message": "tenant context required",
		})
	}

	chartType := c.Param("type")
	if chartType != "sales" && chartType != "orders" && chartType != "users" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4002,
			"message": "invalid chart type",
		})
	}

	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days <= 0 || days > 90 {
		days = 7
	}

	result, err := h.service.GetChartData(c.Request().Context(), schema, chartType, days)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to get chart data: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, result)
}

// GetSalesTrend gets sales trend data
// GET /operator/dashboard/sales-trend
func (h *DashboardHandler) GetSalesTrend(c echo.Context) error {
	schema := middleware.GetSchema(c)
	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days <= 0 || days > 90 {
		days = 7
	}

	result, err := h.service.GetChartData(c.Request().Context(), schema, "sales", days)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to get sales trend",
		})
	}

	return c.JSON(http.StatusOK, result)
}

// GetOrderTrend gets order trend data
// GET /operator/dashboard/order-trend
func (h *DashboardHandler) GetOrderTrend(c echo.Context) error {
	schema := middleware.GetSchema(c)
	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days <= 0 || days > 90 {
		days = 7
	}

	result, err := h.service.GetChartData(c.Request().Context(), schema, "orders", days)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to get order trend",
		})
	}

	return c.JSON(http.StatusOK, result)
}

// GetUserGrowth gets user growth data
// GET /operator/dashboard/user-growth
func (h *DashboardHandler) GetUserGrowth(c echo.Context) error {
	schema := middleware.GetSchema(c)
	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days <= 0 || days > 90 {
		days = 7
	}

	result, err := h.service.GetChartData(c.Request().Context(), schema, "users", days)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to get user growth",
		})
	}

	return c.JSON(http.StatusOK, result)
}

// GetProductRank gets product sales ranking
// GET /operator/dashboard/product-rank
func (h *DashboardHandler) GetProductRank(c echo.Context) error {
	schema := middleware.GetSchema(c)
	rangeType := c.QueryParam("range")
	if rangeType == "" {
		rangeType = "30"
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	result, err := h.service.GetProductRank(c.Request().Context(), schema, rangeType, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    5001,
			"message": "failed to get product rank",
		})
	}

	return c.JSON(http.StatusOK, result)
}
