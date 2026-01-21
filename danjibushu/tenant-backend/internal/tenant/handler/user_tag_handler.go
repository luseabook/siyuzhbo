package handler

import (
	"errors"
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// UserTagHandler handles user tag HTTP requests
type UserTagHandler struct {
	service *service.UserTagService
}

// NewUserTagHandler creates a new UserTagHandler
func NewUserTagHandler(service *service.UserTagService) *UserTagHandler {
	return &UserTagHandler{service: service}
}

// Create creates a new user tag
// POST /api/v1/operator/user-tags
// Requirements 48.1: Create user tag with name, color, description
func (h *UserTagHandler) Create(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	var req models.CreateUserTagRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}

	tag, err := h.service.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, repository.ErrUserTagAlreadyExists) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "user tag with this name already exists"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create user tag"})
	}

	return c.JSON(http.StatusCreated, tag)
}

// GetByID gets a user tag by ID
// GET /api/v1/operator/user-tags/:id
func (h *UserTagHandler) GetByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tag ID required"})
	}

	tag, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserTagNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user tag not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get user tag"})
	}

	return c.JSON(http.StatusOK, tag)
}

// Update updates a user tag
// PUT /api/v1/operator/user-tags/:id
// Requirements 48.2: Update user tag information
func (h *UserTagHandler) Update(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tag ID required"})
	}

	var req models.UpdateUserTagRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	tag, err := h.service.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if errors.Is(err, repository.ErrUserTagNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user tag not found"})
		}
		if errors.Is(err, repository.ErrUserTagAlreadyExists) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "user tag with this name already exists"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update user tag"})
	}

	return c.JSON(http.StatusOK, tag)
}

// Delete deletes a user tag
// DELETE /api/v1/operator/user-tags/:id
// Requirements 48.3: Delete tag and remove all user associations
func (h *UserTagHandler) Delete(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tag ID required"})
	}

	if err := h.service.Delete(c.Request().Context(), tenantID, id); err != nil {
		if errors.Is(err, repository.ErrUserTagNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user tag not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete user tag"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user tag deleted successfully"})
}

// List lists user tags with pagination
// GET /api/v1/operator/user-tags
func (h *UserTagHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	filter := &models.UserTagFilter{
		Keyword: c.QueryParam("keyword"),
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list user tags"})
	}

	return c.JSON(http.StatusOK, result)
}

// ListAll lists all user tags (for dropdowns)
// GET /api/v1/operator/user-tags/all
func (h *UserTagHandler) ListAll(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	tags, err := h.service.ListAll(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list user tags"})
	}

	return c.JSON(http.StatusOK, tags)
}

// AddMemberTags adds tags to a member
// POST /api/v1/operator/user-tags/member
// Requirements 48.4: Add multiple tags to a single user
func (h *UserTagHandler) AddMemberTags(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	var req models.AddMemberTagRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if req.MemberID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "member_id is required"})
	}
	if len(req.TagIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tag_ids is required"})
	}

	if err := h.service.AddMemberTags(c.Request().Context(), tenantID, &req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to add member tags"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "tags added to member successfully"})
}

// BatchAddMemberTags adds tags to multiple members
// POST /api/v1/operator/user-tags/members/batch
// Requirements 48.5: Batch add tags to multiple users
func (h *UserTagHandler) BatchAddMemberTags(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	var req models.BatchAddMemberTagRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if len(req.MemberIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "member_ids is required"})
	}
	if len(req.TagIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tag_ids is required"})
	}

	if err := h.service.BatchAddMemberTags(c.Request().Context(), tenantID, &req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to batch add member tags"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "tags batch added to members successfully"})
}

// RemoveMemberTag removes a tag from a member
// DELETE /api/v1/operator/user-tags/member
// Requirements 48.6: Remove tag from user
func (h *UserTagHandler) RemoveMemberTag(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	var req models.RemoveMemberTagRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if req.MemberID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "member_id is required"})
	}
	if req.TagID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tag_id is required"})
	}

	if err := h.service.RemoveMemberTag(c.Request().Context(), tenantID, &req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to remove member tag"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "tag removed from member successfully"})
}

// GetMemberTags gets all tags for a member
// GET /api/v1/operator/members/:id/tags
func (h *UserTagHandler) GetMemberTags(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	memberID := c.Param("id")
	if memberID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "member ID required"})
	}

	tags, err := h.service.GetMemberTags(c.Request().Context(), tenantID, memberID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get member tags"})
	}

	return c.JSON(http.StatusOK, tags)
}

