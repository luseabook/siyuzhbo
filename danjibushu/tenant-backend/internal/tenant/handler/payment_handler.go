package handler

import (
	"io"
	"net/http"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// PaymentHandler handles payment HTTP requests
type PaymentHandler struct {
	service *service.PaymentService
}

// NewPaymentHandler creates a new PaymentHandler
func NewPaymentHandler(service *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

// CreatePayment handles POST /user/orders/:id/pay - create payment for order
// Requirements 32.4: Initiate WeChat JSAPI payment
func (h *PaymentHandler) CreatePayment(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")

	req := &models.CreatePaymentRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}
	req.OrderID = orderID

	if req.OpenID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "OpenID is required"})
	}

	result, err := h.service.CreatePayment(c.Request().Context(), tenantID, req)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		if err == service.ErrOrderAlreadyPaid {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order already paid"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// PaymentNotify handles POST /payment/notify - WeChat payment callback
// Requirements 32.5: Handle payment callback
func (h *PaymentHandler) PaymentNotify(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	notify := &models.WechatPaymentNotify{}
	if err := c.Bind(notify); err != nil {
		return c.XML(http.StatusOK, models.PaymentCallbackResponse{
			ReturnCode: "FAIL",
			ReturnMsg:  "Invalid request",
		})
	}

	if err := h.service.HandlePaymentNotify(c.Request().Context(), tenantID, notify); err != nil {
		return c.XML(http.StatusOK, models.PaymentCallbackResponse{
			ReturnCode: "FAIL",
			ReturnMsg:  err.Error(),
		})
	}

	return c.XML(http.StatusOK, models.PaymentCallbackResponse{
		ReturnCode: "SUCCESS",
		ReturnMsg:  "OK",
	})
}

// GetPayment handles GET /user/orders/:id/payment - get payment info
func (h *PaymentHandler) GetPayment(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")

	payment, err := h.service.GetPaymentByOrderID(c.Request().Context(), tenantID, orderID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Payment not found"})
	}

	return c.JSON(http.StatusOK, payment)
}

// HuifuPaymentNotify handles POST /payment/huifu/notify - Huifu payment callback
// 注意：汇付回调没有 JWT token，所以使用 HandleHuifuNotifyPublic 自动查找租户
func (h *PaymentHandler) HuifuPaymentNotify(c echo.Context) error {
	// 读取原始请求体
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"resp_code": "000001",
			"resp_desc": "读取请求失败",
		})
	}

	// 尝试获取 tenantID，如果没有则使用 Public 方法自动查找
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		if tid, ok := c.Get("tenant_id").(string); ok && tid != "" {
			tenantID = tid
		}
	}

	// 使用 HandleHuifuNotifyPublic，它会自动查找订单所属的租户
	if err := h.service.HandleHuifuNotifyPublic(c.Request().Context(), tenantID, body); err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"resp_code": "000001",
			"resp_desc": err.Error(),
		})
	}

	// 汇付要求返回成功响应
	return c.JSON(http.StatusOK, map[string]interface{}{
		"resp_code": "000000",
		"resp_desc": "success",
	})
}

// HuifuPaymentNotifyPublic handles POST /huifu/notify - Huifu payment callback (public endpoint)
// This endpoint doesn't require authentication and gets tenantID from config
func (h *PaymentHandler) HuifuPaymentNotifyPublic(c echo.Context) error {
	// 读取原始请求体
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"resp_code": "000001",
			"resp_desc": "读取请求失败",
		})
	}

	// 从配置获取默认租户ID（独立部署模式）
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		// 尝试从 TenantMiddleware 设置的值获取
		if tid, ok := c.Get("tenant_id").(string); ok && tid != "" {
			tenantID = tid
		}
	}

	if err := h.service.HandleHuifuNotifyPublic(c.Request().Context(), tenantID, body); err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"resp_code": "000001",
			"resp_desc": err.Error(),
		})
	}

	// 汇付要求返回成功响应
	return c.JSON(http.StatusOK, map[string]interface{}{
		"resp_code": "000000",
		"resp_desc": "success",
	})
}
