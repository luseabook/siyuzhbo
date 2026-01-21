package handler

import (
	"net/http"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// WatchRewardHandler handles watch reward HTTP requests
type WatchRewardHandler struct {
	service *service.WatchRewardService
}

// NewWatchRewardHandler creates a new watch reward handler
func NewWatchRewardHandler(service *service.WatchRewardService) *WatchRewardHandler {
	return &WatchRewardHandler{service: service}
}

// Create creates a new watch reward
// POST /api/v1/operator/watch-rewards
// Requirements 13.1: Configure reward start time, end time, and amount
func (h *WatchRewardHandler) Create(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateWatchRewardRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	reward, err := h.service.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, reward)
}

// GetByID retrieves a watch reward by ID
// GET /api/v1/operator/watch-rewards/:id
func (h *WatchRewardHandler) GetByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	id := c.Param("id")

	reward, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "reward not found")
	}

	return c.JSON(http.StatusOK, reward)
}

// List retrieves watch rewards with filtering and pagination
// GET /api/v1/operator/watch-rewards
func (h *WatchRewardHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var filter models.WatchRewardFilter
	if err := c.Bind(&filter); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid filter parameters")
	}

	result, err := h.service.List(c.Request().Context(), tenantID, &filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, result)
}

// Update updates a watch reward
// PUT /api/v1/operator/watch-rewards/:id
func (h *WatchRewardHandler) Update(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	id := c.Param("id")

	var req models.UpdateWatchRewardRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	reward, err := h.service.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, reward)
}

// Delete deletes a watch reward
// DELETE /api/v1/operator/watch-rewards/:id
func (h *WatchRewardHandler) Delete(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	id := c.Param("id")

	if err := h.service.Delete(c.Request().Context(), tenantID, id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "reward deleted successfully"})
}

// Activate activates a watch reward
// POST /api/v1/operator/watch-rewards/:id/activate
func (h *WatchRewardHandler) Activate(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	id := c.Param("id")

	reward, err := h.service.Activate(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, reward)
}

// Pause pauses a watch reward
// POST /api/v1/operator/watch-rewards/:id/pause
func (h *WatchRewardHandler) Pause(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	id := c.Param("id")

	reward, err := h.service.Pause(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, reward)
}

// End ends a watch reward
// POST /api/v1/operator/watch-rewards/:id/end
func (h *WatchRewardHandler) End(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	id := c.Param("id")

	reward, err := h.service.End(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, reward)
}

// GetStatistics retrieves statistics for a watch reward
// GET /api/v1/operator/watch-rewards/:id/statistics
func (h *WatchRewardHandler) GetStatistics(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	id := c.Param("id")

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, stats)
}

// ListRecords retrieves watch reward records with filtering
// GET /api/v1/operator/watch-rewards/:id/records
// Requirements 13.5, 13.6: Query participation and claim details
func (h *WatchRewardHandler) ListRecords(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	rewardID := c.Param("id")

	var filter models.WatchRewardRecordFilter
	if err := c.Bind(&filter); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid filter parameters")
	}
	filter.RewardID = rewardID

	result, err := h.service.ListRecords(c.Request().Context(), tenantID, &filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, result)
}

// ListParticipants retrieves participants for a watch reward
// GET /api/v1/operator/watch-rewards/:id/participants
// Requirements 13.5: Show participating users list and participation time
func (h *WatchRewardHandler) ListParticipants(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	rewardID := c.Param("id")

	var filter models.WatchRewardRecordFilter
	if err := c.Bind(&filter); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid filter parameters")
	}
	filter.RewardID = rewardID

	result, err := h.service.ListRecords(c.Request().Context(), tenantID, &filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, result)
}

// ListClaimed retrieves claimed records for a watch reward
// GET /api/v1/operator/watch-rewards/:id/claimed
// Requirements 13.6: Show claimed users list, amount, and time
func (h *WatchRewardHandler) ListClaimed(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	rewardID := c.Param("id")

	var filter models.WatchRewardRecordFilter
	if err := c.Bind(&filter); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid filter parameters")
	}
	filter.RewardID = rewardID
	filter.Status = models.WatchRewardRecordStatusClaimed

	result, err := h.service.ListRecords(c.Request().Context(), tenantID, &filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, result)
}

// GetByRoomID retrieves active watch rewards for a room
// GET /api/v1/operator/rooms/:id/watch-rewards
func (h *WatchRewardHandler) GetByRoomID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	roomID := c.Param("id")

	rewards, err := h.service.GetByRoomID(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, rewards)
}

// === User-facing endpoints ===

// UserGetActiveRewards retrieves active rewards for a room (user view)
// GET /api/v1/user/live/rooms/:id/rewards
func (h *WatchRewardHandler) UserGetActiveRewards(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}
	roomID := c.Param("id")

	rewards, err := h.service.GetActiveRewardsForRoom(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, rewards)
}

// UserJoinReward allows a user to join a watch reward
// POST /api/v1/user/live/rooms/:id/rewards/:rewardId/join
// Requirements 13.3: User participation in watch rewards
func (h *WatchRewardHandler) UserJoinReward(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	if tenantID == "" || memberID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
	}
	rewardID := c.Param("rewardId")

	record, err := h.service.JoinReward(c.Request().Context(), tenantID, memberID, rewardID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, record)
}

// UserUpdateWatchDuration updates user's watch duration
// POST /api/v1/user/live/rooms/:id/rewards/:rewardId/duration
func (h *WatchRewardHandler) UserUpdateWatchDuration(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	if tenantID == "" || memberID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
	}
	rewardID := c.Param("rewardId")

	var req models.UpdateWatchDurationRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	record, err := h.service.UpdateWatchDuration(c.Request().Context(), tenantID, memberID, rewardID, req.WatchDuration)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, record)
}

// UserClaimReward allows a user to claim their reward
// POST /api/v1/user/live/rooms/:id/rewards/:rewardId/claim
// Requirements 13.3: Automatically distribute reward to user account
func (h *WatchRewardHandler) UserClaimReward(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	if tenantID == "" || memberID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
	}
	rewardID := c.Param("rewardId")

	record, err := h.service.ClaimReward(c.Request().Context(), tenantID, memberID, rewardID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, record)
}

// UserGetRewardStatus retrieves user's reward status
// GET /api/v1/user/live/rooms/:id/rewards/:rewardId/status
func (h *WatchRewardHandler) UserGetRewardStatus(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	if tenantID == "" || memberID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
	}
	rewardID := c.Param("rewardId")

	record, err := h.service.GetUserRecord(c.Request().Context(), tenantID, memberID, rewardID)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "record not found")
	}

	return c.JSON(http.StatusOK, record)
}
