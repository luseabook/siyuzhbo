package database

import (
	"testing"
)

func TestValidateSchemaName(t *testing.T) {
	tests := []struct {
		name      string
		schema    string
		wantError bool
	}{
		{"Valid tenant schema", "tenant_123", false},
		{"Valid tenant schema with long ID", "tenant_123456789", false},
		{"Invalid - no prefix", "123", true},
		{"Invalid - wrong prefix", "schema_123", true},
		{"Invalid - SQL injection attempt", "tenant_123; DROP TABLE users; --", true},
		{"Valid - contains letters", "tenant_abc", false},
		{"Invalid - empty", "", true},
		{"Invalid - too long", "tenant_12345678901234567890123456789012345678901234567890", true},
		{"Invalid - public schema", "public", true},
		{"Invalid - information_schema", "information_schema", true},
		{"Invalid - path traversal", "../tenant_123", true},
		{"Invalid - null byte", "tenant_123\x00", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSchemaName(tt.schema)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidateSchemaName(%q) error = %v, wantError %v", tt.schema, err, tt.wantError)
			}
		})
	}
}

func TestValidateTenantID(t *testing.T) {
	tests := []struct {
		name      string
		tenantID  string
		wantError bool
	}{
		{"Valid UUID", "69947e17-bf10-cf53-de12-a6082a1fe610", false},
		{"Valid alphanumeric", "tenant123", false},
		{"Valid with underscore", "tenant_123", false},
		{"Valid with hyphen", "tenant-123", false},
		{"Invalid - SQL injection", "'; DROP TABLE users; --", true},
		{"Invalid - special chars", "tenant@123", true},
		{"Invalid - spaces", "tenant 123", true},
		{"Invalid - empty", "", true},
		{"Invalid - too long", "12345678901234567890123456789012345678901234567890", true},
		{"Invalid - path traversal", "../../../etc/passwd", true},
		{"Invalid - null byte", "tenant\x00123", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTenantID(tt.tenantID)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidateTenantID(%q) error = %v, wantError %v", tt.tenantID, err, tt.wantError)
			}
		})
	}
}

func TestGetSafeSchemaName(t *testing.T) {
	tests := []struct {
		name      string
		tenantID  string
		wantError bool
		expected  string
	}{
		{"Valid numeric tenant ID", "123", false, "tenant_123"},
		{"Valid tenant ID with letters", "abc", false, "tenant_abc"},
		{"SQL injection attempt", "123; DROP TABLE", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := GetSafeSchemaName(tt.tenantID)
			if (err != nil) != tt.wantError {
				t.Errorf("GetSafeSchemaName(%q) error = %v, wantError %v", tt.tenantID, err, tt.wantError)
			}
			if !tt.wantError && result != tt.expected {
				t.Errorf("GetSafeSchemaName(%q) = %q, want %q", tt.tenantID, result, tt.expected)
			}
		})
	}
}
