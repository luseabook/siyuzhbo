package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// RequirePermission creates middleware that checks if user has required permission
func RequirePermission(permission string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			permissions, ok := c.Get("permissions").([]string)
			if !ok {
				return echo.NewHTTPError(http.StatusForbidden, "no permissions found")
			}

			// Check if user has the required permission
			hasPermission := false
			for _, p := range permissions {
				if p == permission || p == "*" {
					hasPermission = true
					break
				}
			}

			if !hasPermission {
				return echo.NewHTTPError(http.StatusForbidden, "permission denied")
			}

			return next(c)
		}
	}
}

// RequireAnyPermission creates middleware that checks if user has any of the required permissions
func RequireAnyPermission(requiredPermissions ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			permissions, ok := c.Get("permissions").([]string)
			if !ok {
				return echo.NewHTTPError(http.StatusForbidden, "no permissions found")
			}

			// Check if user has any of the required permissions
			for _, userPerm := range permissions {
				if userPerm == "*" {
					return next(c)
				}
				for _, reqPerm := range requiredPermissions {
					if userPerm == reqPerm {
						return next(c)
					}
				}
			}

			return echo.NewHTTPError(http.StatusForbidden, "permission denied")
		}
	}
}

// RequireAllPermissions creates middleware that checks if user has all required permissions
func RequireAllPermissions(requiredPermissions ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			permissions, ok := c.Get("permissions").([]string)
			if !ok {
				return echo.NewHTTPError(http.StatusForbidden, "no permissions found")
			}

			// Create a set of user permissions for faster lookup
			permSet := make(map[string]bool)
			for _, p := range permissions {
				permSet[p] = true
			}

			// Check for superuser permission
			if permSet["*"] {
				return next(c)
			}

			// Check if user has all required permissions
			for _, reqPerm := range requiredPermissions {
				if !permSet[reqPerm] {
					return echo.NewHTTPError(http.StatusForbidden, "permission denied")
				}
			}

			return next(c)
		}
	}
}

// HasPermission checks if the user in context has a specific permission
func HasPermission(c echo.Context, permission string) bool {
	permissions, ok := c.Get("permissions").([]string)
	if !ok {
		return false
	}

	for _, p := range permissions {
		if p == permission || p == "*" {
			return true
		}
	}
	return false
}
