package handler

import (
	"net/http"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// AfterSaleHandler handles after-sale HTTP requests
type AfterSaleHandler struct {
	service *service.AfterSaleService
}

// NewAfterSaleHandler creates a new AfterSaleHandler
func NewAfterSaleHandler(service *service.AfterSaleService) *AfterSaleHandler {
	return &AfterSaleHandler{service: service}
}

// List handles GET /after-sales - list after-sales with pagination
// Requirements 45.1: View after-sale list
func (h *AfterSaleHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	filter := &models.AfterSaleFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid filter parameters"})
	}

	result, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// GetByID handles GET /after-sales/:id - get after-sale by ID
// Requirements 45.2: View after-sale details
func (h *AfterSaleHandler) GetByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")

	afterSale, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == service.ErrAfterSaleNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "After-sale not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, afterSale)
}


// GetStatistics handles GET /after-sales/statistics - get after-sale statistics
// Requirements 45.9: View after-sale statistics
func (h *AfterSaleHandler) GetStatistics(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, stats)
}

// Process handles POST /after-sales/:id/process - process an after-sale request
// Requirements 45.3, 45.4, 45.5: Process after-sale (approve/reject)
func (h *AfterSaleHandler) Process(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	afterSaleID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	req := &models.ProcessAfterSaleRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.Action != "approve" && req.Action != "reject" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Action must be 'approve' or 'reject'"})
	}

	if err := h.service.Process(c.Request().Context(), tenantID, afterSaleID, operator, req); err != nil {
		if err == service.ErrAfterSaleNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "After-sale not found"})
		}
		if err == service.ErrInvalidAfterSaleStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid after-sale status for this operation"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "After-sale processed successfully"})
}

// ConfirmReturn handles POST /after-sales/:id/confirm-return - confirm return received
// Requirements 45.6: Confirm return received and execute refund
func (h *AfterSaleHandler) ConfirmReturn(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	afterSaleID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	req := &models.ConfirmReturnReceivedRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := h.service.ConfirmReturnReceived(c.Request().Context(), tenantID, afterSaleID, operator, req); err != nil {
		if err == service.ErrAfterSaleNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "After-sale not found"})
		}
		if err == service.ErrInvalidAfterSaleStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid after-sale status for this operation"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Return confirmed successfully"})
}

// ShipExchange handles POST /after-sales/:id/ship-exchange - ship exchange product
// Requirements 45.7: Ship exchange product
func (h *AfterSaleHandler) ShipExchange(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	afterSaleID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	req := &models.ShipExchangeRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.ExpressCompany == "" || req.ExpressNo == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Express company and number are required"})
	}

	if err := h.service.ShipExchange(c.Request().Context(), tenantID, afterSaleID, operator, req); err != nil {
		if err == service.ErrAfterSaleNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "After-sale not found"})
		}
		if err == service.ErrInvalidAfterSaleStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid after-sale status for this operation"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Exchange product shipped successfully"})
}

// GetLogs handles GET /after-sales/:id/logs - get after-sale logs
func (h *AfterSaleHandler) GetLogs(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	afterSaleID := c.Param("id")

	logs, err := h.service.GetLogs(c.Request().Context(), tenantID, afterSaleID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, logs)
}


// UserCreate handles POST /user/after-sales - user creates an after-sale request
func (h *AfterSaleHandler) UserCreate(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)

	req := &models.CreateAfterSaleRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.OrderID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order ID is required"})
	}
	if req.Reason == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Reason is required"})
	}

	afterSale, err := h.service.Create(c.Request().Context(), tenantID, memberID, req)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, afterSale)
}

// UserList handles GET /user/after-sales - user lists their after-sales
func (h *AfterSaleHandler) UserList(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)

	filter := &models.AfterSaleFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid filter parameters"})
	}
	filter.MemberID = memberID

	result, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// UserGetByID handles GET /user/after-sales/:id - user gets an after-sale by ID
func (h *AfterSaleHandler) UserGetByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	id := c.Param("id")

	afterSale, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == service.ErrAfterSaleNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "After-sale not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Verify ownership
	if afterSale.MemberID != memberID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	return c.JSON(http.StatusOK, afterSale)
}

// UserSubmitReturn handles POST /user/after-sales/:id/return - user submits return tracking
func (h *AfterSaleHandler) UserSubmitReturn(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	afterSaleID := c.Param("id")

	// Verify ownership
	afterSale, err := h.service.GetByID(c.Request().Context(), tenantID, afterSaleID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "After-sale not found"})
	}
	if afterSale.MemberID != memberID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "no permission"})
	}

	req := &models.SubmitReturnShipmentRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.ExpressCompany == "" || req.ExpressNo == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Express company and number are required"})
	}

	if err := h.service.SubmitReturnShipment(c.Request().Context(), tenantID, afterSaleID, req); err != nil {
		if err == service.ErrAfterSaleNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "After-sale not found"})
		}
		if err == service.ErrInvalidAfterSaleStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid after-sale status for this operation"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Return tracking submitted successfully"})
}

// UserCancel handles POST /user/after-sales/:id/cancel - user cancels an after-sale request
func (h *AfterSaleHandler) UserCancel(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	afterSaleID := c.Param("id")

	if err := h.service.Cancel(c.Request().Context(), tenantID, afterSaleID, memberID); err != nil {
		if err == service.ErrAfterSaleNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "After-sale not found"})
		}
		if err == service.ErrInvalidAfterSaleStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cannot cancel after-sale in current status"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "After-sale cancelled successfully"})
}

// GetCounts handles GET /after-sales/counts - get after-sale status counts
// 获取各状态售后数量统计
func (h *AfterSaleHandler) GetCounts(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Return counts in the format expected by frontend
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"msg":  "success",
		"data": map[string]interface{}{
			"all":       stats.TotalCount,
			"pending":   stats.PendingCount,
			"rejected":  stats.RejectedCount,
			"refunded":  stats.CompletedCount,
			"cancelled": 0, // No cancelled count in current model
		},
	})
}
