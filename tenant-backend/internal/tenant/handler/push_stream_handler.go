package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// PushStreamHandler handles push stream HTTP requests
// Implements Requirements 17.1-17.5
type PushStreamHandler struct {
	pushStreamService *service.PushStreamService
}

// NewPushStreamHandler creates a new PushStreamHandler
func NewPushStreamHandler(pushStreamService *service.PushStreamService) *PushStreamHandler {
	return &PushStreamHandler{pushStreamService: pushStreamService}
}

// RequestPushURL requests a push URL for a live room
// POST /api/v1/operator/rooms/:id/push-url
// Requirements 17.1, 17.2:
// - 17.1: Request push URL from admin system
// - 17.2: Display push URL and expiration time
func (h *PushStreamHandler) RequestPushURL(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	pushURLInfo, err := h.pushStreamService.RequestPushURL(c.Request().Context(), tenantID, roomID)
	if err != nil {
		switch err {
		case service.ErrRoomNotFound:
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		case service.ErrNotAuthenticated:
			return echo.NewHTTPError(http.StatusUnauthorized, "tenant not authenticated with admin system")
		case service.ErrServiceDegraded:
			return echo.NewHTTPError(http.StatusServiceUnavailable, "service is in degraded mode")
		case service.ErrPushDisabled:
			return echo.NewHTTPError(http.StatusForbidden, "push permission is disabled")
		case service.ErrInsufficientTraffic:
			return echo.NewHTTPError(http.StatusPaymentRequired, "insufficient traffic quota")
		case service.ErrInsufficientBalance:
			return echo.NewHTTPError(http.StatusPaymentRequired, "insufficient prepaid balance")
		case service.ErrPushURLRequestFailed:
			return echo.NewHTTPError(http.StatusBadGateway, "failed to request push URL from admin system")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}

	return c.JSON(http.StatusOK, pushURLInfo)
}

// GetPushURL gets the cached push URL for a live room
// GET /api/v1/operator/rooms/:id/push-url
// Requirements 17.2: Display push URL and expiration time
func (h *PushStreamHandler) GetPushURL(c echo.Context) error {
	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	pushURLInfo, err := h.pushStreamService.GetCachedPushURL(roomID)
	if err != nil {
		switch err {
		case service.ErrPushURLNotFound:
			return echo.NewHTTPError(http.StatusNotFound, "push URL not found, please request a new one")
		case service.ErrPushURLExpired:
			return echo.NewHTTPError(http.StatusGone, "push URL has expired, please refresh")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}

	return c.JSON(http.StatusOK, pushURLInfo)
}

// RefreshPushURL refreshes the push URL for a live room
// POST /api/v1/operator/rooms/:id/push-url/refresh
// Requirements 17.3: Push URL refresh when expiring
func (h *PushStreamHandler) RefreshPushURL(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	pushURLInfo, err := h.pushStreamService.RefreshPushURL(c.Request().Context(), tenantID, roomID)
	if err != nil {
		switch err {
		case service.ErrRoomNotFound:
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		case service.ErrNotAuthenticated:
			return echo.NewHTTPError(http.StatusUnauthorized, "tenant not authenticated with admin system")
		case service.ErrServiceDegraded:
			return echo.NewHTTPError(http.StatusServiceUnavailable, "service is in degraded mode")
		case service.ErrPushDisabled:
			return echo.NewHTTPError(http.StatusForbidden, "push permission is disabled")
		case service.ErrInsufficientTraffic:
			return echo.NewHTTPError(http.StatusPaymentRequired, "insufficient traffic quota")
		case service.ErrInsufficientBalance:
			return echo.NewHTTPError(http.StatusPaymentRequired, "insufficient prepaid balance")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}

	return c.JSON(http.StatusOK, pushURLInfo)
}

// CheckPushURLExpiry checks push URL expiry status
// GET /api/v1/operator/rooms/:id/push-url/expiry
// Requirements 17.3: Push URL expiry warning (5 minutes before)
func (h *PushStreamHandler) CheckPushURLExpiry(c echo.Context) error {
	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	status := h.pushStreamService.CheckPushURLExpiry(roomID)
	return c.JSON(http.StatusOK, status)
}


// StartStreamMonitoring starts stream status monitoring for a room
// POST /api/v1/operator/rooms/:id/stream/monitor/start
// Requirements 17.4: Stream status monitoring every 30 seconds
func (h *PushStreamHandler) StartStreamMonitoring(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	if err := h.pushStreamService.StartStreamMonitoring(c.Request().Context(), tenantID, roomID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "stream monitoring started",
		"room_id": roomID,
	})
}

// StopStreamMonitoring stops stream status monitoring for a room
// POST /api/v1/operator/rooms/:id/stream/monitor/stop
func (h *PushStreamHandler) StopStreamMonitoring(c echo.Context) error {
	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	h.pushStreamService.StopStreamMonitoring(roomID)

	return c.JSON(http.StatusOK, map[string]string{
		"message": "stream monitoring stopped",
		"room_id": roomID,
	})
}

// GetStreamStatus gets the current stream status for a room
// GET /api/v1/operator/rooms/:id/stream/status
// Requirements 17.4: Check stream status
func (h *PushStreamHandler) GetStreamStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	status, err := h.pushStreamService.GetStreamStatus(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	return c.JSON(http.StatusOK, status)
}

// ReportStreamMetrics reports stream metrics (webhook from streaming service)
// POST /api/v1/operator/rooms/:id/stream/metrics
func (h *PushStreamHandler) ReportStreamMetrics(c echo.Context) error {
	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var metrics models.StreamMetrics
	if err := c.Bind(&metrics); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	h.pushStreamService.ReportStreamMetrics(roomID, &metrics)

	return c.JSON(http.StatusOK, map[string]string{
		"message": "metrics reported",
		"room_id": roomID,
	})
}

// GetPushURLLogs gets push URL logs for a room
// GET /api/v1/operator/rooms/:id/push-url/logs
// Requirements 17.5: View push URL generation records, usage records, traffic consumption
func (h *PushStreamHandler) GetPushURLLogs(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	logs, err := h.pushStreamService.GetPushURLLogs(c.Request().Context(), tenantID, roomID, page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, logs)
}
