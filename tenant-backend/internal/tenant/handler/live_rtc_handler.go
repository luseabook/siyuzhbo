package handler

import (
	"errors"
	"log"
	"net/http"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// LiveRTCHandler handles live RTC (连麦) HTTP requests
// Requirements 1.1, 2.1, 3.1, 4.1, 4.2, 4.3, 5.1, 6.1, 7.1, 7.2, 7.3
type LiveRTCHandler struct {
	rtcService *service.LiveRTCService
}

// NewLiveRTCHandler creates a new LiveRTCHandler
func NewLiveRTCHandler(rtcService *service.LiveRTCService) *LiveRTCHandler {
	return &LiveRTCHandler{
		rtcService: rtcService,
	}
}

// ========== 主播端 API (Operator APIs) ==========

// EnableRTC enables RTC for a live room
// POST /api/v1/operator/rooms/:id/rtc/enable
// Requirements 1.1, 1.3, 1.4, 1.5
func (h *LiveRTCHandler) EnableRTC(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get operator user ID from context (set by JWT middleware)
	operatorID := c.Get("operator_id")
	if operatorID == nil {
		operatorID = c.Get("user_id")
	}
	anchorUserID := ""
	if operatorID != nil {
		anchorUserID = operatorID.(string)
	}
	if anchorUserID == "" {
		anchorUserID = "operator" // Default for testing
	}

	var req models.EnableRTCRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate session type
	if req.SessionType == "" {
		req.SessionType = models.RTCSessionTypeOneToOne
	}

	session, err := h.rtcService.EnableRTC(c.Request().Context(), tenantID, roomID, anchorUserID, &req)
	if err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "RTC enabled successfully",
		"session": session,
	})
}

// DisableRTC disables RTC for a live room
// POST /api/v1/operator/rooms/:id/rtc/disable
// Requirements 1.2
func (h *LiveRTCHandler) DisableRTC(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	if err := h.rtcService.DisableRTC(c.Request().Context(), tenantID, roomID); err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "RTC disabled successfully",
	})
}

// GenerateInviteCode generates an invite code for RTC
// POST /api/v1/operator/rooms/:id/rtc/invite-code
// Requirements 2.1, 2.2, 2.4
func (h *LiveRTCHandler) GenerateInviteCode(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	response, err := h.rtcService.GenerateInviteCode(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, response)
}

// GetRTCRequests gets pending RTC requests for a room
// GET /api/v1/operator/rooms/:id/rtc/requests
// Requirements 3.1
func (h *LiveRTCHandler) GetRTCRequests(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	requests, err := h.rtcService.GetPendingRequests(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, models.RTCRequestListResponse{
		Total: len(requests),
		Data:  requests,
	})
}

// ProcessRequest processes an RTC request (approve or reject)
// POST /api/v1/operator/rooms/:id/rtc/requests/:requestId/process
// Requirements 3.2, 3.3
func (h *LiveRTCHandler) ProcessRequest(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	requestID := c.Param("requestId")
	if requestID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "request ID is required")
	}

	// Get operator user ID from context
	operatorID := c.Get("operator_id")
	if operatorID == nil {
		operatorID = c.Get("user_id")
	}
	anchorUserID := ""
	if operatorID != nil {
		anchorUserID = operatorID.(string)
	}

	var req models.ProcessRequestRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Action != "approve" && req.Action != "reject" {
		return echo.NewHTTPError(http.StatusBadRequest, "action must be 'approve' or 'reject'")
	}

	tokenResponse, err := h.rtcService.ProcessRequest(c.Request().Context(), tenantID, roomID, requestID, anchorUserID, req.Action, req.RejectReason)
	if err != nil {
		return h.handleRTCError(err)
	}

	response := map[string]interface{}{
		"message": "Request processed successfully",
		"action":  req.Action,
	}
	if tokenResponse != nil {
		response["token_info"] = tokenResponse
	}

	return c.JSON(http.StatusOK, response)
}

// KickUser kicks a user from RTC session
// POST /api/v1/operator/rooms/:id/rtc/kick
// Requirements 4.2
func (h *LiveRTCHandler) KickUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.KickUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.UserID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "user_id is required")
	}

	if err := h.rtcService.KickUser(c.Request().Context(), tenantID, roomID, req.UserID); err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "User kicked successfully",
	})
}

// MuteUser mutes or unmutes a user in RTC session
// POST /api/v1/operator/rooms/:id/rtc/mute
// Requirements 4.1
func (h *LiveRTCHandler) MuteUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.MuteUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.UserID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "user_id is required")
	}

	if err := h.rtcService.MuteUser(c.Request().Context(), tenantID, roomID, req.UserID, req.Mute); err != nil {
		return h.handleRTCError(err)
	}

	action := "muted"
	if !req.Mute {
		action = "unmuted"
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "User " + action + " successfully",
	})
}

// EndRTC ends all RTC connections in a session
// POST /api/v1/operator/rooms/:id/rtc/end
// Requirements 4.3
func (h *LiveRTCHandler) EndRTC(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	if err := h.rtcService.EndRTC(c.Request().Context(), tenantID, roomID); err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "RTC session ended successfully",
	})
}

// GetRTCStatus gets the current RTC status for a room
// GET /api/v1/operator/rooms/:id/rtc/status
// Requirements 1.1, 3.1, 4.4
func (h *LiveRTCHandler) GetRTCStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	status, err := h.rtcService.GetRTCStatus(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, status)
}


