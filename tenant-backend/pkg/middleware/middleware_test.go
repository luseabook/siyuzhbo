package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"live-commerce-tenant/pkg/database"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func TestGetTenantID(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if got := GetTenantID(c); got != "" {
		t.Errorf("GetTenantID() = %v, want empty string", got)
	}

	c.Set(string(TenantIDKey), "test-tenant")
	if got := GetTenantID(c); got != "test-tenant" {
		t.Errorf("GetTenantID() = %v, want test-tenant", got)
	}
}

func TestGetUserID(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if got := GetUserID(c); got != "" {
		t.Errorf("GetUserID() = %v, want empty string", got)
	}

	c.Set(string(UserIDKey), "test-user")
	if got := GetUserID(c); got != "test-user" {
		t.Errorf("GetUserID() = %v, want test-user", got)
	}
}

func TestGetSchema(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if got := GetSchema(c); got != "" {
		t.Errorf("GetSchema() = %v, want empty string", got)
	}

	c.Set(string(SchemaKey), "tenant_123")
	if got := GetSchema(c); got != "tenant_123" {
		t.Errorf("GetSchema() = %v, want tenant_123", got)
	}
}

func TestContextKeys(t *testing.T) {
	keys := map[contextKey]bool{
		TenantIDKey: true,
		UserIDKey:   true,
		SchemaKey:   true,
	}

	if len(keys) != 3 {
		t.Error("Context keys should be unique")
	}
}

type staticJWTSecretProvider struct {
	operatorSecret string
	userSecret     string
}

func (p staticJWTSecretProvider) GetOperatorSecret(context.Context, string) string {
	return p.operatorSecret
}

func (p staticJWTSecretProvider) GetUserSecret(context.Context, string) string {
	return p.userSecret
}

func signMapClaimsToken(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return tokenString
}

func signOperatorToken(t *testing.T, secret string, claims *OperatorClaims) string {
	t.Helper()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign operator token: %v", err)
	}
	return tokenString
}

func TestDynamicUserAuthMiddlewareRejectsTenantMismatch(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+signMapClaimsToken(t, "user-secret", jwt.MapClaims{
		"user_id":   "user-1",
		"tenant_id": "tenant-b",
	}))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(string(TenantIDKey), "tenant-a")
	c.Set(string(SchemaKey), database.GetSchemaName("tenant-a"))
	c.SetRequest(req.WithContext(context.WithValue(req.Context(), "tenant_id", "tenant-a")))

	called := false
	handler := DynamicUserAuthMiddleware(staticJWTSecretProvider{userSecret: "user-secret"}, "user-secret")(func(c echo.Context) error {
		called = true
		return c.NoContent(http.StatusOK)
	})

	err := handler(c)
	if err == nil {
		t.Fatal("expected tenant mismatch error")
	}
	httpErr, ok := err.(*echo.HTTPError)
	if !ok {
		t.Fatalf("expected *echo.HTTPError, got %T", err)
	}
	if httpErr.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, httpErr.Code)
	}
	if called {
		t.Fatal("next handler should not be called on tenant mismatch")
	}
}

func TestDynamicUserAuthMiddlewarePreservesTenantContext(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+signMapClaimsToken(t, "user-secret", jwt.MapClaims{
		"user_id":   "user-1",
		"tenant_id": "tenant-a",
	}))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(string(TenantIDKey), "tenant-a")
	c.Set(string(SchemaKey), database.GetSchemaName("tenant-a"))
	c.SetRequest(req.WithContext(context.WithValue(req.Context(), "tenant_id", "tenant-a")))

	handler := DynamicUserAuthMiddleware(staticJWTSecretProvider{userSecret: "user-secret"}, "user-secret")(func(c echo.Context) error {
		if got := GetTenantID(c); got != "tenant-a" {
			t.Fatalf("tenant id = %q, want tenant-a", got)
		}
		if got := GetSchema(c); got != database.GetSchemaName("tenant-a") {
			t.Fatalf("schema = %q, want %q", got, database.GetSchemaName("tenant-a"))
		}
		if got, _ := c.Request().Context().Value("tenant_id").(string); got != "tenant-a" {
			t.Fatalf("request tenant_id = %q, want tenant-a", got)
		}
		if got := GetUserID(c); got != "user-1" {
			t.Fatalf("user id = %q, want user-1", got)
		}
		return c.NoContent(http.StatusOK)
	})

	if err := handler(c); err != nil {
		t.Fatalf("middleware returned error: %v", err)
	}
}

