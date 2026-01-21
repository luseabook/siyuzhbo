package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// StatisticHandler handles statistic-related requests
type StatisticHandler struct {
	service *service.StatisticService
}

// NewStatisticHandler creates a new statistic handler
func NewStatisticHandler(svc *service.StatisticService) *StatisticHandler {
	return &StatisticHandler{service: svc}
}

// GetProductStatistics returns product statistics
func (h *StatisticHandler) GetProductStatistics(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	stats, err := h.service.GetProductStatistics(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get product statistics: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}

// GetUserStatistics returns user statistics
func (h *StatisticHandler) GetUserStatistics(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days <= 0 {
		days = 7
	}

	stats, err := h.service.GetUserStatistics(c.Request().Context(), tenantSchema, days)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get user statistics: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}

// GetLiveStatistics returns live statistics
func (h *StatisticHandler) GetLiveStatistics(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days <= 0 {
		days = 7
	}

	stats, err := h.service.GetLiveStatistics(c.Request().Context(), tenantSchema, days)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get live statistics: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}

// GetSalesStatistics returns sales statistics
func (h *StatisticHandler) GetSalesStatistics(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days <= 0 {
		days = 7
	}

	stats, err := h.service.GetSalesStatistics(c.Request().Context(), tenantSchema, days)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get sales statistics: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}


// GetProductSalesRank returns product sales ranking
// GET /api/v1/operator/statistic/products/rank
func (h *StatisticHandler) GetProductSalesRank(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	rangeStr := c.QueryParam("range")
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 {
		limit = 10
	}

	// Convert range to days
	days := 30
	switch rangeStr {
	case "today":
		days = 1
	case "7":
		days = 7
	case "30":
		days = 30
	case "month":
		days = 30
	case "year":
		days = 365
	}

	stats, err := h.service.GetProductSalesRank(c.Request().Context(), tenantSchema, days, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get product sales rank: " + err.Error(),
		})
	}

	// Ensure we return an empty array instead of null
	if stats == nil {
		stats = []service.ProductRanking{}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}
