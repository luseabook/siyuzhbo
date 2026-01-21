package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// BrandHandler handles brand HTTP requests
type BrandHandler struct {
	brandService *service.BrandService
}

// NewBrandHandler creates a new BrandHandler
func NewBrandHandler(brandService *service.BrandService) *BrandHandler {
	return &BrandHandler{brandService: brandService}
}

// Create creates a new brand
// POST /api/v1/operator/brands
// Requirements 42.1: Create brand with name, logo, and sort order
func (h *BrandHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateBrandRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "brand name is required")
	}

	brand, err := h.brandService.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrBrandAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "brand with this name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create brand")
	}

	return c.JSON(http.StatusCreated, brand)
}

// GetByID gets a brand by ID
// GET /api/v1/operator/brands/:id
func (h *BrandHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "brand ID is required")
	}

	brand, err := h.brandService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrBrandNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "brand not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get brand")
	}

	return c.JSON(http.StatusOK, brand)
}

// Update updates a brand
// PUT /api/v1/operator/brands/:id
// Requirements 42.2: Update brand information
func (h *BrandHandler) Update(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "brand ID is required")
	}

	var req models.UpdateBrandRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	brand, err := h.brandService.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrBrandNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "brand not found")
		}
		if err == repository.ErrBrandAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "brand with this name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update brand")
	}

	return c.JSON(http.StatusOK, brand)
}

// Delete deletes a brand
// DELETE /api/v1/operator/brands/:id
// Requirements 42.3: Check if brand has products before deletion
func (h *BrandHandler) Delete(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "brand ID is required")
	}

	if err := h.brandService.Delete(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrBrandNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "brand not found")
		}
		if err == repository.ErrBrandHasProducts {
			return echo.NewHTTPError(http.StatusConflict, "cannot delete brand with associated products")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete brand")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "brand deleted successfully"})
}

// List lists brands with pagination
// GET /api/v1/operator/brands
func (h *BrandHandler) List(c echo.Context) error {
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

	filter := &models.BrandFilter{
		Name:    name,
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.brandService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list brands")
	}

	return c.JSON(http.StatusOK, result)
}

// ListAll lists all brands without pagination (for dropdowns)
// GET /api/v1/operator/brands/all
func (h *BrandHandler) ListAll(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	brands, err := h.brandService.ListAll(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list brands")
	}

	return c.JSON(http.StatusOK, brands)
}

// UserListBrands lists all brands for user/shop endpoints
// GET /api/v1/user/shop/brands
// Requirements 42.5: User can filter products by brand
func (h *BrandHandler) UserListBrands(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	brands, err := h.brandService.ListAll(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list brands")
	}

	return c.JSON(http.StatusOK, brands)
}
