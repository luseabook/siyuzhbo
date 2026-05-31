package handler

import (
	"testing"

	"live-commerce-tenant/internal/tenant/service"
)

func TestBuildProductExportIncludesHeadersAndRows(t *testing.T) {
	rows := []service.ProductRankItemEnhanced{
		{
			ProductID: "product-1",
			StoreName: "测试商品",
			Visit:     12,
			User:      8,
			Cart:      3,
			Orders:    2,
			Pay:       1,
			Price:     99.5,
			Profit:    0.32,
			Collect:   4,
			Changes:   0.125,
		},
	}

	result := buildProductExport(rows)

	if result.Filename == "" {
		t.Fatal("expected export filename")
	}
	if len(result.FileKey) == 0 || len(result.Header) == 0 {
		t.Fatal("expected export headers and file keys")
	}
	if len(result.FileKey) != len(result.Header) {
		t.Fatalf("file key/header length mismatch: %d != %d", len(result.FileKey), len(result.Header))
	}
	if len(result.Export) != 1 {
		t.Fatalf("expected one export row, got %d", len(result.Export))
	}

	row := result.Export[0]
	if row["product_id"] != "product-1" {
		t.Fatalf("expected product_id to be exported, got %#v", row["product_id"])
	}
	if row["store_name"] != "测试商品" {
		t.Fatalf("expected store_name to be exported, got %#v", row["store_name"])
	}
	if row["price"] != 99.5 {
		t.Fatalf("expected price to be exported, got %#v", row["price"])
	}
}

func TestNormalizeProductRankSortMapsUserFieldToSQLAlias(t *testing.T) {
	if got := normalizeProductRankSort("user"); got != "user_count" {
		t.Fatalf("expected user sort to map to user_count, got %q", got)
	}
	if got := normalizeProductRankSort("price"); got != "price" {
		t.Fatalf("expected price sort to stay price, got %q", got)
	}
	if got := normalizeProductRankSort("price;DROP TABLE products"); got != "pay" {
		t.Fatalf("expected invalid sort to fall back to pay, got %q", got)
	}
}
