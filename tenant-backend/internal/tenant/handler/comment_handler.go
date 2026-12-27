package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// CommentHandler handles comment HTTP requests
type CommentHandler struct {
	commentService *service.CommentService
}

// NewCommentHandler creates a new CommentHandler
func NewCommentHandler(commentService *service.CommentService) *CommentHandler {
	return &CommentHandler{commentService: commentService}
}

// ========== Comment Endpoints ==========

// ListComments lists comments for a room
// GET /api/v1/operator/rooms/:id/comments
// Requirements 12.1: Display all comments, support filtering by user ID and type
func (h *CommentHandler) ListComments(c echo.Context) error {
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

	filter := &models.CommentFilter{
		RoomID:   roomID,
		MemberID: c.QueryParam("member_id"),
		Status:   c.QueryParam("status"),
		Keyword:  c.QueryParam("keyword"),
		Page:     page,
		PerPage:  perPage,
	}

	// Parse boolean filters
	if isOfficial := c.QueryParam("is_official"); isOfficial != "" {
		val := isOfficial == "true"
		filter.IsOfficial = &val
	}
	if isPinned := c.QueryParam("is_pinned"); isPinned != "" {
		val := isPinned == "true"
		filter.IsPinned = &val
	}

	result, err := h.commentService.ListComments(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list comments")
	}

	return c.JSON(http.StatusOK, result)
}

// GetComment gets a comment by ID
// GET /api/v1/operator/rooms/:id/comments/:cid
func (h *CommentHandler) GetComment(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	commentID := c.Param("cid")
	if commentID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "comment ID is required")
	}

	comment, err := h.commentService.GetCommentByID(c.Request().Context(), tenantID, commentID)
	if err != nil {
		if err == repository.ErrCommentNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "comment not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get comment")
	}

	return c.JSON(http.StatusOK, comment)
}

// DeleteComment deletes a comment
// DELETE /api/v1/operator/rooms/:id/comments/:cid
// Requirements 12.2: Delete comment from live room
func (h *CommentHandler) DeleteComment(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	commentID := c.Param("cid")
	if commentID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "comment ID is required")
	}

	if err := h.commentService.DeleteComment(c.Request().Context(), tenantID, commentID); err != nil {
		if err == repository.ErrCommentNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "comment not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete comment")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "comment deleted successfully"})
}

// PinComment pins or unpins a comment
// POST /api/v1/operator/rooms/:id/comments/:cid/pin
// Requirements 12.3: Pin comment to top right corner
func (h *CommentHandler) PinComment(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	commentID := c.Param("cid")
	if commentID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "comment ID is required")
	}

	var req models.PinCommentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.commentService.PinComment(c.Request().Context(), tenantID, commentID, req.IsPinned); err != nil {
		if err == repository.ErrCommentNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "comment not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to pin comment")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "comment pin status updated"})
}

// GetPinnedComment gets the pinned comment for a room
// GET /api/v1/operator/rooms/:id/comments/pinned
func (h *CommentHandler) GetPinnedComment(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	comment, err := h.commentService.GetPinnedComment(c.Request().Context(), tenantID, roomID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get pinned comment")
	}

	if comment == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{"pinned_comment": nil})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"pinned_comment": comment})
}

// ReplyToComment creates an official reply to a comment
// POST /api/v1/operator/rooms/:id/comments/:cid/reply
// Requirements 12.6: Reply to comments as official
func (h *CommentHandler) ReplyToComment(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	commentID := c.Param("cid")
	if commentID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "comment ID is required")
	}

	var req models.ReplyCommentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "reply content is required")
	}

	// Get operator name from context (in production, this would come from JWT)
	operatorName := c.Get("operator_name")
	if operatorName == nil {
		operatorName = "官方客服"
	}

	reply, err := h.commentService.ReplyToComment(c.Request().Context(), tenantID, commentID, req.Content, operatorName.(string))
	if err != nil {
		if err == repository.ErrCommentNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "comment not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to reply to comment")
	}

	return c.JSON(http.StatusCreated, reply)
}

// ========== User Status Endpoints ==========

// MuteUser mutes a user in a room
// POST /api/v1/operator/rooms/:id/users/mute
// Requirements 12.4: Mute user in live room
func (h *CommentHandler) MuteUser(c echo.Context) error {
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

	if req.MemberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	if err := h.commentService.MuteUser(c.Request().Context(), tenantID, roomID, &req); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to mute user")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user muted successfully"})
}

