package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// FeedbackHandler handles feedback HTTP requests
type FeedbackHandler struct {
	feedbackService *service.FeedbackService
}

// NewFeedbackHandler creates a new FeedbackHandler
func NewFeedbackHandler(feedbackService *service.FeedbackService) *FeedbackHandler {
	return &FeedbackHandler{feedbackService: feedbackService}
}

// ========== Operator Endpoints ==========

// ListFeedbacks lists all feedbacks for operators
// GET /api/v1/operator/feedbacks
// Requirements 29.4: View feedback list with status
func (h *FeedbackHandler) ListFeedbacks(c echo.Context) error {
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

	filter := &models.FeedbackFilter{
		MemberID: c.QueryParam("member_id"),
		Type:     models.FeedbackType(c.QueryParam("type")),
		Status:   models.FeedbackStatus(c.QueryParam("status")),
		Keyword:  c.QueryParam("keyword"),
		Page:     page,
		PerPage:  perPage,
	}

	result, err := h.feedbackService.ListFeedbacks(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list feedbacks")
	}

	return c.JSON(http.StatusOK, result)
}

// GetFeedback gets a feedback by ID for operators
// GET /api/v1/operator/feedbacks/:id
// Requirements 29.5: View feedback detail with reply
func (h *FeedbackHandler) GetFeedback(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "feedback ID is required")
	}

	feedback, err := h.feedbackService.GetFeedbackByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrFeedbackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "feedback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get feedback")
	}

	return c.JSON(http.StatusOK, feedback)
}

func (h *FeedbackHandler) GetStatistics(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	stats, err := h.feedbackService.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get feedback statistics")
	}

	return c.JSON(http.StatusOK, stats)
}

// ReplyFeedback replies to a feedback
// POST /api/v1/operator/feedbacks/:id/reply
// Requirements 29.6: Admin reply to feedback
func (h *FeedbackHandler) ReplyFeedback(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "feedback ID is required")
	}

	var req models.ReplyFeedbackRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.ReplyContent == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "reply content is required")
	}

	// Get operator name from context
	operatorName := c.Get("operator_name")
	if operatorName == nil {
		operatorName = "管理员"
	}

	if err := h.feedbackService.ReplyFeedback(c.Request().Context(), tenantID, id, req.ReplyContent, operatorName.(string)); err != nil {
		if err == repository.ErrFeedbackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "feedback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to reply feedback")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "feedback replied successfully"})
}

// UpdateFeedbackStatus updates feedback status
// PUT /api/v1/operator/feedbacks/:id/status
func (h *FeedbackHandler) UpdateFeedbackStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "feedback ID is required")
	}

	var req models.UpdateFeedbackStatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.feedbackService.UpdateFeedbackStatus(c.Request().Context(), tenantID, id, req.Status); err != nil {
		if err == repository.ErrFeedbackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "feedback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update feedback status")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "feedback status updated successfully"})
}

// CloseFeedback closes a feedback
// POST /api/v1/operator/feedbacks/:id/close
func (h *FeedbackHandler) CloseFeedback(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "feedback ID is required")
	}

	if err := h.feedbackService.CloseFeedback(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrFeedbackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "feedback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to close feedback")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "feedback closed successfully"})
}

// DeleteFeedback deletes a feedback
// DELETE /api/v1/operator/feedbacks/:id
func (h *FeedbackHandler) DeleteFeedback(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "feedback ID is required")
	}

	if err := h.feedbackService.DeleteFeedback(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrFeedbackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "feedback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete feedback")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "feedback deleted successfully"})
}

// ========== User Endpoints (for mini program) ==========

// UserCreateFeedback creates a feedback from user
// POST /api/v1/user/feedbacks
// Requirements 29.2: Submit feedback with type, content, images
func (h *FeedbackHandler) UserCreateFeedback(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	// Get user info from context (set by UserAuthMiddleware)
	memberID := c.Get("user_id")
	if memberID == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}
	nickname := c.Get("nickname")
	if nickname == nil {
		nickname = ""
	}
	avatar := c.Get("avatar")
	if avatar == nil {
		avatar = ""
	}
	phone := c.Get("phone")
	if phone == nil {
		phone = ""
	}

	var req models.CreateFeedbackRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate request
	if req.Type == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "feedback type is required")
	}
	if req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "feedback content is required")
	}
	if len(req.Content) > 1000 {
		return echo.NewHTTPError(http.StatusBadRequest, "feedback content too long (max 1000 characters)")
	}
	if len(req.Images) > 9 {
		return echo.NewHTTPError(http.StatusBadRequest, "too many images (max 9)")
	}

	feedback, err := h.feedbackService.CreateFeedback(
		c.Request().Context(), tenantID, &req,
		memberID.(string), nickname.(string), avatar.(string), phone.(string),
	)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create feedback")
	}

	return c.JSON(http.StatusCreated, feedback)
}

// UserListFeedbacks lists feedbacks for current user
// GET /api/v1/user/feedbacks
// Requirements 29.4: User can view their own feedback list
func (h *FeedbackHandler) UserListFeedbacks(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	// Get user info from context
	memberID := c.Get("user_id")
	if memberID == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.FeedbackFilter{
		Type:    models.FeedbackType(c.QueryParam("type")),
		Status:  models.FeedbackStatus(c.QueryParam("status")),
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.feedbackService.ListUserFeedbacks(c.Request().Context(), tenantID, memberID.(string), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list feedbacks")
	}

	return c.JSON(http.StatusOK, result)
}

// UserGetFeedback gets a feedback by ID for current user
// GET /api/v1/user/feedbacks/:id
// Requirements 29.5: View feedback detail with reply
func (h *FeedbackHandler) UserGetFeedback(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	// Get user info from context
	memberID := c.Get("user_id")
	if memberID == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "feedback ID is required")
	}

	feedback, err := h.feedbackService.GetFeedbackByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrFeedbackNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "feedback not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get feedback")
	}

	// Verify the feedback belongs to the current user
	if feedback.MemberID != memberID.(string) {
		return echo.NewHTTPError(http.StatusForbidden, "access denied")
	}

	return c.JSON(http.StatusOK, feedback)
}
