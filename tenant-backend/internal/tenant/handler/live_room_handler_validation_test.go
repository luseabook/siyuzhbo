package handler

import "testing"

func TestValidateExternalProductURL(t *testing.T) {
	t.Run("accepts https urls", func(t *testing.T) {
		if err := validateExternalProductURL("https://example.com/product?id=1"); err != nil {
			t.Fatalf("validateExternalProductURL() returned error for valid https url: %v", err)
		}
	})

	t.Run("rejects javascript scheme", func(t *testing.T) {
		if err := validateExternalProductURL("javascript:alert(1)"); err == nil {
			t.Fatal("validateExternalProductURL() = nil, want error for javascript scheme")
		}
	})

	t.Run("rejects non https scheme", func(t *testing.T) {
		if err := validateExternalProductURL("http://example.com/product"); err == nil {
			t.Fatal("validateExternalProductURL() = nil, want error for non-https scheme")
		}
	})
}
