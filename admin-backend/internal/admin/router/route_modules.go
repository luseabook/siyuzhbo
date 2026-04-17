package router

import (
	"live-commerce-admin/internal/admin/handler"
	"live-commerce-admin/pkg/middleware"

	"github.com/labstack/echo/v4"
)

func registerPublicAuthRoutes(public *echo.Group, authHandler *handler.AuthHandler) {
	public.POST("/login", authHandler.Login, middleware.RateLimitMiddleware(0.5, 5))
	public.POST("/refresh-token", authHandler.RefreshToken, middleware.RateLimitMiddleware(1, 10))
}
