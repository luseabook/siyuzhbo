package service

import (
	"errors"
	"testing"

	"live-commerce-tenant/api/models"
)

func TestEnsureRoomProductCartSupportedRejectsExternalProducts(t *testing.T) {
	err := ensureRoomProductCartSupported(&models.RoomProduct{
		ProductType: models.RoomProductTypeExternal,
	})

	if !errors.Is(err, ErrRoomProductCartUnsupported) {
		t.Fatalf("ensureRoomProductCartSupported() = %v, want ErrRoomProductCartUnsupported", err)
	}
}

func TestEnsureRoomProductCartSupportedAllowsInternalProducts(t *testing.T) {
	err := ensureRoomProductCartSupported(&models.RoomProduct{
		ProductType: models.RoomProductTypeInternal,
	})

	if err != nil {
		t.Fatalf("ensureRoomProductCartSupported() returned error: %v", err)
	}
}
