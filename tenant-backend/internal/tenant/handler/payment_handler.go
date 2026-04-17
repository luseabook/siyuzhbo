package handler

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

const maxPaymentCallbackBodySize int64 = 1 << 20 // 1 MiB

func readLimitedBody(req *http.Request, maxBytes int64) ([]byte, error) {
	reader := io.LimitReader(req.Body, maxBytes+1)
	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxBytes {
		return nil, fmt.Errorf("request body too large")
	}
	return body, nil
}

// PaymentHandler handles payment HTTP requests
type PaymentHandler struct {
	service         *service.PaymentService
	callbackService *service.PaymentCallbackService
}

// NewPaymentHandler creates a new PaymentHandler
func NewPaymentHandler(service *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

// SetCallbackService sets the callback service for multi-merchant support
// Requirements 4.1-4.5: Support multi-merchant callback handling
func (h *PaymentHandler) SetCallbackService(callbackService *service.PaymentCallbackService) {
	h.callbackService = callbackService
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

	// 如果前端没有传 OpenID，从 JWT token 中获取用户ID，然后查询数据库获取 openid
	if req.OpenID == "" {
		// 尝试从 context 获取用户ID
		userID := middleware.GetUserID(c)
		if userID != "" {
			// 从数据库查询用户的 openid
			openID, err := h.service.GetUserOpenID(c.Request().Context(), tenantID, userID)
			if err == nil && openID != "" {
				req.OpenID = openID
			}
		}
	}

	// 如果还是没有 OpenID，返回错误
	if req.OpenID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "OpenID is required, please re-login"})
	}

	// 获取客户端 IP
	clientIP := c.RealIP()

	// 使用具备多商户轮换和自动重试能力的下单链路
	result, err := h.service.CreatePaymentWithRetry(c.Request().Context(), tenantID, req, clientIP)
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
// Requirements 4.1-4.5: Support multi-merchant callback handling
func (h *PaymentHandler) PaymentNotify(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	// Read raw body for signature verification
	body, err := readLimitedBody(c.Request(), maxPaymentCallbackBodySize)
	if err != nil {
		return c.XML(http.StatusOK, models.PaymentCallbackResponse{
			ReturnCode: "FAIL",
			ReturnMsg:  "Failed to read request body",
		})
	}

	// 1. Try Parse as V3 JSON (API v3)
	// API v3 callbacks are JSON and contain "resource_type"
	notifyV3 := &models.WechatPaymentNotifyV3{}
	if err := json.Unmarshal(body, notifyV3); err == nil && notifyV3.ResourceType == "encrypt-resource" {
		// This is a V3 callback
		headers := map[string]string{
			"Wechatpay-Serial":    c.Request().Header.Get("Wechatpay-Serial"),
			"Wechatpay-Signature": c.Request().Header.Get("Wechatpay-Signature"),
			"Wechatpay-Timestamp": c.Request().Header.Get("Wechatpay-Timestamp"),
			"Wechatpay-Nonce":     c.Request().Header.Get("Wechatpay-Nonce"),
		}

		// SECURITY: Ensure callback service is initialized
		if h.callbackService == nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"code":    "FAIL",
				"message": "callback service not initialized",
			})
		}

		if err := h.callbackService.HandleMultiMerchantNotifyV3(c.Request().Context(), tenantID, notifyV3, headers, string(body)); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"code":    "FAIL",
				"message": err.Error(),
			})
		}
		return c.JSON(http.StatusOK, map[string]string{
			"code":    "SUCCESS",
			"message": "OK",
		})
	}

	// 2. Fallback to Parse XML (API v2)
	// Parse XML to get notify data and raw params
	notify := &models.WechatPaymentNotify{}
	if err := xml.Unmarshal(body, notify); err != nil {
		return c.XML(http.StatusOK, models.PaymentCallbackResponse{
			ReturnCode: "FAIL",
			ReturnMsg:  "Invalid XML format",
		})
	}

	// Parse raw params for signature verification
	rawParams := parseXMLToMap(body)

	// Requirements 4.1-4.5: Use multi-merchant callback service if available
	if h.callbackService != nil && notify.MchID != "" {
		if err := h.callbackService.HandleMultiMerchantNotify(c.Request().Context(), tenantID, notify, rawParams); err != nil {
			// Log the error but return appropriate response
			if err == service.ErrCallbackVerifyFailed {
				return c.XML(http.StatusOK, models.PaymentCallbackResponse{
					ReturnCode: "FAIL",
					ReturnMsg:  "Signature verification failed",
				})
			}
			if err == service.ErrCallbackMerchantNotFound {
				return c.XML(http.StatusOK, models.PaymentCallbackResponse{
					ReturnCode: "FAIL",
					ReturnMsg:  "Merchant not found",
				})
			}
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

	// Fall back to standard payment notify handling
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

// PaymentNotifyPublic handles POST /payment/wechat/notify - WeChat payment callback (public)
// This endpoint performs cross-tenant lookup and does not rely on middleware headers
func (h *PaymentHandler) PaymentNotifyPublic(c echo.Context) error {
	// Try to get tenantID from context (if available via config or optional middleware)
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		if tid, ok := c.Get("tenant_id").(string); ok && tid != "" {
			tenantID = tid
		}
	}

	// Read raw body
	body, err := readLimitedBody(c.Request(), maxPaymentCallbackBodySize)
	if err != nil {
		return c.XML(http.StatusOK, models.PaymentCallbackResponse{
			ReturnCode: "FAIL",
			ReturnMsg:  "Failed to read request body",
		})
	}

	// 1. Try Parse as V3 JSON (API v3) for Multi-Merchant Public Callback
	notifyV3 := &models.WechatPaymentNotifyV3{}
	if err := json.Unmarshal(body, notifyV3); err == nil && notifyV3.ResourceType == "encrypt-resource" {
		// This is a V3 callback on the public endpoint
		// SECURITY: Ensure callback service is initialized
		if h.callbackService == nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"code":    "FAIL",
				"message": "callback service not initialized",
			})
		}

		headers := map[string]string{
			"Wechatpay-Serial":    c.Request().Header.Get("Wechatpay-Serial"),
			"Wechatpay-Signature": c.Request().Header.Get("Wechatpay-Signature"),
			"Wechatpay-Timestamp": c.Request().Header.Get("Wechatpay-Timestamp"),
			"Wechatpay-Nonce":     c.Request().Header.Get("Wechatpay-Nonce"),
		}

		if err := h.callbackService.HandlePaymentNotifyPublicV3(c.Request().Context(), notifyV3, headers, string(body)); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"code":    "FAIL",
				"message": err.Error(),
			})
		}
		return c.JSON(http.StatusOK, map[string]string{
			"code":    "SUCCESS",
			"message": "OK",
		})
	}

	// Parse XML to get notify data
	notify := &models.WechatPaymentNotify{}
	if err := xml.Unmarshal(body, notify); err != nil {
		return c.XML(http.StatusOK, models.PaymentCallbackResponse{
			ReturnCode: "FAIL",
			ReturnMsg:  "Invalid XML format",
		})
	}

	// Parse raw params for signature verification if needed (handled in service)
	// rawParams := parseXMLToMap(body)

	// Call public service method which handles tenant lookup
	// Note: We don't support multi-merchant lookup in this public handler yet,
	// unless we enhance HandlePaymentNotifyPublic to also do that lookup.
	// For now, this fixes the standard WeChat Pay callback issue.
	if err := h.service.HandlePaymentNotifyPublic(c.Request().Context(), tenantID, notify); err != nil {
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

// parseXMLToMap parses XML body to a map for signature verification
func parseXMLToMap(body []byte) map[string]string {
	result := make(map[string]string)

	// Simple XML parsing for WeChat callback format
	// WeChat callbacks use a simple <xml><key>value</key></xml> format
	type xmlItem struct {
		XMLName xml.Name
		Value   string `xml:",chardata"`
	}
	type xmlMap struct {
		XMLName xml.Name
		Items   []xmlItem `xml:",any"`
	}

	var data xmlMap
	if err := xml.Unmarshal(body, &data); err != nil {
		return result
	}

	for _, item := range data.Items {
		result[item.XMLName.Local] = item.Value
	}

	return result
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
	body, err := readLimitedBody(c.Request(), maxPaymentCallbackBodySize)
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
	body, err := readLimitedBody(c.Request(), maxPaymentCallbackBodySize)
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
