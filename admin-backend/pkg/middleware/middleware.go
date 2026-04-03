package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"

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
	origins := []string{"http://localhost:3000", "http://localhost:3001"}
	if env := os.Getenv("CORS_ALLOWED_ORIGINS"); env != "" {
		origins = strings.Split(env, ",")
	}
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: origins,
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization, "X-Tenant-ID"},
	})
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

			// Parse token
			token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}

			claims, ok := token.Claims.(*JWTClaims)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token claims")
			}

			// Set user info in context
			c.Set(string(UserIDKey), claims.UserID)
			c.Set(string(TenantIDKey), claims.TenantID)
			c.Set("role", claims.Role)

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

			// Parse token
			token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}

			claims, ok := token.Claims.(*JWTClaims)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token claims")
			}

			// Set user info in context
			c.Set(string(UserIDKey), claims.UserID)
			c.Set(string(TenantIDKey), claims.TenantID)

			return next(c)
		}
	}
}

// TenantMiddleware creates a multi-tenant schema isolation middleware
// It extracts tenant ID from header or JWT claims and sets up the tenant context
func TenantMiddleware(db *database.PostgresPool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get tenant ID from header first
			tenantID := c.Request().Header.Get("X-Tenant-ID")
			if tenantID == "" {
				// Try to get from JWT claims (set by JWTMiddleware)
				if tid, ok := c.Get(string(TenantIDKey)).(string); ok && tid != "" {
					tenantID = tid
				}
			}

			if tenantID == "" {
				return echo.NewHTTPError(http.StatusBadRequest, "tenant ID is required")
			}

			// Validate tenant ID format (basic validation)
			if len(tenantID) > 36 || len(tenantID) < 1 {
				return echo.NewHTTPError(http.StatusBadRequest, "invalid tenant ID format")
			}

			// Set schema name using the database helper
			schemaName := database.GetSchemaName(tenantID)
			c.Set(string(SchemaKey), schemaName)
			c.Set(string(TenantIDKey), tenantID)

			// Store database pool reference for later use
			c.Set("db_pool", db)

			// Create TenantDB helper and store in context
			tenantDB := database.NewTenantDB(db, tenantID)
			c.Set("tenant_db", tenantDB)

			// Add tenant context to request context for use in services
			ctx := context.WithValue(c.Request().Context(), TenantIDKey, tenantID)
			ctx = context.WithValue(ctx, SchemaKey, schemaName)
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
				schemaName := database.GetSchemaName(tenantID)
				c.Set(string(SchemaKey), schemaName)
				c.Set(string(TenantIDKey), tenantID)
				c.Set("db_pool", db)
				c.Set("tenant_db", database.NewTenantDB(db, tenantID))

				ctx := context.WithValue(c.Request().Context(), TenantIDKey, tenantID)
				ctx = context.WithValue(ctx, SchemaKey, schemaName)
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
