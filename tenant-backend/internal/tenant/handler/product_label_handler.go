package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// ProductLabelHandler handles product label HTTP requests
type ProductLabelHandler struct {
	labelService *service.ProductLabelService
}

// NewProductLabelHandler creates a new ProductLabelHandler
func NewProductLabelHandler(labelService *service.ProductLabelService) *ProductLabelHandler {
	return &ProductLabelHandler{labelService: labelService}
}

// Create creates a new product label
// POST /api/v1/operator/product-labels
// Requirements 43.1: Create label with name, color, and sort order
func (h *ProductLabelHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateProductLabelRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "label name is required")
	}

	label, err := h.labelService.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrProductLabelAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "label with this name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create label")
	}

	return c.JSON(http.StatusCreated, label)
}

// GetByID gets a product label by ID
// GET /api/v1/operator/product-labels/:id
func (h *ProductLabelHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "label ID is required")
	}

	label, err := h.labelService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrProductLabelNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "label not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get label")
	}

	return c.JSON(http.StatusOK, label)
}

// Update updates a product label
// PUT /api/v1/operator/product-labels/:id
// Requirements 43.2: Update label information
func (h *ProductLabelHandler) Update(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "label ID is required")
	}

	var req models.UpdateProductLabelRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	label, err := h.labelService.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrProductLabelNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "label not found")
		}
		if err == repository.ErrProductLabelAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "label with this name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update label")
	}

	return c.JSON(http.StatusOK, label)
}

// Delete deletes a product label
// DELETE /api/v1/operator/product-labels/:id
// Requirements 43.3: Remove all product associations and delete label
func (h *ProductLabelHandler) Delete(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "label ID is required")
	}

	if err := h.labelService.Delete(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrProductLabelNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "label not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete label")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "label deleted successfully"})
}

// List lists product labels with pagination
// GET /api/v1/operator/product-labels
func (h *ProductLabelHandler) List(c echo.Context) error {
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

	filter := &models.ProductLabelFilter{
		Name:    name,
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.labelService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list labels")
	}

	return c.JSON(http.StatusOK, result)
}

// ListAll lists all product labels without pagination (for dropdowns)
// GET /api/v1/operator/product-labels/all
func (h *ProductLabelHandler) ListAll(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	labels, err := h.labelService.ListAll(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list labels")
	}

	return c.JSON(http.StatusOK, labels)
}
