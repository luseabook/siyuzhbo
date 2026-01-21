package handler

import (
	"net/http"
	"strconv"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// KeyHandler handles key management HTTP requests
type KeyHandler struct {
	keyService *service.KeyService
}

// NewKeyHandler creates a new KeyHandler
func NewKeyHandler(keyService *service.KeyService) *KeyHandler {
	return &KeyHandler{keyService: keyService}
}

// StoreKey stores a new system key
// POST /api/v1/admin/keys
func (h *KeyHandler) StoreKey(c echo.Context) error {
	var req models.CreateKeyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.KeyType == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key_type is required")
	}
	if req.KeyName == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key_name is required")
	}
	if req.KeyValue == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key_value is required")
	}

	key, err := h.keyService.StoreKey(c.Request().Context(), &req)
	if err != nil {
		if err == service.ErrKeyAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "key already exists")
		}
		if err == service.ErrEncryptionFailed {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to encrypt key")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to store key")
	}

	return c.JSON(http.StatusCreated, key)
}

// GetKey gets a system key by ID
// GET /api/v1/admin/keys/:id
func (h *KeyHandler) GetKey(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key ID is required")
	}

	key, err := h.keyService.GetKey(c.Request().Context(), id)
	if err != nil {
		if err == service.ErrKeyNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "key not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get key")
	}

	return c.JSON(http.StatusOK, key)
}

// UpdateKey updates a system key
// PUT /api/v1/admin/keys/:id
func (h *KeyHandler) UpdateKey(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key ID is required")
	}

	var req models.UpdateKeyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	key, err := h.keyService.UpdateKey(c.Request().Context(), id, &req)
	if err != nil {
		if err == service.ErrKeyNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "key not found")
		}
		if err == service.ErrEncryptionFailed {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to encrypt key")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update key")
	}

	return c.JSON(http.StatusOK, key)
}

// DeleteKey deletes a system key
// DELETE /api/v1/admin/keys/:id
func (h *KeyHandler) DeleteKey(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key ID is required")
	}

	if err := h.keyService.DeleteKey(c.Request().Context(), id); err != nil {
		if err == service.ErrKeyNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "key not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete key")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "key deleted successfully"})
}

// ListKeys lists system keys with pagination
// GET /api/v1/admin/keys
func (h *KeyHandler) ListKeys(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	keyType := c.QueryParam("key_type")

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	result, err := h.keyService.ListKeys(c.Request().Context(), keyType, page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list keys")
	}

	return c.JSON(http.StatusOK, result)
}

// GetAliyunLiveConfig gets the Aliyun Live configuration
// GET /api/v1/admin/keys/aliyun-live
func (h *KeyHandler) GetAliyunLiveConfig(c echo.Context) error {
	config, err := h.keyService.GetAliyunLiveConfig(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get Aliyun Live config")
	}

	// Mask the auth key for security
	if config.AuthKey != "" {
		config.AuthKey = "********"
	}

	return c.JSON(http.StatusOK, config)
}

// SetAliyunLiveConfig sets the Aliyun Live configuration
// PUT /api/v1/admin/keys/aliyun-live
func (h *KeyHandler) SetAliyunLiveConfig(c echo.Context) error {
	var config models.AliyunLiveConfig
	if err := c.Bind(&config); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.keyService.SetAliyunLiveConfig(c.Request().Context(), &config); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to set Aliyun Live config")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Aliyun Live config updated successfully"})
}

// GeneratePushURL generates a push URL for a tenant's live room
// POST /api/v1/live/push-url
func (h *KeyHandler) GeneratePushURL(c echo.Context) error {
	var req models.GeneratePushURLRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.TenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant_id is required")
	}
	if req.RoomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room_id is required")
	}

	result, err := h.keyService.GeneratePushURL(c.Request().Context(), &req)
	if err != nil {
		switch err {
		case service.ErrTenantPushDisabled:
			return echo.NewHTTPError(http.StatusForbidden, "tenant push permission is disabled")
		case service.ErrTenantNotActive:
			return echo.NewHTTPError(http.StatusForbidden, "tenant is not active")
		case service.ErrInsufficientTraffic:
			return echo.NewHTTPError(http.StatusPaymentRequired, "insufficient traffic quota")
		case service.ErrInsufficientBalance:
			return echo.NewHTTPError(http.StatusPaymentRequired, "insufficient prepaid balance")
		case service.ErrLiveConfigNotFound:
			return echo.NewHTTPError(http.StatusServiceUnavailable, "live service not configured")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to generate push URL")
		}
	}

	return c.JSON(http.StatusOK, result)
}

// GetPushURLLogs gets push URL logs with filtering
// GET /api/v1/admin/push-url-logs
func (h *KeyHandler) GetPushURLLogs(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.PushURLLogFilter{
		TenantID:  c.QueryParam("tenant_id"),
		RoomID:    c.QueryParam("room_id"),
		Status:    c.QueryParam("status"),
		StartTime: c.QueryParam("start_time"),
		EndTime:   c.QueryParam("end_time"),
		Page:      page,
		PerPage:   perPage,
	}

	result, err := h.keyService.GetPushURLLogs(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get push URL logs")
	}

	return c.JSON(http.StatusOK, result)
}

// DisableTenantPush disables push permission for a tenant
// POST /api/v1/admin/tenants/:id/disable-push
func (h *KeyHandler) DisableTenantPush(c echo.Context) error {
	tenantID := c.Param("id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Get current user ID from context
	userID, _ := c.Get("user_id").(string)

	if err := h.keyService.DisableTenantPush(c.Request().Context(), tenantID, userID, req.Reason); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to disable tenant push")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "tenant push disabled successfully"})
}

// EnableTenantPush enables push permission for a tenant
// POST /api/v1/admin/tenants/:id/enable-push
func (h *KeyHandler) EnableTenantPush(c echo.Context) error {
	tenantID := c.Param("id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	if err := h.keyService.EnableTenantPush(c.Request().Context(), tenantID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to enable tenant push")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "tenant push enabled successfully"})
}

// GetTenantPushPermission gets tenant push permission status
// GET /api/v1/admin/tenants/:id/push-permission
func (h *KeyHandler) GetTenantPushPermission(c echo.Context) error {
	tenantID := c.Param("id")
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	perm, err := h.keyService.GetTenantPushPermission(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get push permission")
	}

	return c.JSON(http.StatusOK, perm)
}
