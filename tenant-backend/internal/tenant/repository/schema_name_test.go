package repository

import "testing"

func TestResolveTenantSchema(t *testing.T) {
	t.Run("adds schema prefix for raw tenant id", func(t *testing.T) {
		got := resolveTenantSchema("18948f0745e7dc3a9102cb70adff68e5")
		want := "tenant_18948f0745e7dc3a9102cb70adff68e5"
		if got != want {
			t.Fatalf("resolveTenantSchema() = %q, want %q", got, want)
		}
	})

	t.Run("keeps explicit schema name unchanged", func(t *testing.T) {
		got := resolveTenantSchema("tenant_demo")
		if got != "tenant_demo" {
			t.Fatalf("resolveTenantSchema() = %q, want tenant_demo", got)
		}
	})
}
