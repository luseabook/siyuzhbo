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
