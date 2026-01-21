package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// FreightHandler handles freight template and express company HTTP requests
type FreightHandler struct {
	freightService *service.FreightService
}

// NewFreightHandler creates a new FreightHandler
func NewFreightHandler(freightService *service.FreightService) *FreightHandler {
	return &FreightHandler{freightService: freightService}
}

// Freight Template Handlers

// CreateTemplate creates a new freight template
// POST /api/v1/operator/freight/templates
// Requirements 40.1: Create freight template with name and charge type
func (h *FreightHandler) CreateTemplate(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateFreightTemplateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "template name is required")
	}
	if req.ChargeType == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "charge type is required")
	}
	if req.ChargeType != models.ChargeTypeByPiece && req.ChargeType != models.ChargeTypeByWeight {
		return echo.NewHTTPError(http.StatusBadRequest, "charge type must be 'piece' or 'weight'")
	}

	template, err := h.freightService.CreateTemplate(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create freight template")
	}

	return c.JSON(http.StatusCreated, template)
}

// GetTemplateByID gets a freight template by ID
// GET /api/v1/operator/freight/templates/:id
func (h *FreightHandler) GetTemplateByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "template ID is required")
	}

	template, err := h.freightService.GetTemplateByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrFreightTemplateNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "freight template not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get freight template")
	}

	return c.JSON(http.StatusOK, template)
}

// UpdateTemplate updates a freight template
// PUT /api/v1/operator/freight/templates/:id
// Requirements 40.5: Update template configuration
func (h *FreightHandler) UpdateTemplate(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "template ID is required")
	}

	var req models.UpdateFreightTemplateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.ChargeType != nil && *req.ChargeType != models.ChargeTypeByPiece && *req.ChargeType != models.ChargeTypeByWeight {
		return echo.NewHTTPError(http.StatusBadRequest, "charge type must be 'piece' or 'weight'")
	}

	template, err := h.freightService.UpdateTemplate(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrFreightTemplateNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "freight template not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update freight template")
	}

	return c.JSON(http.StatusOK, template)
}

// DeleteTemplate deletes a freight template
// DELETE /api/v1/operator/freight/templates/:id
// Requirements 40.6: Check if template has associated products before deletion
func (h *FreightHandler) DeleteTemplate(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "template ID is required")
	}

	if err := h.freightService.DeleteTemplate(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrFreightTemplateNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "freight template not found")
		}
		if err == repository.ErrFreightTemplateHasProducts {
			return echo.NewHTTPError(http.StatusConflict, "cannot delete template with associated products")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete freight template")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "freight template deleted successfully"})
}

// ListTemplates lists freight templates with pagination
// GET /api/v1/operator/freight/templates
func (h *FreightHandler) ListTemplates(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.FreightTemplateFilter{
		Name:    c.QueryParam("name"),
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.freightService.ListTemplates(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list freight templates")
	}

	return c.JSON(http.StatusOK, result)
}

// ListAllTemplates lists all freight templates (for dropdowns)
// GET /api/v1/operator/freight/templates/all
func (h *FreightHandler) ListAllTemplates(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	templates, err := h.freightService.ListAllTemplates(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list freight templates")
	}

	return c.JSON(http.StatusOK, templates)
}

// CalculateFreight calculates freight based on template rules
// POST /api/v1/operator/freight/calculate
// Requirements 40.7: Calculate order freight based on template rules
func (h *FreightHandler) CalculateFreight(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CalculateFreightRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.TemplateID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "template ID is required")
	}
	if req.Province == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "province is required")
	}
	if req.Quantity <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "quantity must be greater than 0")
	}

	result, err := h.freightService.CalculateFreight(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrFreightTemplateNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "freight template not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to calculate freight")
	}

	return c.JSON(http.StatusOK, result)
}

