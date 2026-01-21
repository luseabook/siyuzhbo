package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// SpecTemplateHandler handles spec template HTTP requests
type SpecTemplateHandler struct {
	templateService *service.SpecTemplateService
}

// NewSpecTemplateHandler creates a new SpecTemplateHandler
func NewSpecTemplateHandler(templateService *service.SpecTemplateService) *SpecTemplateHandler {
	return &SpecTemplateHandler{templateService: templateService}
}

// Create creates a new spec template
// POST /api/v1/operator/spec-templates
// Requirements 44.1: Create template with spec name and value list
func (h *SpecTemplateHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateSpecTemplateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "template name is required")
	}

	if len(req.SpecValues) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "spec values are required")
	}

	template, err := h.templateService.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, template)
}

// GetByID gets a spec template by ID
// GET /api/v1/operator/spec-templates/:id
func (h *SpecTemplateHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "template ID is required")
	}

	template, err := h.templateService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrSpecTemplateNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "template not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get template")
	}

	return c.JSON(http.StatusOK, template)
}

// Update updates a spec template
// PUT /api/v1/operator/spec-templates/:id
// Requirements 44.2: Update template information
func (h *SpecTemplateHandler) Update(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "template ID is required")
	}

	var req models.UpdateSpecTemplateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	template, err := h.templateService.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrSpecTemplateNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "template not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, template)
}

// Delete deletes a spec template
// DELETE /api/v1/operator/spec-templates/:id
// Requirements 44.3: Delete template without affecting products that used it
func (h *SpecTemplateHandler) Delete(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "template ID is required")
	}

	if err := h.templateService.Delete(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrSpecTemplateNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "template not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete template")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "template deleted successfully"})
}

// List lists spec templates with pagination
// GET /api/v1/operator/spec-templates
func (h *SpecTemplateHandler) List(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	name := c.QueryParam("name")

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.SpecTemplateFilter{
		Name:    name,
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.templateService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list templates")
	}

	return c.JSON(http.StatusOK, result)
}

// ListAll lists all spec templates without pagination (for dropdowns)
// GET /api/v1/operator/spec-templates/all
func (h *SpecTemplateHandler) ListAll(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	templates, err := h.templateService.ListAll(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list templates")
	}

	return c.JSON(http.StatusOK, templates)
}
