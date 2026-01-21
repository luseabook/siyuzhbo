package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestGetTenantID(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// Test when tenant ID is not set
	if got := GetTenantID(c); got != "" {
		t.Errorf("GetTenantID() = %v, want empty string", got)
	}

	// Test when tenant ID is set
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

	// Test when user ID is not set
	if got := GetUserID(c); got != "" {
		t.Errorf("GetUserID() = %v, want empty string", got)
	}

	// Test when user ID is set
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

	// Test when schema is not set
	if got := GetSchema(c); got != "" {
		t.Errorf("GetSchema() = %v, want empty string", got)
	}

	// Test when schema is set
	c.Set(string(SchemaKey), "tenant_123")
	if got := GetSchema(c); got != "tenant_123" {
		t.Errorf("GetSchema() = %v, want tenant_123", got)
	}
}

func TestContextKeys(t *testing.T) {
	// Verify context keys are unique
	keys := map[contextKey]bool{
		TenantIDKey: true,
		UserIDKey:   true,
		SchemaKey:   true,
	}

	if len(keys) != 3 {
		t.Error("Context keys should be unique")
	}
}
