package handler

import (
	"errors"
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// UserGroupHandler handles user group HTTP requests
type UserGroupHandler struct {
	service *service.UserGroupService
}

// NewUserGroupHandler creates a new UserGroupHandler
func NewUserGroupHandler(service *service.UserGroupService) *UserGroupHandler {
	return &UserGroupHandler{service: service}
}

// CreateGroup creates a new user group
// POST /api/user-groups
// Requirements 49.1: Create group with name and description
func (h *UserGroupHandler) CreateGroup(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	var req models.CreateUserGroupRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}
	if req.Type == "" {
		req.Type = "static"
	}
	if req.Type != "static" && req.Type != "dynamic" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Type must be 'static' or 'dynamic'"})
	}

	group, err := h.service.CreateGroup(c.Request().Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, repository.ErrUserGroupAlreadyExists) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "Group with this name already exists"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, group)
}

// GetGroup gets a user group by ID
// GET /api/user-groups/:id
func (h *UserGroupHandler) GetGroup(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	group, err := h.service.GetGroup(c.Request().Context(), tenantID, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserGroupNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Group not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, group)
}


// UpdateGroup updates a user group
// PUT /api/user-groups/:id
func (h *UserGroupHandler) UpdateGroup(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	var req models.UpdateUserGroupRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	group, err := h.service.UpdateGroup(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if errors.Is(err, repository.ErrUserGroupNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Group not found"})
		}
		if errors.Is(err, repository.ErrUserGroupAlreadyExists) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "Group with this name already exists"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, group)
}

