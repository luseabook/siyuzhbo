package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"
	"live-commerce-tenant/pkg/websocket"
)

// RedPacketHandler handles red packet HTTP requests
type RedPacketHandler struct {
	service *service.RedPacketService
	wsHub   *websocket.Hub
}

// NewRedPacketHandler creates a new red packet handler
func NewRedPacketHandler(service *service.RedPacketService, wsHub *websocket.Hub) *RedPacketHandler {
	return &RedPacketHandler{
		service: service,
		wsHub:   wsHub,
	}
}

// Create creates a new red packet
// POST /api/v1/operator/red-packets
func (h *RedPacketHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	var req models.CreateRedPacketRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	packet, err := h.service.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, packet)
}

// List lists red packets
// GET /api/v1/operator/red-packets
func (h *RedPacketHandler) List(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	var req models.ListRedPacketRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}

	result, err := h.service.List(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, result)
}

// GetByID gets a red packet by ID
// GET /api/v1/operator/red-packets/:id
func (h *RedPacketHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	id := c.Param("id")
	packet, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "red packet not found")
	}

	return c.JSON(http.StatusOK, packet)
}

// Delete deletes a red packet
// DELETE /api/v1/operator/red-packets/:id
func (h *RedPacketHandler) Delete(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	id := c.Param("id")
	err := h.service.Delete(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.NoContent(http.StatusNoContent)
}

// Send sends a red packet to a live room
// POST /api/v1/operator/rooms/:roomId/red-packets/:packetId/send
func (h *RedPacketHandler) Send(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	roomID := c.Param("roomId")
	packetID := c.Param("packetId")

	err := h.service.Send(c.Request().Context(), tenantID, roomID, packetID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// 通过 WebSocket 推送红包消息到直播间
	if h.wsHub != nil {
		packet, _ := h.service.GetByID(c.Request().Context(), tenantID, packetID)
		if packet != nil {
			// 从红包配置读取倒计时，默认10秒
			countdown := packet.Countdown
			if countdown <= 0 {
				countdown = 10
			}
			h.wsHub.BroadcastToRoom(tenantID, roomID, "red_packet", map[string]interface{}{
				"id":              packet.ID,
				"red_packet_type": packet.Type, // 红包类型：normal/rain/timed
				"total_amount":    packet.TotalAmount,
				"total_num":       packet.TotalNum,
				"name":            packet.Name,
				"countdown":       countdown, // 从红包配置读取倒计时
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "red packet sent"})
}

// ScheduleSend schedules a red packet to be sent
// POST /api/v1/operator/rooms/:roomId/red-packets/:packetId/schedule
func (h *RedPacketHandler) ScheduleSend(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	roomID := c.Param("roomId")
	packetID := c.Param("packetId")

	var req struct {
		ScheduledAt *time.Time `json:"scheduled_at"`
	}
	// 允许空 body，不强制要求 scheduled_at
	_ = c.Bind(&req)

	// 如果没有指定时间或时间为空，立即发送
	if req.ScheduledAt == nil || req.ScheduledAt.IsZero() {
		// 立即发送红包
		err := h.service.Send(c.Request().Context(), tenantID, roomID, packetID)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}

		// 通过 WebSocket 推送红包消息到直播间
		if h.wsHub != nil {
			packet, _ := h.service.GetByID(c.Request().Context(), tenantID, packetID)
			if packet != nil {
				countdown := packet.Countdown
				if countdown <= 0 {
					countdown = 10
				}
				h.wsHub.BroadcastToRoom(tenantID, roomID, "red_packet", map[string]interface{}{
					"id":              packet.ID,
					"red_packet_type": packet.Type,
					"total_amount":    packet.TotalAmount,
					"total_num":       packet.TotalNum,
					"name":            packet.Name,
					"countdown":       countdown,
				})
			}
		}

		return c.JSON(http.StatusOK, map[string]string{"message": "red packet sent"})
	}

	// 定时发送
	err := h.service.ScheduleSend(c.Request().Context(), tenantID, roomID, packetID, *req.ScheduledAt)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "red packet scheduled"})
}

// GetClaimHistory gets claim history for a red packet
// GET /api/v1/operator/red-packets/:id/claims
// GET /api/v1/operator/red-packets/:id/records
func (h *RedPacketHandler) GetClaimHistory(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	id := c.Param("id")
	
	// Parse pagination params
	page := 1
	perPage := 20
	if p := c.QueryParam("page"); p != "" {
		if v, err := parseInt(p); err == nil && v > 0 {
			page = v
		}
	}
	if pp := c.QueryParam("per_page"); pp != "" {
		if v, err := parseInt(pp); err == nil && v > 0 {
			perPage = v
		}
	}
	
	claims, err := h.service.GetClaimHistory(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// Apply pagination
	total := len(claims)
	start := (page - 1) * perPage
	end := start + perPage
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	
	pagedClaims := claims
	if start < total {
		pagedClaims = claims[start:end]
	} else {
		pagedClaims = []*models.RedPacketClaim{}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"total":    total,
		"page":     page,
		"per_page": perPage,
		"data":     pagedClaims,
	})
}

// parseInt helper function
func parseInt(s string) (int, error) {
	var v int
	_, err := fmt.Sscanf(s, "%d", &v)
	return v, err
}

// GetStatistics gets red packet statistics
// GET /api/v1/operator/red-packets/statistics
func (h *RedPacketHandler) GetStatistics(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, stats)
}

