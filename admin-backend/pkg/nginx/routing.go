// Package nginx provides utilities for nginx configuration validation and routing logic.
package nginx

import (
	"regexp"
	"strings"
)

// RouteTarget represents the target backend for a route
type RouteTarget string

const (
	// TargetAdminBackend routes to admin-backend service
	TargetAdminBackend RouteTarget = "admin_backend"
	// TargetTenantBackend routes to tenant-backend service
	TargetTenantBackend RouteTarget = "tenant_backend"
	// TargetStaticAdmin serves admin static files
	TargetStaticAdmin RouteTarget = "static_admin"
	// TargetStaticTenant serves tenant static files
	TargetStaticTenant RouteTarget = "static_tenant"
	// TargetStaticH5 serves H5 static files
	TargetStaticH5 RouteTarget = "static_h5"
	// TargetHealth serves health check
	TargetHealth RouteTarget = "health"
	// TargetWebSocket routes to WebSocket handler
	TargetWebSocket RouteTarget = "websocket"
	// TargetDenied denies access
	TargetDenied RouteTarget = "denied"
	// TargetUnknown for unmatched routes
	TargetUnknown RouteTarget = "unknown"
)

// RoutingRule represents a single nginx routing rule
type RoutingRule struct {
	PathPrefix string
	PathRegex  *regexp.Regexp
	Target     RouteTarget
	Priority   int // Lower number = higher priority
}

// Router implements nginx-like path routing logic
type Router struct {
	rules []RoutingRule
}

// NewRouter creates a new Router with production routing rules
// based on Requirements 2.1, 2.2, 2.3, 2.4
func NewRouter() *Router {
	r := &Router{
		rules: []RoutingRule{
			// Requirement 2.4: WebSocket routes (highest priority for specific paths)
			{PathPrefix: "/ws/admin", Target: TargetWebSocket, Priority: 1},
			{PathPrefix: "/ws", Target: TargetWebSocket, Priority: 2},

			// Health check endpoints
			{PathPrefix: "/health", Target: TargetHealth, Priority: 3},
			{PathPrefix: "/api/v1/admin/health", Target: TargetAdminBackend, Priority: 4},
			{PathPrefix: "/api/v1/operator/health", Target: TargetTenantBackend, Priority: 5},

			// Requirement 2.2: /api/v1/admin proxies to admin-backend
			{PathPrefix: "/api/v1/admin", Target: TargetAdminBackend, Priority: 10},

			// Requirement 2.3: /api/v1/operator proxies to tenant-backend
			{PathPrefix: "/api/v1/operator", Target: TargetTenantBackend, Priority: 11},

			// Requirement 2.1: /admin serves admin-web static files
			{PathPrefix: "/admin", Target: TargetStaticAdmin, Priority: 20},

			// Tenant static files
			{PathPrefix: "/tenant", Target: TargetStaticTenant, Priority: 21},

			// Hidden files are denied
			{PathRegex: regexp.MustCompile(`/\.`), Target: TargetDenied, Priority: 100},

			// Default: H5 static files (root path)
			{PathPrefix: "/", Target: TargetStaticH5, Priority: 999},
		},
	}
	return r
}

// Route determines the target for a given request path
func (r *Router) Route(path string) RouteTarget {
	// Normalize path
	path = normalizePath(path)

	// Check rules in priority order (rules are already sorted by priority)
	for _, rule := range r.rules {
		if rule.PathRegex != nil {
			if rule.PathRegex.MatchString(path) {
				return rule.Target
			}
		} else if rule.PathPrefix != "" {
			if strings.HasPrefix(path, rule.PathPrefix) {
				return rule.Target
			}
		}
	}

	return TargetUnknown
}

// IsAPIRoute returns true if the path is an API route
func (r *Router) IsAPIRoute(path string) bool {
	target := r.Route(path)
	return target == TargetAdminBackend || target == TargetTenantBackend
}

// IsStaticRoute returns true if the path is a static file route
func (r *Router) IsStaticRoute(path string) bool {
	target := r.Route(path)
	return target == TargetStaticAdmin || target == TargetStaticTenant || target == TargetStaticH5
}

// IsWebSocketRoute returns true if the path is a WebSocket route
func (r *Router) IsWebSocketRoute(path string) bool {
	return r.Route(path) == TargetWebSocket
}

// GetBackendForPath returns the backend service name for API routes
func (r *Router) GetBackendForPath(path string) string {
	target := r.Route(path)
	switch target {
	case TargetAdminBackend:
		return "admin-backend:8080"
	case TargetTenantBackend:
		return "tenant-backend:8081"
	default:
		return ""
	}
}

// normalizePath normalizes a URL path
func normalizePath(path string) string {
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	// Remove trailing slash except for root
	if len(path) > 1 && strings.HasSuffix(path, "/") {
		path = strings.TrimSuffix(path, "/")
	}
	return path
}

// CacheConfig represents cache configuration for a path
type CacheConfig struct {
	ShouldCache bool
	MaxAge      int    // in seconds
	CacheType   string // "public", "private", "no-store"
}

// GetCacheConfig returns the cache configuration for a given path
// based on Requirement 2.5
func GetCacheConfig(path string) CacheConfig {
	// Static assets get 1 year cache
	if isStaticAsset(path) {
		return CacheConfig{
			ShouldCache: true,
			MaxAge:      31536000, // 1 year in seconds
			CacheType:   "public, immutable",
		}
	}

	// API responses should not be cached
	if strings.HasPrefix(path, "/api/") {
		return CacheConfig{
			ShouldCache: false,
			MaxAge:      0,
			CacheType:   "no-store, no-cache, must-revalidate",
		}
	}

	// HTML pages - short cache or no cache
	return CacheConfig{
		ShouldCache: false,
		MaxAge:      0,
		CacheType:   "no-cache",
	}
}

// isStaticAsset checks if the path is a static asset
func isStaticAsset(path string) bool {
	staticExtensions := []string{
		".js", ".css", ".png", ".jpg", ".jpeg", ".gif", ".ico",
		".svg", ".woff", ".woff2", ".ttf", ".eot", ".map",
	}

	lowerPath := strings.ToLower(path)
	for _, ext := range staticExtensions {
		if strings.HasSuffix(lowerPath, ext) {
			return true
		}
	}

	// Also check for assets directory pattern
	if strings.Contains(path, "/assets/") {
		return true
	}

	return false
}

// ProxyHeaders represents the headers that should be forwarded
// based on Requirement 2.6
type ProxyHeaders struct {
	XRealIP          string
	XForwardedFor    string
	XForwardedProto  string
	XRequestID       string
	Host             string
	Upgrade          string // For WebSocket
	Connection       string // For WebSocket
}

// GetProxyHeaders returns the headers that should be set for proxying
func GetProxyHeaders(remoteAddr, forwardedFor, proto, requestID, host string, isWebSocket bool) ProxyHeaders {
	headers := ProxyHeaders{
		XRealIP:         remoteAddr,
		XForwardedFor:   appendForwardedFor(forwardedFor, remoteAddr),
		XForwardedProto: proto,
		XRequestID:      requestID,
		Host:            host,
	}

	if isWebSocket {
		headers.Upgrade = "websocket"
		headers.Connection = "upgrade"
	}

	return headers
}

// appendForwardedFor appends the remote address to the X-Forwarded-For header
func appendForwardedFor(existing, remoteAddr string) string {
	if existing == "" {
		return remoteAddr
	}
	return existing + ", " + remoteAddr
}
