package handler

import (
	"context"
	"errors"
	"net/http"
	neturl "net/url"
	"strconv"
	"strings"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

var errInvalidExternalProductURL = errors.New("external product url must be a valid https url")

// LiveRoomHandler handles live room HTTP requests
type LiveRoomHandler struct {
	liveRoomService             *service.LiveRoomService
	pushStreamService           *service.PushStreamService
	externalProductStateService *service.LiveRoomExternalProductStateService
}

// NewLiveRoomHandler creates a new LiveRoomHandler
func NewLiveRoomHandler(
	liveRoomService *service.LiveRoomService,
	pushStreamService *service.PushStreamService,
	externalProductStateService *service.LiveRoomExternalProductStateService,
) *LiveRoomHandler {
	return &LiveRoomHandler{
		liveRoomService:             liveRoomService,
		pushStreamService:           pushStreamService,
		externalProductStateService: externalProductStateService,
	}
}

// Create creates a new live room
// POST /api/v1/operator/rooms
// Requirements 11.1: Create live room (auto-approved)
func (h *LiveRoomHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateRoomRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room name is required")
	}
	if req.Type == "" {
		req.Type = models.LiveRoomTypeVideo
	}
	if req.DisplayMode == "" {
		req.DisplayMode = models.LiveRoomDisplayVertical
	}
	if req.ViewMode == "" {
		req.ViewMode = models.LiveRoomViewFree
	}

	// Validate view mode and password
	if req.ViewMode == models.LiveRoomViewPassword && req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "password is required for password-protected rooms")
	}

	room, err := h.liveRoomService.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrLiveRoomAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "live room with this name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create live room")
	}

	// Auto-generate push URL for the new room
	var pushURLInfo *models.PushURLInfo
	if h.pushStreamService != nil {
		pushURLInfo, err = h.pushStreamService.RequestPushURL(c.Request().Context(), tenantID, room.ID)
		if err != nil {
			// Check for specific errors that should fail room creation
			switch err {
			case service.ErrInsufficientTraffic:
				// Delete the created room since we can't get push URL
				h.liveRoomService.Delete(c.Request().Context(), tenantID, room.ID)
				return echo.NewHTTPError(http.StatusPaymentRequired, "流量不足，请联系管理员充值")
			case service.ErrInsufficientBalance:
				h.liveRoomService.Delete(c.Request().Context(), tenantID, room.ID)
				return echo.NewHTTPError(http.StatusPaymentRequired, "预付费余额不足，请联系管理员充值")
			case service.ErrPushDisabled:
				h.liveRoomService.Delete(c.Request().Context(), tenantID, room.ID)
				return echo.NewHTTPError(http.StatusForbidden, "推流权限已被禁用，请联系管理员")
			default:
				// For other errors, log but don't fail room creation
				c.Logger().Warnf("Failed to auto-generate push URL for room %s: %v", room.ID, err)
			}
		}
	}

	// Return room with push URL info if available
	if pushURLInfo != nil {
		return c.JSON(http.StatusCreated, map[string]interface{}{
			"room":     room,
			"push_url": pushURLInfo,
		})
	}

	return c.JSON(http.StatusCreated, room)
}

// GetByID gets a live room by ID
// GET /api/v1/operator/rooms/:id
func (h *LiveRoomHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	room, err := h.liveRoomService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get live room")
	}

	if err := h.attachExternalProduct(c.Request().Context(), tenantID, room); err != nil {
		c.Logger().Warnf("failed to load external product for room %s: %v", id, err)
	}

	return c.JSON(http.StatusOK, room)
}

// Update updates a live room
// PUT /api/v1/operator/rooms/:id
// Requirements 11.2: Update live room configuration
func (h *LiveRoomHandler) Update(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.UpdateRoomRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	room, err := h.liveRoomService.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update live room")
	}

	return c.JSON(http.StatusOK, room)
}

// Delete deletes a live room
// DELETE /api/v1/operator/rooms/:id
func (h *LiveRoomHandler) Delete(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	if err := h.liveRoomService.Delete(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete live room")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "live room deleted successfully"})
}

// List lists live rooms with pagination
// GET /api/v1/operator/rooms
func (h *LiveRoomHandler) List(c echo.Context) error {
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

	filter := &models.RoomFilter{
		Name:    c.QueryParam("name"),
		Status:  models.LiveRoomStatus(c.QueryParam("status")),
		Type:    models.LiveRoomType(c.QueryParam("type")),
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.liveRoomService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list live rooms")
	}

	return c.JSON(http.StatusOK, result)
}

// Copy copies a live room
// POST /api/v1/operator/rooms/:id/copy
// Requirements 11.2: Copy existing room configuration
func (h *LiveRoomHandler) Copy(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.CopyRoomRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "new room name is required")
	}

	room, err := h.liveRoomService.Copy(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "source live room not found")
		}
		if err == repository.ErrLiveRoomAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "live room with this name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to copy live room")
	}

	return c.JSON(http.StatusCreated, room)
}

