package aliyun

import (
	"strings"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 17: Push URL Signing Correctness**
// **Validates: Requirements 16.1, 16.2**
// For any push URL generation request, the URL should contain valid MD5 signature with correct parameters.
func TestPushURLSigningCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	config := LiveConfig{
		PushDomain: "push.example.com",
		PlayDomain: "play.example.com",
		AppName:    "live",
		AuthKey:    "test-auth-key-12345",
		AuthExpiry: 24 * time.Hour,
	}
	service, _ := NewLiveService(config)

	// Generator for stream names
	streamNameGen := gen.RegexMatch(`[a-z0-9_]{1,20}`)

	// Generator for expiry durations (1 hour to 24 hours)
	expiryGen := gen.Int64Range(3600, 86400).Map(func(seconds int64) time.Duration {
		return time.Duration(seconds) * time.Second
	})

	// Property: Push URL contains auth_key parameter
	properties.Property("push URL contains auth_key parameter", prop.ForAll(
		func(streamName string, expiry time.Duration) bool {
			result, err := service.GeneratePushURL(streamName, expiry)
			if err != nil {
				return false
			}
			return strings.Contains(result.URL, "auth_key=")
		},
		streamNameGen,
		expiryGen,
	))

	// Property: Push URL contains correct domain
	properties.Property("push URL contains correct domain", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePushURL(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return strings.Contains(result.URL, config.PushDomain)
		},
		streamNameGen,
	))

	// Property: Push URL contains correct app name
	properties.Property("push URL contains correct app name", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePushURL(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return strings.Contains(result.URL, "/"+config.AppName+"/")
		},
		streamNameGen,
	))

	// Property: Push URL contains stream name
	properties.Property("push URL contains stream name", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePushURL(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return strings.Contains(result.URL, streamName)
		},
		streamNameGen,
	))

	// Property: Push URL starts with rtmp://
	properties.Property("push URL starts with rtmp://", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePushURL(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return strings.HasPrefix(result.URL, "rtmp://")
		},
		streamNameGen,
	))

	// Property: Auth key contains MD5 hash (32 hex characters)
	properties.Property("auth key contains MD5 hash", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePushURL(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			// Extract auth_key value
			parts := strings.Split(result.URL, "auth_key=")
			if len(parts) != 2 {
				return false
			}
			authKey := parts[1]
			// Auth key format: {timestamp}-0-0-{md5hash}
			keyParts := strings.Split(authKey, "-")
			if len(keyParts) != 4 {
				return false
			}
			// MD5 hash should be 32 hex characters
			return len(keyParts[3]) == 32
		},
		streamNameGen,
	))

	// Property: Expiry time is correctly set
	properties.Property("expiry time is correctly set", prop.ForAll(
		func(streamName string, expiry time.Duration) bool {
			result, err := service.GeneratePushURL(streamName, expiry)
			if err != nil {
				return false
			}
			expectedExpiry := time.Now().Add(expiry)
			diff := result.ExpiresAt.Sub(expectedExpiry)
			if diff < 0 {
				diff = -diff
			}
			return diff < 2*time.Second
		},
		streamNameGen,
		expiryGen,
	))

	// Property: Same inputs produce same URL (deterministic within same second)
	properties.Property("same inputs produce consistent URLs", prop.ForAll(
		func(streamName string) bool {
			result1, _ := service.GeneratePushURL(streamName, 1*time.Hour)
			result2, _ := service.GeneratePushURL(streamName, 1*time.Hour)
			// URLs should be the same if generated in the same second
			return result1.URL == result2.URL || result1.ExpiresAt.Unix() != result2.ExpiresAt.Unix()
		},
		streamNameGen,
	))

	properties.TestingRun(t)
}

