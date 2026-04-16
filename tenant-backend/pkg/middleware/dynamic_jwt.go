package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"live-commerce-tenant/pkg/database"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// JWTSecretProvider is an interface for getting JWT secrets dynamically
type JWTSecretProvider interface {
	GetOperatorSecret(ctx context.Context, tenantID string) string
	GetUserSecret(ctx context.Context, tenantID string) string
}

// DynamicJWTMiddleware creates a JWT middleware that gets secrets dynamically per tenant
// This supports SaaS multi-tenant architecture where each tenant can have their own JWT secret
func DynamicJWTMiddleware(provider JWTSecretProvider, defaultSecret string) echo.MiddlewareFunc {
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

			// Get tenant ID from context (set by TenantMiddleware)
			tenantID := GetTenantID(c)
			
			// Get the appropriate secret for this tenant
			secret := defaultSecret
			if provider != nil && tenantID != "" {
				secret = provider.GetOperatorSecret(c.Request().Context(), tenantID)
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

// DynamicUserAuthMiddleware creates a user JWT middleware that gets secrets dynamically per tenant
func DynamicUserAuthMiddleware(provider JWTSecretProvider, defaultSecret string) echo.MiddlewareFunc {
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

			// Get tenant ID from context (set by TenantMiddleware)
			tenantID := GetTenantID(c)
			
			// Get the appropriate secret for this tenant
			secret := defaultSecret
			if provider != nil && tenantID != "" {
				secret = provider.GetUserSecret(c.Request().Context(), tenantID)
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
			tokenTenantID, _ := claims["tenant_id"].(string)
			schemaName, _ := claims["schema"].(string)

			if schemaName == "" && tokenTenantID != "" {
				schemaName = database.GetSchemaName(tokenTenantID)
			}

			// SECURITY: validate tenant_id and schema from JWT claims before they
			// flow into dynamic SQL interpolation across the codebase.
			if tokenTenantID != "" {
				if err := database.ValidateTenantID(tokenTenantID); err != nil {
					return echo.NewHTTPError(http.StatusUnauthorized, "invalid tenant id in token")
				}
			}
			if schemaName != "" {
				if err := database.ValidateSchemaName(schemaName); err != nil {
					return echo.NewHTTPError(http.StatusUnauthorized, "invalid tenant schema in token")
				}
			}

			if tokenTenantID != "" {
				c.Set(string(TenantIDKey), tokenTenantID)
			}
			if schemaName != "" {
				c.Set(string(SchemaKey), schemaName)
			}
			
			// Update request context
			ctx := c.Request().Context()
			ctx = context.WithValue(ctx, "user_id", userID)
			if tokenTenantID != "" {
				ctx = context.WithValue(ctx, "tenant_id", tokenTenantID)
			}
			if schemaName != "" {
				ctx = context.WithValue(ctx, "tenant_schema", schemaName)
			}
			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}

// DynamicUserAuthMiddlewareOptional creates an optional user JWT middleware
func DynamicUserAuthMiddlewareOptional(provider JWTSecretProvider, defaultSecret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return next(c)
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				return next(c)
			}

			// Get tenant ID from context
			tenantID := GetTenantID(c)
			
			// Get the appropriate secret for this tenant
			secret := defaultSecret
			if provider != nil && tenantID != "" {
				secret = provider.GetUserSecret(c.Request().Context(), tenantID)
			}

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				return next(c)
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return next(c)
			}

			userID, _ := claims["user_id"].(string)
			if userID != "" {
				c.Set(string(UserIDKey), userID)
			}
			
			tokenTenantID, _ := claims["tenant_id"].(string)
			if tokenTenantID != "" {
				c.Set(string(TenantIDKey), tokenTenantID)
			}

			return next(c)
		}
	}
}
