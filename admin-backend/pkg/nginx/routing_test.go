package nginx

import (
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 3: Nginx Routing Correctness**
// **Validates: Requirements 2.1, 2.2, 2.3**
// For any HTTP request with path prefix, the request should be routed to the
// correct backend service based on path matching rules.

// TestNginxRoutingCorrectness_Property tests that all paths are routed correctly
// according to the nginx configuration rules.
func TestNginxRoutingCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 100

	properties := gopter.NewProperties(parameters)

	router := NewRouter()

	// Property 1: /admin paths always route to static admin files (Requirement 2.1)
	properties.Property("admin paths route to static admin", prop.ForAll(
		func(suffix string) bool {
			path := "/admin" + suffix
			target := router.Route(path)

			// /admin paths should go to static admin, unless they match a more specific rule
			// like /admin/api which doesn't exist in our config
			if strings.HasPrefix(path, "/admin") && !strings.HasPrefix(path, "/api/") {
				return target == TargetStaticAdmin
			}
			return true
		},
		genPathSuffix(),
	))

	// Property 2: /api/v1/admin paths always route to admin-backend (Requirement 2.2)
	properties.Property("api/v1/admin paths route to admin-backend", prop.ForAll(
		func(suffix string) bool {
			path := "/api/v1/admin" + suffix
			target := router.Route(path)
			return target == TargetAdminBackend
		},
		genPathSuffix(),
	))

	// Property 3: /api/v1/operator paths always route to tenant-backend (Requirement 2.3)
	properties.Property("api/v1/operator paths route to tenant-backend", prop.ForAll(
		func(suffix string) bool {
			path := "/api/v1/operator" + suffix
			target := router.Route(path)
			return target == TargetTenantBackend
		},
		genPathSuffix(),
	))

	// Property 4: /ws paths route to WebSocket handler (Requirement 2.4)
	properties.Property("ws paths route to websocket", prop.ForAll(
		func(suffix string) bool {
			path := "/ws" + suffix
			target := router.Route(path)
			return target == TargetWebSocket
		},
		genPathSuffix(),
	))

	// Property 5: Hidden files (starting with .) are denied
	// Note: This only applies to paths that don't match higher-priority rules
	// (like /ws, /api, /admin, /tenant, /health)
	properties.Property("hidden files are denied", prop.ForAll(
		func(prefix string, hiddenName string) bool {
			// Ensure hidden name starts with dot
			if !strings.HasPrefix(hiddenName, ".") {
				hiddenName = "." + hiddenName
			}
			path := "/" + prefix + "/" + hiddenName

			// Skip paths that match higher-priority rules
			if strings.HasPrefix(path, "/ws") ||
				strings.HasPrefix(path, "/api/") ||
				strings.HasPrefix(path, "/admin") ||
				strings.HasPrefix(path, "/tenant") ||
				strings.HasPrefix(path, "/health") {
				return true // These have higher priority rules
			}

			target := router.Route(path)
			return target == TargetDenied
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			// Exclude prefixes that would match higher-priority rules
			return !strings.HasPrefix(s, "ws") &&
				!strings.HasPrefix(s, "api") &&
				!strings.HasPrefix(s, "admin") &&
				!strings.HasPrefix(s, "tenant") &&
				!strings.HasPrefix(s, "health")
		}),
		gen.AnyString().Map(func(s string) string {
			// Ensure it's a valid hidden file name
			if s == "" {
				return ".hidden"
			}
			return "." + strings.ReplaceAll(s, "/", "")
		}),
	))

	// Property 6: Root paths without specific prefix route to H5 static
	properties.Property("unmatched paths route to h5 static", prop.ForAll(
		func(path string) bool {
			// Skip paths that match other rules
			if strings.HasPrefix(path, "/admin") ||
				strings.HasPrefix(path, "/api/") ||
				strings.HasPrefix(path, "/ws") ||
				strings.HasPrefix(path, "/tenant") ||
				strings.HasPrefix(path, "/health") ||
				strings.Contains(path, "/.") {
				return true // Skip, these have specific rules
			}

			target := router.Route(path)
			return target == TargetStaticH5
		},
		genValidPath(),
	))

	properties.TestingRun(t)
}

// TestRoutingPriorityCorrectness_Property tests that more specific routes
// take precedence over less specific ones.
func TestRoutingPriorityCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	router := NewRouter()

	// Property: /api/v1/admin/health routes to admin-backend (not generic health)
	properties.Property("api health routes to backend not generic health", prop.ForAll(
		func(backend string) bool {
			var path string
			var expectedTarget RouteTarget

			if backend == "admin" {
				path = "/api/v1/admin/health"
				expectedTarget = TargetAdminBackend
			} else {
				path = "/api/v1/operator/health"
				expectedTarget = TargetTenantBackend
			}

			target := router.Route(path)
			return target == expectedTarget
		},
		gen.OneConstOf("admin", "operator"),
	))

	// Property: /ws/admin routes to WebSocket (more specific than /ws)
	properties.Property("ws/admin routes correctly", prop.ForAll(
		func(suffix string) bool {
			path := "/ws/admin" + suffix
			target := router.Route(path)
			return target == TargetWebSocket
		},
		genPathSuffix(),
	))

	properties.TestingRun(t)
}