// StartLive starts a live room
// POST /api/v1/operator/rooms/:id/start
func (h *LiveRoomHandler) StartLive(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	if err := h.liveRoomService.StartLive(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	if err := h.clearExternalProductState(c.Request().Context(), tenantID, id); err != nil {
		c.Logger().Warnf("failed to clear external product on live start for room %s: %v", id, err)
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "live room started successfully"})
}

// EndLive ends a live room
// POST /api/v1/operator/rooms/:id/end
func (h *LiveRoomHandler) EndLive(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	if err := h.liveRoomService.EndLive(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	if err := h.clearExternalProductState(c.Request().Context(), tenantID, id); err != nil {
		c.Logger().Warnf("failed to clear external product on live end for room %s: %v", id, err)
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "live room ended successfully"})
}

// GetExternalProduct gets the current external product card for a room.
func (h *LiveRoomHandler) GetExternalProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	product, err := h.getExternalProductState(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get external product")
	}
	if product == nil {
		return c.JSON(http.StatusOK, models.LiveRoomExternalProduct{})
	}

	return c.JSON(http.StatusOK, product)
}

// SetExternalProduct stores the current external product card for a room.
func (h *LiveRoomHandler) SetExternalProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.LiveRoomExternalProduct
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	req.URL = strings.TrimSpace(req.URL)
	req.Title = strings.TrimSpace(req.Title)
	req.Image = strings.TrimSpace(req.Image)
	req.Price = strings.TrimSpace(req.Price)

	if req.URL == "" || req.Title == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "external product url and title are required")
	}
	if err := validateExternalProductURL(req.URL); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, errInvalidExternalProductURL.Error())
	}

	if err := h.setExternalProductState(c.Request().Context(), tenantID, id, &req); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to save external product")
	}

	return c.JSON(http.StatusOK, req)
}

// ClearExternalProduct clears the current external product card for a room.
func (h *LiveRoomHandler) ClearExternalProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	if err := h.clearExternalProductState(c.Request().Context(), tenantID, id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to clear external product")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "external product cleared"})
}

func validateExternalProductURL(rawURL string) error {
	parsedURL, err := neturl.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil {
		return errInvalidExternalProductURL
	}
	if parsedURL.Scheme != "https" || parsedURL.Host == "" {
		return errInvalidExternalProductURL
	}

	return nil
}

// UpdateFeatures updates live room features
// PUT /api/v1/operator/rooms/:id/features
// Requirements 11.6, 11.7, 11.8: Feature switches configuration
func (h *LiveRoomHandler) UpdateFeatures(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.UpdateFeaturesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Features == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "features are required")
	}

	if err := h.liveRoomService.UpdateFeatures(c.Request().Context(), tenantID, id, req.Features); err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update features")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "features updated successfully"})
}

// UpdateMarquee updates live room marquee settings
// PUT /api/v1/operator/rooms/:id/marquee
// Requirements 11.9: Marquee configuration
func (h *LiveRoomHandler) UpdateMarquee(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.UpdateMarqueeRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Marquee == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "marquee settings are required")
	}

	if err := h.liveRoomService.UpdateMarquee(c.Request().Context(), tenantID, id, req.Marquee); err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update marquee")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "marquee updated successfully"})
}

// UpdateSignIn updates live room sign-in settings
// PUT /api/v1/operator/rooms/:id/sign-in
// Requirements 11.10: Sign-in configuration
func (h *LiveRoomHandler) UpdateSignIn(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.UpdateSignInRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.SignIn == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "sign-in settings are required")
	}

	if err := h.liveRoomService.UpdateSignIn(c.Request().Context(), tenantID, id, req.SignIn); err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update sign-in")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "sign-in settings updated successfully"})
}

// UpdateSensitiveWords updates live room sensitive words
// PUT /api/v1/operator/rooms/:id/sensitive-words
// Requirements 11.13: Sensitive words configuration
func (h *LiveRoomHandler) UpdateSensitiveWords(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.UpdateSensitiveWordsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.liveRoomService.UpdateSensitiveWords(c.Request().Context(), tenantID, id, req.SensitiveWords); err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update sensitive words")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "sensitive words updated successfully"})
}

