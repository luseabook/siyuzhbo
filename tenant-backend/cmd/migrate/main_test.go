package main

import (
	"strings"
	"testing"
)

func TestProductCommissionPolicyMigrationStatements(t *testing.T) {
	statements := productCommissionPolicyMigrationStatements("tenant_test")
	sql := strings.Join(statements, "\n")

	required := []string{
		`CREATE TABLE IF NOT EXISTS "tenant_test".product_commission_policy`,
		"product_id VARCHAR(36) NOT NULL",
		"CONSTRAINT uk_product_commission_product UNIQUE (tenant_id, product_id)",
		`ALTER TABLE "tenant_test".product_commission_policy OWNER TO live_user`,
		`GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE "tenant_test".product_commission_policy TO live_user`,
		`CREATE INDEX IF NOT EXISTS idx_pcp_product_id ON "tenant_test".product_commission_policy(product_id)`,
	}
	for _, fragment := range required {
		if !strings.Contains(sql, fragment) {
			t.Fatalf("migration SQL missing %q:\n%s", fragment, sql)
		}
	}

	if strings.Contains(sql, "product_id UUID") {
		t.Fatalf("product_id must match products.id VARCHAR(36), got UUID in:\n%s", sql)
	}
}

func TestShopDIYConfigMigrationStatements(t *testing.T) {
	statements := shopDIYConfigMigrationStatements("tenant_test")
	sql := strings.Join(statements, "\n")

	required := []string{
		`DELETE FROM "tenant_test".shop_diy_configs`,
		"PARTITION BY tenant_id, config_type",
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_shop_diy_configs_tenant_type_unique ON "tenant_test".shop_diy_configs(tenant_id, config_type)`,
	}
	for _, fragment := range required {
		if !strings.Contains(sql, fragment) {
			t.Fatalf("migration SQL missing %q:\n%s", fragment, sql)
		}
	}
}

func TestUserCartMigrationStatements(t *testing.T) {
	statements := userCartMigrationStatements("tenant_test")
	sql := strings.Join(statements, "\n")

	required := []string{
		`CREATE TABLE IF NOT EXISTS "tenant_test".cart_items`,
		"user_id VARCHAR(36) NOT NULL",
		"product_id VARCHAR(36) NOT NULL",
		"selected BOOLEAN DEFAULT true",
		`CREATE INDEX IF NOT EXISTS idx_cart_items_user_id ON "tenant_test".cart_items(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_cart_items_product_id ON "tenant_test".cart_items(product_id)`,
		`ALTER TABLE "tenant_test".cart_items OWNER TO live_user`,
		`GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE "tenant_test".cart_items TO live_user`,
	}
	for _, fragment := range required {
		if !strings.Contains(sql, fragment) {
			t.Fatalf("migration SQL missing %q:\n%s", fragment, sql)
		}
	}

	if strings.Contains(sql, "product_id UUID") {
		t.Fatalf("product_id must match products.id VARCHAR(36), got UUID in:\n%s", sql)
	}
}

func TestProductReviewMigrationStatements(t *testing.T) {
	statements := productReviewMigrationStatements("tenant_test")
	sql := strings.Join(statements, "\n")

	required := []string{
		`CREATE TABLE IF NOT EXISTS "tenant_test".product_reviews`,
		"product_id VARCHAR(36) NOT NULL",
		"member_avatar VARCHAR(500)",
		"images JSONB DEFAULT '[]'",
		"reply_content TEXT",
		`CREATE INDEX IF NOT EXISTS idx_product_reviews_product_id ON "tenant_test".product_reviews(product_id)`,
		`CREATE INDEX IF NOT EXISTS idx_product_reviews_status ON "tenant_test".product_reviews(status)`,
		`ALTER TABLE "tenant_test".product_reviews OWNER TO live_user`,
		`GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE "tenant_test".product_reviews TO live_user`,
	}
	for _, fragment := range required {
		if !strings.Contains(sql, fragment) {
			t.Fatalf("migration SQL missing %q:\n%s", fragment, sql)
		}
	}

	if strings.Contains(sql, "product_id UUID") {
		t.Fatalf("product_id must match products.id VARCHAR(36), got UUID in:\n%s", sql)
	}
}