// DeleteGroup deletes a user group
// DELETE /api/user-groups/:id
// Requirements 49.8: Delete group without affecting users
func (h *UserGroupHandler) DeleteGroup(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	err := h.service.DeleteGroup(c.Request().Context(), tenantID, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserGroupNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Group not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}

// ListGroups lists user groups with pagination
// GET /api/user-groups
func (h *UserGroupHandler) ListGroups(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	filter := &models.UserGroupFilter{
		Keyword: c.QueryParam("keyword"),
		Type:    c.QueryParam("type"),
		Page:    page,
		PerPage: perPage,
	}

	if isEnabled := c.QueryParam("is_enabled"); isEnabled != "" {
		enabled := isEnabled == "true"
		filter.IsEnabled = &enabled
	}

	result, err := h.service.ListGroups(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// ListAllGroups lists all enabled user groups
// GET /api/user-groups/all
func (h *UserGroupHandler) ListAllGroups(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	groups, err := h.service.ListAllGroups(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, groups)
}

// GetStatistics gets user group statistics
// GET /api/user-groups/statistics
func (h *UserGroupHandler) GetStatistics(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, stats)
}

// AddMember adds a member to a group
// POST /api/user-groups/:id/members
// Requirements 49.3: Manually add user to group
func (h *UserGroupHandler) AddMember(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	groupID := c.Param("id")

	var req struct {
		MemberID string `json:"member_id"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.MemberID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Member ID is required"})
	}

	err := h.service.AddMember(c.Request().Context(), tenantID, &models.AddGroupMemberRequest{
		GroupID:  groupID,
		MemberID: req.MemberID,
	})
	if err != nil {
		if errors.Is(err, repository.ErrUserGroupNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Group not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Member added successfully"})
}

// BatchAddMembers adds multiple members to a group
// POST /api/user-groups/:id/members/batch
// Requirements 49.4: Batch add users to group
func (h *UserGroupHandler) BatchAddMembers(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	groupID := c.Param("id")

	var req struct {
		MemberIDs []string `json:"member_ids"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if len(req.MemberIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Member IDs are required"})
	}

	count, err := h.service.BatchAddMembers(c.Request().Context(), tenantID, &models.BatchAddGroupMembersRequest{
		GroupID:   groupID,
		MemberIDs: req.MemberIDs,
	})
	if err != nil {
		if errors.Is(err, repository.ErrUserGroupNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Group not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Members added successfully",
		"count":   count,
	})
}

// RemoveMember removes a member from a group
// DELETE /api/user-groups/:id/members/:member_id
// Requirements 49.5: Remove user from group
func (h *UserGroupHandler) RemoveMember(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	groupID := c.Param("id")
	memberID := c.Param("member_id")

	err := h.service.RemoveMember(c.Request().Context(), tenantID, &models.RemoveGroupMemberRequest{
		GroupID:  groupID,
		MemberID: memberID,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}


// ListGroupMembers lists members in a group
// GET /api/user-groups/:id/members
// Requirements 49.7: View group users
func (h *UserGroupHandler) ListGroupMembers(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	groupID := c.Param("id")

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	filter := &models.GroupMembersFilter{
		GroupID: groupID,
		Keyword: c.QueryParam("keyword"),
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.service.ListGroupMembers(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// GetMemberGroups gets all groups for a member
// GET /api/members/:member_id/groups
func (h *UserGroupHandler) GetMemberGroups(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	memberID := c.Param("member_id")

	groups, err := h.service.GetMemberGroups(c.Request().Context(), tenantID, memberID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, groups)
}

// SyncDynamicGroup syncs members for a dynamic group
// POST /api/user-groups/:id/sync
// Requirements 49.6: Automatically update group members based on conditions
func (h *UserGroupHandler) SyncDynamicGroup(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	groupID := c.Param("id")

	count, err := h.service.SyncDynamicGroup(c.Request().Context(), tenantID, groupID)
	if err != nil {
		if errors.Is(err, repository.ErrUserGroupNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Group not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":       "Group synced successfully",
		"members_added": count,
	})
}

// SyncAllDynamicGroups syncs all enabled dynamic groups
// POST /api/user-groups/sync-all
func (h *UserGroupHandler) SyncAllDynamicGroups(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	err := h.service.SyncAllDynamicGroups(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "All dynamic groups synced successfully"})
}

// CreateGroupActivity creates a group-exclusive activity
// POST /api/user-groups/:id/activities
// Requirements 49.10: Set up group-exclusive activities
func (h *UserGroupHandler) CreateGroupActivity(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	groupID := c.Param("id")

	var req models.GroupActivityRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}
	req.GroupID = groupID

	if req.ActivityID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Activity ID is required"})
	}

	activity, err := h.service.CreateGroupActivity(c.Request().Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, repository.ErrUserGroupNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Group not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, activity)
}

// GetGroupActivities gets activities for a group
// GET /api/user-groups/:id/activities
func (h *UserGroupHandler) GetGroupActivities(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	groupID := c.Param("id")

	activities, err := h.service.GetGroupActivities(c.Request().Context(), tenantID, groupID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, activities)
}

// DeleteGroupActivity deletes a group activity
// DELETE /api/user-groups/activities/:activity_id
func (h *UserGroupHandler) DeleteGroupActivity(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	activityID := c.Param("activity_id")

	err := h.service.DeleteGroupActivity(c.Request().Context(), tenantID, activityID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}

// SendGroupMessage sends a message to all members in a group
// POST /api/user-groups/:id/messages
// Requirements 49.9: Send message to all users in group
func (h *UserGroupHandler) SendGroupMessage(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	groupID := c.Param("id")

	var req models.SendGroupMessageRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}
	req.GroupID = groupID

	if req.Title == "" || req.Content == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Title and content are required"})
	}

	// Get all member IDs in the group
	memberIDs, err := h.service.GetGroupMemberIDs(c.Request().Context(), tenantID, groupID)
	if err != nil {
		if errors.Is(err, repository.ErrUserGroupNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Group not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Send messages to all members
	sentCount, failedCount := h.service.SendGroupMessage(c.Request().Context(), tenantID, memberIDs, &req)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":         "Message sent",
		"recipient_count": len(memberIDs),
		"sent_count":      sentCount,
		"failed_count":    failedCount,
	})
}
