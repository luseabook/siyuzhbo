package database

import "testing"

func TestTenantGormTableName(t *testing.T) {
	tests := []struct {
		name     string
		tenantID string
		table    string
		want     string
		wantErr  bool
	}{
		{
			name:     "valid tenant and table",
			tenantID: "tenant-001",
			table:    "products",
			want:     `"tenant_tenant_001"."products"`,
		},
		{
			name:     "invalid tenant",
			tenantID: "tenant 001",
			table:    "products",
			wantErr:  true,
		},
		{
			name:     "invalid table",
			tenantID: "tenant-001",
			table:    `products;drop table users`,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TenantGormTableName(tt.tenantID, tt.table)
			if (err != nil) != tt.wantErr {
				t.Fatalf("TenantGormTableName() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("TenantGormTableName() = %q, want %q", got, tt.want)
			}
		})
	}
}