// ListMembersByTag lists members that have a specific tag
// GET /api/v1/operator/user-tags/:id/members
// Requirements 48.7: Filter users by tag
func (h *UserTagHandler) ListMembersByTag(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	tagID := c.Param("id")
	if tagID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tag ID required"})
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	filter := &models.MembersByTagFilter{
		TagID:   tagID,
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.service.ListMembersByTag(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list members by tag"})
	}

	return c.JSON(http.StatusOK, result)
}

// GetStatistics gets user tag statistics
// GET /api/v1/operator/user-tags/statistics
// Requirements 48.10: View tag statistics
func (h *UserTagHandler) GetStatistics(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get user tag statistics"})
	}

	return c.JSON(http.StatusOK, stats)
}


// CreateAutoTagRule creates a new auto-tag rule
// POST /api/v1/operator/auto-tag-rules
// Requirements 48.8: Configure auto-tag rules
func (h *UserTagHandler) CreateAutoTagRule(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	var req models.CreateAutoTagRuleRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}
	if req.TagID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tag_id is required"})
	}
	if len(req.Conditions) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "conditions is required"})
	}

	rule, err := h.service.CreateAutoTagRule(c.Request().Context(), tenantID, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create auto-tag rule"})
	}

	return c.JSON(http.StatusCreated, rule)
}

// GetAutoTagRuleByID gets an auto-tag rule by ID
// GET /api/v1/operator/auto-tag-rules/:id
func (h *UserTagHandler) GetAutoTagRuleByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "rule ID required"})
	}

	rule, err := h.service.GetAutoTagRuleByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "auto-tag rule not found"})
	}

	return c.JSON(http.StatusOK, rule)
}

// UpdateAutoTagRule updates an auto-tag rule
// PUT /api/v1/operator/auto-tag-rules/:id
func (h *UserTagHandler) UpdateAutoTagRule(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "rule ID required"})
	}

	var req models.UpdateAutoTagRuleRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	rule, err := h.service.UpdateAutoTagRule(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update auto-tag rule"})
	}

	return c.JSON(http.StatusOK, rule)
}

// DeleteAutoTagRule deletes an auto-tag rule
// DELETE /api/v1/operator/auto-tag-rules/:id
func (h *UserTagHandler) DeleteAutoTagRule(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "rule ID required"})
	}

	if err := h.service.DeleteAutoTagRule(c.Request().Context(), tenantID, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete auto-tag rule"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "auto-tag rule deleted successfully"})
}

// ListAutoTagRules lists auto-tag rules with pagination
// GET /api/v1/operator/auto-tag-rules
func (h *UserTagHandler) ListAutoTagRules(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	var isEnabled *bool
	if enabledStr := c.QueryParam("is_enabled"); enabledStr != "" {
		enabled := enabledStr == "true"
		isEnabled = &enabled
	}

	filter := &models.AutoTagRuleFilter{
		TagID:     c.QueryParam("tag_id"),
		IsEnabled: isEnabled,
		Page:      page,
		PerPage:   perPage,
	}

	result, err := h.service.ListAutoTagRules(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list auto-tag rules"})
	}

	return c.JSON(http.StatusOK, result)
}

// ExecuteAutoTagRule executes an auto-tag rule
// POST /api/v1/operator/auto-tag-rules/:id/execute
// Requirements 48.9: Automatically add tags when users meet conditions
func (h *UserTagHandler) ExecuteAutoTagRule(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "rule ID required"})
	}

	affected, err := h.service.ExecuteAutoTagRule(c.Request().Context(), tenantID, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to execute auto-tag rule"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":        "auto-tag rule executed successfully",
		"affected_count": affected,
	})
}

// ExecuteAllAutoTagRules executes all enabled auto-tag rules
// POST /api/v1/operator/auto-tag-rules/execute-all
// Requirements 48.9: Automatically add tags when users meet conditions
func (h *UserTagHandler) ExecuteAllAutoTagRules(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant ID required"})
	}

	results, err := h.service.ExecuteAllEnabledAutoTagRules(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to execute auto-tag rules"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "all enabled auto-tag rules executed successfully",
		"results": results,
	})
}
