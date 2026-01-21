package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

type UserCouponHandler struct {
	service *service.UserCouponService
}

func NewUserCouponHandler(svc *service.UserCouponService) *UserCouponHandler {
	return &UserCouponHandler{service: svc}
}

func (h *UserCouponHandler) List(c echo.Context) error {
	userID := c.Get("user_id").(string)
	status := c.QueryParam("status")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	coupons, total, err := h.service.List(c.Request().Context(), userID, status, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  coupons,
			"total": total,
		},
	})
}

func (h *UserCouponHandler) Receive(c echo.Context) error {
	userID := c.Get("user_id").(string)
	couponID := c.Param("id")
	
	coupon, err := h.service.Receive(c.Request().Context(), userID, couponID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "领取成功",
		"data":    coupon,
	})
}

// GetStats returns user's coupon statistics
// GET /api/v1/user/coupons/stats
func (h *UserCouponHandler) GetStats(c echo.Context) error {
	userID := c.Get("user_id").(string)
	
	stats, err := h.service.GetStats(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}

// GetCenter returns available coupons in the coupon center
// GET /api/v1/user/coupons/center
func (h *UserCouponHandler) GetCenter(c echo.Context) error {
	userID := c.Get("user_id").(string)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	coupons, total, err := h.service.GetCenterCoupons(c.Request().Context(), userID, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  coupons,
			"total": total,
		},
	})
}

// GetAvailable returns available coupons for an order
// GET /api/v1/user/coupons/available
func (h *UserCouponHandler) GetAvailable(c echo.Context) error {
	userID := c.Get("user_id").(string)
	amountStr := c.QueryParam("amount")
	
	// Parse amount, default to 0 if not provided
	amount := 0.0
	if amountStr != "" {
		if parsed, err := strconv.ParseFloat(amountStr, 64); err == nil {
			amount = parsed
		}
	}

	coupons, err := h.service.GetAvailableCoupons(c.Request().Context(), userID, amount)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}

	// Return empty array if no coupons, not 404
	if coupons == nil {
		coupons = []*service.UserCoupon{}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": coupons,
	})
}
