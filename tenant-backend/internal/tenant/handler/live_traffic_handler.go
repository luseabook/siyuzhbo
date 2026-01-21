package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"
)

type LiveTrafficHandler struct {
	service *service.LiveTrafficService
}

func NewLiveTrafficHandler(svc *service.LiveTrafficService) *LiveTrafficHandler {
	return &LiveTrafficHandler{service: svc}
}

// List 获取流量日志列表
func (h *LiveTrafficHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page <= 0 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	if pageSize <= 0 {
		pageSize = 20
	}
	trafficType := c.QueryParam("type")
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")

	var startTime, endTime time.Time
	if startDate != "" {
		startTime, _ = time.Parse("2006-01-02", startDate)
	}
	if endDate != "" {
		endTime, _ = time.Parse("2006-01-02", endDate)
		endTime = endTime.Add(24*time.Hour - time.Second)
	}

	filter := &service.TrafficFilter{
		Type:      trafficType,
		StartTime: startTime,
		EndTime:   endTime,
		Page:      page,
		PageSize:  pageSize,
	}

	list, total, totalUsed, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"code": 1,
			"msg":  err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"msg":  "success",
		"data": map[string]interface{}{
			"list":       list,
			"total":      total,
			"total_used": totalUsed,
		},
	})
}

// GetTrafficInfo 获取流量概览
func (h *LiveTrafficHandler) GetTrafficInfo(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	info, err := h.service.GetTrafficInfo(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"code": 1,
			"msg":  err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"msg":  "success",
		"data": info,
	})
}