// UserGetActiveRedPackets gets active red packets for a room (for H5 users)
// GET /api/v1/user/live/rooms/:id/red-packets
func (h *RedPacketHandler) UserGetActiveRedPackets(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room id is required")
	}

	packets, err := h.service.GetActiveByRoomID(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": packets,
	})
}

// UserClaimRedPacket claims a red packet (for H5 users)
// POST /api/v1/user/live/rooms/:id/red-packets/:packetId/claim
func (h *RedPacketHandler) UserClaimRedPacket(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	packetID := c.Param("packetId")
	if packetID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "packet id is required")
	}

	// Get member ID from context (set by UserAuthMiddleware)
	memberID := middleware.GetUserID(c)
	if memberID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	// Get openID for WeChat transfer (optional)
	openID := c.QueryParam("open_id")

	result, err := h.service.Claim(c.Request().Context(), tenantID, packetID, memberID, openID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, result)
}

// UserGetRedPacketInfo gets red packet info (for H5 users)
// GET /api/v1/user/red-packets/:id
func (h *RedPacketHandler) UserGetRedPacketInfo(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	id := c.Param("id")
	packet, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "red packet not found")
	}

	// Return limited info for users
	return c.JSON(http.StatusOK, map[string]interface{}{
		"id":            packet.ID,
		"name":          packet.Name,
		"type":          packet.Type,
		"cashout_type":  packet.CashoutType,
		"total_amount":  packet.TotalAmount,
		"total_num":     packet.TotalNum,
		"remain_num":    packet.RemainNum,
		"status":        packet.Status,
		"claimed_count": packet.TotalNum - packet.RemainNum,
	})
}

// UserGetBalance gets user's red packet balance
// GET /api/v1/user/red-packets/balance
func (h *RedPacketHandler) UserGetBalance(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	memberID := middleware.GetUserID(c)
	if memberID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	balance, err := h.service.GetUserBalance(c.Request().Context(), tenantID, memberID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, balance)
}

// UserGetRecords gets user's red packet claim records
// GET /api/v1/user/red-packets/records
func (h *RedPacketHandler) UserGetRecords(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "tenant not found")
	}

	memberID := middleware.GetUserID(c)
	if memberID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	// Parse pagination params
	page := 1
	perPage := 10
	if p := c.QueryParam("page"); p != "" {
		if v, err := parseInt(p); err == nil && v > 0 {
			page = v
		}
	}
	if pp := c.QueryParam("per_page"); pp != "" {
		if v, err := parseInt(pp); err == nil && v > 0 {
			perPage = v
		}
	}

	records, err := h.service.GetUserClaimRecords(c.Request().Context(), tenantID, memberID, page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, records)
}