// UserCalculateFreight calculates freight for user based on address and items
// POST /api/v1/user/orders/calculate-freight
// This is the user-facing API for miniprogram/h5
func (h *FreightHandler) UserCalculateFreight(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	var req models.UserCalculateFreightRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Items) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "items is required")
	}

	// Get province and city from address or request
	var province, city string
	if req.AddressID != "" {
		var err error
		province, city, err = h.freightService.GetAddressInfo(c.Request().Context(), userID, req.AddressID)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid address")
		}
	} else if req.Province != "" {
		province = req.Province
		city = req.City
	} else {
		// No address info, return free shipping
		return c.JSON(http.StatusOK, &models.UserCalculateFreightResponse{
			Freight:    0,
			CanDeliver: true,
		})
	}

	result, err := h.freightService.UserCalculateFreight(c.Request().Context(), tenantID, &req, province, city)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to calculate freight")
	}

	return c.JSON(http.StatusOK, result)
}

// Express Company Handlers

// CreateExpressCompany creates a new express company
// POST /api/v1/operator/freight/express
func (h *FreightHandler) CreateExpressCompany(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateExpressCompanyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "company name is required")
	}
	if req.Code == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "company code is required")
	}

	company, err := h.freightService.CreateExpressCompany(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create express company")
	}

	return c.JSON(http.StatusCreated, company)
}

// GetExpressCompanyByID gets an express company by ID
// GET /api/v1/operator/freight/express/:id
func (h *FreightHandler) GetExpressCompanyByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "company ID is required")
	}

	company, err := h.freightService.GetExpressCompanyByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrExpressCompanyNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "express company not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get express company")
	}

	return c.JSON(http.StatusOK, company)
}

// UpdateExpressCompany updates an express company
// PUT /api/v1/operator/freight/express/:id
func (h *FreightHandler) UpdateExpressCompany(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "company ID is required")
	}

	var req models.UpdateExpressCompanyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	company, err := h.freightService.UpdateExpressCompany(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrExpressCompanyNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "express company not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update express company")
	}

	return c.JSON(http.StatusOK, company)
}

// DeleteExpressCompany deletes an express company
// DELETE /api/v1/operator/freight/express/:id
func (h *FreightHandler) DeleteExpressCompany(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "company ID is required")
	}

	if err := h.freightService.DeleteExpressCompany(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrExpressCompanyNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "express company not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete express company")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "express company deleted successfully"})
}

// ListExpressCompanies lists express companies with pagination
// GET /api/v1/operator/freight/express
// Requirements 41.1: View express company list
func (h *FreightHandler) ListExpressCompanies(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.ExpressCompanyFilter{
		Name:    c.QueryParam("name"),
		Page:    page,
		PerPage: perPage,
	}

	// Parse is_enabled filter
	if isEnabled := c.QueryParam("is_enabled"); isEnabled != "" {
		v := isEnabled == "true"
		filter.IsEnabled = &v
	}

	result, err := h.freightService.ListExpressCompanies(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list express companies")
	}

	return c.JSON(http.StatusOK, result)
}

// ListEnabledExpressCompanies lists all enabled express companies (for dropdowns)
// GET /api/v1/operator/freight/express/enabled
func (h *FreightHandler) ListEnabledExpressCompanies(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	companies, err := h.freightService.ListEnabledExpressCompanies(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list express companies")
	}

	return c.JSON(http.StatusOK, companies)
}

// EnableExpressCompany enables an express company
// POST /api/v1/operator/freight/express/:id/enable
// Requirements 41.2: Enable express company
func (h *FreightHandler) EnableExpressCompany(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "company ID is required")
	}

	if err := h.freightService.SetExpressCompanyEnabled(c.Request().Context(), tenantID, id, true); err != nil {
		if err == repository.ErrExpressCompanyNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "express company not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to enable express company")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "express company enabled successfully"})
}

// DisableExpressCompany disables an express company
// POST /api/v1/operator/freight/express/:id/disable
// Requirements 41.3: Disable express company
func (h *FreightHandler) DisableExpressCompany(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "company ID is required")
	}

	if err := h.freightService.SetExpressCompanyEnabled(c.Request().Context(), tenantID, id, false); err != nil {
		if err == repository.ErrExpressCompanyNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "express company not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to disable express company")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "express company disabled successfully"})
}

// SetExpressCompanyDefault sets an express company as default
// POST /api/v1/operator/freight/express/:id/default
// Requirements 41.4: Set default express company
func (h *FreightHandler) SetExpressCompanyDefault(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "company ID is required")
	}

	if err := h.freightService.SetExpressCompanyDefault(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrExpressCompanyNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "express company not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to set express company as default")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "express company set as default successfully"})
}
