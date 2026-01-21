package oss

import (
	"strings"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 11: Signed URL Expiry**
// **Validates: Requirements 10.3**
// For any generated signed URL, the URL should be valid for the configured expiry duration and invalid after.
func TestSignedURLExpiry_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Create a test client
	config := Config{
		Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
		AccessKeyID:     "test-key-id",
		AccessKeySecret: "test-key-secret",
		BucketName:      "test-bucket",
		SignedURLExpiry: 1 * time.Hour,
	}
	client, _ := NewClient(config)

	// Generator for expiry durations (1 minute to 24 hours)
	expiryGen := gen.Int64Range(60, 86400).Map(func(seconds int64) time.Duration {
		return time.Duration(seconds) * time.Second
	})

	// Generator for object keys
	keyGen := gen.RegexMatch(`[a-z0-9]{1,10}/\d{4}/\d{2}/\d{2}/[a-z0-9]{1,20}\.(jpg|png|pdf)`)

	// Property: Signed URL expires at the correct time
	properties.Property("signed URL expires at correct time", prop.ForAll(
		func(key string, expiry time.Duration) bool {
			result, err := client.GenerateSignedURLWithOptions(key, &SignedURLOptions{Expiry: expiry})
			if err != nil {
				return false
			}

			// Check that expiry time is approximately correct (within 2 seconds)
			expectedExpiry := time.Now().Add(expiry)
			diff := result.ExpiresAt.Sub(expectedExpiry)
			if diff < 0 {
				diff = -diff
			}
			return diff < 2*time.Second
		},
		keyGen,
		expiryGen,
	))

	// Property: URL is not expired immediately after generation
	properties.Property("URL is not expired immediately", prop.ForAll(
		func(key string, expiry time.Duration) bool {
			result, err := client.GenerateSignedURLWithOptions(key, &SignedURLOptions{Expiry: expiry})
			if err != nil {
				return false
			}
			return !IsURLExpired(result.ExpiresAt)
		},
		keyGen,
		expiryGen,
	))

	// Property: Remaining validity is approximately equal to expiry
	properties.Property("remaining validity matches expiry", prop.ForAll(
		func(key string, expiry time.Duration) bool {
			result, err := client.GenerateSignedURLWithOptions(key, &SignedURLOptions{Expiry: expiry})
			if err != nil {
				return false
			}

			remaining := GetRemainingValidity(result.ExpiresAt)
			diff := remaining - expiry
			if diff < 0 {
				diff = -diff
			}
			// Allow 2 second tolerance
			return diff < 2*time.Second
		},
		keyGen,
		expiryGen,
	))

	// Property: Signed URL contains Expires parameter
	properties.Property("signed URL contains Expires parameter", prop.ForAll(
		func(key string, expiry time.Duration) bool {
			result, err := client.GenerateSignedURLWithOptions(key, &SignedURLOptions{Expiry: expiry})
			if err != nil {
				return false
			}
			return strings.Contains(result.URL, "Expires=")
		},
		keyGen,
		expiryGen,
	))

	// Property: Signed URL contains Signature parameter
	properties.Property("signed URL contains Signature parameter", prop.ForAll(
		func(key string, expiry time.Duration) bool {
			result, err := client.GenerateSignedURLWithOptions(key, &SignedURLOptions{Expiry: expiry})
			if err != nil {
				return false
			}
			return strings.Contains(result.URL, "Signature=")
		},
		keyGen,
		expiryGen,
	))

	// Property: Different expiry times produce different URLs
	properties.Property("different expiry times produce different URLs", prop.ForAll(
		func(key string) bool {
			result1, _ := client.GenerateSignedURLWithOptions(key, &SignedURLOptions{Expiry: 1 * time.Hour})
			result2, _ := client.GenerateSignedURLWithOptions(key, &SignedURLOptions{Expiry: 2 * time.Hour})
			return result1.URL != result2.URL
		},
		keyGen,
	))

	// Property: Same inputs produce same URL (deterministic)
	properties.Property("same inputs produce same URL", prop.ForAll(
		func(key string, expirySeconds int64) bool {
			expiry := time.Duration(expirySeconds) * time.Second
			// Generate two URLs at the same time
			result1, _ := client.generateSignedURLWithExpiry(key, time.Now().Add(expiry).Unix())
			result2, _ := client.generateSignedURLWithExpiry(key, time.Now().Add(expiry).Unix())
			return result1 == result2
		},
		keyGen,
		gen.Int64Range(60, 86400),
	))

	properties.TestingRun(t)
}

func TestIsURLExpired(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{
			name:      "future time is not expired",
			expiresAt: time.Now().Add(1 * time.Hour),
			want:      false,
		},
		{
			name:      "past time is expired",
			expiresAt: time.Now().Add(-1 * time.Hour),
			want:      true,
		},
		{
			name:      "just past is expired",
			expiresAt: time.Now().Add(-1 * time.Second),
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsURLExpired(tt.expiresAt); got != tt.want {
				t.Errorf("IsURLExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetRemainingValidity(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt time.Time
		wantZero  bool
	}{
		{
			name:      "future time has remaining validity",
			expiresAt: time.Now().Add(1 * time.Hour),
			wantZero:  false,
		},
		{
			name:      "past time has zero remaining validity",
			expiresAt: time.Now().Add(-1 * time.Hour),
			wantZero:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetRemainingValidity(tt.expiresAt)
			if tt.wantZero && got != 0 {
				t.Errorf("GetRemainingValidity() = %v, want 0", got)
			}
			if !tt.wantZero && got <= 0 {
				t.Errorf("GetRemainingValidity() = %v, want > 0", got)
			}
		})
	}
}

func TestGenerateDownloadURL(t *testing.T) {
	config := Config{
		Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
		AccessKeyID:     "test-key-id",
		AccessKeySecret: "test-key-secret",
		BucketName:      "test-bucket",
	}
	client, _ := NewClient(config)

	result, err := client.GenerateDownloadURL("test/file.pdf", "document.pdf", 1*time.Hour)
	if err != nil {
		t.Fatalf("GenerateDownloadURL failed: %v", err)
	}

	if !strings.Contains(result.URL, "response-content-disposition") {
		t.Error("Download URL should contain content-disposition parameter")
	}
}

func TestGeneratePreviewURL(t *testing.T) {
	config := Config{
		Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
		AccessKeyID:     "test-key-id",
		AccessKeySecret: "test-key-secret",
		BucketName:      "test-bucket",
	}
	client, _ := NewClient(config)

	result, err := client.GeneratePreviewURL("test/image.jpg", "image/jpeg", 1*time.Hour)
	if err != nil {
		t.Fatalf("GeneratePreviewURL failed: %v", err)
	}

	if !strings.Contains(result.URL, "response-content-type") {
		t.Error("Preview URL should contain content-type parameter")
	}
}

func TestGenerateUploadURL(t *testing.T) {
	config := Config{
		Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
		AccessKeyID:     "test-key-id",
		AccessKeySecret: "test-key-secret",
		BucketName:      "test-bucket",
	}
	client, _ := NewClient(config)

	result, err := client.GenerateUploadURL("test/upload.jpg", "image/jpeg", 1*time.Hour)
	if err != nil {
		t.Fatalf("GenerateUploadURL failed: %v", err)
	}

	if result.URL == "" {
		t.Error("Upload URL should not be empty")
	}
	if result.Key != "test/upload.jpg" {
		t.Errorf("Key should be 'test/upload.jpg', got: %s", result.Key)
	}
}
