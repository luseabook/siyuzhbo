package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// TrafficHandler handles traffic HTTP requests
type TrafficHandler struct {
	trafficService *service.TrafficService
}

// NewTrafficHandler creates a new TrafficHandler
func NewTrafficHandler(trafficService *service.TrafficService) *TrafficHandler {
	return &TrafficHandler{trafficService: trafficService}
}

// GetOverview gets the traffic overview
// GET /api/v1/admin/traffic/overview
func (h *TrafficHandler) GetOverview(c echo.Context) error {
	overview, err := h.trafficService.GetTrafficOverview(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get traffic overview")
	}
	return c.JSON(http.StatusOK, overview)
}

// Purchase purchases traffic for the platform pool
// POST /api/v1/admin/traffic/purchase
func (h *TrafficHandler) Purchase(c echo.Context) error {
	var req models.PurchaseTrafficRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Amount <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "amount must be greater than 0")
	}

	if err := h.trafficService.PurchaseTraffic(c.Request().Context(), &req); err != nil {
		if err == service.ErrInvalidTrafficAmount {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid traffic amount")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to purchase traffic")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "traffic purchased successfully",
		"amount":  req.Amount,
	})
}

// ListPurchaseLogs lists traffic purchase logs
// GET /api/v1/admin/traffic/purchase-logs
func (h *TrafficHandler) ListPurchaseLogs(c echo.Context) error {
	page := 1
	perPage := 10

	if p := c.QueryParam("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if pp := c.QueryParam("per_page"); pp != "" {
		if v, err := strconv.Atoi(pp); err == nil && v > 0 && v <= 100 {
			perPage = v
		}
	}

	result, err := h.trafficService.ListPurchaseLogs(c.Request().Context(), page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list purchase logs")
	}

	return c.JSON(http.StatusOK, result)
}

// DeletePurchaseLog deletes a traffic purchase log
// DELETE /api/v1/admin/traffic/purchase-logs/:id
func (h *TrafficHandler) DeletePurchaseLog(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "id is required")
	}

	if err := h.trafficService.DeletePurchaseLog(c.Request().Context(), id); err != nil {
		if err.Error() == "purchase log not found" {
			return echo.NewHTTPError(http.StatusNotFound, "purchase log not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete purchase log")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "purchase log deleted successfully",
	})
}


// Allocate allocates traffic to a tenant
// POST /api/v1/admin/traffic/allocate
func (h *TrafficHandler) Allocate(c echo.Context) error {
	var req models.AllocateTrafficRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.TenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}
	if req.Amount <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "amount must be greater than 0")
	}

	if err := h.trafficService.AllocateTraffic(c.Request().Context(), &req); err != nil {
		if err == service.ErrInsufficientPoolTraffic {
			return echo.NewHTTPError(http.StatusBadRequest, "insufficient traffic in pool")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to allocate traffic")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":   "traffic allocated successfully",
		"tenant_id": req.TenantID,
		"amount":    req.Amount,
	})
}

// Adjust adjusts a tenant's traffic allocation
// POST /api/v1/admin/traffic/adjust
func (h *TrafficHandler) Adjust(c echo.Context) error {
	var req models.AdjustTrafficRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.TenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}
	if req.Delta == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "delta cannot be 0")
	}
	if req.Reason == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "reason is required")
	}

	if err := h.trafficService.AdjustTraffic(c.Request().Context(), &req); err != nil {
		if err == service.ErrInsufficientPoolTraffic {
			return echo.NewHTTPError(http.StatusBadRequest, "insufficient traffic in pool")
		}
		if err == service.ErrInsufficientTenantTraffic {
			return echo.NewHTTPError(http.StatusBadRequest, "insufficient tenant traffic")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to adjust traffic")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":   "traffic adjusted successfully",
		"tenant_id": req.TenantID,
		"delta":     req.Delta,
	})
}

// Consume records traffic consumption
// POST /api/v1/admin/traffic/consume
func (h *TrafficHandler) Consume(c echo.Context) error {
	var req models.ConsumeTrafficRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.TenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}
	if req.RoomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room_id is required")
	}
	if req.Amount <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "amount must be greater than 0")
	}
	if req.Duration <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "duration must be greater than 0")
	}

	response, err := h.trafficService.ConsumeTraffic(c.Request().Context(), &req)
	if err != nil {
		if err == service.ErrTenantTrafficDepleted {
			return echo.NewHTTPError(http.StatusForbidden, "tenant traffic depleted")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to consume traffic")
	}

	return c.JSON(http.StatusOK, response)
}

// GetTenantTraffic gets traffic information for a tenant
// GET /api/v1/admin/traffic/tenant/:tenant_id
func (h *TrafficHandler) GetTenantTraffic(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}

	allocation, err := h.trafficService.GetTenantTraffic(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get tenant traffic")
	}

	return c.JSON(http.StatusOK, allocation)
}

// CheckAlert checks if a tenant needs a traffic alert
// GET /api/v1/admin/traffic/tenant/:tenant_id/alert
func (h *TrafficHandler) CheckAlert(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}

	alert, err := h.trafficService.CheckTrafficAlert(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to check traffic alert")
	}

	if alert == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"has_alert": false,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"has_alert": true,
		"alert":     alert,
	})
}

// ListConsumptions lists traffic consumption records for a tenant
// GET /api/v1/admin/traffic/tenant/:tenant_id/consumptions
func (h *TrafficHandler) ListConsumptions(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	consumptions, err := h.trafficService.ListTenantConsumptions(c.Request().Context(), tenantID, limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list consumptions")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": consumptions,
	})
}


// RechargePrepaid recharges or adjusts a tenant's prepaid balance
// POST /api/v1/admin/prepaid/recharge
func (h *TrafficHandler) RechargePrepaid(c echo.Context) error {
	var req models.PrepaidRechargeRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.TenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}
	if req.Amount == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "amount cannot be zero")
	}

	response, err := h.trafficService.RechargePrepaidBalance(c.Request().Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrInsufficientBalance) {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update prepaid balance")
	}

	action := "recharged"
	if req.Amount < 0 {
		action = "adjusted"
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":     fmt.Sprintf("prepaid balance %s successfully", action),
		"tenant_id":   req.TenantID,
		"amount":      req.Amount,
		"new_balance": response.Balance,
	})
}

// GetPrepaidBalance gets a tenant's prepaid balance
// GET /api/v1/admin/prepaid/tenant/:tenant_id
func (h *TrafficHandler) GetPrepaidBalance(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}

	response, err := h.trafficService.GetTenantPrepaidBalance(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get prepaid balance")
	}

	return c.JSON(http.StatusOK, response)
}

// CheckPrepaidAlert checks if a tenant needs a prepaid balance alert
// GET /api/v1/admin/prepaid/tenant/:tenant_id/alert
func (h *TrafficHandler) CheckPrepaidAlert(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}

	alert, err := h.trafficService.CheckPrepaidAlert(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to check prepaid alert")
	}

	if alert == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"has_alert": false,
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"has_alert": true,
		"alert":     alert,
	})
}

// ListPrepaidRechargeLogs lists prepaid recharge logs for a tenant
// GET /api/v1/admin/prepaid/tenant/:tenant_id/logs
func (h *TrafficHandler) ListPrepaidRechargeLogs(c echo.Context) error {
	tenantID := c.Param("tenant_id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	logs, err := h.trafficService.ListPrepaidRechargeLogs(c.Request().Context(), tenantID, limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list recharge logs")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": logs,
	})
}
