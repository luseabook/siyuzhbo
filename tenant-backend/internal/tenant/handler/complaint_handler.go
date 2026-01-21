package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// ComplaintHandler handles complaint HTTP requests
// Requirements: 1.1, 2.1, 3.1, 4.1, 5.1, 6.1, 7.1, 8.4, 10.2, 10.3, 11.1, 12.2, 13.2, 13.3
type ComplaintHandler struct {
	service *service.ComplaintService
	log     *logger.Logger
}

// NewComplaintHandler creates a new ComplaintHandler
func NewComplaintHandler(service *service.ComplaintService, log *logger.Logger) *ComplaintHandler {
	return &ComplaintHandler{
		service: service,
		log:     log,
	}
}

// List handles GET /operator/complaints - list complaints with pagination and filtering
// Requirements: 1.1, 1.2, 1.3, 1.6 - Display paginated list with filtering
func (h *ComplaintHandler) List(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	// Parse filter parameters
	filter := &models.ComplaintFilter{
		BeginDate:          c.QueryParam("begin_date"),
		EndDate:            c.QueryParam("end_date"),
		Status:             models.ComplaintState(c.QueryParam("status")),
		AssignedOperatorID: c.QueryParam("assigned_operator_id"),
		Keyword:            c.QueryParam("keyword"),
	}

	// Parse pagination
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page <= 0 {
		page = 1
	}
	filter.Page = page

	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if perPage <= 0 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	filter.PerPage = perPage

	result, err := h.service.GetComplaintList(c.Request().Context(), tenantSchema, filter)
	if err != nil {
		h.log.Error("Failed to get complaint list", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}


// GetByID handles GET /operator/complaints/:id - get complaint detail
// Requirements: 2.1 - Display complete complaint details
func (h *ComplaintHandler) GetByID(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	complaintID := c.Param("id")
	if complaintID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint ID is required"})
	}

	complaint, err := h.service.GetComplaintDetail(c.Request().Context(), tenantSchema, complaintID)
	if err != nil {
		if err == service.ErrComplaintNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "complaint not found"})
		}
		h.log.Error("Failed to get complaint detail", "complaint_id", complaintID, "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, complaint)
}

// GetHistory handles GET /operator/complaints/:id/history - get negotiation history
// Requirements: 3.1 - Display complete negotiation history in chronological order
func (h *ComplaintHandler) GetHistory(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	complaintID := c.Param("id")
	if complaintID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint ID is required"})
	}

	history, err := h.service.GetNegotiationHistory(c.Request().Context(), tenantSchema, complaintID)
	if err != nil {
		if err == service.ErrComplaintNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "complaint not found"})
		}
		h.log.Error("Failed to get negotiation history", "complaint_id", complaintID, "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": history,
	})
}

// ResponseRequest represents a request to respond to a complaint
type ComplaintResponseRequest struct {
	ResponseContent string `json:"response_content"`
}

// Response handles POST /operator/complaints/:id/response - respond to a complaint
// Requirements: 4.1, 4.4, 13.2 - Send response and record operation log
func (h *ComplaintHandler) Response(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	complaintID := c.Param("id")
	if complaintID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint ID is required"})
	}

	var req ComplaintResponseRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	// Get operator info from context
	operatorID := middleware.GetOperatorID(c)
	operatorName := middleware.GetOperatorName(c)

	serviceReq := &service.ResponseRequest{
		ComplaintID:     complaintID,
		ResponseContent: req.ResponseContent,
		OperatorID:      operatorID,
		OperatorName:    operatorName,
		IPAddress:       c.RealIP(),
		UserAgent:       c.Request().UserAgent(),
	}

	if err := h.service.ResponseToComplaint(c.Request().Context(), tenantSchema, serviceReq); err != nil {
		if err == service.ErrComplaintNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "complaint not found"})
		}
		if err == service.ErrInvalidComplaintStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint is already processed"})
		}
		if err == service.ErrResponseContentTooLong {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "response content exceeds 200 characters"})
		}
		if err == service.ErrEmptyResponseContent {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "response content is empty"})
		}
		h.log.Error("Failed to respond to complaint", "complaint_id", complaintID, "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "response sent successfully"})
}

// Complete handles POST /operator/complaints/:id/complete - mark complaint as complete
// Requirements: 5.1, 5.2, 5.3, 13.3 - Mark complete and record operation log
func (h *ComplaintHandler) Complete(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	complaintID := c.Param("id")
	if complaintID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint ID is required"})
	}

	// Get operator info from context
	operatorID := middleware.GetOperatorID(c)
	operatorName := middleware.GetOperatorName(c)

	if err := h.service.CompleteComplaint(c.Request().Context(), tenantSchema, complaintID, operatorID, operatorName, c.RealIP(), c.Request().UserAgent()); err != nil {
		if err == service.ErrComplaintNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "complaint not found"})
		}
		if err == service.ErrInvalidComplaintStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint is already processed"})
		}
		h.log.Error("Failed to complete complaint", "complaint_id", complaintID, "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "complaint marked as complete"})
}

