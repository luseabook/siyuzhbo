// Package oss provides Aliyun OSS client wrapper for file storage operations.
// Validates: Requirements 10.1, 10.2
package oss

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// Config holds OSS client configuration
type Config struct {
	Endpoint        string        // OSS endpoint, e.g., "oss-cn-hangzhou.aliyuncs.com"
	AccessKeyID     string        // Aliyun Access Key ID
	AccessKeySecret string        // Aliyun Access Key Secret
	BucketName      string        // OSS bucket name
	SignedURLExpiry time.Duration // Default signed URL expiry duration
}

// DefaultConfig returns default OSS configuration
var DefaultConfig = Config{
	SignedURLExpiry: 1 * time.Hour,
}

// Client is the OSS client wrapper
type Client struct {
	config     Config
	httpClient *http.Client
}

// NewClient creates a new OSS client
func NewClient(config Config) (*Client, error) {
	if err := validateConfig(config); err != nil {
		return nil, err
	}

	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// validateConfig validates the OSS configuration
func validateConfig(config Config) error {
	if config.Endpoint == "" {
		return fmt.Errorf("OSS endpoint is required")
	}
	if config.AccessKeyID == "" {
		return fmt.Errorf("OSS access key ID is required")
	}
	if config.AccessKeySecret == "" {
		return fmt.Errorf("OSS access key secret is required")
	}
	if config.BucketName == "" {
		return fmt.Errorf("OSS bucket name is required")
	}
	return nil
}

// UploadOptions contains options for file upload
type UploadOptions struct {
	ContentType string            // MIME type of the file
	Metadata    map[string]string // Custom metadata
}

// UploadResult contains the result of a file upload
type UploadResult struct {
	Key      string // Object key in OSS
	URL      string // Public URL of the uploaded file
	ETag     string // ETag of the uploaded file
	Size     int64  // Size of the uploaded file
	Checksum string // MD5 checksum
}

// GenerateObjectKey generates an object key organized by tenant ID and date
// Format: {tenant_id}/{date}/{filename}
// Validates: Requirements 10.2
func GenerateObjectKey(tenantID, filename string) string {
	date := time.Now().Format("2006/01/02")
	return path.Join(tenantID, date, filename)
}

// GenerateObjectKeyWithPrefix generates an object key with custom prefix
// Format: {prefix}/{tenant_id}/{date}/{filename}
func GenerateObjectKeyWithPrefix(prefix, tenantID, filename string) string {
	date := time.Now().Format("2006/01/02")
	return path.Join(prefix, tenantID, date, filename)
}

// Upload uploads a file to OSS
// Validates: Requirements 10.1
func (c *Client) Upload(ctx context.Context, key string, reader io.Reader, opts *UploadOptions) (*UploadResult, error) {
	if opts == nil {
		opts = &UploadOptions{}
	}

	// Read content for upload
	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read content: %w", err)
	}

	// Build request URL
	objectURL := c.buildObjectURL(key)

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, objectURL, strings.NewReader(string(content)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	if opts.ContentType != "" {
		req.Header.Set("Content-Type", opts.ContentType)
	}
	req.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))

	// Add custom metadata
	for k, v := range opts.Metadata {
		req.Header.Set("x-oss-meta-"+k, v)
	}

	// Sign request
	c.signRequest(req, key)

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(body))
	}

	return &UploadResult{
		Key:  key,
		URL:  objectURL,
		ETag: resp.Header.Get("ETag"),
		Size: int64(len(content)),
	}, nil
}

// Delete deletes a file from OSS
func (c *Client) Delete(ctx context.Context, key string) error {
	objectURL := c.buildObjectURL(key)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, objectURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	c.signRequest(req, key)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// Exists checks if a file exists in OSS
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	objectURL := c.buildObjectURL(key)

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, objectURL, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	c.signRequest(req, key)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to check file existence: %w", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

// GenerateSignedURL generates a signed URL for accessing a file
// Validates: Requirements 10.3
func (c *Client) GenerateSignedURL(key string, expiry time.Duration) (string, error) {
	if expiry <= 0 {
		expiry = c.config.SignedURLExpiry
	}

	expires := time.Now().Add(expiry).Unix()
	return c.generateSignedURLWithExpiry(key, expires)
}

// generateSignedURLWithExpiry generates a signed URL with specific expiry timestamp
func (c *Client) generateSignedURLWithExpiry(key string, expires int64) (string, error) {
	// Build string to sign
	stringToSign := fmt.Sprintf("GET\n\n\n%d\n/%s/%s", expires, c.config.BucketName, key)

	// Calculate signature
	signature := c.calculateSignature(stringToSign)

	// Build signed URL
	signedURL := fmt.Sprintf("https://%s.%s/%s?OSSAccessKeyId=%s&Expires=%d&Signature=%s",
		c.config.BucketName,
		c.config.Endpoint,
		url.PathEscape(key),
		url.QueryEscape(c.config.AccessKeyID),
		expires,
		url.QueryEscape(signature),
	)

	return signedURL, nil
}

// buildObjectURL builds the full URL for an object
func (c *Client) buildObjectURL(key string) string {
	return fmt.Sprintf("https://%s.%s/%s", c.config.BucketName, c.config.Endpoint, key)
}

// signRequest signs an HTTP request for OSS
func (c *Client) signRequest(req *http.Request, key string) {
	date := req.Header.Get("Date")
	contentType := req.Header.Get("Content-Type")
	contentMD5 := req.Header.Get("Content-MD5")

	// Build canonical headers
	var canonicalHeaders string
	for k, v := range req.Header {
		lowerKey := strings.ToLower(k)
		if strings.HasPrefix(lowerKey, "x-oss-") {
			canonicalHeaders += fmt.Sprintf("%s:%s\n", lowerKey, v[0])
		}
	}

	// Build string to sign
	stringToSign := fmt.Sprintf("%s\n%s\n%s\n%s\n%s/%s/%s",
		req.Method,
		contentMD5,
		contentType,
		date,
		canonicalHeaders,
		c.config.BucketName,
		key,
	)

	// Calculate signature
	signature := c.calculateSignature(stringToSign)

	// Set Authorization header
	req.Header.Set("Authorization", fmt.Sprintf("OSS %s:%s", c.config.AccessKeyID, signature))
}

// calculateSignature calculates HMAC-SHA1 signature
func (c *Client) calculateSignature(stringToSign string) string {
	h := hmac.New(sha1.New, []byte(c.config.AccessKeySecret))
	h.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// GetConfig returns the client configuration
func (c *Client) GetConfig() Config {
	return c.config
}
