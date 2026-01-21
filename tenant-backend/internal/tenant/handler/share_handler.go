package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// ShareHandler handles share tracking HTTP requests
type ShareHandler struct {
	shareService *service.ShareService
}

// NewShareHandler creates a new ShareHandler
func NewShareHandler(shareService *service.ShareService) *ShareHandler {
	return &ShareHandler{shareService: shareService}
}

// ========== User Endpoints (for mini program) ==========

// RecordShare records a share action
// POST /api/v1/user/share/record
// Requirements 23.3: Record share behavior
func (h *ShareHandler) RecordShare(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	// Get user info from context (set by UserAuthMiddleware)
	userID := c.Get("user_id")
	if userID == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	// Get promoter ID - user must be a promoter to record shares
	promoterID := c.Get("promoter_id")
	if promoterID == nil || promoterID.(string) == "" {
		// Use user ID as promoter ID if not explicitly set
		promoterID = userID
	}

	var req models.RecordShareRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate request
	if req.ShareType == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "share_type is required")
	}
	if req.TargetID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "target_id is required")
	}
	if req.ShareChannel == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "share_channel is required")
	}

	record, err := h.shareService.RecordShare(c.Request().Context(), tenantID, promoterID.(string), &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to record share")
	}

	return c.JSON(http.StatusCreated, record)
}

// GetShareStats gets share statistics for current user
// GET /api/v1/user/promoter/share-stats
// Requirements 23.4: Share statistics for promoter
func (h *ShareHandler) GetShareStats(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	// Get user info from context
	userID := c.Get("user_id")
	if userID == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	// Get promoter ID
	promoterID := c.Get("promoter_id")
	if promoterID == nil || promoterID.(string) == "" {
		promoterID = userID
	}

	stats, err := h.shareService.GetShareStats(c.Request().Context(), tenantID, promoterID.(string))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get share stats")
	}

	return c.JSON(http.StatusOK, stats)
}

// ListUserShareRecords lists share records for current user
// GET /api/v1/user/promoter/share-records
func (h *ShareHandler) ListUserShareRecords(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	// Get user info from context
	userID := c.Get("user_id")
	if userID == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	// Get promoter ID
	promoterID := c.Get("promoter_id")
	if promoterID == nil || promoterID.(string) == "" {
		promoterID = userID
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.ShareRecordFilter{
		PromoterID:   promoterID.(string),
		ShareType:    models.ShareType(c.QueryParam("share_type")),
		ShareChannel: models.ShareChannel(c.QueryParam("share_channel")),
		Page:         page,
		PerPage:      perPage,
	}

	result, err := h.shareService.ListShareRecords(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list share records")
	}

	return c.JSON(http.StatusOK, result)
}

// ========== Operator Endpoints ==========

// ListShareRecords lists all share records for operators
// GET /api/v1/operator/share-records
func (h *ShareHandler) ListShareRecords(c echo.Context) error {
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

	filter := &models.ShareRecordFilter{
		PromoterID:   c.QueryParam("promoter_id"),
		ShareType:    models.ShareType(c.QueryParam("share_type")),
		TargetID:     c.QueryParam("target_id"),
		ShareChannel: models.ShareChannel(c.QueryParam("share_channel")),
		Page:         page,
		PerPage:      perPage,
	}

	result, err := h.shareService.ListShareRecords(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list share records")
	}

	return c.JSON(http.StatusOK, result)
}

// GetPromoterShareStats gets share statistics for a specific promoter
// GET /api/v1/operator/promoters/:id/share-stats
func (h *ShareHandler) GetPromoterShareStats(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	promoterID := c.Param("id")
	if promoterID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "promoter ID is required")
	}

	stats, err := h.shareService.GetShareStats(c.Request().Context(), tenantID, promoterID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get share stats")
	}

	return c.JSON(http.StatusOK, stats)
}
