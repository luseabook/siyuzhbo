package handler

import (
	"net/http"
	"strconv"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// MemberHandler handles member HTTP requests
type MemberHandler struct {
	memberService *service.MemberService
}

// NewMemberHandler creates a new MemberHandler
func NewMemberHandler(memberService *service.MemberService) *MemberHandler {
	return &MemberHandler{memberService: memberService}
}

// Create creates a new member
// POST /api/v1/operator/members
// Requirements 25.4: Manual member creation
func (h *MemberHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateMemberRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Nickname == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "nickname is required")
	}

	member, err := h.memberService.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrMemberAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "member with this phone already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create member")
	}

	return c.JSON(http.StatusCreated, member)
}

// GetByID gets a member by ID
// GET /api/v1/operator/members/:id
// Requirements 25.3: View member details
func (h *MemberHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	member, err := h.memberService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrMemberNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "member not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get member")
	}

	return c.JSON(http.StatusOK, member)
}

// Update updates a member
// PUT /api/v1/operator/members/:id
// Requirements 25.6: Update member information
func (h *MemberHandler) Update(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	var req models.UpdateMemberRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	member, err := h.memberService.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrMemberNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "member not found")
		}
		if err == repository.ErrMemberAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "member with this phone already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update member")
	}

	return c.JSON(http.StatusOK, member)
}

// Remove marks a member as removed
// DELETE /api/v1/operator/members/:id
// Requirements 25.7: Remove member
func (h *MemberHandler) Remove(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	if err := h.memberService.Remove(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrMemberNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "member not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to remove member")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "member removed successfully"})
}

// List lists members with pagination
// GET /api/v1/operator/members
// Requirements 25.1, 25.2: Member list with filtering and search
func (h *MemberHandler) List(c echo.Context) error {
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

	filter := &models.MemberFilter{
		MemberID:   c.QueryParam("member_id"), // 会员ID精确搜索
		Keyword:    c.QueryParam("keyword"),
		Level:      models.MemberLevel(c.QueryParam("level")),
		PromoterID: c.QueryParam("promoter_id"),
		Status:     c.QueryParam("status"),
		Page:       page,
		PerPage:    perPage,
	}

	// Parse date filters
	if startDate := c.QueryParam("start_date"); startDate != "" {
		if t, err := time.Parse("2006-01-02", startDate); err == nil {
			filter.StartDate = &t
		}
	}
	if endDate := c.QueryParam("end_date"); endDate != "" {
		if t, err := time.Parse("2006-01-02", endDate); err == nil {
			// Set to end of day
			t = t.Add(24*time.Hour - time.Second)
			filter.EndDate = &t
		}
	}

	result, err := h.memberService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list members")
	}

	return c.JSON(http.StatusOK, result)
}

// Import imports members from Excel data
// POST /api/v1/operator/members/import
// Requirements 25.5: Excel batch import
func (h *MemberHandler) Import(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.MemberImportRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Members) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "no members to import")
	}

	result, err := h.memberService.Import(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to import members")
	}

	return c.JSON(http.StatusOK, result)
}

// CalculateLevel calculates and updates member level
// POST /api/v1/operator/members/:id/calculate-level
// Requirements 25.8: Automatic level calculation
func (h *MemberHandler) CalculateLevel(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	member, err := h.memberService.CalculateLevel(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrMemberNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "member not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to calculate member level")
	}

	return c.JSON(http.StatusOK, member)
}

// AdjustLevel manually adjusts member level
// POST /api/v1/operator/members/:id/adjust-level
func (h *MemberHandler) AdjustLevel(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	var req models.AdjustLevelRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Level == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "level is required")
	}

	member, err := h.memberService.AdjustLevel(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrMemberNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "member not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to adjust member level")
	}

	return c.JSON(http.StatusOK, member)
}

