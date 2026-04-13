package handler

import (
	"fmt"

	"live-commerce-tenant/pkg/database"

	"github.com/labstack/echo/v4"
)

func tenantGormTableName(c echo.Context, tableName string) (string, error) {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return "", fmt.Errorf("tenant context not found")
	}
	return database.TenantGormTableName(tenantID, tableName)
}