// GenerateURLScheme generates a mini program URL scheme for the room
// POST /api/v1/operator/rooms/:id/scheme
// Requirements 33.1, 33.2: Mini program URL scheme generation
func (h *LiveRoomHandler) GenerateURLScheme(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get shop name from request or use default
	shopName := c.QueryParam("shop_name")
	if shopName == "" {
		shopName = "直播间"
	}

	scheme, err := h.liveRoomService.GenerateURLScheme(c.Request().Context(), tenantID, id, shopName)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to generate URL scheme")
	}

	return c.JSON(http.StatusOK, scheme)
}

// GetURLScheme gets the URL scheme for a room
// GET /api/v1/operator/rooms/:id/scheme
func (h *LiveRoomHandler) GetURLScheme(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	scheme, err := h.liveRoomService.GetURLScheme(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, scheme)
}

// SetVisibility sets room visibility
// POST /api/v1/operator/rooms/:id/visibility
func (h *LiveRoomHandler) SetVisibility(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req struct {
		Visible bool `json:"visible"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.liveRoomService.SetVisibility(c.Request().Context(), tenantID, id, req.Visible); err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update visibility")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "visibility updated successfully"})
}

// POST /api/v1/operator/rooms/:id/rts
func (h *LiveRoomHandler) SetRts(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req struct {
		UseRts bool `json:"use_rts"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.liveRoomService.SetRts(c.Request().Context(), tenantID, id, req.UseRts); err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update RTS setting")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "RTS setting updated successfully"})
}

// UserListRooms lists live rooms for user/H5 endpoints
// GET /api/v1/user/live/rooms
func (h *LiveRoomHandler) UserListRooms(c echo.Context) error {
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

	// Only show visible rooms to users
	filter := &models.RoomFilter{
		Name:    c.QueryParam("name"),
		Status:  models.LiveRoomStatus(c.QueryParam("status")),
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.liveRoomService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list live rooms")
	}

	// Filter out invisible rooms
	visibleRooms := []*models.LiveRoom{}
	for _, room := range result.Data {
		if room.IsVisible {
			visibleRooms = append(visibleRooms, room)
		}
	}
	result.Data = visibleRooms
	result.Total = int64(len(visibleRooms))

	return c.JSON(http.StatusOK, result)
}

// UserGetRoom gets a live room detail for user/H5 endpoints
// GET /api/v1/user/live/rooms/:id
func (h *LiveRoomHandler) UserGetRoom(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	room, err := h.liveRoomService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get live room")
	}

	// Check visibility
	if !room.IsVisible {
		return echo.NewHTTPError(http.StatusNotFound, "live room not found")
	}

	// Increment view count
	h.liveRoomService.IncrementViewCount(c.Request().Context(), tenantID, id)

	if err := h.attachExternalProduct(c.Request().Context(), tenantID, room); err != nil {
		c.Logger().Warnf("failed to load external product for room %s: %v", id, err)
	}

	return c.JSON(http.StatusOK, room)
}

func (h *LiveRoomHandler) attachExternalProduct(ctx context.Context, tenantID string, room *models.LiveRoom) error {
	if room == nil {
		return nil
	}

	product, err := h.getExternalProductState(ctx, tenantID, room.ID)
	if err != nil {
		return err
	}

	room.ExternalProduct = product
	return nil
}

func (h *LiveRoomHandler) getExternalProductState(ctx context.Context, tenantID, roomID string) (*models.LiveRoomExternalProduct, error) {
	if h.externalProductStateService == nil {
		return nil, nil
	}

	return h.externalProductStateService.Get(ctx, tenantID, roomID)
}

func (h *LiveRoomHandler) setExternalProductState(ctx context.Context, tenantID, roomID string, product *models.LiveRoomExternalProduct) error {
	if h.externalProductStateService == nil {
		return nil
	}

	return h.externalProductStateService.Set(ctx, tenantID, roomID, product)
}

func (h *LiveRoomHandler) clearExternalProductState(ctx context.Context, tenantID, roomID string) error {
	if h.externalProductStateService == nil {
		return nil
	}

	return h.externalProductStateService.Clear(ctx, tenantID, roomID)
}

