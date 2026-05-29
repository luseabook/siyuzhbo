package models

import (
	"reflect"
	"testing"
)

func TestUpdateRoomRequestIncludesTypeField(t *testing.T) {
	requestType := reflect.TypeOf(UpdateRoomRequest{})

	field, ok := requestType.FieldByName("Type")
	if !ok {
		t.Fatal("UpdateRoomRequest should expose a Type field for live room edits")
	}

	if got := field.Tag.Get("json"); got != "type" {
		t.Fatalf("UpdateRoomRequest Type json tag = %q, want %q", got, "type")
	}
}

func TestLiveRoomExposesAnchorFields(t *testing.T) {
	roomType := reflect.TypeOf(LiveRoom{})

	tests := []struct {
		fieldName string
		jsonTag   string
	}{
		{fieldName: "AnchorID", jsonTag: "anchor_id,omitempty"},
		{fieldName: "AnchorName", jsonTag: "anchor_name,omitempty"},
		{fieldName: "AnchorAvatar", jsonTag: "anchor_avatar,omitempty"},
	}

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, ok := roomType.FieldByName(tt.fieldName)
			if !ok {
				t.Fatalf("LiveRoom should expose %s for mini program anchor display", tt.fieldName)
			}

			if got := field.Tag.Get("json"); got != tt.jsonTag {
				t.Fatalf("LiveRoom %s json tag = %q, want %q", tt.fieldName, got, tt.jsonTag)
			}
		})
	}
}

func TestRoomRequestsExposeAnchorID(t *testing.T) {
	tests := []struct {
		name        string
		requestType reflect.Type
	}{
		{name: "create", requestType: reflect.TypeOf(CreateRoomRequest{})},
		{name: "update", requestType: reflect.TypeOf(UpdateRoomRequest{})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			field, ok := tt.requestType.FieldByName("AnchorID")
			if !ok {
				t.Fatalf("%s room request should accept AnchorID", tt.name)
			}

			if got := field.Tag.Get("json"); got != "anchor_id" {
				t.Fatalf("%s room AnchorID json tag = %q, want %q", tt.name, got, "anchor_id")
			}
		})
	}
}
