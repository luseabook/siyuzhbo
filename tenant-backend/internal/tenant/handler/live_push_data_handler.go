package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"
)

type LivePushDataHandler struct {
	service *service.LivePushDataService
}

func NewLivePushDataHandler(svc *service.LivePushDataService) *LivePushDataHandler {
	return &LivePushDataHandler{service: svc}
}

// List 获取推流数据列表
// Requirements: 5.1, 9.1 - 展示推流流量、播放流量列
func (h *LivePushDataHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page <= 0 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	if pageSize <= 0 {
		pageSize = 20
	}
	roomName := c.QueryParam("room_name")
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")

	var startTime, endTime int64
	if startDate != "" {
		t, _ := time.Parse("2006-01-02", startDate)
		startTime = t.Unix()
	}
	if endDate != "" {
		t, _ := time.Parse("2006-01-02", endDate)
		endTime = t.Add(24*time.Hour - time.Second).Unix()
	}

	filter := &service.PushDataFilter{
		RoomName:  roomName,
		StartTime: startTime,
		EndTime:   endTime,
		Page:      page,
		PageSize:  pageSize,
	}

	list, total, err := h.service.List(c.Request().Context(), tenantID, filter)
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
			"list":  list,
			"total": total,
		},
	})
}

// GetByRoom 获取指定直播间的推流数据
func (h *LivePushDataHandler) GetByRoom(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	roomID := c.Param("roomId")

	list, err := h.service.GetByRoomID(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"code": 1,
			"msg":  err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"msg":  "success",
		"data": list,
	})
}

// GetDetail 获取推流日志详情（包含分协议流量）
// Requirements: 5.2, 9.2 - 展示分协议流量（RTMP/HLS/FLV）占比
func (h *LivePushDataHandler) GetDetail(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	pushLogID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"code": 1,
			"msg":  "invalid push log id",
		})
	}

	detail, err := h.service.GetDetail(c.Request().Context(), tenantID, pushLogID)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"code": 1,
			"msg":  err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"msg":  "success",
		"data": detail,
	})
}
