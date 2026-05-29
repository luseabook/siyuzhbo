package router

import (
	"testing"

	"live-commerce-tenant/internal/tenant/handler"

	"github.com/labstack/echo/v4"
)

func TestIsLargeUploadRequestPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "operator image upload", path: "/api/v1/operator/upload/image", want: true},
		{name: "operator upload collection", path: "/api/v1/operator/upload", want: true},
		{name: "user image upload", path: "/api/v1/upload/image", want: true},
		{name: "normal operator api", path: "/api/v1/operator/products/demo-product-001/commission", want: false},
		{name: "similar prefix is not upload", path: "/api/v1/operator/uploaded/image", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isLargeUploadRequestPath(tt.path); got != tt.want {
				t.Fatalf("isLargeUploadRequestPath(%q)=%v want=%v", tt.path, got, tt.want)
			}
		})
	}
}

func TestRegisterPublicShopConfigRoutesIncludesLegacyCustomerServicePath(t *testing.T) {
	e := echo.New()
	api := e.Group("/api/v1")
	public := api.Group("/public")
	shopConfigHandler := &handler.ShopConfigHandler{}

	registerPublicShopConfigRoutes(api, public, shopConfigHandler)

	routes := e.Routes()
	wantPaths := map[string]bool{
		"/api/v1/public/shop/customer-service": false,
		"/api/v1/shop/customer-service":        false,
	}

	for _, route := range routes {
		if route.Method != "GET" {
			continue
		}
		if _, ok := wantPaths[route.Path]; ok {
			wantPaths[route.Path] = true
		}
	}

	for path, found := range wantPaths {
		if !found {
			t.Fatalf("expected GET route %s to be registered", path)
		}
	}
}
