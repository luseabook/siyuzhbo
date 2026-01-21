package handler

import (
	"net/http"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// RefundHandler handles refund HTTP requests
type RefundHandler struct {
	service *service.RefundService
}

// NewRefundHandler creates a new RefundHandler
func NewRefundHandler(service *service.RefundService) *RefundHandler {
	return &RefundHandler{service: service}
}

// List handles GET /refunds - list refunds with pagination
// Requirements 10.15: View refund records
func (h *RefundHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	filter := &models.RefundFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid filter parameters"})
	}

	result, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// GetByID handles GET /refunds/:id - get refund by ID
func (h *RefundHandler) GetByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")

	refund, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == service.ErrRefundNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Refund not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, refund)
}

// GetStatistics handles GET /refunds/statistics - get refund statistics
// Requirements 10.16: Export refund statistics
func (h *RefundHandler) GetStatistics(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, stats)
}

// Review handles POST /refunds/:id/review - review a refund request
// Requirements 10.11, 10.12: Process refund (approve/reject)
func (h *RefundHandler) Review(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	refundID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	req := &models.ReviewRefundRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := h.service.Review(c.Request().Context(), tenantID, refundID, operator, req); err != nil {
		if err == service.ErrRefundNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Refund not found"})
		}
		if err == service.ErrInvalidRefundStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid refund status for this operation"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	action := "rejected"
	if req.Approved {
		action = "approved"
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Refund " + action + " successfully"})
}

// ConfirmReturn handles POST /refunds/:id/confirm-return - confirm return received
func (h *RefundHandler) ConfirmReturn(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	refundID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	req := &models.ConfirmReturnRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := h.service.ConfirmReturn(c.Request().Context(), tenantID, refundID, operator, req); err != nil {
		if err == service.ErrRefundNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Refund not found"})
		}
		if err == service.ErrInvalidRefundStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid refund status for this operation"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Return confirmed successfully"})
}

// GetByOrderID handles GET /orders/:id/refunds - get refunds by order ID
func (h *RefundHandler) GetByOrderID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")

	refunds, err := h.service.GetByOrderID(c.Request().Context(), tenantID, orderID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, refunds)
}

// UserCreate handles POST /user/orders/:id/refund - user creates a refund request
// Requirements 10.11: Apply for refund
func (h *RefundHandler) UserCreate(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	orderID := c.Param("id")

	req := &models.CreateRefundRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}
	req.OrderID = orderID

	if req.Amount <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Refund amount must be greater than 0"})
	}

	refund, err := h.service.Create(c.Request().Context(), tenantID, memberID, req)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		if err == service.ErrCommissionAlreadyWithdrawn {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cannot refund: commission already withdrawn"})
		}
		if err == service.ErrRefundAmountExceeded {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Refund amount exceeds order paid amount"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, refund)
}

// UserGetRefunds handles GET /user/orders/:id/refunds - user gets refunds for an order
func (h *RefundHandler) UserGetRefunds(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	orderID := c.Param("id")

	// Get refunds
	refunds, err := h.service.GetByOrderID(c.Request().Context(), tenantID, orderID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Filter to only show user's refunds
	var userRefunds []*models.Refund
	for _, r := range refunds {
		if r.MemberID == memberID {
			userRefunds = append(userRefunds, r)
		}
	}

	return c.JSON(http.StatusOK, userRefunds)
}

// UserSubmitReturn handles POST /user/refunds/:id/return - user submits return tracking
func (h *RefundHandler) UserSubmitReturn(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	refundID := c.Param("id")

	req := &models.SubmitReturnRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.ExpressNo == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Express number is required"})
	}

	if err := h.service.SubmitReturn(c.Request().Context(), tenantID, refundID, req); err != nil {
		if err == service.ErrRefundNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Refund not found"})
		}
		if err == service.ErrInvalidRefundStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid refund status for this operation"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Return tracking submitted successfully"})
}

// UserCancel handles POST /user/refunds/:id/cancel - user cancels a refund request
func (h *RefundHandler) UserCancel(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	refundID := c.Param("id")

	if err := h.service.Cancel(c.Request().Context(), tenantID, refundID, memberID); err != nil {
		if err == service.ErrRefundNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Refund not found"})
		}
		if err == service.ErrInvalidRefundStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cannot cancel refund in current status"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Refund cancelled successfully"})
}
