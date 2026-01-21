package oss

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/google/uuid"
)

// Config represents OSS configuration
type Config struct {
	Endpoint        string `json:"endpoint" yaml:"endpoint"`
	AccessKeyID     string `json:"access_key_id" yaml:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret" yaml:"access_key_secret"`
	BucketName      string `json:"bucket_name" yaml:"bucket_name"`
	Domain          string `json:"domain" yaml:"domain"` // CDN domain or bucket domain
}

// Client represents an OSS client
type Client struct {
	client *oss.Client
	bucket *oss.Bucket
	config Config
}

// NewClient creates a new OSS client
func NewClient(cfg Config) (*Client, error) {
	client, err := oss.New(cfg.Endpoint, cfg.AccessKeyID, cfg.AccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("failed to create OSS client: %w", err)
	}

	bucket, err := client.Bucket(cfg.BucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to get bucket: %w", err)
	}

	return &Client{
		client: client,
		bucket: bucket,
		config: cfg,
	}, nil
}

// UploadFile uploads a file to OSS
func (c *Client) UploadFile(ctx context.Context, reader io.Reader, filename string, contentType string) (string, error) {
	// Generate unique object key
	ext := filepath.Ext(filename)
	objectKey := fmt.Sprintf("uploads/%s/%s%s", time.Now().Format("2006/01/02"), uuid.New().String(), ext)

	// Set options
	options := []oss.Option{
		oss.ContentType(contentType),
	}

	// Upload
	err := c.bucket.PutObject(objectKey, reader, options...)
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// Return URL
	return c.GetURL(objectKey), nil
}

// UploadImage uploads an image to OSS with image-specific path
func (c *Client) UploadImage(ctx context.Context, reader io.Reader, filename string, category string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".webp" {
		return "", fmt.Errorf("unsupported image format: %s", ext)
	}

	objectKey := fmt.Sprintf("images/%s/%s/%s%s", category, time.Now().Format("2006/01/02"), uuid.New().String(), ext)

	contentType := "image/jpeg"
	switch ext {
	case ".png":
		contentType = "image/png"
	case ".gif":
		contentType = "image/gif"
	case ".webp":
		contentType = "image/webp"
	}

	options := []oss.Option{
		oss.ContentType(contentType),
	}

	err := c.bucket.PutObject(objectKey, reader, options...)
	if err != nil {
		return "", fmt.Errorf("failed to upload image: %w", err)
	}

	return c.GetURL(objectKey), nil
}

// UploadVideo uploads a video to OSS
func (c *Client) UploadVideo(ctx context.Context, reader io.Reader, filename string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext != ".mp4" && ext != ".mov" && ext != ".avi" && ext != ".mkv" {
		return "", fmt.Errorf("unsupported video format: %s", ext)
	}

	objectKey := fmt.Sprintf("videos/%s/%s%s", time.Now().Format("2006/01/02"), uuid.New().String(), ext)

	contentType := "video/mp4"
	switch ext {
	case ".mov":
		contentType = "video/quicktime"
	case ".avi":
		contentType = "video/x-msvideo"
	case ".mkv":
		contentType = "video/x-matroska"
	}

	options := []oss.Option{
		oss.ContentType(contentType),
	}

	err := c.bucket.PutObject(objectKey, reader, options...)
	if err != nil {
		return "", fmt.Errorf("failed to upload video: %w", err)
	}

	return c.GetURL(objectKey), nil
}

// DeleteFile deletes a file from OSS
func (c *Client) DeleteFile(ctx context.Context, objectKey string) error {
	// Extract object key from URL if full URL is provided
	if strings.HasPrefix(objectKey, "http") {
		objectKey = c.extractObjectKey(objectKey)
	}

	err := c.bucket.DeleteObject(objectKey)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// GetURL returns the full URL for an object key
func (c *Client) GetURL(objectKey string) string {
	if c.config.Domain != "" {
		return fmt.Sprintf("https://%s/%s", c.config.Domain, objectKey)
	}
	return fmt.Sprintf("https://%s.%s/%s", c.config.BucketName, c.config.Endpoint, objectKey)
}

// GetSignedURL returns a signed URL for private access
func (c *Client) GetSignedURL(objectKey string, expireSeconds int64) (string, error) {
	signedURL, err := c.bucket.SignURL(objectKey, oss.HTTPGet, expireSeconds)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}
	return signedURL, nil
}

// extractObjectKey extracts object key from full URL
func (c *Client) extractObjectKey(url string) string {
	// Remove domain part
	if c.config.Domain != "" {
		url = strings.TrimPrefix(url, fmt.Sprintf("https://%s/", c.config.Domain))
	} else {
		url = strings.TrimPrefix(url, fmt.Sprintf("https://%s.%s/", c.config.BucketName, c.config.Endpoint))
	}
	return url
}

// FileInfo represents file information
type FileInfo struct {
	URL       string    `json:"url"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ListFiles lists files in a directory
func (c *Client) ListFiles(ctx context.Context, prefix string, maxKeys int) ([]string, error) {
	marker := ""
	var files []string

	for {
		lsRes, err := c.bucket.ListObjects(oss.Prefix(prefix), oss.Marker(marker), oss.MaxKeys(maxKeys))
		if err != nil {
			return nil, fmt.Errorf("failed to list files: %w", err)
		}

		for _, object := range lsRes.Objects {
			files = append(files, c.GetURL(object.Key))
		}

		if !lsRes.IsTruncated {
			break
		}
		marker = lsRes.NextMarker
	}

	return files, nil
}

// ListFilesWithInfo lists files with detailed information
func (c *Client) ListFilesWithInfo(ctx context.Context, prefix string, maxKeys int) ([]FileInfo, error) {
	marker := ""
	var files []FileInfo

	for {
		lsRes, err := c.bucket.ListObjects(oss.Prefix(prefix), oss.Marker(marker), oss.MaxKeys(maxKeys))
		if err != nil {
			return nil, fmt.Errorf("failed to list files: %w", err)
		}

		for _, object := range lsRes.Objects {
			// Skip directory markers
			if strings.HasSuffix(object.Key, "/") {
				continue
			}
			files = append(files, FileInfo{
				URL:       c.GetURL(object.Key),
				Key:       object.Key,
				Name:      filepath.Base(object.Key),
				Size:      object.Size,
				UpdatedAt: object.LastModified,
			})
		}

		if !lsRes.IsTruncated {
			break
		}
		marker = lsRes.NextMarker
	}

	return files, nil
}