// UnmuteUser unmutes a user
// POST /api/v1/operator/rooms/:id/users/:mid/unmute
func (h *CommentHandler) UnmuteUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	memberID := c.Param("mid")
	if roomID == "" || memberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID and member ID are required")
	}

	if err := h.commentService.UnmuteUser(c.Request().Context(), tenantID, roomID, memberID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to unmute user")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user unmuted successfully"})
}

// BanUser bans a user from a room
// POST /api/v1/operator/rooms/:id/users/ban
// Requirements 12.5: Ban user from live room
func (h *CommentHandler) BanUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	var req models.BanUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.MemberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "member ID is required")
	}

	if err := h.commentService.BanUser(c.Request().Context(), tenantID, roomID, &req); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to ban user")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user banned successfully"})
}

// UnbanUser unbans a user
// POST /api/v1/operator/rooms/:id/users/:mid/unban
func (h *CommentHandler) UnbanUser(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	memberID := c.Param("mid")
	if roomID == "" || memberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID and member ID are required")
	}

	if err := h.commentService.UnbanUser(c.Request().Context(), tenantID, roomID, memberID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to unban user")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user unbanned successfully"})
}

// GetUserStatus gets a user's status in a room
// GET /api/v1/operator/rooms/:id/users/:mid/status
func (h *CommentHandler) GetUserStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	memberID := c.Param("mid")
	if roomID == "" || memberID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID and member ID are required")
	}

	status, err := h.commentService.GetUserStatus(c.Request().Context(), tenantID, roomID, memberID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get user status")
	}

	return c.JSON(http.StatusOK, status)
}

// UserGetOwnStatus gets the current user's status in a room
// GET /api/v1/user/live/rooms/:id/user-status
func (h *CommentHandler) UserGetOwnStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user ID from JWT token
	userID := c.Get("user_id")
	if userID == nil {
		// User not logged in, return default status (allowed to view)
		return c.JSON(http.StatusOK, map[string]interface{}{
			"is_muted":  false,
			"is_banned": false,
		})
	}

	memberID, ok := userID.(string)
	if !ok || memberID == "" {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"is_muted":  false,
			"is_banned": false,
		})
	}

	status, err := h.commentService.GetUserStatus(c.Request().Context(), tenantID, roomID, memberID)
	if err != nil {
		// On error, return default status
		return c.JSON(http.StatusOK, map[string]interface{}{
			"is_muted":  false,
			"is_banned": false,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"is_muted":  status.Status == "muted",
		"is_banned": status.Status == "banned",
	})
}

// ListUserStatuses lists user statuses for a room
// GET /api/v1/operator/rooms/:id/users/statuses
func (h *CommentHandler) ListUserStatuses(c echo.Context) error {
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

	filter := &models.UserStatusFilter{
		RoomID:   roomID,
		MemberID: c.QueryParam("member_id"),
		Status:   models.UserStatus(c.QueryParam("status")),
		Page:     page,
		PerPage:  perPage,
	}

	result, err := h.commentService.ListUserStatuses(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list user statuses")
	}

	return c.JSON(http.StatusOK, result)
}

// ========== Sensitive Word Endpoints ==========

// CreateSensitiveWord creates a new sensitive word
// POST /api/v1/operator/sensitive-words
// Requirements 12.7: Sensitive word filtering
func (h *CommentHandler) CreateSensitiveWord(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateSensitiveWordRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Word == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "word is required")
	}

	word, err := h.commentService.CreateSensitiveWord(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create sensitive word")
	}

	return c.JSON(http.StatusCreated, word)
}

// BatchCreateSensitiveWords creates multiple sensitive words
// POST /api/v1/operator/sensitive-words/batch
func (h *CommentHandler) BatchCreateSensitiveWords(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.BatchCreateSensitiveWordsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Words) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "words are required")
	}

	count, err := h.commentService.BatchCreateSensitiveWords(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create sensitive words")
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "sensitive words created",
		"count":   count,
	})
}

