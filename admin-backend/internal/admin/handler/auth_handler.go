package handler

import (
	"net/http"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// AuthHandler handles authentication HTTP requests
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login handles user login
// POST /api/v1/public/login
func (h *AuthHandler) Login(c echo.Context) error {
	var req models.LoginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Username == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "username and password are required")
	}

	// Get client IP
	ip := c.RealIP()

	resp, err := h.authService.Login(c.Request().Context(), &req, ip)
	if err != nil {
		// Log the actual error for debugging
		c.Logger().Errorf("Login error for user %s: %v", req.Username, err)
		
		switch err {
		case service.ErrInvalidCredentials:
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid username or password")
		case service.ErrUserDisabled:
			return echo.NewHTTPError(http.StatusForbidden, "user account is disabled")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}

	return c.JSON(http.StatusOK, resp)
}

// Logout handles user logout
// POST /api/v1/admin/logout
func (h *AuthHandler) Logout(c echo.Context) error {
	userID := c.Get("user_id").(string)
	if userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	if err := h.authService.Logout(c.Request().Context(), userID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "logout failed")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "logged out successfully"})
}

// RefreshToken handles token refresh
// POST /api/v1/public/refresh-token
func (h *AuthHandler) RefreshToken(c echo.Context) error {
	var req models.RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.RefreshToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "refresh token is required")
	}

	resp, err := h.authService.RefreshToken(c.Request().Context(), req.RefreshToken)
	if err != nil {
		switch err {
		case service.ErrInvalidToken:
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid refresh token")
		case service.ErrUserDisabled:
			return echo.NewHTTPError(http.StatusForbidden, "user account is disabled")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "token refresh failed")
		}
	}

	return c.JSON(http.StatusOK, resp)
}

// GetCurrentUser returns the current authenticated user info
// GET /api/v1/admin/me
func (h *AuthHandler) GetCurrentUser(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "user not authenticated")
	}

	// Return user info from token claims
	username, _ := c.Get("username").(string)
	permissions, _ := c.Get("permissions").([]string)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user_id":     userID,
		"username":    username,
		"permissions": permissions,
	})
}
