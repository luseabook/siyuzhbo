package oss

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 10: OSS File Path Organization**
// **Validates: Requirements 10.2**
// For any uploaded file, the storage path should follow the pattern: {tenant_id}/{date}/{filename}
func TestOSSFilePathOrganization_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for valid tenant IDs (alphanumeric, 1-32 chars)
	tenantIDGen := gen.RegexMatch(`[a-zA-Z0-9]{1,32}`)

	// Generator for valid filenames (alphanumeric with extension)
	filenameGen := gen.RegexMatch(`[a-zA-Z0-9_-]{1,50}\.(jpg|png|gif|mp4|pdf)`)

	// Property: Generated path contains tenant ID
	properties.Property("path contains tenant ID", prop.ForAll(
		func(tenantID, filename string) bool {
			key := GenerateObjectKey(tenantID, filename)
			return strings.Contains(key, tenantID)
		},
		tenantIDGen,
		filenameGen,
	))

	// Property: Generated path contains filename
	properties.Property("path contains filename", prop.ForAll(
		func(tenantID, filename string) bool {
			key := GenerateObjectKey(tenantID, filename)
			return strings.HasSuffix(key, filename)
		},
		tenantIDGen,
		filenameGen,
	))

	// Property: Generated path follows date format YYYY/MM/DD
	properties.Property("path contains valid date format", prop.ForAll(
		func(tenantID, filename string) bool {
			key := GenerateObjectKey(tenantID, filename)
			// Check for date pattern in path
			datePattern := regexp.MustCompile(`\d{4}/\d{2}/\d{2}`)
			return datePattern.MatchString(key)
		},
		tenantIDGen,
		filenameGen,
	))

	// Property: Path structure is {tenant_id}/{date}/{filename}
	properties.Property("path follows correct structure", prop.ForAll(
		func(tenantID, filename string) bool {
			key := GenerateObjectKey(tenantID, filename)
			parts := strings.Split(key, "/")
			// Should have at least 4 parts: tenant_id, year, month, day/filename
			if len(parts) < 4 {
				return false
			}
			// First part should be tenant ID
			if parts[0] != tenantID {
				return false
			}
			// Last part should be filename
			if parts[len(parts)-1] != filename {
				return false
			}
			return true
		},
		tenantIDGen,
		filenameGen,
	))

	// Property: Path with prefix follows correct structure
	properties.Property("path with prefix follows correct structure", prop.ForAll(
		func(prefix, tenantID, filename string) bool {
			key := GenerateObjectKeyWithPrefix(prefix, tenantID, filename)
			// Should start with prefix
			if !strings.HasPrefix(key, prefix) {
				return false
			}
			// Should contain tenant ID
			if !strings.Contains(key, tenantID) {
				return false
			}
			// Should end with filename
			if !strings.HasSuffix(key, filename) {
				return false
			}
			return true
		},
		gen.RegexMatch(`[a-z]{1,10}`),
		tenantIDGen,
		filenameGen,
	))

	// Property: Same inputs produce same output (deterministic)
	properties.Property("path generation is deterministic within same day", prop.ForAll(
		func(tenantID, filename string) bool {
			key1 := GenerateObjectKey(tenantID, filename)
			key2 := GenerateObjectKey(tenantID, filename)
			return key1 == key2
		},
		tenantIDGen,
		filenameGen,
	))

	properties.TestingRun(t)
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
				AccessKeyID:     "test-key-id",
				AccessKeySecret: "test-key-secret",
				BucketName:      "test-bucket",
			},
			wantErr: false,
		},
		{
			name: "missing endpoint",
			config: Config{
				AccessKeyID:     "test-key-id",
				AccessKeySecret: "test-key-secret",
				BucketName:      "test-bucket",
			},
			wantErr: true,
		},
		{
			name: "missing access key ID",
			config: Config{
				Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
				AccessKeySecret: "test-key-secret",
				BucketName:      "test-bucket",
			},
			wantErr: true,
		},
		{
			name: "missing access key secret",
			config: Config{
				Endpoint:    "oss-cn-hangzhou.aliyuncs.com",
				AccessKeyID: "test-key-id",
				BucketName:  "test-bucket",
			},
			wantErr: true,
		},
		{
			name: "missing bucket name",
			config: Config{
				Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
				AccessKeyID:     "test-key-id",
				AccessKeySecret: "test-key-secret",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewClient(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewClient() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGenerateObjectKey(t *testing.T) {
	tenantID := "tenant123"
	filename := "test.jpg"

	key := GenerateObjectKey(tenantID, filename)

	// Check tenant ID is at the beginning
	if !strings.HasPrefix(key, tenantID+"/") {
		t.Errorf("Key should start with tenant ID, got: %s", key)
	}

	// Check filename is at the end
	if !strings.HasSuffix(key, filename) {
		t.Errorf("Key should end with filename, got: %s", key)
	}

	// Check date format
	today := time.Now().Format("2006/01/02")
	if !strings.Contains(key, today) {
		t.Errorf("Key should contain today's date %s, got: %s", today, key)
	}
}

func TestGenerateObjectKeyWithPrefix(t *testing.T) {
	prefix := "images"
	tenantID := "tenant123"
	filename := "test.jpg"

	key := GenerateObjectKeyWithPrefix(prefix, tenantID, filename)

	// Check prefix is at the beginning
	if !strings.HasPrefix(key, prefix+"/") {
		t.Errorf("Key should start with prefix, got: %s", key)
	}

	// Check tenant ID is present
	if !strings.Contains(key, tenantID) {
		t.Errorf("Key should contain tenant ID, got: %s", key)
	}

	// Check filename is at the end
	if !strings.HasSuffix(key, filename) {
		t.Errorf("Key should end with filename, got: %s", key)
	}
}

func TestSignedURLGeneration(t *testing.T) {
	config := Config{
		Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
		AccessKeyID:     "test-key-id",
		AccessKeySecret: "test-key-secret",
		BucketName:      "test-bucket",
		SignedURLExpiry: 1 * time.Hour,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	key := "tenant123/2024/01/01/test.jpg"
	signedURL, err := client.GenerateSignedURL(key, 1*time.Hour)
	if err != nil {
		t.Fatalf("Failed to generate signed URL: %v", err)
	}

	// Check URL contains required parameters
	if !strings.Contains(signedURL, "OSSAccessKeyId=") {
		t.Error("Signed URL should contain OSSAccessKeyId")
	}
	if !strings.Contains(signedURL, "Expires=") {
		t.Error("Signed URL should contain Expires")
	}
	if !strings.Contains(signedURL, "Signature=") {
		t.Error("Signed URL should contain Signature")
	}
	if !strings.Contains(signedURL, config.BucketName) {
		t.Error("Signed URL should contain bucket name")
	}
}