// ListSensitiveWords lists sensitive words
// GET /api/v1/operator/sensitive-words
func (h *CommentHandler) ListSensitiveWords(c echo.Context) error {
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

	filter := &models.SensitiveWordFilter{
		RoomID:  c.QueryParam("room_id"),
		Keyword: c.QueryParam("keyword"),
		Page:    page,
		PerPage: perPage,
	}

	if isGlobal := c.QueryParam("is_global"); isGlobal != "" {
		val := isGlobal == "true"
		filter.IsGlobal = &val
	}

	result, err := h.commentService.ListSensitiveWords(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list sensitive words")
	}

	return c.JSON(http.StatusOK, result)
}

// DeleteSensitiveWord deletes a sensitive word
// DELETE /api/v1/operator/sensitive-words/:id
func (h *CommentHandler) DeleteSensitiveWord(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "sensitive word ID is required")
	}

	if err := h.commentService.DeleteSensitiveWord(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrSensitiveWordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "sensitive word not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete sensitive word")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "sensitive word deleted successfully"})
}

// CheckSensitiveWords checks content for sensitive words
// POST /api/v1/operator/sensitive-words/check
func (h *CommentHandler) CheckSensitiveWords(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req struct {
		RoomID  string `json:"room_id"`
		Content string `json:"content" validate:"required"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "content is required")
	}

	result, err := h.commentService.CheckSensitiveWords(c.Request().Context(), tenantID, req.RoomID, req.Content)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to check sensitive words")
	}

	return c.JSON(http.StatusOK, result)
}

// ========== User Endpoints (for mini program / H5) ==========

func resolveCommentUserInfo(
	ctx context.Context,
	tenantID, memberID, ctxNickname, ctxAvatar string,
	lookup func(context.Context, string, string) (string, string),
) (string, string) {
	ctxNickname = strings.TrimSpace(ctxNickname)
	ctxAvatar = strings.TrimSpace(ctxAvatar)

	if memberID != "" && memberID != "anonymous" && lookup != nil && (ctxNickname == "" || ctxNickname == "用户" || ctxAvatar == "") {
		dbNickname, dbAvatar := lookup(ctx, tenantID, memberID)
		dbNickname = strings.TrimSpace(dbNickname)
		dbAvatar = strings.TrimSpace(dbAvatar)
		if (ctxNickname == "" || ctxNickname == "用户") && dbNickname != "" {
			ctxNickname = dbNickname
		}
		if ctxAvatar == "" && dbAvatar != "" {
			ctxAvatar = dbAvatar
		}
	}

	if ctxNickname == "" {
		ctxNickname = "用户"
	}
	return ctxNickname, ctxAvatar
}

// UserSendComment sends a comment from a user
// POST /api/v1/user/live/rooms/:id/comments
func (h *CommentHandler) UserSendComment(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("id")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// Get user info from context (set by UserAuthMiddleware)
	memberID, _ := c.Get("user_id").(string)
	if memberID == "" {
		memberID = "anonymous"
	}
	ctxNickname, _ := c.Get("nickname").(string)
	ctxAvatar, _ := c.Get("avatar").(string)
	nickname, avatar := resolveCommentUserInfo(
		c.Request().Context(),
		tenantID,
		memberID,
		ctxNickname,
		ctxAvatar,
		h.commentService.GetUserInfo,
	)

	// Check if user can comment
	canComment, reason := h.commentService.CanUserComment(c.Request().Context(), tenantID, roomID, memberID)
	if !canComment {
		return echo.NewHTTPError(http.StatusForbidden, reason)
	}

	var req models.CreateCommentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	req.RoomID = roomID
	if req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "comment content is required")
	}

	// Create comment with sensitive word filtering
	comment, checkResult, err := h.commentService.CreateCommentWithFilter(
		c.Request().Context(), tenantID, &req,
		memberID, nickname, avatar,
	)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to send comment")
	}

	response := map[string]interface{}{
		"comment": comment,
	}
	if checkResult.HasSensitiveWord {
		response["warning"] = "your comment contains sensitive words and has been filtered"
	}

	return c.JSON(http.StatusCreated, response)
}

// UserListComments lists comments for a user
// GET /api/v1/user/live/rooms/:id/comments
func (h *CommentHandler) UserListComments(c echo.Context) error {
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
		perPage = 50
	}

	// Only show normal and pinned comments to users
	filter := &models.CommentFilter{
		RoomID:  roomID,
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.commentService.ListComments(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list comments")
	}

	return c.JSON(http.StatusOK, result)
}
