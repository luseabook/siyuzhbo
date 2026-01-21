package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// InvoiceHandler handles invoice-related requests
type InvoiceHandler struct {
	service *service.InvoiceService
}

// NewInvoiceHandler creates a new invoice handler
func NewInvoiceHandler(svc *service.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{service: svc}
}

// List returns invoices with pagination
func (h *InvoiceHandler) List(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	filter := service.InvoiceFilter{
		OrderID:   c.QueryParam("order_id"),
		UserID:    c.QueryParam("user_id"),
		Status:    c.QueryParam("status"),
		Type:      c.QueryParam("type"),
		StartDate: c.QueryParam("start_date"),
		EndDate:   c.QueryParam("end_date"),
	}
	filter.Page, _ = strconv.Atoi(c.QueryParam("page"))
	filter.PageSize, _ = strconv.Atoi(c.QueryParam("page_size"))

	invoices, total, err := h.service.List(c.Request().Context(), tenantSchema, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get invoices: " + err.Error(),
		})
	}

	stats, _ := h.service.GetStatistics(c.Request().Context(), tenantSchema)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  invoices,
			"total": total,
			"stats": stats,
		},
	})
}

// GetByID returns an invoice by ID
func (h *InvoiceHandler) GetByID(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	invoice, err := h.service.GetByID(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get invoice: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": invoice,
	})
}

// Issue issues an invoice
func (h *InvoiceHandler) Issue(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	var req service.IssueInvoiceRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid params",
		})
	}

	err := h.service.Issue(c.Request().Context(), tenantSchema, id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to issue: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

// Cancel cancels an invoice
func (h *InvoiceHandler) Cancel(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	var req struct {
		Reason string `json:"reason"`
	}
	c.Bind(&req)

	err := h.service.Cancel(c.Request().Context(), tenantSchema, id, req.Reason)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to cancel: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}
