package handler

import (
	"net/http"
	"strconv"
	"time"

	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// LivePushDataHandler handles live push data requests
type LivePushDataHandler struct {
	svc *service.LivePushDataService
}

// NewLivePushDataHandler creates a new LivePushDataHandler
func NewLivePushDataHandler(svc *service.LivePushDataService) *LivePushDataHandler {
	return &LivePushDataHandler{svc: svc}
}

// List returns push data list with pagination
func (h *LivePushDataHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	filter := &service.PushDataFilter{
		TenantID: c.QueryParam("tenant_id"),
		RoomName: c.QueryParam("room_name"),
		Page:     page,
		PageSize: pageSize,
	}

	// Parse date range
	if startDate := c.QueryParam("start_date"); startDate != "" {
		if t, err := time.Parse("2006-01-02", startDate); err == nil {
			filter.StartTime = t.Unix()
		}
	}
	if endDate := c.QueryParam("end_date"); endDate != "" {
		if t, err := time.Parse("2006-01-02", endDate); err == nil {
			filter.EndTime = t.Add(24*time.Hour - time.Second).Unix()
		}
	}

	list, total, err := h.svc.List(c.Request().Context(), filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": "获取推流数据失败",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data": map[string]interface{}{
			"list":      list,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// GetStats returns push data statistics
func (h *LivePushDataHandler) GetStats(c echo.Context) error {
	tenantID := c.QueryParam("tenant_id")

	stats, err := h.svc.GetStats(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": "获取统计数据失败",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    stats,
	})
}