// AssignRequest represents a request to assign a complaint
type AssignRequest struct {
	OperatorID string `json:"operator_id"`
}

// Assign handles POST /operator/complaints/:id/assign - assign complaint to operator
// Requirements: 8.4 - Manual reassignment
func (h *ComplaintHandler) Assign(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	complaintID := c.Param("id")
	if complaintID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint ID is required"})
	}

	var req AssignRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if req.OperatorID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "operator_id is required"})
	}

	// Get current operator info
	assignedBy := middleware.GetOperatorID(c)
	assignedByName := middleware.GetOperatorName(c)

	if err := h.service.AssignComplaint(c.Request().Context(), tenantSchema, complaintID, req.OperatorID, assignedBy, assignedByName, c.RealIP(), c.Request().UserAgent()); err != nil {
		if err == service.ErrComplaintNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "complaint not found"})
		}
		if err == service.ErrOperatorNotFound {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "operator not found"})
		}
		h.log.Error("Failed to assign complaint", "complaint_id", complaintID, "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "complaint assigned successfully"})
}


// BatchResponseRequest represents a batch response request
type BatchResponseHandlerRequest struct {
	ComplaintIDs    []string `json:"complaint_ids"`
	ResponseContent string   `json:"response_content"`
}

// BatchResponse handles POST /operator/complaints/batch/response - batch respond to complaints
// Requirements: 10.1, 10.2, 10.4, 10.5 - Batch reply with limit
func (h *ComplaintHandler) BatchResponse(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	var req BatchResponseHandlerRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if len(req.ComplaintIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint_ids is required"})
	}

	// Get operator info from context
	operatorID := middleware.GetOperatorID(c)
	operatorName := middleware.GetOperatorName(c)

	serviceReq := &service.BatchResponseRequest{
		ComplaintIDs:    req.ComplaintIDs,
		ResponseContent: req.ResponseContent,
		OperatorID:      operatorID,
		OperatorName:    operatorName,
		IPAddress:       c.RealIP(),
		UserAgent:       c.Request().UserAgent(),
	}

	result, err := h.service.BatchResponse(c.Request().Context(), tenantSchema, serviceReq)
	if err != nil {
		if err == service.ErrBatchLimitExceeded {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "batch operation limit exceeded (max 50)"})
		}
		if err == service.ErrResponseContentTooLong {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "response content exceeds 200 characters"})
		}
		if err == service.ErrEmptyResponseContent {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "response content is empty"})
		}
		h.log.Error("Failed to batch respond to complaints", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// BatchCompleteRequest represents a batch complete request
type BatchCompleteRequest struct {
	ComplaintIDs []string `json:"complaint_ids"`
}

// BatchComplete handles POST /operator/complaints/batch/complete - batch complete complaints
// Requirements: 10.3 - Batch complete
func (h *ComplaintHandler) BatchComplete(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	var req BatchCompleteRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if len(req.ComplaintIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint_ids is required"})
	}

	// Get operator info from context
	operatorID := middleware.GetOperatorID(c)
	operatorName := middleware.GetOperatorName(c)

	result, err := h.service.BatchComplete(c.Request().Context(), tenantSchema, req.ComplaintIDs, operatorID, operatorName, c.RealIP(), c.Request().UserAgent())
	if err != nil {
		if err == service.ErrBatchLimitExceeded {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "batch operation limit exceeded (max 50)"})
		}
		h.log.Error("Failed to batch complete complaints", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// GetStatistics handles GET /operator/complaints/statistics - get complaint statistics
// Requirements: 6.1 - Display statistics dashboard
func (h *ComplaintHandler) GetStatistics(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	// Parse filter parameters
	filter := &models.StatisticsFilter{
		BeginDate: c.QueryParam("begin_date"),
		EndDate:   c.QueryParam("end_date"),
	}

	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days > 0 {
		filter.Days = days
	}

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantSchema, filter)
	if err != nil {
		h.log.Error("Failed to get complaint statistics", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, stats)
}

// Export handles POST /operator/complaints/export - export complaints to Excel
// Requirements: 11.1, 11.2, 11.3, 11.4 - Export with all required fields
func (h *ComplaintHandler) Export(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	// Parse filter from request body
	filter := &models.ComplaintFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	exportItems, total, err := h.service.ExportComplaints(c.Request().Context(), tenantSchema, filter)
	if err != nil {
		h.log.Error("Failed to export complaints", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Return export data with headers
	return c.JSON(http.StatusOK, map[string]interface{}{
		"headers":      service.GetExportHeaders(),
		"data":         exportItems,
		"total":        total,
		"record_count": len(exportItems),
	})
}

// RefundRequest represents a request to initiate refund
type RefundRequest struct {
	OrderID string `json:"order_id"`
}

// InitiateRefund handles POST /operator/complaints/:id/refund - initiate refund for complaint order
// Requirements: 12.1, 12.2, 12.3, 12.4, 12.5 - Initiate refund from complaint
func (h *ComplaintHandler) InitiateRefund(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	complaintID := c.Param("id")
	if complaintID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint ID is required"})
	}

	var req RefundRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if req.OrderID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "order_id is required"})
	}

	// Get operator info from context
	operatorID := middleware.GetOperatorID(c)
	operatorName := middleware.GetOperatorName(c)

	if err := h.service.InitiateRefund(c.Request().Context(), tenantSchema, complaintID, req.OrderID, operatorID, operatorName, c.RealIP(), c.Request().UserAgent()); err != nil {
		if err == service.ErrComplaintNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "complaint not found"})
		}
		h.log.Error("Failed to initiate refund", "complaint_id", complaintID, "order_id", req.OrderID, "error", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "refund initiated successfully"})
}