func TestDynamicUserAuthMiddlewareAllowsMissingTenantClaim(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+signMapClaimsToken(t, "user-secret", jwt.MapClaims{
		"user_id": "user-1",
	}))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(string(TenantIDKey), "tenant-a")
	c.Set(string(SchemaKey), database.GetSchemaName("tenant-a"))
	c.SetRequest(req.WithContext(context.WithValue(req.Context(), "tenant_id", "tenant-a")))

	handler := DynamicUserAuthMiddleware(staticJWTSecretProvider{userSecret: "user-secret"}, "user-secret")(func(c echo.Context) error {
		if got := GetTenantID(c); got != "tenant-a" {
			t.Fatalf("tenant id = %q, want tenant-a", got)
		}
		if got := GetSchema(c); got != database.GetSchemaName("tenant-a") {
			t.Fatalf("schema = %q, want %q", got, database.GetSchemaName("tenant-a"))
		}
		return c.NoContent(http.StatusOK)
	})

	if err := handler(c); err != nil {
		t.Fatalf("middleware returned error: %v", err)
	}
}

func TestDynamicJWTMiddlewareRejectsTenantMismatch(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+signOperatorToken(t, "operator-secret", &OperatorClaims{
		OperatorID: "operator-1",
		Name:       "operator",
		Role:       "admin",
		TenantID:   "tenant-b",
	}))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(string(TenantIDKey), "tenant-a")

	called := false
	handler := DynamicJWTMiddleware(staticJWTSecretProvider{operatorSecret: "operator-secret"}, "operator-secret")(func(c echo.Context) error {
		called = true
		return c.NoContent(http.StatusOK)
	})

	err := handler(c)
	if err == nil {
		t.Fatal("expected tenant mismatch error")
	}
	httpErr, ok := err.(*echo.HTTPError)
	if !ok {
		t.Fatalf("expected *echo.HTTPError, got %T", err)
	}
	if httpErr.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, httpErr.Code)
	}
	if called {
		t.Fatal("next handler should not be called on tenant mismatch")
	}
}

func TestDynamicUserAuthMiddlewareOptionalIgnoresTenantMismatch(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+signMapClaimsToken(t, "user-secret", jwt.MapClaims{
		"user_id":   "user-1",
		"tenant_id": "tenant-b",
	}))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(string(TenantIDKey), "tenant-a")

	handler := DynamicUserAuthMiddlewareOptional(staticJWTSecretProvider{userSecret: "user-secret"}, "user-secret")(func(c echo.Context) error {
		if got := GetTenantID(c); got != "tenant-a" {
			t.Fatalf("tenant id = %q, want tenant-a", got)
		}
		if got := GetUserID(c); got != "" {
			t.Fatalf("user id = %q, want guest access", got)
		}
		return c.NoContent(http.StatusOK)
	})

	if err := handler(c); err != nil {
		t.Fatalf("middleware returned error: %v", err)
	}
}

func TestUserAuthMiddlewareWithSecretRejectsTenantMismatch(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+signMapClaimsToken(t, "user-secret", jwt.MapClaims{
		"user_id":   "user-1",
		"tenant_id": "tenant-b",
	}))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(string(TenantIDKey), "tenant-a")
	c.Set(string(SchemaKey), database.GetSchemaName("tenant-a"))
	c.SetRequest(req.WithContext(context.WithValue(req.Context(), "tenant_id", "tenant-a")))

	err := UserAuthMiddlewareWithSecret("user-secret")(func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})(c)
	if err == nil {
		t.Fatal("expected tenant mismatch error")
	}
	httpErr, ok := err.(*echo.HTTPError)
	if !ok {
		t.Fatalf("expected *echo.HTTPError, got %T", err)
	}
	if httpErr.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, httpErr.Code)
	}
}

func TestTenantMiddlewareWithConfigValidatesTenantID(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := TenantMiddlewareWithConfig(nil, "tenant bad")(func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})(c)
	if err == nil {
		t.Fatal("expected invalid tenant error")
	}
	httpErr, ok := err.(*echo.HTTPError)
	if !ok {
		t.Fatalf("expected *echo.HTTPError, got %T", err)
	}
	if httpErr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, httpErr.Code)
	}
}

func TestTenantMiddlewareWithConfigSkipsPaymentNotifyPaths(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment/notify", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	called := false
	err := TenantMiddlewareWithConfig(nil, "")(func(c echo.Context) error {
		called = true
		return c.NoContent(http.StatusOK)
	})(c)
	if err != nil {
		t.Fatalf("middleware returned error: %v", err)
	}
	if !called {
		t.Fatal("expected next handler to be called for payment notify path")
	}
}