// TestCacheConfigCorrectness_Property tests that cache configuration is correct
// for different path types (Requirement 2.5).
func TestCacheConfigCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: Static assets get 1 year cache
	properties.Property("static assets get 1 year cache", prop.ForAll(
		func(basePath string, ext string) bool {
			path := basePath + ext
			config := GetCacheConfig(path)

			// Should have 1 year cache (31536000 seconds)
			return config.ShouldCache &&
				config.MaxAge == 31536000 &&
				strings.Contains(config.CacheType, "public")
		},
		gen.OneConstOf("/admin/assets/app", "/tenant/assets/main", "/assets/bundle"),
		gen.OneConstOf(".js", ".css", ".png", ".jpg", ".svg", ".woff2"),
	))

	// Property: API responses are not cached
	properties.Property("api responses are not cached", prop.ForAll(
		func(apiPath string) bool {
			path := "/api/v1/" + apiPath
			config := GetCacheConfig(path)

			return !config.ShouldCache &&
				config.MaxAge == 0 &&
				strings.Contains(config.CacheType, "no-store")
		},
		gen.OneConstOf("admin/users", "operator/products", "admin/tenants", "operator/orders"),
	))

	properties.TestingRun(t)
}

// TestProxyHeadersCorrectness_Property tests that proxy headers are set correctly
// (Requirement 2.6).
func TestProxyHeadersCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: X-Real-IP is always set to remote address
	properties.Property("X-Real-IP is set correctly", prop.ForAll(
		func(remoteAddr string) bool {
			headers := GetProxyHeaders(remoteAddr, "", "https", "req-123", "example.com", false)
			return headers.XRealIP == remoteAddr
		},
		genIPAddress(),
	))

	// Property: X-Forwarded-For appends remote address
	properties.Property("X-Forwarded-For appends correctly", prop.ForAll(
		func(existing string, remoteAddr string) bool {
			headers := GetProxyHeaders(remoteAddr, existing, "https", "req-123", "example.com", false)

			if existing == "" {
				return headers.XForwardedFor == remoteAddr
			}
			return headers.XForwardedFor == existing+", "+remoteAddr
		},
		gen.OneConstOf("", "10.0.0.1", "10.0.0.1, 10.0.0.2"),
		genIPAddress(),
	))

	// Property: WebSocket headers are set for WebSocket requests
	properties.Property("WebSocket headers set for WS requests", prop.ForAll(
		func(remoteAddr string) bool {
			headers := GetProxyHeaders(remoteAddr, "", "https", "req-123", "example.com", true)
			return headers.Upgrade == "websocket" && headers.Connection == "upgrade"
		},
		genIPAddress(),
	))

	// Property: WebSocket headers are NOT set for non-WebSocket requests
	properties.Property("WebSocket headers not set for non-WS requests", prop.ForAll(
		func(remoteAddr string) bool {
			headers := GetProxyHeaders(remoteAddr, "", "https", "req-123", "example.com", false)
			return headers.Upgrade == "" && headers.Connection == ""
		},
		genIPAddress(),
	))

	properties.TestingRun(t)
}

// TestRouterHelperMethods tests the helper methods on Router
func TestRouterHelperMethods(t *testing.T) {
	router := NewRouter()

	// Test IsAPIRoute
	testCases := []struct {
		path     string
		isAPI    bool
		isStatic bool
		isWS     bool
	}{
		{"/api/v1/admin/users", true, false, false},
		{"/api/v1/operator/products", true, false, false},
		{"/admin/index.html", false, true, false},
		{"/tenant/dashboard", false, true, false},
		{"/ws/chat", false, false, true},
		{"/ws/admin/notifications", false, false, true},
		{"/", false, true, false},
	}

	for _, tc := range testCases {
		if router.IsAPIRoute(tc.path) != tc.isAPI {
			t.Errorf("IsAPIRoute(%s) = %v, want %v", tc.path, router.IsAPIRoute(tc.path), tc.isAPI)
		}
		if router.IsStaticRoute(tc.path) != tc.isStatic {
			t.Errorf("IsStaticRoute(%s) = %v, want %v", tc.path, router.IsStaticRoute(tc.path), tc.isStatic)
		}
		if router.IsWebSocketRoute(tc.path) != tc.isWS {
			t.Errorf("IsWebSocketRoute(%s) = %v, want %v", tc.path, router.IsWebSocketRoute(tc.path), tc.isWS)
		}
	}
}

// TestGetBackendForPath tests backend resolution
func TestGetBackendForPath(t *testing.T) {
	router := NewRouter()

	testCases := []struct {
		path    string
		backend string
	}{
		{"/api/v1/admin/users", "admin-backend:8080"},
		{"/api/v1/admin/tenants", "admin-backend:8080"},
		{"/api/v1/operator/products", "tenant-backend:8081"},
		{"/api/v1/operator/orders", "tenant-backend:8081"},
		{"/admin", ""},
		{"/ws", ""},
	}

	for _, tc := range testCases {
		backend := router.GetBackendForPath(tc.path)
		if backend != tc.backend {
			t.Errorf("GetBackendForPath(%s) = %s, want %s", tc.path, backend, tc.backend)
		}
	}
}

// Generator helpers

// genPathSuffix generates valid path suffixes
func genPathSuffix() gopter.Gen {
	return gen.OneConstOf(
		"",
		"/",
		"/users",
		"/products",
		"/orders/123",
		"/health",
		"/v2/items",
		"/dashboard",
		"/settings/profile",
	)
}

// genValidPath generates valid URL paths
func genValidPath() gopter.Gen {
	return gen.OneConstOf(
		"/",
		"/index.html",
		"/page/about",
		"/products/123",
		"/cart",
		"/checkout",
		"/user/profile",
		"/search",
		"/category/electronics",
	)
}

// genIPAddress generates valid IP addresses
func genIPAddress() gopter.Gen {
	return gen.OneConstOf(
		"192.168.1.1",
		"10.0.0.1",
		"172.16.0.1",
		"8.8.8.8",
		"127.0.0.1",
		"203.0.113.50",
	)
}