// DownloadImage handles GET /operator/complaints/image - download complaint image
// Requirements: 2.2, 2.3 - Download and display images via Huifu API
func (h *ComplaintHandler) DownloadImage(c echo.Context) error {
	mediaURL := c.QueryParam("media_url")
	if mediaURL == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "media_url is required"})
	}

	imageData, err := h.service.DownloadImage(c.Request().Context(), mediaURL)
	if err != nil {
		h.log.Error("Failed to download image", "media_url", mediaURL, "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Set content type and return image data
	c.Response().Header().Set("Content-Type", "image/jpeg")
	c.Response().Header().Set("Cache-Control", "max-age=86400") // Cache for 24 hours
	return c.Blob(http.StatusOK, "image/jpeg", imageData)
}

// GetUnreadCount handles GET /operator/complaints/unread-count - get unread complaint count
// Requirements: 7.4 - Show badge with unread count
func (h *ComplaintHandler) GetUnreadCount(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	operatorID := middleware.GetOperatorID(c)

	count, err := h.service.GetUnreadCount(c.Request().Context(), tenantSchema, operatorID)
	if err != nil {
		h.log.Error("Failed to get unread count", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"unread_count": count,
	})
}

// MarkAsRead handles POST /operator/complaints/:id/read - mark complaint as read
func (h *ComplaintHandler) MarkAsRead(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	complaintID := c.Param("id")
	if complaintID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "complaint ID is required"})
	}

	if err := h.service.MarkAsRead(c.Request().Context(), tenantSchema, complaintID); err != nil {
		if err == service.ErrComplaintNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "complaint not found"})
		}
		h.log.Error("Failed to mark complaint as read", "complaint_id", complaintID, "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "complaint marked as read"})
}

// GetNotifications handles GET /operator/complaints/notifications - get notification list
// Requirements: 7.1, 7.2, 7.3 - Display new complaints, warnings, and breach notifications
func (h *ComplaintHandler) GetNotifications(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	operatorID := middleware.GetOperatorID(c)

	// Parse pagination
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page <= 0 {
		page = 1
	}

	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if perPage <= 0 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}

	result, err := h.service.GetNotifications(c.Request().Context(), tenantSchema, operatorID, page, perPage)
	if err != nil {
		h.log.Error("Failed to get notifications", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// MarkNotificationAsRead handles POST /operator/complaints/notifications/:id/read - mark notification as read
func (h *ComplaintHandler) MarkNotificationAsRead(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	notificationID := c.Param("id")
	if notificationID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "notification ID is required"})
	}

	if err := h.service.MarkNotificationAsRead(c.Request().Context(), tenantSchema, notificationID); err != nil {
		h.log.Error("Failed to mark notification as read", "notification_id", notificationID, "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "notification marked as read"})
}

// MarkAllNotificationsAsRead handles POST /operator/complaints/notifications/read-all - mark all notifications as read
func (h *ComplaintHandler) MarkAllNotificationsAsRead(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	if tenantSchema == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant schema is required"})
	}

	operatorID := middleware.GetOperatorID(c)

	if err := h.service.MarkAllNotificationsAsRead(c.Request().Context(), tenantSchema, operatorID); err != nil {
		h.log.Error("Failed to mark all notifications as read", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "all notifications marked as read"})
}
