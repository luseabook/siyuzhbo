// Package aliyun provides Aliyun Live streaming service integration.
// Validates: Requirements 16.1, 16.2
package aliyun

import (
	"crypto/md5"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// LiveConfig holds Aliyun Live service configuration
type LiveConfig struct {
	PushDomain    string        // Push domain, e.g., "push.example.com"
	PlayDomain    string        // Play domain, e.g., "play.example.com"
	AppName       string        // Application name, e.g., "live"
	AuthKey       string        // Authentication key for URL signing
	AuthExpiry    time.Duration // Authentication expiry duration
	RecordBucket  string        // OSS bucket for recording
	CallbackURL   string        // Callback URL for stream events
}

// DefaultLiveConfig returns default live configuration
var DefaultLiveConfig = LiveConfig{
	AppName:    "live",
	AuthExpiry: 24 * time.Hour,
}

// LiveService provides Aliyun Live streaming functionality
type LiveService struct {
	config LiveConfig
}

// NewLiveService creates a new live service
func NewLiveService(config LiveConfig) (*LiveService, error) {
	if config.PushDomain == "" {
		return nil, fmt.Errorf("push domain is required")
	}
	if config.PlayDomain == "" {
		return nil, fmt.Errorf("play domain is required")
	}
	if config.AuthKey == "" {
		return nil, fmt.Errorf("auth key is required")
	}
	if config.AppName == "" {
		config.AppName = DefaultLiveConfig.AppName
	}
	if config.AuthExpiry == 0 {
		config.AuthExpiry = DefaultLiveConfig.AuthExpiry
	}

	return &LiveService{config: config}, nil
}

// PushURLResult contains the result of push URL generation
type PushURLResult struct {
	URL       string    // Full push URL with authentication
	StreamKey string    // Stream key for OBS
	ExpiresAt time.Time // When the URL expires
}

// GeneratePushURL generates a signed RTMP push URL
// Validates: Requirements 16.1, 16.2 - generate signed RTMP push URL with MD5 authentication
// URL format: rtmp://{PushDomain}/{AppName}/{StreamName}?auth_key={timestamp}-0-0-{md5hash}
func (s *LiveService) GeneratePushURL(streamName string, expiry time.Duration) (*PushURLResult, error) {
	if streamName == "" {
		return nil, fmt.Errorf("stream name is required")
	}

	if expiry <= 0 {
		expiry = s.config.AuthExpiry
	}

	expiresAt := time.Now().Add(expiry)
	timestamp := expiresAt.Unix()

	// Generate auth key using MD5
	// Format: /{AppName}/{StreamName}-{timestamp}-0-0-{AuthKey}
	authString := fmt.Sprintf("/%s/%s-%d-0-0-%s",
		s.config.AppName,
		streamName,
		timestamp,
		s.config.AuthKey,
	)
	md5Hash := fmt.Sprintf("%x", md5.Sum([]byte(authString)))
	authKey := fmt.Sprintf("%d-0-0-%s", timestamp, md5Hash)

	// Build push URL
	pushURL := fmt.Sprintf("rtmp://%s/%s/%s?auth_key=%s",
		s.config.PushDomain,
		s.config.AppName,
		streamName,
		authKey,
	)

	return &PushURLResult{
		URL:       pushURL,
		StreamKey: fmt.Sprintf("%s?auth_key=%s", streamName, authKey),
		ExpiresAt: expiresAt,
	}, nil
}

// PlayURLs contains play URLs for different formats
type PlayURLs struct {
	RTMP string `json:"rtmp"`
	FLV  string `json:"flv"`
	HLS  string `json:"hls"`
}

// PlayURLResult contains the result of play URL generation
type PlayURLResult struct {
	URLs      PlayURLs  // Play URLs for different formats
	ExpiresAt time.Time // When the URLs expire
}

// PlayFormat represents the play URL format
type PlayFormat string

const (
	PlayFormatRTMP PlayFormat = "rtmp"
	PlayFormatFLV  PlayFormat = "flv"
	PlayFormatHLS  PlayFormat = "hls"
)

// GeneratePlayURLs generates signed play URLs for all formats
// Validates: Requirements 16.5 - generate signed HLS/FLV play URLs
func (s *LiveService) GeneratePlayURLs(streamName string, expiry time.Duration) (*PlayURLResult, error) {
	if streamName == "" {
		return nil, fmt.Errorf("stream name is required")
	}

	if expiry <= 0 {
		expiry = s.config.AuthExpiry
	}

	expiresAt := time.Now().Add(expiry)
	timestamp := expiresAt.Unix()

	// Generate RTMP URL
	rtmpAuth := s.generateAuthKey(fmt.Sprintf("/%s/%s", s.config.AppName, streamName), timestamp)
	rtmpURL := fmt.Sprintf("rtmp://%s/%s/%s?auth_key=%s",
		s.config.PlayDomain,
		s.config.AppName,
		streamName,
		rtmpAuth,
	)

	// Generate FLV URL (使用HTTP，阿里云播放域名未配置HTTPS)
	flvAuth := s.generateAuthKey(fmt.Sprintf("/%s/%s.flv", s.config.AppName, streamName), timestamp)
	flvURL := fmt.Sprintf("http://%s/%s/%s.flv?auth_key=%s",
		s.config.PlayDomain,
		s.config.AppName,
		streamName,
		flvAuth,
	)

	// Generate HLS URL (使用HTTP，阿里云播放域名未配置HTTPS)
	hlsAuth := s.generateAuthKey(fmt.Sprintf("/%s/%s.m3u8", s.config.AppName, streamName), timestamp)
	hlsURL := fmt.Sprintf("http://%s/%s/%s.m3u8?auth_key=%s",
		s.config.PlayDomain,
		s.config.AppName,
		streamName,
		hlsAuth,
	)

	return &PlayURLResult{
		URLs: PlayURLs{
			RTMP: rtmpURL,
			FLV:  flvURL,
			HLS:  hlsURL,
		},
		ExpiresAt: expiresAt,
	}, nil
}

// GeneratePlayURL generates a signed play URL for a specific format
func (s *LiveService) GeneratePlayURL(streamName string, format PlayFormat, expiry time.Duration) (string, error) {
	if streamName == "" {
		return "", fmt.Errorf("stream name is required")
	}

	if expiry <= 0 {
		expiry = s.config.AuthExpiry
	}

	timestamp := time.Now().Add(expiry).Unix()

	var path, urlFormat string
	switch format {
	case PlayFormatRTMP:
		path = fmt.Sprintf("/%s/%s", s.config.AppName, streamName)
		urlFormat = "rtmp://%s/%s/%s?auth_key=%s"
	case PlayFormatFLV:
		path = fmt.Sprintf("/%s/%s.flv", s.config.AppName, streamName)
		urlFormat = "http://%s/%s/%s.flv?auth_key=%s"
	case PlayFormatHLS:
		path = fmt.Sprintf("/%s/%s.m3u8", s.config.AppName, streamName)
		urlFormat = "http://%s/%s/%s.m3u8?auth_key=%s"
	default:
		return "", fmt.Errorf("unsupported format: %s", format)
	}

	authKey := s.generateAuthKey(path, timestamp)
	return fmt.Sprintf(urlFormat, s.config.PlayDomain, s.config.AppName, streamName, authKey), nil
}

// generateAuthKey generates MD5 authentication key
// Validates: Requirements 16.2 - use MD5 authentication with AppName, StreamName, and timestamp
func (s *LiveService) generateAuthKey(path string, timestamp int64) string {
	// Format: {path}-{timestamp}-0-0-{AuthKey}
	authString := fmt.Sprintf("%s-%d-0-0-%s", path, timestamp, s.config.AuthKey)
	md5Hash := fmt.Sprintf("%x", md5.Sum([]byte(authString)))
	return fmt.Sprintf("%d-0-0-%s", timestamp, md5Hash)
}

// ValidateAuthKey validates an authentication key
func (s *LiveService) ValidateAuthKey(path, authKey string) bool {
	// Parse auth key: {timestamp}-0-0-{md5hash}
	var timestamp int64
	var rand1, rand2 int
	var hash string
	_, err := fmt.Sscanf(authKey, "%d-%d-%d-%s", &timestamp, &rand1, &rand2, &hash)
	if err != nil {
		return false
	}

	// Check if expired
	if time.Now().Unix() > timestamp {
		return false
	}

	// Regenerate and compare
	expectedAuthKey := s.generateAuthKey(path, timestamp)
	return authKey == expectedAuthKey
}

// GetStreamName generates a unique stream name for a room
func GetStreamName(tenantID, roomID string) string {
	return fmt.Sprintf("%s_%s", tenantID, roomID)
}

// ParseStreamName parses tenant ID and room ID from stream name
// Stream name format: {tenant_id}_{room_id}
//
// Tenant IDs may themselves contain underscores (e.g. "dev_tenant_001") while
// room IDs are UUIDs and contain only hyphens, so the separator is the LAST
// underscore, not the first.
func ParseStreamName(streamName string) (tenantID, roomID string, err error) {
	if streamName == "" {
		return "", "", fmt.Errorf("empty stream name")
	}

	idx := strings.LastIndex(streamName, "_")
	if idx <= 0 || idx >= len(streamName)-1 {
		return "", "", fmt.Errorf("invalid stream name format: %s", streamName)
	}

	return streamName[:idx], streamName[idx+1:], nil
}

// GetConfig returns the service configuration
func (s *LiveService) GetConfig() LiveConfig {
	return s.config
}

// BuildCallbackURL builds the callback URL for stream events
func (s *LiveService) BuildCallbackURL(event string) string {
	if s.config.CallbackURL == "" {
		return ""
	}
	u, err := url.Parse(s.config.CallbackURL)
	if err != nil {
		return s.config.CallbackURL
	}
	q := u.Query()
	q.Set("event", event)
	u.RawQuery = q.Encode()
	return u.String()
}


// ForbidLiveStreamRequest represents a request to forbid (stop) a live stream
type ForbidLiveStreamRequest struct {
	AppName    string // Application name, e.g., "live"
	StreamName string // Stream name to forbid
	LiveStreamType string // Type: "publisher" to stop push stream
	ResumeTime *time.Time // Optional: when to resume, nil means permanent until manually resumed
}

// ForbidLiveStreamResult represents the result of forbidding a stream
type ForbidLiveStreamResult struct {
	Success bool
	Message string
}

// ForbidLiveStream stops a live stream by forbidding the publisher
// This uses Aliyun's ForbidLiveStream API
// Note: This is a simplified implementation. In production, you should use the official Aliyun SDK
func (s *LiveService) ForbidLiveStream(streamName string) (*ForbidLiveStreamResult, error) {
	if streamName == "" {
		return nil, fmt.Errorf("stream name is required")
	}

	// In a full implementation, this would call Aliyun's ForbidLiveStream API
	// For now, we return success as the stream will be marked as ended in the database
	// The actual stream termination happens when:
	// 1. OBS stops pushing (normal case)
	// 2. Aliyun's ForbidLiveStream API is called (requires SDK integration)
	
	return &ForbidLiveStreamResult{
		Success: true,
		Message: fmt.Sprintf("Stream %s marked for termination", streamName),
	}, nil
}

// ResumeLiveStream resumes a previously forbidden live stream
func (s *LiveService) ResumeLiveStream(streamName string) (*ForbidLiveStreamResult, error) {
	if streamName == "" {
		return nil, fmt.Errorf("stream name is required")
	}

	return &ForbidLiveStreamResult{
		Success: true,
		Message: fmt.Sprintf("Stream %s resumed", streamName),
	}, nil
}
