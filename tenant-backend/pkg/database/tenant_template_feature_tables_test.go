package database

import (
	"os"
	"strings"
	"testing"
)

func TestTenantTemplateIncludesAttachmentAndPaymentFeatureTables(t *testing.T) {
	content, err := os.ReadFile("../../../database/tenant_template.sql")
	if err != nil {
		t.Fatalf("read tenant_template.sql: %v", err)
	}

	requiredSnippets := []string{
		"CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.attachment_categories",
		"CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.attachments",
		"CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.wechat_merchant_accounts",
		"CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.huifu_merchant_accounts",
		"CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.payment_router_config",
	}

	for _, snippet := range requiredSnippets {
		if !strings.Contains(string(content), snippet) {
			t.Fatalf("tenant_template.sql must include %q", snippet)
		}
	}
}
