package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

// Context keys
type contextKey string

const (
	TenantIDKey contextKey = "tenant_id"
	UserIDKey   contextKey = "user_id"
	SchemaKey   contextKey = "schema"
)

// JWTClaims represents JWT claims
type JWTClaims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Schema   string `json:"schema"` // tenant schema name
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// LoggerMiddleware creates a logging middleware
func LoggerMiddleware(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			req := c.Request()
			res := c.Response()

			// Get request ID
			requestID := c.Response().Header().Get(echo.HeaderXRequestID)

			err := next(c)

			// Log request
			log.WithRequestID(requestID).Info("HTTP Request",
				"method", req.Method,
				"uri", req.RequestURI,
				"status", res.Status,
				"latency", time.Since(start).String(),
				"ip", c.RealIP(),
				"user_agent", req.UserAgent(),
			)

			return err
		}
	}
}

// CORSMiddleware creates a CORS middleware
func CORSMiddleware() echo.MiddlewareFunc {
	origins := []string{"http://localhost:3001", "http://localhost:5173"}
	if env := os.Getenv("CORS_ALLOWED_ORIGINS"); env != "" {
		origins = strings.Split(env, ",")
	}
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: origins,
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions, http.MethodPatch},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
			"X-Tenant-ID",
			"Form-type",      // CRMEB custom header
			"Authori-zation", // CRMEB custom auth header
			"X-Source",       // CRMEB source header
		},
		ExposeHeaders:    []string{"Content-Length", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           86400,
	})
}

