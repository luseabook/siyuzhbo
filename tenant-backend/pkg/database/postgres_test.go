package database

import (
	"testing"
)

func TestGetSchemaName(t *testing.T) {
	tests := []struct {
		name     string
		tenantID string
		want     string
	}{
		{
			name:     "simple tenant ID",
			tenantID: "123",
			want:     "tenant_123",
		},
		{
			name:     "UUID tenant ID",
			tenantID: "550e8400-e29b-41d4-a716-446655440000",
			want:     "tenant_550e8400_e29b_41d4_a716_446655440000",
		},
		{
			name:     "alphanumeric tenant ID",
			tenantID: "tenant001",
			want:     "tenant_tenant001",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetSchemaName(tt.tenantID)
			if got != tt.want {
				t.Errorf("GetSchemaName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateTenantIDFromPostgres(t *testing.T) {
	tests := []struct {
		name     string
		tenantID string
		wantErr  bool
	}{
		{
			name:     "valid simple ID",
			tenantID: "123",
			wantErr:  false,
		},
		{
			name:     "valid UUID",
			tenantID: "550e8400-e29b-41d4-a716-446655440000",
			wantErr:  false,
		},
		{
			name:     "valid alphanumeric",
			tenantID: "tenant_001",
			wantErr:  false,
		},
		{
			name:     "empty ID",
			tenantID: "",
			wantErr:  true,
		},
		{
			name:     "ID too long",
			tenantID: "this-is-a-very-long-tenant-id-that-exceeds-the-maximum-allowed-length",
			wantErr:  true,
		},
		{
			name:     "invalid characters - spaces",
			tenantID: "tenant 001",
			wantErr:  true,
		},
		{
			name:     "invalid characters - special",
			tenantID: "tenant@001",
			wantErr:  true,
		},
		{
			name:     "invalid characters - SQL injection attempt",
			tenantID: "tenant'; DROP TABLE users;--",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTenantID(tt.tenantID)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTenantID() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