// AdjustPoints adjusts member points balance
// POST /api/v1/operator/members/:id/adjust-points
func (h *MemberHandler) AdjustPoints(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	var req models.AdjustPointsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Action != "add" && req.Action != "deduct" {
		return echo.NewHTTPError(http.StatusBadRequest, "action must be 'add' or 'deduct'")
	}

	if req.Amount <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "amount must be greater than 0")
	}

	balance, err := h.memberService.AdjustPoints(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrMemberNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "member not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to adjust member points")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"balance": balance,
		"message": "points adjusted successfully",
	})
}

// RecalculateAllLevels recalculates levels for all members
// POST /api/v1/operator/members/recalculate-levels
// Requirements 25.8: Automatic level calculation
func (h *MemberHandler) RecalculateAllLevels(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	updated, err := h.memberService.RecalculateAllLevels(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to recalculate member levels")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "member levels recalculated",
		"updated": updated,
	})
}

// GetStatistics gets member statistics
// GET /api/v1/operator/members/statistics
func (h *MemberHandler) GetStatistics(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	stats, err := h.memberService.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get member statistics")
	}

	return c.JSON(http.StatusOK, stats)
}

// Search searches members by keyword
// GET /api/v1/operator/members/search
// Requirements 25.2: Search by nickname, member ID, phone
func (h *MemberHandler) Search(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	keyword := c.QueryParam("keyword")
	if keyword == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "keyword is required")
	}

	filter := &models.MemberFilter{
		Keyword: keyword,
		Page:    1,
		PerPage: 20,
	}

	result, err := h.memberService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to search members")
	}

	return c.JSON(http.StatusOK, result)
}


// Export exports members to Excel format
// GET /api/v1/operator/members/export
// Requirements 4.1, 4.2: Member export functionality
func (h *MemberHandler) Export(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	// Parse filter parameters
	filter := &models.MemberFilter{
		MemberID:   c.QueryParam("member_id"),
		Keyword:    c.QueryParam("keyword"),
		Level:      models.MemberLevel(c.QueryParam("level")),
		PromoterID: c.QueryParam("promoter_id"),
		Status:     c.QueryParam("status"),
		Page:       1,
		PerPage:    10000, // Export limit
	}

	// Parse date filters
	if startDate := c.QueryParam("start_date"); startDate != "" {
		if t, err := time.Parse("2006-01-02", startDate); err == nil {
			filter.StartDate = &t
		}
	}
	if endDate := c.QueryParam("end_date"); endDate != "" {
		if t, err := time.Parse("2006-01-02", endDate); err == nil {
			t = t.Add(24*time.Hour - time.Second)
			filter.EndDate = &t
		}
	}

	result, err := h.memberService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list members for export")
	}

	// Convert to export items
	// Requirements 4.2: Export fields - 会员ID、昵称、手机号、等级、余额、积分、注册时间、上级推荐人
	exportItems := make([]models.MemberExportItem, 0, len(result.Data))
	for _, m := range result.Data {
		item := models.MemberExportItem{
			MemberID:     m.ID,
			Nickname:     m.Nickname,
			Phone:        m.Phone,
			Level:        string(m.Level),
			Balance:      m.TotalSpent, // Using TotalSpent as balance indicator
			Points:       m.PointsBalance,
			RegisterTime: m.CreatedAt.Format("2006-01-02 15:04:05"),
			PromoterName: m.PromoterName,
		}
		exportItems = append(exportItems, item)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"total": result.Total,
		"data":  exportItems,
	})
}

// ImportPreview previews member import data
// POST /api/v1/operator/members/import/preview
// Requirements 4.3, 4.4, 4.6: Import preview with validation
func (h *MemberHandler) ImportPreview(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.MemberImportPreviewRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Members) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "no members to preview")
	}

	result, err := h.memberService.ImportPreview(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to preview import")
	}

	return c.JSON(http.StatusOK, result)
}

// ImportConfirm confirms and executes member import
// POST /api/v1/operator/members/import/confirm
// Requirements 4.5: Confirm import and batch update
func (h *MemberHandler) ImportConfirm(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.MemberImportConfirmRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Members) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "no members to import")
	}

	result, err := h.memberService.ImportConfirm(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to confirm import")
	}

	return c.JSON(http.StatusOK, result)
}
