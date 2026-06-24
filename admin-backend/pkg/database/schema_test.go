package database

import (
	"strings"
	"testing"
)

func TestGetSchemaNamePreservesHyphenatedTenantID(t *testing.T) {
	got := GetSchemaName("dev-tenant-001")
	if got != "tenant_dev-tenant-001" {
		t.Fatalf("GetSchemaName() = %q, want %q", got, "tenant_dev-tenant-001")
	}
}

func TestNormalizeTemplateSQLRemovesUnsupportedPG17Directives(t *testing.T) {
	raw := strings.Join([]string{
		"\\restrict abc123",
		"SET transaction_timeout = 0;",
		"CREATE SCHEMA TENANT_SCHEMA_PLACEHOLDER;",
		"\\unrestrict abc123",
	}, "\n")

	got := normalizeTemplateSQL(raw, "tenant_demo")

	if strings.Contains(got, "\\restrict") {
		t.Fatal("normalizeTemplateSQL should remove \\restrict directives")
	}
	if strings.Contains(got, "\\unrestrict") {
		t.Fatal("normalizeTemplateSQL should remove \\unrestrict directives")
	}
	if strings.Contains(got, "transaction_timeout") {
		t.Fatal("normalizeTemplateSQL should remove transaction_timeout statements")
	}
	if strings.Contains(got, "CREATE SCHEMA tenant_demo;") {
		t.Fatal("normalizeTemplateSQL should remove duplicate CREATE SCHEMA statements")
	}
	if strings.Contains(got, "TENANT_SCHEMA_PLACEHOLDER") {
		t.Fatal("normalizeTemplateSQL should replace schema placeholder")
	}
}
