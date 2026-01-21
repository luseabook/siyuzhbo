package handler

import (
	"net/http"
	"strconv"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/internal/admin/service"
	"live-commerce-admin/pkg/logger"

	"github.com/labstack/echo/v4"
)

// TenantHandler handles tenant HTTP requests
type TenantHandler struct {
	tenantService *service.TenantService
	log           *logger.Logger
}

// NewTenantHandler creates a new TenantHandler
func NewTenantHandler(tenantService *service.TenantService) *TenantHandler {
	return &TenantHandler{
		tenantService: tenantService,
		log:           tenantService.GetLogger(),
	}
}

// Create creates a new tenant
// POST /api/v1/admin/tenants
func (h *TenantHandler) Create(c echo.Context) error {
	var req models.CreateTenantRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant name is required")
	}
	if req.ContactName == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "contact name is required")
	}
	if req.ContactPhone == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "contact phone is required")
	}
	if req.Email == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "email is required")
	}

	tenant, err := h.tenantService.Create(c.Request().Context(), &req)
	if err != nil {
		if err == repository.ErrTenantAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "tenant already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create tenant")
	}

	return c.JSON(http.StatusCreated, tenant)
}


// GetByID gets a tenant by ID
// GET /api/v1/admin/tenants/:id
func (h *TenantHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	tenant, err := h.tenantService.GetByID(c.Request().Context(), id)
	if err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get tenant")
	}

	return c.JSON(http.StatusOK, tenant)
}

// Update updates a tenant
// PUT /api/v1/admin/tenants/:id
func (h *TenantHandler) Update(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	var req models.UpdateTenantRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	tenant, err := h.tenantService.Update(c.Request().Context(), id, &req)
	if err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update tenant")
	}

	return c.JSON(http.StatusOK, tenant)
}

// Delete deletes a tenant
// DELETE /api/v1/admin/tenants/:id
func (h *TenantHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	if err := h.tenantService.Delete(c.Request().Context(), id); err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete tenant")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "tenant deleted successfully"})
}

// List lists tenants with pagination
// GET /api/v1/admin/tenants
func (h *TenantHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	status := c.QueryParam("status")
	name := c.QueryParam("name")

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.TenantFilter{
		Status: status,
		Name:   name,
		Page:   page,
		PerPage: perPage,
	}

	result, err := h.tenantService.List(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list tenants")
	}

	return c.JSON(http.StatusOK, result)
}

// Approve approves a tenant and creates their schema
// POST /api/v1/admin/tenants/:id/approve
func (h *TenantHandler) Approve(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	if err := h.tenantService.Approve(c.Request().Context(), id); err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		if err == service.ErrTenantAlreadyApproved {
			return echo.NewHTTPError(http.StatusBadRequest, "tenant is already approved")
		}
		if err == service.ErrTenantDisabled {
			return echo.NewHTTPError(http.StatusBadRequest, "cannot approve a disabled tenant")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to approve tenant: "+err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "tenant approved successfully"})
}

// Disable disables a tenant
// POST /api/v1/admin/tenants/:id/disable
func (h *TenantHandler) Disable(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	if err := h.tenantService.Disable(c.Request().Context(), id); err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		if err == service.ErrTenantAlreadyDisabled {
			return echo.NewHTTPError(http.StatusBadRequest, "tenant is already disabled")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to disable tenant")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "tenant disabled successfully"})
}

// Enable enables a disabled tenant
// POST /api/v1/admin/tenants/:id/enable
func (h *TenantHandler) Enable(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	if err := h.tenantService.Enable(c.Request().Context(), id); err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		if err == service.ErrTenantNotDisabled {
			return echo.NewHTTPError(http.StatusBadRequest, "tenant is not disabled")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to enable tenant")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "tenant enabled successfully"})
}

// GetSecretKey gets the secret key for a tenant (admin only)
// GET /api/v1/admin/tenants/:id/secret-key
func (h *TenantHandler) GetSecretKey(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	secretKey, err := h.tenantService.GetSecretKey(c.Request().Context(), id)
	if err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get secret key")
	}

	return c.JSON(http.StatusOK, map[string]string{"secret_key": secretKey})
}

// RegenerateSecretKey regenerates the secret key for a tenant
// POST /api/v1/admin/tenants/:id/regenerate-secret-key
func (h *TenantHandler) RegenerateSecretKey(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	secretKey, err := h.tenantService.RegenerateSecretKey(c.Request().Context(), id)
	if err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to regenerate secret key")
	}

	return c.JSON(http.StatusOK, map[string]string{"secret_key": secretKey})
}

// ========== 任务 4.3: 租户资源配额管理 ==========

// GetQuota gets tenant quota settings
// GET /api/v1/admin/tenants/:id/quota
func (h *TenantHandler) GetQuota(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	quota, err := h.tenantService.GetQuota(c.Request().Context(), id)
	if err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get tenant quota")
	}

	return c.JSON(http.StatusOK, quota)
}

// UpdateQuota updates tenant quota settings
// PUT /api/v1/admin/tenants/:id/quota
func (h *TenantHandler) UpdateQuota(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	var req models.UpdateQuotaRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	quota, err := h.tenantService.UpdateQuota(c.Request().Context(), id, &req)
	if err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update tenant quota")
	}

	return c.JSON(http.StatusOK, quota)
}

// GetQuotaUsage gets tenant quota usage
// GET /api/v1/admin/tenants/:id/quota-usage
func (h *TenantHandler) GetQuotaUsage(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	usage, err := h.tenantService.GetQuotaUsage(c.Request().Context(), id)
	if err != nil {
		h.log.Error("Failed to get quota usage", "tenant_id", id, "error", err)
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get quota usage")
	}

	return c.JSON(http.StatusOK, usage)
}

// CheckQuotaExceeded checks if tenant has exceeded any quota
// GET /api/v1/admin/tenants/:id/quota-check
func (h *TenantHandler) CheckQuotaExceeded(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	exceeded, err := h.tenantService.CheckQuotaExceeded(c.Request().Context(), id)
	if err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to check quota")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"tenant_id": id,
		"exceeded":  exceeded,
	})
}

// ========== 任务 4.4: 租户监控数据查询 ==========

// GetMonitorData gets complete monitoring data for a tenant
// GET /api/v1/admin/tenants/:id/monitor
func (h *TenantHandler) GetMonitorData(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
	}

	data, err := h.tenantService.GetTenantMonitorData(c.Request().Context(), id)
	if err != nil {
		if err == repository.ErrTenantNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "tenant not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get monitor data")
	}

	return c.JSON(http.StatusOK, data)
}

// GetTenantsOverview gets overview statistics for all tenants
// GET /api/v1/admin/tenants/overview
func (h *TenantHandler) GetTenantsOverview(c echo.Context) error {
	overview, err := h.tenantService.GetTenantsOverview(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get tenants overview")
	}

	return c.JSON(http.StatusOK, overview)
}

// ListMonitorData lists tenant monitoring data with pagination
// GET /api/v1/admin/tenants/monitor
func (h *TenantHandler) ListMonitorData(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	status := c.QueryParam("status")
	sortBy := c.QueryParam("sort_by")
	sortOrder := c.QueryParam("sort_order")
	alertOnly := c.QueryParam("alert_only") == "true"

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.TenantMonitorFilter{
		Status:    status,
		SortBy:    sortBy,
		SortOrder: sortOrder,
		AlertOnly: alertOnly,
		Page:      page,
		PerPage:   perPage,
	}

	result, err := h.tenantService.ListTenantMonitorData(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list monitor data")
	}

	return c.JSON(http.StatusOK, result)
}
