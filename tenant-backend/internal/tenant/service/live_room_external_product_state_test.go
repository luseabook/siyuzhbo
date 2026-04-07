package service

import (
	"context"
	"testing"

	"live-commerce-tenant/api/models"
)

func TestLiveRoomExternalProductStateService_InMemoryLifecycle(t *testing.T) {
	ctx := context.Background()
	service := NewLiveRoomExternalProductStateService(nil)

	got, err := service.Get(ctx, "tenant-a", "room-a")
	if err != nil {
		t.Fatalf("Get() returned error for empty state: %v", err)
	}
	if got != nil {
		t.Fatalf("Get() = %#v, want nil for empty state", got)
	}

	expected := &models.LiveRoomExternalProduct{
		URL:   "https://example.com/product",
		Title: "外链商品",
		Image: "https://example.com/product.png",
		Price: "99.00",
	}

	if err := service.Set(ctx, "tenant-a", "room-a", expected); err != nil {
		t.Fatalf("Set() returned error: %v", err)
	}

	got, err = service.Get(ctx, "tenant-a", "room-a")
	if err != nil {
		t.Fatalf("Get() returned error after Set(): %v", err)
	}
	if got == nil {
		t.Fatal("Get() = nil, want stored external product")
	}
	if *got != *expected {
		t.Fatalf("Get() = %#v, want %#v", got, expected)
	}

	if err := service.Clear(ctx, "tenant-a", "room-a"); err != nil {
		t.Fatalf("Clear() returned error: %v", err)
	}

	got, err = service.Get(ctx, "tenant-a", "room-a")
	if err != nil {
		t.Fatalf("Get() returned error after Clear(): %v", err)
	}
	if got != nil {
		t.Fatalf("Get() = %#v after Clear(), want nil", got)
	}
}

func TestLiveRoomExternalProductStateService_TenantIsolation(t *testing.T) {
	ctx := context.Background()
	service := NewLiveRoomExternalProductStateService(nil)

	if err := service.Set(ctx, "tenant-a", "room-a", &models.LiveRoomExternalProduct{
		URL:   "https://example.com/a",
		Title: "A",
	}); err != nil {
		t.Fatalf("Set() tenant-a returned error: %v", err)
	}

	if err := service.Set(ctx, "tenant-b", "room-a", &models.LiveRoomExternalProduct{
		URL:   "https://example.com/b",
		Title: "B",
	}); err != nil {
		t.Fatalf("Set() tenant-b returned error: %v", err)
	}

	gotA, err := service.Get(ctx, "tenant-a", "room-a")
	if err != nil {
		t.Fatalf("Get() tenant-a returned error: %v", err)
	}
	gotB, err := service.Get(ctx, "tenant-b", "room-a")
	if err != nil {
		t.Fatalf("Get() tenant-b returned error: %v", err)
	}

	if gotA == nil || gotA.Title != "A" {
		t.Fatalf("tenant-a Get() = %#v, want title A", gotA)
	}
	if gotB == nil || gotB.Title != "B" {
		t.Fatalf("tenant-b Get() = %#v, want title B", gotB)
	}
}