// ========== 观众端 API (User APIs) ==========

// ApplyRTC allows a viewer to apply for RTC
// POST /api/v1/user/live/rooms/:id/rtc/apply
// Requirements 5.1
func (h *LiveRTCHandler) ApplyRTC(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user ID from context (set by UserAuthMiddleware)
	userID := c.Get("user_id")
	if userID == nil || userID.(string) == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user authentication required")
	}

	response, err := h.rtcService.ApplyRTC(c.Request().Context(), tenantID, roomID, userID.(string))
	if err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, response)
}

// JoinByCode allows a viewer to join RTC using an invite code
// POST /api/v1/user/live/rooms/:id/rtc/join-by-code
// Requirements 6.1, 6.2, 6.3
func (h *LiveRTCHandler) JoinByCode(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user ID from context
	userID := c.Get("user_id")
	if userID == nil || userID.(string) == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user authentication required")
	}

	var req models.JoinByCodeRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.InviteCode == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "invite_code is required")
	}

	tokenResponse, err := h.rtcService.JoinByCode(c.Request().Context(), tenantID, roomID, userID.(string), req.InviteCode)
	if err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":    "Joined RTC successfully",
		"token_info": tokenResponse,
	})
}

// CancelApply cancels a pending RTC application
// POST /api/v1/user/live/rooms/:id/rtc/cancel
// Requirements 5.3
func (h *LiveRTCHandler) CancelApply(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user ID from context
	userID := c.Get("user_id")
	if userID == nil || userID.(string) == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user authentication required")
	}

	if err := h.rtcService.CancelApply(c.Request().Context(), tenantID, roomID, userID.(string)); err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Application cancelled successfully",
	})
}

// GetRTCToken gets RTC token for a connected user
// GET /api/v1/user/live/rooms/:id/rtc/token
// Requirements 3.2, 6.1
func (h *LiveRTCHandler) GetRTCToken(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user ID from context
	userID := c.Get("user_id")
	if userID == nil || userID.(string) == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user authentication required")
	}

	tokenResponse, err := h.rtcService.GenerateRTCToken(c.Request().Context(), tenantID, roomID, userID.(string))
	if err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, tokenResponse)
}

// LeaveRTC allows a participant to leave the RTC session
// POST /api/v1/user/live/rooms/:id/rtc/leave
// Requirements 7.3
func (h *LiveRTCHandler) LeaveRTC(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user ID from context
	userID := c.Get("user_id")
	if userID == nil || userID.(string) == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user authentication required")
	}

	if err := h.rtcService.LeaveRTC(c.Request().Context(), tenantID, roomID, userID.(string)); err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Left RTC successfully",
	})
}

// UpdateMedia updates a participant's media status (video/audio)
// POST /api/v1/user/live/rooms/:id/rtc/media
// Requirements 7.1, 7.2
func (h *LiveRTCHandler) UpdateMedia(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user ID from context
	userID := c.Get("user_id")
	if userID == nil || userID.(string) == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user authentication required")
	}

	var req models.MediaControlRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.rtcService.UpdateMedia(c.Request().Context(), tenantID, roomID, userID.(string), req.VideoEnabled, req.AudioEnabled); err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Media status updated successfully",
	})
}

// UserGetRTCStatus gets the current RTC status for a room (user endpoint)
// GET /api/v1/user/live/rooms/:id/rtc/status
func (h *LiveRTCHandler) UserGetRTCStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	status, err := h.rtcService.GetRTCStatus(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return h.handleRTCError(err)
	}

	return c.JSON(http.StatusOK, status)
}

// ========== Error Handling ==========

// handleRTCError converts service errors to HTTP errors
func (h *LiveRTCHandler) handleRTCError(err error) error {
	// Log the actual error for debugging
	log.Printf("[RTC Error] %v", err)
	
	switch {
	case errors.Is(err, service.ErrRTCRoomNotLive):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "ROOM_NOT_LIVE",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCAlreadyEnabled):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "RTC_ALREADY_ENABLED",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCNotEnabled):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "RTC_NOT_ENABLED",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCInvalidSessionType):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "INVALID_SESSION_TYPE",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCMaxParticipants):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "MAX_PARTICIPANTS_EXCEEDED",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCInvalidInviteCode):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "INVALID_INVITE_CODE",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCInviteCodeExpired):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "INVITE_CODE_EXPIRED",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCUserNotInSession):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "USER_NOT_IN_SESSION",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCAlreadyInRTC):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "ALREADY_IN_RTC",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCRequestNotFound):
		return echo.NewHTTPError(http.StatusNotFound, map[string]string{
			"code":    "REQUEST_NOT_FOUND",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCRequestExpired):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "REQUEST_EXPIRED",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCRequestAlreadyProcessed):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "REQUEST_ALREADY_PROCESSED",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCSessionFull):
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{
			"code":    "SESSION_FULL",
			"message": err.Error(),
		})
	case errors.Is(err, service.ErrRTCNotAvailable):
		return echo.NewHTTPError(http.StatusServiceUnavailable, map[string]string{
			"code":    "RTC_NOT_AVAILABLE",
			"message": err.Error(),
		})
	default:
		// Log detailed error for debugging
		log.Printf("[RTC Internal Error] Unhandled error: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, map[string]string{
			"code":    "INTERNAL_ERROR",
			"message": "An internal error occurred",
			"detail":  err.Error(),
		})
	}
}
