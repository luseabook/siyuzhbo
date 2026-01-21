package handler

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// OperatorAuthHandler handles operator authentication
type OperatorAuthHandler struct {
	service *service.OperatorAuthService
}

// NewOperatorAuthHandler creates a new OperatorAuthHandler
func NewOperatorAuthHandler(service *service.OperatorAuthService) *OperatorAuthHandler {
	return &OperatorAuthHandler{service: service}
}

// Login handles operator login
// POST /api/v1/operator/login
func (h *OperatorAuthHandler) Login(c echo.Context) error {
	// Get tenant ID from context (set by TenantMiddleware)
	tenantID := c.Get("tenant_id")
	if tenantID == nil || tenantID.(string) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4001,
			"message": "缺少租户标识",
		})
	}

	var req service.LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4002,
			"message": "请求参数错误",
		})
	}

	if req.Username == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4003,
			"message": "用户名和密码不能为空",
		})
	}

	// Get client IP
	clientIP := c.RealIP()

	// Login
	resp, err := h.service.Login(c.Request().Context(), tenantID.(string), &req, clientIP)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"code":    4011,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, resp)
}

// GetCurrentOperator gets current logged in operator info
// GET /api/v1/operator/me
func (h *OperatorAuthHandler) GetCurrentOperator(c echo.Context) error {
	operatorID := c.Get("operator_id")
	operatorName := c.Get("operator_name")
	operatorRole := c.Get("operator_role")
	tenantID := c.Get("tenant_id")

	return c.JSON(http.StatusOK, map[string]interface{}{
		"id":        operatorID,
		"name":      operatorName,
		"role":      operatorRole,
		"tenant_id": tenantID,
	})
}

// ChangePassword changes operator password
// POST /api/v1/operator/change-password
func (h *OperatorAuthHandler) ChangePassword(c echo.Context) error {
	operatorID := c.Get("operator_id")
	tenantID := c.Get("tenant_id")

	if operatorID == nil || tenantID == nil {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"code":    4011,
			"message": "未登录",
		})
	}

	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4001,
			"message": "请求参数错误",
		})
	}

	if req.OldPassword == "" || req.NewPassword == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4002,
			"message": "原密码和新密码不能为空",
		})
	}

	if len(req.NewPassword) < 6 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4003,
			"message": "新密码长度不能少于6位",
		})
	}

	err := h.service.ChangePassword(c.Request().Context(), tenantID.(string), operatorID.(string), req.OldPassword, req.NewPassword)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    4004,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "密码修改成功",
	})
}
