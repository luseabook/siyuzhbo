package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// CategoryHandler handles category HTTP requests
type CategoryHandler struct {
	categoryService *service.CategoryService
}

// NewCategoryHandler creates a new CategoryHandler
func NewCategoryHandler(categoryService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

// getTenantID extracts tenant ID from context (set by TenantMiddleware)
func getTenantID(c echo.Context) string {
	tenantID := c.Get("tenant_id")
	if tenantID == nil {
		return ""
	}
	return tenantID.(string)
}

// Create creates a new category
// POST /api/v1/operator/categories
// Requirements 8.1: Create category with name, sort order, and icon
func (h *CategoryHandler) Create(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.CreateCategoryRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "category name is required")
	}

	category, err := h.categoryService.Create(c.Request().Context(), tenantID, &req)
	if err != nil {
		if err == repository.ErrCategoryAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "category with this name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create category")
	}

	return c.JSON(http.StatusCreated, category)
}

// GetByID gets a category by ID
// GET /api/v1/operator/categories/:id
func (h *CategoryHandler) GetByID(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "category ID is required")
	}

	category, err := h.categoryService.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == repository.ErrCategoryNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "category not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get category")
	}

	return c.JSON(http.StatusOK, category)
}

// Update updates a category
// PUT /api/v1/operator/categories/:id
// Requirements 8.2: Update category information
func (h *CategoryHandler) Update(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "category ID is required")
	}

	var req models.UpdateCategoryRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	category, err := h.categoryService.Update(c.Request().Context(), tenantID, id, &req)
	if err != nil {
		if err == repository.ErrCategoryNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "category not found")
		}
		if err == repository.ErrCategoryAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "category with this name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update category")
	}

	return c.JSON(http.StatusOK, category)
}

// Delete deletes a category
// DELETE /api/v1/operator/categories/:id
// Requirements 8.3: Check if category has products before deletion
func (h *CategoryHandler) Delete(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "category ID is required")
	}

	if err := h.categoryService.Delete(c.Request().Context(), tenantID, id); err != nil {
		if err == repository.ErrCategoryNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "category not found")
		}
		if err == repository.ErrCategoryHasProducts {
			return echo.NewHTTPError(http.StatusConflict, "cannot delete category with associated products")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete category")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "category deleted successfully"})
}

// List lists categories with pagination
// GET /api/v1/operator/categories
func (h *CategoryHandler) List(c echo.Context) error {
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

	filter := &models.CategoryFilter{
		Name:    name,
		Page:    page,
		PerPage: perPage,
	}

	result, err := h.categoryService.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list categories")
	}

	return c.JSON(http.StatusOK, result)
}

// ListAll lists all categories without pagination (for dropdowns)
// GET /api/v1/operator/categories/all
func (h *CategoryHandler) ListAll(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	categories, err := h.categoryService.ListAll(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list categories")
	}

	return c.JSON(http.StatusOK, categories)
}

// UpdateSort updates the sort order of multiple categories
// PUT /api/v1/operator/categories/sort
// Requirements 8.4: Adjust category display order
func (h *CategoryHandler) UpdateSort(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	var req models.UpdateCategorySortRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if len(req.Categories) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "categories list is required")
	}

	if err := h.categoryService.UpdateSort(c.Request().Context(), tenantID, &req); err != nil {
		if err == repository.ErrCategoryNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "one or more categories not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update category sort order")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "category sort order updated successfully"})
}

// UserListCategories lists all categories for user/shop endpoints
// GET /api/v1/user/shop/categories
func (h *CategoryHandler) UserListCategories(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	categories, err := h.categoryService.ListAll(c.Request().Context(), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list categories")
	}

	return c.JSON(http.StatusOK, categories)
}
