package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/service"

	"github.com/labstack/echo/v4"
)

// OperationLogMiddleware creates middleware that logs operations
func OperationLogMiddleware(logService *service.LogService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Skip GET requests and certain paths
			method := c.Request().Method
			path := c.Request().URL.Path

			// Only log write operations (POST, PUT, DELETE, PATCH)
			if method == "GET" || method == "OPTIONS" || method == "HEAD" {
				return next(c)
			}

			// Skip login/logout/refresh paths for operation logs (they have login logs)
			if strings.Contains(path, "/login") || strings.Contains(path, "/logout") || strings.Contains(path, "/refresh") {
				return next(c)
			}

			// Skip health and metrics endpoints
			if path == "/health" || path == "/metrics" {
				return next(c)
			}

			// Get user info from context
			userID, _ := c.Get("user_id").(string)
			if userID == "" {
				// Not authenticated, skip logging
				return next(c)
			}

			// Read request body for details
			var bodyBytes []byte
			if c.Request().Body != nil {
				bodyBytes, _ = io.ReadAll(c.Request().Body)
				c.Request().Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}

			// Execute the handler
			err := next(c)

			// Determine action and resource from path and method
			action, resource, resourceID := parsePathInfo(method, path)

			// Parse request body for details
			details := make(map[string]interface{})
			if len(bodyBytes) > 0 {
				var bodyMap map[string]interface{}
				if json.Unmarshal(bodyBytes, &bodyMap) == nil {
					// Remove sensitive fields
					delete(bodyMap, "password")
					delete(bodyMap, "old_password")
					delete(bodyMap, "new_password")
					details["request"] = bodyMap
				}
			}
			details["status_code"] = c.Response().Status

			// Create operation log
			log := &models.OperationLog{
				UserID:     userID,
				Action:     action,
				Resource:   resource,
				ResourceID: resourceID,
				Details:    details,
				IPAddress:  c.RealIP(),
			}

			// Log asynchronously to not block the response
			go func() {
				_ = logService.CreateOperationLog(c.Request().Context(), log)
			}()

			return err
		}
	}
}

// parsePathInfo extracts action, resource, and resourceID from path and method
func parsePathInfo(method, path string) (action, resource, resourceID string) {
	// Remove /api/v1/admin prefix
	path = strings.TrimPrefix(path, "/api/v1/admin")
	path = strings.TrimPrefix(path, "/api/v1")
	path = strings.TrimPrefix(path, "/")

	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		return method, "unknown", ""
	}

	resource = parts[0]
	if len(parts) > 1 {
		resourceID = parts[1]
	}

	// Determine action based on method and path
	switch method {
	case "POST":
		if len(parts) > 2 {
			// e.g., /users/:id/roles -> assign_roles
			action = parts[2]
		} else if resourceID != "" {
			action = "update"
		} else {
			action = "create"
		}
	case "PUT":
		action = "update"
	case "DELETE":
		action = "delete"
	case "PATCH":
		action = "patch"
	default:
		action = method
	}

	return action, resource, resourceID
}
