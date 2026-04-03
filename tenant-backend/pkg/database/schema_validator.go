package database

import (
	"fmt"
	"regexp"
)

// schemaNamePattern validates tenant schema names
// Only allows: tenant_ followed by hex characters (from generateID) or alphanumeric/underscores
var schemaNamePattern = regexp.MustCompile(`^tenant_[a-f0-9_]+$`)

// ValidateSchemaName validates that a schema name is safe to use in SQL queries
// This prevents SQL injection attacks through schema name manipulation
func ValidateSchemaName(schemaName string) error {
	if schemaName == "" {
		return fmt.Errorf("schema name cannot be empty")
	}

	if !schemaNamePattern.MatchString(schemaName) {
		return fmt.Errorf("invalid schema name format: %s (must match pattern: tenant_[digits])", schemaName)
	}

	// Additional length check to prevent extremely long names
	if len(schemaName) > 50 {
		return fmt.Errorf("schema name too long: %s (max 50 characters)", schemaName)
	}

	return nil
}

// GetSafeSchemaName validates and returns a safe schema name
// Returns error if validation fails
func GetSafeSchemaName(tenantID string) (string, error) {
	schemaName := GetSchemaName(tenantID)
	if err := ValidateSchemaName(schemaName); err != nil {
		return "", err
	}
	return schemaName, nil
}

// ValidateTenantID validates that a tenant ID contains only safe characters
// Tenant IDs should only contain alphanumeric characters and hyphens
func ValidateTenantID(tenantID string) error {
	if tenantID == "" {
		return fmt.Errorf("tenant ID cannot be empty")
	}

	// Allow alphanumeric, hyphens, and underscores only
	validPattern := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validPattern.MatchString(tenantID) {
		return fmt.Errorf("invalid tenant ID format: %s (only alphanumeric, hyphens, and underscores allowed)", tenantID)
	}

	if len(tenantID) > 36 {
		return fmt.Errorf("tenant ID too long: %s (max 36 characters)", tenantID)
	}

	return nil
}
