package handler

import (
	"errors"
	"net/http"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// UserProfileHandler handles user profile HTTP requests
// Requirements 1.1-1.4, 2.1-2.6, 3.3
type UserProfileHandler struct {
	service *service.UserProfileService
}

// NewUserProfileHandler creates a new UserProfileHandler
func NewUserProfileHandler(svc *service.UserProfileService) *UserProfileHandler {
	return &UserProfileHandler{service: svc}
}

// GetProfile handles GET /api/v1/user/profile
// Requirements 1.1, 1.2, 1.3, 3.3
func (h *UserProfileHandler) GetProfile(c echo.Context) error {
	// Extract user ID from context (set by UserAuthMiddleware)
	// Requirements 1.2, 1.3: Authentication is handled by middleware
	userIDVal := c.Get("user_id")
	if userIDVal == nil {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"code":    1,
			"message": "unauthorized",
		})
	}
	userID := userIDVal.(string)

	// Call service to get profile
	// Requirements 1.1: Return user's profile data
	profile, err := h.service.GetProfile(c.Request().Context(), userID)
	if err != nil {
		// Requirements 3.3: Handle missing tenant context
		if errors.Is(err, service.ErrTenantNotFound) {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    1,
				"message": "tenant context not found",
			})
		}
		if errors.Is(err, service.ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    1,
				"message": "user not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	// Requirements 1.1: Return profile data with code 0
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": profile,
	})
}

// UpdateProfile handles PUT /api/v1/user/profile
// Requirements 2.1, 2.6
func (h *UserProfileHandler) UpdateProfile(c echo.Context) error {
	// Extract user ID from context (set by UserAuthMiddleware)
	// Requirements 2.6: Authentication is handled by middleware
	userIDVal := c.Get("user_id")
	if userIDVal == nil {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"code":    1,
			"message": "unauthorized",
		})
	}
	userID := userIDVal.(string)

	// Bind and validate request body
	var req service.UpdateUserProfileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid params",
		})
	}

	// Call service to update profile
	// Requirements 2.1: Persist changes to database
	profile, err := h.service.UpdateProfile(c.Request().Context(), userID, &req)
	if err != nil {
		// Handle validation errors with code 1
		if errors.Is(err, service.ErrEmptyNickname) ||
			errors.Is(err, service.ErrNicknameTooLong) ||
			errors.Is(err, service.ErrInvalidAvatarURL) {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    1,
				"message": err.Error(),
			})
		}
		if errors.Is(err, service.ErrTenantNotFound) {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    1,
				"message": "tenant context not found",
			})
		}
		if errors.Is(err, service.ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    1,
				"message": "user not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	// Return updated profile with success message
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    profile,
	})
}