// **Feature: production-deployment, Property 18: Play URL Format Support**
// **Validates: Requirements 16.5**
// For any play URL request, the system should generate URLs for all supported formats (RTMP, FLV, HLS).
func TestPlayURLFormatSupport_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	config := LiveConfig{
		PushDomain: "push.example.com",
		PlayDomain: "play.example.com",
		AppName:    "live",
		AuthKey:    "test-auth-key-12345",
		AuthExpiry: 24 * time.Hour,
	}
	service, _ := NewLiveService(config)

	streamNameGen := gen.RegexMatch(`[a-z0-9_]{1,20}`)

	// Property: Play URLs contain all formats
	properties.Property("play URLs contain all formats", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePlayURLs(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return result.URLs.RTMP != "" && result.URLs.FLV != "" && result.URLs.HLS != ""
		},
		streamNameGen,
	))

	// Property: RTMP URL starts with rtmp://
	properties.Property("RTMP URL starts with rtmp://", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePlayURLs(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return strings.HasPrefix(result.URLs.RTMP, "rtmp://")
		},
		streamNameGen,
	))

	// Property: FLV URL starts with http:// or https:// and contains .flv
	// Note: Implementation uses HTTP as Aliyun play domain may not have HTTPS configured
	properties.Property("FLV URL has correct format", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePlayURLs(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return (strings.HasPrefix(result.URLs.FLV, "http://") || strings.HasPrefix(result.URLs.FLV, "https://")) &&
				strings.Contains(result.URLs.FLV, ".flv")
		},
		streamNameGen,
	))

	// Property: HLS URL starts with http:// or https:// and contains .m3u8
	// Note: Implementation uses HTTP as Aliyun play domain may not have HTTPS configured
	properties.Property("HLS URL has correct format", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePlayURLs(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return (strings.HasPrefix(result.URLs.HLS, "http://") || strings.HasPrefix(result.URLs.HLS, "https://")) &&
				strings.Contains(result.URLs.HLS, ".m3u8")
		},
		streamNameGen,
	))

	// Property: All play URLs contain auth_key
	properties.Property("all play URLs contain auth_key", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePlayURLs(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return strings.Contains(result.URLs.RTMP, "auth_key=") &&
				strings.Contains(result.URLs.FLV, "auth_key=") &&
				strings.Contains(result.URLs.HLS, "auth_key=")
		},
		streamNameGen,
	))

	// Property: All play URLs contain correct domain
	properties.Property("all play URLs contain correct domain", prop.ForAll(
		func(streamName string) bool {
			result, err := service.GeneratePlayURLs(streamName, 1*time.Hour)
			if err != nil {
				return false
			}
			return strings.Contains(result.URLs.RTMP, config.PlayDomain) &&
				strings.Contains(result.URLs.FLV, config.PlayDomain) &&
				strings.Contains(result.URLs.HLS, config.PlayDomain)
		},
		streamNameGen,
	))

	properties.TestingRun(t)
}

