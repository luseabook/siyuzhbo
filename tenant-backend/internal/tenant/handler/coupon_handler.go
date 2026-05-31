package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// CouponHandler handles coupon management requests
type CouponHandler struct {
	service *service.CouponService
}

// NewCouponHandler creates a new coupon handler
func NewCouponHandler(svc *service.CouponService) *CouponHandler {
	return &CouponHandler{service: svc}
}

// List returns coupons with filtering and pagination
func (h *CouponHandler) List(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	filter := &service.CouponFilter{
		Name:      c.QueryParam("name"),
		Type:      service.CouponType(c.QueryParam("type")),
		Status:    service.CouponStatus(c.QueryParam("status")),
		StartDate: c.QueryParam("start_date"),
		EndDate:   c.QueryParam("end_date"),
		Page:      1,
		PageSize:  20,
	}

	if page, err := strconv.Atoi(c.QueryParam("page")); err == nil && page > 0 {
		filter.Page = page
	}
	if pageSize, err := strconv.Atoi(c.QueryParam("page_size")); err == nil && pageSize > 0 {
		filter.PageSize = pageSize
	}

	coupons, total, stats, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"list":  coupons,
		"total": total,
		"stats": stats,
	})
}

// GetByID returns a coupon by ID
func (h *CouponHandler) GetByID(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	coupon, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "优惠券不存在")
	}

	return c.JSON(http.StatusOK, coupon)
}

// Create creates a new coupon
func (h *CouponHandler) Create(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	var req service.CreateCouponRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	coupon, err := h.service.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, coupon)
}

// Update updates a coupon
func (h *CouponHandler) Update(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	var req service.CreateCouponRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	coupon, err := h.service.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, coupon)
}

// Delete deletes a coupon
func (h *CouponHandler) Delete(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	if err := h.service.Delete(c.Request().Context(), tenantID, id); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "删除成功"})
}

// UpdateStatus updates coupon status
func (h *CouponHandler) UpdateStatus(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")

	var req struct {
		Status service.CouponStatus `json:"status"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.service.UpdateStatus(c.Request().Context(), tenantID, id, req.Status); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "状态更新成功"})
}

// GetStatistics returns coupon statistics
func (h *CouponHandler) GetStatistics(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, stats)
}

// Distribute distributes coupons to users
func (h *CouponHandler) Distribute(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)

	var req struct {
		CouponID string   `json:"coupon_id"`
		UserIDs  []string `json:"user_ids"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	successCount, failedCount, failedUsers, err := h.service.DistributeCoupons(c.Request().Context(), tenantID, req.CouponID, req.UserIDs)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success_count": successCount,
		"failed_count":  failedCount,
		"failed_users":  failedUsers,
	})
}

// GetRecords returns coupon receive/use records
func (h *CouponHandler) GetRecords(c echo.Context) error {
	tenantID := c.Get("tenant_id").(string)
	id := c.Param("id")
	page := 1
	pageSize := 20
	if v, err := strconv.Atoi(c.QueryParam("page")); err == nil && v > 0 {
		page = v
	}
	if v, err := strconv.Atoi(c.QueryParam("page_size")); err == nil && v > 0 {
		pageSize = v
	}

	records, total, err := h.service.GetRecords(c.Request().Context(), tenantID, id, page, pageSize)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"list":  records,
		"total": total,
	})
}
