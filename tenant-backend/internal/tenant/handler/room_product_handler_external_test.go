package handler

import (
	"testing"

	"live-commerce-tenant/api/models"
)

func TestValidateAddRoomProductRequest(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		req     models.AddRoomProductRequest
		wantErr bool
	}{
		{
			name: "internal product requires product id",
			req: models.AddRoomProductRequest{
				ProductType: models.RoomProductTypeInternal,
			},
			wantErr: true,
		},
		{
			name: "external product requires title and url",
			req: models.AddRoomProductRequest{
				ProductType: models.RoomProductTypeExternal,
			},
			wantErr: true,
		},
		{
			name: "external product requires https url",
			req: models.AddRoomProductRequest{
				ProductType:    models.RoomProductTypeExternal,
				ExternalTitle:  "外链商品",
				ExternalURL:    "http://example.com/product",
				ExternalPrice:  "99.00",
				ExternalImage:  "https://example.com/p.png",
			},
			wantErr: true,
		},
		{
			name: "valid internal product passes",
			req: models.AddRoomProductRequest{
				ProductType: models.RoomProductTypeInternal,
				ProductID:   "product-1",
			},
			wantErr: false,
		},
		{
			name: "valid external product passes",
			req: models.AddRoomProductRequest{
				ProductType:   models.RoomProductTypeExternal,
				ExternalTitle: "外链商品",
				ExternalURL:   "https://example.com/product?id=1",
			},
			wantErr: false,
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := validateAddRoomProductRequest(&tc.req)
			if tc.wantErr && err == nil {
				t.Fatal("validateAddRoomProductRequest() = nil, want error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("validateAddRoomProductRequest() returned error: %v", err)
			}
		})
	}
}