func TestNewLiveService(t *testing.T) {
	tests := []struct {
		name    string
		config  LiveConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: LiveConfig{
				PushDomain: "push.example.com",
				PlayDomain: "play.example.com",
				AuthKey:    "test-key",
			},
			wantErr: false,
		},
		{
			name: "missing push domain",
			config: LiveConfig{
				PlayDomain: "play.example.com",
				AuthKey:    "test-key",
			},
			wantErr: true,
		},
		{
			name: "missing play domain",
			config: LiveConfig{
				PushDomain: "push.example.com",
				AuthKey:    "test-key",
			},
			wantErr: true,
		},
		{
			name: "missing auth key",
			config: LiveConfig{
				PushDomain: "push.example.com",
				PlayDomain: "play.example.com",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewLiveService(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewLiveService() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGeneratePushURL(t *testing.T) {
	config := LiveConfig{
		PushDomain: "push.example.com",
		PlayDomain: "play.example.com",
		AppName:    "live",
		AuthKey:    "test-auth-key",
		AuthExpiry: 24 * time.Hour,
	}
	service, _ := NewLiveService(config)

	result, err := service.GeneratePushURL("test_stream", 1*time.Hour)
	if err != nil {
		t.Fatalf("GeneratePushURL failed: %v", err)
	}

	if !strings.HasPrefix(result.URL, "rtmp://push.example.com/live/test_stream") {
		t.Errorf("URL format incorrect: %s", result.URL)
	}

	if result.StreamKey == "" {
		t.Error("StreamKey should not be empty")
	}

	if result.ExpiresAt.Before(time.Now()) {
		t.Error("ExpiresAt should be in the future")
	}
}

func TestGeneratePlayURLs(t *testing.T) {
	config := LiveConfig{
		PushDomain: "push.example.com",
		PlayDomain: "play.example.com",
		AppName:    "live",
		AuthKey:    "test-auth-key",
	}
	service, _ := NewLiveService(config)

	result, err := service.GeneratePlayURLs("test_stream", 1*time.Hour)
	if err != nil {
		t.Fatalf("GeneratePlayURLs failed: %v", err)
	}

	if !strings.HasPrefix(result.URLs.RTMP, "rtmp://") {
		t.Errorf("RTMP URL should start with rtmp://, got: %s", result.URLs.RTMP)
	}

	if !strings.HasPrefix(result.URLs.FLV, "http://") && !strings.HasPrefix(result.URLs.FLV, "https://") || !strings.Contains(result.URLs.FLV, ".flv") {
		t.Errorf("FLV URL format incorrect: %s", result.URLs.FLV)
	}

	if !strings.HasPrefix(result.URLs.HLS, "http://") && !strings.HasPrefix(result.URLs.HLS, "https://") || !strings.Contains(result.URLs.HLS, ".m3u8") {
		t.Errorf("HLS URL format incorrect: %s", result.URLs.HLS)
	}
}

func TestGeneratePlayURL(t *testing.T) {
	config := LiveConfig{
		PushDomain: "push.example.com",
		PlayDomain: "play.example.com",
		AppName:    "live",
		AuthKey:    "test-auth-key",
	}
	service, _ := NewLiveService(config)

	tests := []struct {
		format   PlayFormat
		prefix   string
		contains string
	}{
		{PlayFormatRTMP, "rtmp://", ""},
		{PlayFormatFLV, "http://", ".flv"},  // Note: Implementation uses HTTP
		{PlayFormatHLS, "http://", ".m3u8"}, // Note: Implementation uses HTTP
	}

	for _, tt := range tests {
		t.Run(string(tt.format), func(t *testing.T) {
			url, err := service.GeneratePlayURL("test_stream", tt.format, 1*time.Hour)
			if err != nil {
				t.Fatalf("GeneratePlayURL failed: %v", err)
			}

			if !strings.HasPrefix(url, tt.prefix) {
				t.Errorf("URL should start with %s, got: %s", tt.prefix, url)
			}

			if tt.contains != "" && !strings.Contains(url, tt.contains) {
				t.Errorf("URL should contain %s, got: %s", tt.contains, url)
			}
		})
	}
}

func TestGetStreamName(t *testing.T) {
	streamName := GetStreamName("tenant123", "room456")
	expected := "tenant123_room456"
	if streamName != expected {
		t.Errorf("GetStreamName() = %v, want %v", streamName, expected)
	}
}

func TestValidateAuthKey(t *testing.T) {
	config := LiveConfig{
		PushDomain: "push.example.com",
		PlayDomain: "play.example.com",
		AppName:    "live",
		AuthKey:    "test-auth-key",
	}
	service, _ := NewLiveService(config)

	// Generate a valid auth key
	result, _ := service.GeneratePushURL("test_stream", 1*time.Hour)
	parts := strings.Split(result.URL, "auth_key=")
	authKey := parts[1]

	// Validate the auth key
	path := "/live/test_stream"
	if !service.ValidateAuthKey(path, authKey) {
		t.Error("ValidateAuthKey should return true for valid auth key")
	}

	// Test with invalid auth key
	if service.ValidateAuthKey(path, "invalid-auth-key") {
		t.Error("ValidateAuthKey should return false for invalid auth key")
	}
}
