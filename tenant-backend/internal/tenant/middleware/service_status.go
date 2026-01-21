package middleware

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// ServiceStatusMiddleware creates middleware that checks service status
// Implements Requirements 6.3 and 6.4:
// - 6.3: WHEN 心跳验证失败连续3次 THEN Tenant_System SHALL 进入降级模式，禁止新的直播和订单操作
// - 6.4: WHEN 心跳验证失败连续10次 THEN Tenant_System SHALL 停止所有服务并展示系统维护提示
func ServiceStatusMiddleware(heartbeatClient *service.HeartbeatClient) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			status := heartbeatClient.GetStatus()

			// If service is stopped, reject all requests (Requirement 6.4)
			if status == service.StatusStopped {
				return echo.NewHTTPError(http.StatusServiceUnavailable, map[string]interface{}{
					"error":   "service_unavailable",
					"message": heartbeatClient.GetStatusMessage(),
					"status":  status.String(),
				})
			}

			// Store status in context for handlers to check
			c.Set("service_status", status)
			c.Set("heartbeat_client", heartbeatClient)

			return next(c)
		}
	}
}

// RequireNormalStatus creates middleware that requires normal service status
// Use this for endpoints that should be blocked during degradation (Requirement 6.3)
func RequireNormalStatus(heartbeatClient *service.HeartbeatClient) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			status := heartbeatClient.GetStatus()

			// Block if service is degraded or stopped
			if status != service.StatusNormal {
				return echo.NewHTTPError(http.StatusServiceUnavailable, map[string]interface{}{
					"error":   "service_degraded",
					"message": heartbeatClient.GetStatusMessage(),
					"status":  status.String(),
				})
			}

			return next(c)
		}
	}
}

// GetServiceStatus is a helper to get service status from context
func GetServiceStatus(c echo.Context) service.ServiceStatus {
	if status, ok := c.Get("service_status").(service.ServiceStatus); ok {
		return status
	}
	return service.StatusNormal
}

// GetHeartbeatClient is a helper to get heartbeat client from context
func GetHeartbeatClient(c echo.Context) *service.HeartbeatClient {
	if client, ok := c.Get("heartbeat_client").(*service.HeartbeatClient); ok {
		return client
	}
	return nil
}