// UserEnterRoom handles user entering a room
// POST /api/v1/user/live/rooms/:id/enter
func (h *LiveRoomHandler) UserEnterRoom(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	room, err := h.liveRoomService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get live room")
	}

	// Check view mode
	if room.ViewMode == models.LiveRoomViewPassword {
		var req struct {
			Password string `json:"password"`
		}
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
		}
		if req.Password != room.Password {
			return echo.NewHTTPError(http.StatusForbidden, "incorrect password")
		}
	}

	// Check whitelist for whitelist mode
	if room.ViewMode == models.LiveRoomViewWhitelist {
		userID := c.Get("user_id")
		if userID == nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "authentication required for whitelist rooms")
		}
		
		isWhitelisted, err := h.liveRoomService.CheckWhitelist(c.Request().Context(), tenantID, id, userID.(string))
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to check whitelist")
		}
		if !isWhitelisted {
			return echo.NewHTTPError(http.StatusForbidden, "you are not in the whitelist for this room")
		}
	}

	// Get play URL from push stream service
	var playURL, rtsURL string
	if h.pushStreamService != nil {
		pushInfo, err := h.pushStreamService.GetCachedPushURL(id)
		if err != nil {
			c.Logger().Warnf("Failed to get play URL for room %s: %v", id, err)
		} else if pushInfo != nil {
			playURL = pushInfo.PlayURL
			rtsURL = pushInfo.RtsURL
			c.Logger().Infof("Got play URL for room %s: %s", id, playURL)
		}
	} else {
		c.Logger().Warn("pushStreamService is nil")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":  "entered room successfully",
		"room":     room,
		"play_url": playURL,
		"rts_url":  rtsURL,
	})
}

// UserRenewPlayURL returns a freshly signed play URL so a viewer who is still
// watching does not lose playback when the previous signature expires.
// POST /api/v1/user/live/rooms/:id/play-url
func (h *LiveRoomHandler) UserRenewPlayURL(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	room, err := h.liveRoomService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrLiveRoomNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "live room not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get live room")
	}
	if room.Status != models.LiveRoomStatusLive && room.Status != models.LiveRoomStatusPushing {
		return echo.NewHTTPError(http.StatusConflict, "live room is not streaming")
	}

	if h.pushStreamService == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "push stream service unavailable")
	}

	info, err := h.pushStreamService.RenewPlayURL(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to renew play url")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"play_url":   info.PlayURL,
		"rts_url":    info.RtsURL,
		"expire_in":  info.ExpireIn,
		"expire_time": info.ExpireTime,
	})
}

// UserLikeRoom handles user liking a room
// POST /api/v1/user/live/rooms/:id/like
func (h *LiveRoomHandler) UserLikeRoom(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	if err := h.liveRoomService.IncrementLikeCount(c.Request().Context(), tenantID, id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to like room")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "liked successfully"})
}

// UserLeaveRoom handles user leaving a room
// POST /api/v1/user/live/rooms/:id/leave
func (h *LiveRoomHandler) UserLeaveRoom(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user info from context
	userID := c.Get("user_id")
	if userID == nil {
		userID = "anonymous"
	}

	// Decrement online count
	if err := h.liveRoomService.DecrementOnlineCount(c.Request().Context(), tenantID, id); err != nil {
		// Log error but don't fail the request
		// User should be able to leave even if count update fails
	}

	// Record leave event (for analytics)
	h.liveRoomService.RecordUserLeave(c.Request().Context(), tenantID, id, userID.(string))

	return c.JSON(http.StatusOK, map[string]string{"message": "left room successfully"})
}

// UserSendDanmaku handles user sending danmaku (bullet comment)
// POST /api/v1/user/live/rooms/:id/danmaku
func (h *LiveRoomHandler) UserSendDanmaku(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user info from context
	userID := c.Get("user_id")
	if userID == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	// Get user's nickname and avatar from database
	nickname, avatar := h.liveRoomService.GetUserInfo(c.Request().Context(), tenantID, userID.(string))

	var req models.SendDanmakuRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "danmaku content is required")
	}

	// Check if user is muted or banned
	canSend, reason := h.liveRoomService.CanUserSendDanmaku(c.Request().Context(), tenantID, roomID, userID.(string))
	if !canSend {
		return echo.NewHTTPError(http.StatusForbidden, reason)
	}

	// Send danmaku with sensitive word filtering
	danmaku, err := h.liveRoomService.SendDanmaku(c.Request().Context(), tenantID, roomID, &req, userID.(string), nickname, avatar)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to send danmaku")
	}

	return c.JSON(http.StatusCreated, danmaku)
}
