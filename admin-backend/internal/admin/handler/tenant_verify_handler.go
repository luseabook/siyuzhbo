package handler

import (
	"net/http"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// TenantVerifyHandler handles tenant verification HTTP requests
// Implements Requirements 6.1, 6.2, 6.5
type TenantVerifyHandler struct {
	verifyService *service.TenantVerifyService
}

// NewTenantVerifyHandler creates a new TenantVerifyHandler
func NewTenantVerifyHandler(verifyService *service.TenantVerifyService) *TenantVerifyHandler {
	return &TenantVerifyHandler{verifyService: verifyService}
}

// VerifyTenant handles tenant identity verification
// POST /api/v1/tenant/verify
// Implements Requirement 6.1: WHEN Tenant_System启动 THEN Tenant_System SHALL 向Admin_System发送身份验证请求
func (h *TenantVerifyHandler) VerifyTenant(c echo.Context) error {
	var req models.VerifyTenantRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate required fields
	if req.TenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}
	if req.SecretKey == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "secret_key is required")
	}

	resp, err := h.verifyService.VerifyTenant(c.Request().Context(), &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "verification failed")
	}

	// Return appropriate status based on verification result
	if !resp.Valid {
		return c.JSON(http.StatusUnauthorized, resp)
	}

	return c.JSON(http.StatusOK, resp)
}

// Heartbeat handles heartbeat from tenant system
// POST /api/v1/tenant/heartbeat
// Implements Requirements 6.2, 6.5:
// - 6.2: WHILE Tenant_System运行中 THEN Tenant_System SHALL 每5分钟向Admin_System发送心跳请求
// - 6.5: WHEN Admin_System收到心跳请求 THEN Admin_System SHALL 验证租户状态并返回服务配置更新
func (h *TenantVerifyHandler) Heartbeat(c echo.Context) error {
	var req models.HeartbeatRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate required fields
	if req.TenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}
	if req.Token == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "token is required")
	}

	resp, err := h.verifyService.HandleHeartbeat(c.Request().Context(), &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "heartbeat processing failed")
	}

	// Return appropriate status based on heartbeat result
	if !resp.Valid {
		return c.JSON(http.StatusUnauthorized, resp)
	}

	return c.JSON(http.StatusOK, resp)
}

// GetHeartbeatStatus gets the last heartbeat status for a tenant (admin only)
// GET /api/v1/admin/tenants/:id/heartbeat-status
func (h *TenantVerifyHandler) GetHeartbeatStatus(c echo.Context) error {
	tenantID := c.Param("id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	status, lastHeartbeat, err := h.verifyService.GetTenantHeartbeatStatus(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"tenant_id":      tenantID,
			"status":         "unknown",
			"last_heartbeat": nil,
			"message":        "no heartbeat recorded",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"tenant_id":      tenantID,
		"status":         status,
		"last_heartbeat": lastHeartbeat,
	})
}
