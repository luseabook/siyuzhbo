package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// PlaybackHandler handles playback HTTP requests
type PlaybackHandler struct {
	playbackService *service.PlaybackService
}

// NewPlaybackHandler creates a new PlaybackHandler
func NewPlaybackHandler(playbackService *service.PlaybackService) *PlaybackHandler {
	return &PlaybackHandler{playbackService: playbackService}
}

// Create creates a new playback
// POST /api/v1/operator/playbacks
// Requirements 18.1: Create playback record
func (h *PlaybackHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreatePlaybackRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.RoomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room_id is required")
	}

	playback, err := h.playbackService.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create playback: "+err.Error())
	}

	return c.JSON(http.StatusCreated, playback)
}

// GenerateForRoom generates playback for a room when live ends
// POST /api/v1/operator/rooms/:id/playback/generate
// Requirements 18.1: Auto-generate playback after live ends
func (h *PlaybackHandler) GenerateForRoom(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	playback, err := h.playbackService.GeneratePlaybackForRoom(c.Request().Context(), tenantID, roomID)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, playback)
}

// GetByID gets a playback by ID
// GET /api/v1/operator/playbacks/:id
func (h *PlaybackHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "playback ID is required")
	}

	playback, err := h.playbackService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrPlaybackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "playback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get playback")
	}

	return c.JSON(http.StatusOK, playback)
}

// GetByRoomID gets playback by room ID
// GET /api/v1/operator/rooms/:id/playback
func (h *PlaybackHandler) GetByRoomID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	playback, err := h.playbackService.GetByRoomID(c.Request().Context(), tenantID, roomID)
	if err != nil {
		if err == repository.ErrPlaybackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "playback not found for this room")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get playback")
	}

	return c.JSON(http.StatusOK, playback)
}

// Update updates a playback
// PUT /api/v1/operator/playbacks/:id
// Requirements 18.3: Edit playback title, cover, description
func (h *PlaybackHandler) Update(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "playback ID is required")
	}

	var req models.UpdatePlaybackRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	playback, err := h.playbackService.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrPlaybackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "playback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update playback")
	}

	return c.JSON(http.StatusOK, playback)
}

// UpdateStatus updates playback status (internal use by recording processor)
// PUT /api/v1/operator/playbacks/:id/status
func (h *PlaybackHandler) UpdateStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "playback ID is required")
	}

	var req models.UpdatePlaybackStatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Status == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "status is required")
	}

	if err := h.playbackService.UpdateStatus(c.Request().Context(), tenantID, id, &req); err != nil {
		if err == repository.ErrPlaybackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "playback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update playback status")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "playback status updated successfully"})
}

// Delete deletes a playback
// DELETE /api/v1/operator/playbacks/:id
// Requirements 18.4: Delete playback
func (h *PlaybackHandler) Delete(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "playback ID is required")
	}

	if err := h.playbackService.Delete(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrPlaybackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "playback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete playback")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "playback deleted successfully"})
}

// List lists playbacks with pagination
// GET /api/v1/operator/playbacks
// Requirements 18.2: View playback list with time, duration, view count
func (h *PlaybackHandler) List(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.PlaybackFilter{
		RoomID:     c.QueryParam("room_id"),
		Status:     models.PlaybackStatus(c.QueryParam("status")),
		Visibility: models.PlaybackVisibility(c.QueryParam("visibility")),
		Keyword:    c.QueryParam("keyword"),
		Page:       page,
		PerPage:    perPage,
	}

	result, err := h.playbackService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list playbacks")
	}

	return c.JSON(http.StatusOK, result)
}

// SetVisibility sets playback visibility
// POST /api/v1/operator/playbacks/:id/visibility
// Requirements 18.5: Set playback visibility (public, hidden, whitelist)
func (h *PlaybackHandler) SetVisibility(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "playback ID is required")
	}

	var req models.SetPlaybackVisibilityRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Visibility == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "visibility is required")
	}

	// Validate visibility value
	switch req.Visibility {
	case models.PlaybackVisibilityPublic, models.PlaybackVisibilityHidden, models.PlaybackVisibilityWhitelist:
		// Valid
	default:
		return echo.NewHTTPError(http.StatusBadRequest, "invalid visibility value")
	}

	if err := h.playbackService.SetVisibility(c.Request().Context(), tenantID, id, req.Visibility); err != nil {
		if err == repository.ErrPlaybackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "playback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update visibility")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "visibility updated successfully"})
}

// GetStatistics gets playback statistics
// GET /api/v1/operator/playbacks/statistics
func (h *PlaybackHandler) GetStatistics(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	stats, err := h.playbackService.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get statistics")
	}

	return c.JSON(http.StatusOK, stats)
}

// UserList lists playbacks for user viewing
// GET /api/v1/user/live/playbacks
func (h *PlaybackHandler) UserList(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.PlaybackFilter{
		RoomID:  c.QueryParam("room_id"),
		Keyword: c.QueryParam("keyword"),
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.playbackService.UserListPlaybacks(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list playbacks")
	}

	return c.JSON(http.StatusOK, result)
}

// UserGetByID gets a playback for user viewing
// GET /api/v1/user/live/playbacks/:id
func (h *PlaybackHandler) UserGetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "playback ID is required")
	}

	playback, err := h.playbackService.UserGetPlayback(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrPlaybackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "playback not found")
		}
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	return c.JSON(http.StatusOK, playback)
}
