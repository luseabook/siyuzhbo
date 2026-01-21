// Package oss provides signed URL generation for OSS objects.
// Validates: Requirements 10.3
package oss

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/url"
	"time"
)

// SignedURLOptions contains options for generating signed URLs
type SignedURLOptions struct {
	Expiry          time.Duration     // URL expiry duration (default: 1 hour)
	ContentType     string            // Content-Type for the response
	ContentDisposition string         // Content-Disposition header
	ResponseHeaders map[string]string // Custom response headers
}

// DefaultSignedURLOptions returns default options for signed URL generation
var DefaultSignedURLOptions = SignedURLOptions{
	Expiry: 1 * time.Hour,
}

// SignedURLResult contains the result of signed URL generation
type SignedURLResult struct {
	URL       string    // The signed URL
	ExpiresAt time.Time // When the URL expires
	Key       string    // The object key
}

// GenerateSignedURLWithOptions generates a signed URL with custom options
// Validates: Requirements 10.3
func (c *Client) GenerateSignedURLWithOptions(key string, opts *SignedURLOptions) (*SignedURLResult, error) {
	if opts == nil {
		opts = &DefaultSignedURLOptions
	}

	expiry := opts.Expiry
	if expiry <= 0 {
		expiry = c.config.SignedURLExpiry
	}
	if expiry <= 0 {
		expiry = 1 * time.Hour
	}

	expiresAt := time.Now().Add(expiry)
	expires := expiresAt.Unix()

	// Build query parameters for response headers
	queryParams := url.Values{}
	if opts.ContentType != "" {
		queryParams.Set("response-content-type", opts.ContentType)
	}
	if opts.ContentDisposition != "" {
		queryParams.Set("response-content-disposition", opts.ContentDisposition)
	}
	for k, v := range opts.ResponseHeaders {
		queryParams.Set("response-"+k, v)
	}

	// Build string to sign
	stringToSign := c.buildStringToSign("GET", key, expires, queryParams)

	// Calculate signature
	signature := c.calculateHMACSHA1(stringToSign)

	// Build signed URL
	signedURL := c.buildSignedURL(key, expires, signature, queryParams)

	return &SignedURLResult{
		URL:       signedURL,
		ExpiresAt: expiresAt,
		Key:       key,
	}, nil
}

// GenerateDownloadURL generates a signed URL for downloading a file
func (c *Client) GenerateDownloadURL(key, filename string, expiry time.Duration) (*SignedURLResult, error) {
	opts := &SignedURLOptions{
		Expiry:             expiry,
		ContentDisposition: fmt.Sprintf("attachment; filename=\"%s\"", filename),
	}
	return c.GenerateSignedURLWithOptions(key, opts)
}

// GeneratePreviewURL generates a signed URL for previewing a file in browser
func (c *Client) GeneratePreviewURL(key, contentType string, expiry time.Duration) (*SignedURLResult, error) {
	opts := &SignedURLOptions{
		Expiry:             expiry,
		ContentType:        contentType,
		ContentDisposition: "inline",
	}
	return c.GenerateSignedURLWithOptions(key, opts)
}

// GenerateUploadURL generates a signed URL for uploading a file (PUT)
func (c *Client) GenerateUploadURL(key, contentType string, expiry time.Duration) (*SignedURLResult, error) {
	if expiry <= 0 {
		expiry = 1 * time.Hour
	}

	expiresAt := time.Now().Add(expiry)
	expires := expiresAt.Unix()

	// Build string to sign for PUT
	stringToSign := fmt.Sprintf("PUT\n\n%s\n%d\n/%s/%s",
		contentType,
		expires,
		c.config.BucketName,
		key,
	)

	// Calculate signature
	signature := c.calculateHMACSHA1(stringToSign)

	// Build signed URL
	signedURL := fmt.Sprintf("https://%s.%s/%s?OSSAccessKeyId=%s&Expires=%d&Signature=%s",
		c.config.BucketName,
		c.config.Endpoint,
		url.PathEscape(key),
		url.QueryEscape(c.config.AccessKeyID),
		expires,
		url.QueryEscape(signature),
	)

	return &SignedURLResult{
		URL:       signedURL,
		ExpiresAt: expiresAt,
		Key:       key,
	}, nil
}

// IsURLExpired checks if a signed URL has expired
func IsURLExpired(expiresAt time.Time) bool {
	return time.Now().After(expiresAt)
}

// GetRemainingValidity returns the remaining validity duration of a signed URL
func GetRemainingValidity(expiresAt time.Time) time.Duration {
	remaining := time.Until(expiresAt)
	if remaining < 0 {
		return 0
	}
	return remaining
}

// buildStringToSign builds the string to sign for URL signing
func (c *Client) buildStringToSign(method, key string, expires int64, queryParams url.Values) string {
	// Build canonical query string
	canonicalQuery := ""
	if len(queryParams) > 0 {
		canonicalQuery = "\n" + queryParams.Encode()
	}

	return fmt.Sprintf("%s\n\n\n%d\n/%s/%s%s",
		method,
		expires,
		c.config.BucketName,
		key,
		canonicalQuery,
	)
}

// calculateHMACSHA1 calculates HMAC-SHA1 signature
func (c *Client) calculateHMACSHA1(stringToSign string) string {
	h := hmac.New(sha1.New, []byte(c.config.AccessKeySecret))
	h.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// buildSignedURL builds the final signed URL
func (c *Client) buildSignedURL(key string, expires int64, signature string, queryParams url.Values) string {
	// Add required parameters
	queryParams.Set("OSSAccessKeyId", c.config.AccessKeyID)
	queryParams.Set("Expires", fmt.Sprintf("%d", expires))
	queryParams.Set("Signature", signature)

	return fmt.Sprintf("https://%s.%s/%s?%s",
		c.config.BucketName,
		c.config.Endpoint,
		url.PathEscape(key),
		queryParams.Encode(),
	)
}
