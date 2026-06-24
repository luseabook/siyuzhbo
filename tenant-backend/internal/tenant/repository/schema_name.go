package repository

import "live-commerce-tenant/pkg/database"

func resolveTenantSchema(tenantID string) string {
	if len(tenantID) > 7 && tenantID[:7] == "tenant_" {
		return tenantID
	}
	return database.GetSchemaName(tenantID)
}
