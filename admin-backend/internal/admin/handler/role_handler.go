package handler

import (
	"net/http"
	"strconv"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// RoleHandler handles role HTTP requests
type RoleHandler struct {
	roleService *service.RoleService
}

// NewRoleHandler creates a new RoleHandler
func NewRoleHandler(roleService *service.RoleService) *RoleHandler {
	return &RoleHandler{roleService: roleService}
}

// Create creates a new role
// POST /api/v1/admin/roles
func (h *RoleHandler) Create(c echo.Context) error {
	var req models.CreateRoleRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "role name is required")
	}

	role, err := h.roleService.Create(c.Request().Context(), &req)
	if err != nil {
		if err == repository.ErrRoleAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "role name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create role")
	}

	return c.JSON(http.StatusCreated, role)
}

// GetByID gets a role by ID
// GET /api/v1/admin/roles/:id
func (h *RoleHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "role ID is required")
	}

	role, err := h.roleService.GetByID(c.Request().Context(), id)
	if err != nil {
		if err == repository.ErrRoleNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "role not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get role")
	}

	return c.JSON(http.StatusOK, role)
}

// Update updates a role
// PUT /api/v1/admin/roles/:id
func (h *RoleHandler) Update(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "role ID is required")
	}

	var req models.UpdateRoleRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	role, err := h.roleService.Update(c.Request().Context(), id, &req)
	if err != nil {
		if err == repository.ErrRoleNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "role not found")
		}
		if err == repository.ErrRoleAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "role name already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update role")
	}

	return c.JSON(http.StatusOK, role)
}

// Delete deletes a role
// DELETE /api/v1/admin/roles/:id
func (h *RoleHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "role ID is required")
	}

	if err := h.roleService.Delete(c.Request().Context(), id); err != nil {
		if err == repository.ErrRoleNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "role not found")
		}
		if err == repository.ErrRoleInUse {
			return echo.NewHTTPError(http.StatusConflict, "role is in use by users")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete role")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "role deleted successfully"})
}

// List lists roles with pagination
// GET /api/v1/admin/roles
func (h *RoleHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	result, err := h.roleService.List(c.Request().Context(), page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list roles")
	}

	return c.JSON(http.StatusOK, result)
}

// GetAllPermissions returns all available permissions
// GET /api/v1/admin/permissions
func (h *RoleHandler) GetAllPermissions(c echo.Context) error {
	permissions := h.roleService.GetAllPermissions()
	return c.JSON(http.StatusOK, permissions)
}

// GetPermissionsTree returns permissions in tree structure
// GET /api/v1/admin/permissions/tree
func (h *RoleHandler) GetPermissionsTree(c echo.Context) error {
	permissions := h.roleService.GetAllPermissions()
	// Convert to tree structure
	tree := make([]map[string]interface{}, 0)
	for _, p := range permissions {
		tree = append(tree, map[string]interface{}{
			"id":       p.ID,
			"name":     p.Name,
			"code":     p.Code,
			"children": []interface{}{},
		})
	}
	return c.JSON(http.StatusOK, tree)
}

// GetRolePermissions returns permissions for a role
// GET /api/v1/admin/roles/:id/permissions
func (h *RoleHandler) GetRolePermissions(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "role ID is required")
	}

	role, err := h.roleService.GetByID(c.Request().Context(), id)
	if err != nil {
		if err == repository.ErrRoleNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "role not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get role")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"permission_ids": role.Permissions,
	})
}

// UpdateRolePermissions updates permissions for a role
// PUT /api/v1/admin/roles/:id/permissions
func (h *RoleHandler) UpdateRolePermissions(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "role ID is required")
	}

	var req struct {
		PermissionIDs []string `json:"permission_ids"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.roleService.UpdatePermissions(c.Request().Context(), id, req.PermissionIDs); err != nil {
		if err == repository.ErrRoleNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "role not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update permissions")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "permissions updated successfully"})
}
