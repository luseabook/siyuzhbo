package handler

import (
	"net/http"
	"strconv"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// AdminUserHandler handles admin user HTTP requests
type AdminUserHandler struct {
	userService *service.AdminUserService
}

// NewAdminUserHandler creates a new AdminUserHandler
func NewAdminUserHandler(userService *service.AdminUserService) *AdminUserHandler {
	return &AdminUserHandler{userService: userService}
}

// Create creates a new admin user
// POST /api/v1/admin/users
func (h *AdminUserHandler) Create(c echo.Context) error {
	var req models.CreateAdminUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Username == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "username and password are required")
	}

	if len(req.Username) < 3 || len(req.Username) > 50 {
		return echo.NewHTTPError(http.StatusBadRequest, "username must be between 3 and 50 characters")
	}

	if len(req.Password) < 6 {
		return echo.NewHTTPError(http.StatusBadRequest, "password must be at least 6 characters")
	}

	user, err := h.userService.Create(c.Request().Context(), &req)
	if err != nil {
		if err == repository.ErrUserAlreadyExists {
			return echo.NewHTTPError(http.StatusConflict, "username already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create user")
	}

	return c.JSON(http.StatusCreated, user)
}


// GetByID gets an admin user by ID
// GET /api/v1/admin/users/:id
func (h *AdminUserHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "user ID is required")
	}

	user, err := h.userService.GetByID(c.Request().Context(), id)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "user not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get user")
	}

	return c.JSON(http.StatusOK, user)
}

// Update updates an admin user
// PUT /api/v1/admin/users/:id
func (h *AdminUserHandler) Update(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "user ID is required")
	}

	var req models.UpdateAdminUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	user, err := h.userService.Update(c.Request().Context(), id, &req)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "user not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update user")
	}

	return c.JSON(http.StatusOK, user)
}

// Delete deletes an admin user
// DELETE /api/v1/admin/users/:id
func (h *AdminUserHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "user ID is required")
	}

	// Prevent self-deletion
	currentUserID, _ := c.Get("user_id").(string)
	if currentUserID == id {
		return echo.NewHTTPError(http.StatusBadRequest, "cannot delete your own account")
	}

	if err := h.userService.Delete(c.Request().Context(), id); err != nil {
		if err == repository.ErrUserNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "user not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete user")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "user deleted successfully"})
}

// List lists admin users with pagination
// GET /api/v1/admin/users
func (h *AdminUserHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	status := c.QueryParam("status")

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	result, err := h.userService.List(c.Request().Context(), page, perPage, status)
	if err != nil {
		c.Logger().Errorf("Failed to list users: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list users")
	}

	return c.JSON(http.StatusOK, result)
}

// ChangePassword changes user password
// POST /api/v1/admin/users/:id/change-password
func (h *AdminUserHandler) ChangePassword(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "user ID is required")
	}

	// Only allow users to change their own password
	currentUserID, _ := c.Get("user_id").(string)
	if currentUserID != id {
		return echo.NewHTTPError(http.StatusForbidden, "can only change your own password")
	}

	var req models.ChangePasswordRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.OldPassword == "" || req.NewPassword == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "old and new passwords are required")
	}

	if len(req.NewPassword) < 6 {
		return echo.NewHTTPError(http.StatusBadRequest, "new password must be at least 6 characters")
	}

	if err := h.userService.ChangePassword(c.Request().Context(), id, &req); err != nil {
		if err == service.ErrPasswordMismatch {
			return echo.NewHTTPError(http.StatusBadRequest, "old password is incorrect")
		}
		if err == repository.ErrUserNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "user not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to change password")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "password changed successfully"})
}

// AssignRoles assigns roles to a user
// POST /api/v1/admin/users/:id/roles
func (h *AdminUserHandler) AssignRoles(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "user ID is required")
	}

	var req models.AssignRolesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.userService.AssignRoles(c.Request().Context(), id, req.RoleIDs); err != nil {
		if err == repository.ErrUserNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "user not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to assign roles")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "roles assigned successfully"})
}

// ResetPassword resets user password to default
// POST /api/v1/admin/admin-users/:id/reset-password
func (h *AdminUserHandler) ResetPassword(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "user ID is required")
	}

	// Reset password to default "123456"
	if err := h.userService.ResetPassword(c.Request().Context(), id, "123456"); err != nil {
		if err == repository.ErrUserNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "user not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to reset password")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "password reset successfully"})
}