// OperatorClaims represents JWT claims for operators
type OperatorClaims struct {
	OperatorID string `json:"operator_id"`
	TenantID   string `json:"tenant_id"`
	Username   string `json:"username"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	jwt.RegisteredClaims
}

// JWTMiddleware creates a JWT authentication middleware for operators
func JWTMiddleware() echo.MiddlewareFunc {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		panic("JWT_SECRET environment variable is not set")
	}
	return JWTMiddlewareWithSecret(secret)
}

// JWTMiddlewareWithSecret creates a JWT authentication middleware with custom secret
func JWTMiddlewareWithSecret(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
			}

			// Parse token with OperatorClaims
			token, err := jwt.ParseWithClaims(tokenString, &OperatorClaims{}, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}

			claims, ok := token.Claims.(*OperatorClaims)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token claims")
			}

			// Set operator info in context
			c.Set("operator_id", claims.OperatorID)
			c.Set("operator_name", claims.Name)
			c.Set("operator_role", claims.Role)
			c.Set(string(TenantIDKey), claims.TenantID)
			c.Set(string(UserIDKey), claims.OperatorID)

			return next(c)
		}
	}
}

// UserAuthMiddleware creates a JWT authentication middleware for end users
func UserAuthMiddleware() echo.MiddlewareFunc {
	secret := os.Getenv("JWT_USER_SECRET")
	if secret == "" {
		panic("JWT_USER_SECRET environment variable is not set")
	}
	return UserAuthMiddlewareWithSecret(secret)
}

// UserAuthMiddlewareWithSecret creates a JWT authentication middleware with custom secret
func UserAuthMiddlewareWithSecret(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
			}

			// Parse token using MapClaims for flexibility
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token claims")
			}

			// Extract user_id from claims
			userID, _ := claims["user_id"].(string)
			if userID == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing user_id in token")
			}

			// Set user_id in echo context
			c.Set(string(UserIDKey), userID)

			// Extract tenant_id and schema from claims
			// Only set if present in token, don't override existing values from TenantMiddleware
			tenantID, _ := claims["tenant_id"].(string)
			schemaName, _ := claims["schema"].(string)

			// If schema is empty but tenant_id exists, derive schema from tenant_id
			if schemaName == "" && tenantID != "" {
				schemaName = database.GetSchemaName(tenantID)
			}

			// SECURITY: validate schema name before accepting (protects all downstream
			// dynamic SQL that interpolates %s schema into queries). A malformed or
			// tampered schema claim must fail fast with 401 — never flow downstream.
			if schemaName != "" {
				if err := database.ValidateSchemaName(schemaName); err != nil {
					return echo.NewHTTPError(http.StatusUnauthorized, "invalid tenant schema in token")
				}
			}
			if tenantID != "" {
				if err := database.ValidateTenantID(tenantID); err != nil {
					return echo.NewHTTPError(http.StatusUnauthorized, "invalid tenant id in token")
				}
			}

			// Only set tenant_id if it's in the token (don't override TenantMiddleware)
			if tenantID != "" {
				c.Set(string(TenantIDKey), tenantID)
			}

			// Only set schema if it's in the token (don't override TenantMiddleware)
			if schemaName != "" {
				c.Set(string(SchemaKey), schemaName)
			}

			// Update request context with user_id
			ctx := c.Request().Context()
			ctx = context.WithValue(ctx, "user_id", userID)

			// Only update tenant context if values are present in token
			if tenantID != "" {
				ctx = context.WithValue(ctx, "tenant_id", tenantID)
			}
			if schemaName != "" {
				ctx = context.WithValue(ctx, "tenant_schema", schemaName)
			}
			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}

// UserAuthMiddlewareOptional creates an optional JWT authentication middleware for end users
// It will try to authenticate but won't fail if no token is provided
// Useful for endpoints that work for both guests and logged-in users
func UserAuthMiddlewareOptional(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				// No auth header, continue as guest
				return next(c)
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				// Invalid format, continue as guest
				return next(c)
			}

			// Parse token using MapClaims for flexibility
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				// Invalid token, continue as guest
				return next(c)
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				// Invalid claims, continue as guest
				return next(c)
			}

			// Extract user_id from claims
			userID, _ := claims["user_id"].(string)
			if userID != "" {
				c.Set(string(UserIDKey), userID)
			}

			// Extract tenant_id from claims
			tenantID, _ := claims["tenant_id"].(string)
			if tenantID != "" {
				c.Set(string(TenantIDKey), tenantID)
			}

			return next(c)
		}
	}
}

// TenantMiddleware creates a multi-tenant schema isolation middleware
// It extracts tenant ID from config (for standalone deployment) or header/JWT claims
func TenantMiddleware(db *database.PostgresPool) echo.MiddlewareFunc {
	return TenantMiddlewareWithConfig(db, "")
}

// TenantMiddlewareWithConfig creates a tenant middleware with a configured tenant ID
// If configuredTenantID is set, it will be used instead of header/JWT claims
func TenantMiddlewareWithConfig(db *database.PostgresPool, configuredTenantID string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Skip tenant check for payment callbacks (public endpoints)
			// These endpoints handle tenant resolution internally or don't need it
			path := c.Request().URL.Path
			if strings.Contains(path, "/payment/notify") || strings.Contains(path, "/huifu/notify") {
				return next(c)
			}

			var tenantID string

			// 优先使用配置的租户ID（独立部署模式）
			if configuredTenantID != "" {
				tenantID = configuredTenantID
			} else {
				// Get tenant ID from header first
				tenantID = c.Request().Header.Get("X-Tenant-ID")
				if tenantID == "" {
					// Try to get from JWT claims (set by JWTMiddleware)
					if tid, ok := c.Get(string(TenantIDKey)).(string); ok && tid != "" {
						tenantID = tid
					}
				}
			}

			if tenantID == "" {
				return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
			}

			// Validate tenant ID format (char whitelist + length)
			if err := database.ValidateTenantID(tenantID); err != nil {
				return echo.NewHTTPError(http.StatusBadRequest, "invalid tenant ID format")
			}

			// Set schema name using the database helper
			schemaName := database.GetSchemaName(tenantID)
			// SECURITY: defence-in-depth — ensure derived schema still matches
			// the strict regex (guards against unexpected characters slipping through
			// via tenantID normalization).
			if err := database.ValidateSchemaName(schemaName); err != nil {
				return echo.NewHTTPError(http.StatusBadRequest, "invalid tenant schema")
			}
			c.Set(string(SchemaKey), schemaName)
			c.Set(string(TenantIDKey), tenantID)

			// Store database pool reference for later use
			c.Set("db_pool", db)

			// Create TenantDB helper and store in context
			tenantDB := database.NewTenantDB(db, tenantID)
			c.Set("tenant_db", tenantDB)

			// Add tenant context to request context for use in services
			// Use string keys for compatibility with services
			ctx := context.WithValue(c.Request().Context(), "tenant_id", tenantID)
			ctx = context.WithValue(ctx, "tenant_schema", schemaName)
			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}

// TenantMiddlewareOptional creates a multi-tenant middleware that doesn't require tenant ID
// Useful for public endpoints that may or may not have tenant context
func TenantMiddlewareOptional(db *database.PostgresPool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get tenant ID from header first
			tenantID := c.Request().Header.Get("X-Tenant-ID")
			if tenantID == "" {
				// Try to get from JWT claims
				if tid, ok := c.Get(string(TenantIDKey)).(string); ok && tid != "" {
					tenantID = tid
				}
			}

			// If tenant ID is provided, set up tenant context
			if tenantID != "" {
				// SECURITY: validate untrusted header/claim input before deriving schema.
				if err := database.ValidateTenantID(tenantID); err != nil {
					return echo.NewHTTPError(http.StatusBadRequest, "invalid tenant ID format")
				}
				schemaName := database.GetSchemaName(tenantID)
				if err := database.ValidateSchemaName(schemaName); err != nil {
					return echo.NewHTTPError(http.StatusBadRequest, "invalid tenant schema")
				}
				c.Set(string(SchemaKey), schemaName)
				c.Set(string(TenantIDKey), tenantID)
				c.Set("db_pool", db)
				c.Set("tenant_db", database.NewTenantDB(db, tenantID))

				// Use string keys for compatibility with services
				ctx := context.WithValue(c.Request().Context(), "tenant_id", tenantID)
				ctx = context.WithValue(ctx, "tenant_schema", schemaName)
				c.SetRequest(c.Request().WithContext(ctx))
			}

			return next(c)
		}
	}
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(requestsPerSecond float64, burst int) echo.MiddlewareFunc {
	config := middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{Rate: rate.Limit(requestsPerSecond), Burst: burst},
		),
	}
	return middleware.RateLimiterWithConfig(config)
}

// GetTenantID gets tenant ID from context
func GetTenantID(c echo.Context) string {
	if tid, ok := c.Get(string(TenantIDKey)).(string); ok {
		return tid
	}
	return ""
}

// GetTenantIDFromContext gets tenant ID from standard context
func GetTenantIDFromContext(ctx context.Context) string {
	if tid, ok := ctx.Value(TenantIDKey).(string); ok {
		return tid
	}
	return ""
}

// GetUserID gets user ID from context
func GetUserID(c echo.Context) string {
	if uid, ok := c.Get(string(UserIDKey)).(string); ok {
		return uid
	}
	return ""
}

// GetSchema gets schema name from context
func GetSchema(c echo.Context) string {
	if schema, ok := c.Get(string(SchemaKey)).(string); ok {
		return schema
	}
	return ""
}

// GetSchemaFromContext gets schema name from standard context
func GetSchemaFromContext(ctx context.Context) string {
	if schema, ok := ctx.Value(SchemaKey).(string); ok {
		return schema
	}
	return ""
}

// GetTenantDB gets TenantDB helper from echo context
func GetTenantDB(c echo.Context) *database.TenantDB {
	if tdb, ok := c.Get("tenant_db").(*database.TenantDB); ok {
		return tdb
	}
	return nil
}

// GetDBPool gets database pool from echo context
func GetDBPool(c echo.Context) *database.PostgresPool {
	if pool, ok := c.Get("db_pool").(*database.PostgresPool); ok {
		return pool
	}
	return nil
}

// MustGetTenantDB gets TenantDB helper from echo context, panics if not found
func MustGetTenantDB(c echo.Context) *database.TenantDB {
	tdb := GetTenantDB(c)
	if tdb == nil {
		panic("tenant_db not found in context - ensure TenantMiddleware is applied")
	}
	return tdb
}

// GetOperatorName gets operator name from context (for logging purposes)
func GetOperatorName(c echo.Context) string {
	// Try to get from JWT claims
	if name, ok := c.Get("operator_name").(string); ok && name != "" {
		return name
	}
	// Fall back to user ID
	if uid := GetUserID(c); uid != "" {
		return uid
	}
	return "system"
}

// PermissionChecker is an interface for checking permissions
type PermissionChecker interface {
	CheckPermission(ctx context.Context, tenantID, operatorID, permission string) bool
}

// PermissionMiddleware creates a middleware that checks if the operator has the required permission
// **Validates: Requirements 3.4**
func PermissionMiddleware(checker PermissionChecker, permission string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			tenantID := GetTenantID(c)
			operatorID := GetUserID(c)

			if tenantID == "" || operatorID == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "未授权访问")
			}

			// Check if operator has the required permission
			hasPermission := checker.CheckPermission(c.Request().Context(), tenantID, operatorID, permission)
			if !hasPermission {
				return echo.NewHTTPError(http.StatusForbidden, map[string]interface{}{
					"code":    4004,
					"message": "权限不足",
				})
			}

			return next(c)
		}
	}
}

// PermissionMiddlewareMultiple creates a middleware that checks if the operator has any of the required permissions
// **Validates: Requirements 3.4**
func PermissionMiddlewareMultiple(checker PermissionChecker, permissions ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			tenantID := GetTenantID(c)
			operatorID := GetUserID(c)

			if tenantID == "" || operatorID == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "未授权访问")
			}

			// Check if operator has any of the required permissions
			for _, permission := range permissions {
				if checker.CheckPermission(c.Request().Context(), tenantID, operatorID, permission) {
					return next(c)
				}
			}

			return echo.NewHTTPError(http.StatusForbidden, map[string]interface{}{
				"code":    4004,
				"message": "权限不足",
			})
		}
	}
}

// GetOperatorID gets operator ID from context
func GetOperatorID(c echo.Context) string {
	if oid, ok := c.Get("operator_id").(string); ok {
		return oid
	}
	return GetUserID(c)
}
