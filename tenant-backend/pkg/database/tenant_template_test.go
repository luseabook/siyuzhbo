package database

import (
	"os"
	"regexp"
	"testing"
)

func TestTenantTemplateShopDIYConfigsSupportsUpsert(t *testing.T) {
	content, err := os.ReadFile("../../../database/tenant_template.sql")
	if err != nil {
		t.Fatalf("read tenant_template.sql: %v", err)
	}

	uniquePattern := regexp.MustCompile(`(?is)(UNIQUE\s*\(\s*tenant_id\s*,\s*config_type\s*\)|CREATE\s+UNIQUE\s+INDEX[^;]+shop_diy_configs[^;]+tenant_id[^;]+config_type)`)
	if !uniquePattern.Match(content) {
		t.Fatal("tenant_template.sql must define a unique key for shop_diy_configs(tenant_id, config_type) because DIY config saves use ON CONFLICT")
	}
}
