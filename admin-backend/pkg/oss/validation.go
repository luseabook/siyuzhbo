// Package oss provides file upload validation for OSS operations.
// Validates: Requirements 10.4, 10.5
package oss

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
)

// FileType represents the type of file being uploaded
type FileType string

const (
	FileTypeImage FileType = "image"
	FileTypeVideo FileType = "video"
	FileTypeAudio FileType = "audio"
	FileTypeDocument FileType = "document"
	FileTypeUnknown FileType = "unknown"
)

// Size constants
const (
	KB = 1024
	MB = 1024 * KB
	GB = 1024 * MB

	// Default size limits
	DefaultImageMaxSize    = 10 * MB  // 10MB for images
	DefaultVideoMaxSize    = 500 * MB // 500MB for videos
	DefaultAudioMaxSize    = 50 * MB  // 50MB for audio
	DefaultDocumentMaxSize = 20 * MB  // 20MB for documents
)

// ValidationConfig holds file validation configuration
type ValidationConfig struct {
	// Image validation
	AllowedImageTypes []string
	MaxImageSize      int64

	// Video validation
	AllowedVideoTypes []string
	MaxVideoSize      int64

	// Audio validation
	AllowedAudioTypes []string
	MaxAudioSize      int64

	// Document validation
	AllowedDocumentTypes []string
	MaxDocumentSize      int64
}

// DefaultValidationConfig returns default validation configuration
var DefaultValidationConfig = ValidationConfig{
	AllowedImageTypes: []string{
		"image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp", "image/bmp",
	},
	MaxImageSize: DefaultImageMaxSize,

	AllowedVideoTypes: []string{
		"video/mp4", "video/mpeg", "video/quicktime", "video/x-msvideo", "video/webm",
		"video/x-flv", "video/x-ms-wmv",
	},
	MaxVideoSize: DefaultVideoMaxSize,

	AllowedAudioTypes: []string{
		"audio/mpeg", "audio/mp3", "audio/wav", "audio/ogg", "audio/aac",
	},
	MaxAudioSize: DefaultAudioMaxSize,

	AllowedDocumentTypes: []string{
		"application/pdf", "application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"text/plain", "text/csv",
	},
	MaxDocumentSize: DefaultDocumentMaxSize,
}

// ValidationError represents a file validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// FileValidator validates file uploads
type FileValidator struct {
	config ValidationConfig
}

// NewFileValidator creates a new file validator
func NewFileValidator(config *ValidationConfig) *FileValidator {
	if config == nil {
		config = &DefaultValidationConfig
	}
	return &FileValidator{config: *config}
}

// ValidateFile validates a file based on its type and size
func (v *FileValidator) ValidateFile(header *multipart.FileHeader, fileType FileType) error {
	// Validate file size
	if err := v.validateSize(header.Size, fileType); err != nil {
		return err
	}

	// Validate content type
	contentType := header.Header.Get("Content-Type")
	if err := v.validateContentType(contentType, fileType); err != nil {
		return err
	}

	// Validate file extension
	if err := v.validateExtension(header.Filename, fileType); err != nil {
		return err
	}

	return nil
}

// ValidateImage validates an image file
// Validates: Requirements 10.4
func (v *FileValidator) ValidateImage(header *multipart.FileHeader) error {
	return v.ValidateFile(header, FileTypeImage)
}

// ValidateVideo validates a video file
// Validates: Requirements 10.5
func (v *FileValidator) ValidateVideo(header *multipart.FileHeader) error {
	return v.ValidateFile(header, FileTypeVideo)
}

// ValidateAudio validates an audio file
func (v *FileValidator) ValidateAudio(header *multipart.FileHeader) error {
	return v.ValidateFile(header, FileTypeAudio)
}

// ValidateDocument validates a document file
func (v *FileValidator) ValidateDocument(header *multipart.FileHeader) error {
	return v.ValidateFile(header, FileTypeDocument)
}

// validateSize validates file size based on file type
func (v *FileValidator) validateSize(size int64, fileType FileType) error {
	var maxSize int64
	switch fileType {
	case FileTypeImage:
		maxSize = v.config.MaxImageSize
	case FileTypeVideo:
		maxSize = v.config.MaxVideoSize
	case FileTypeAudio:
		maxSize = v.config.MaxAudioSize
	case FileTypeDocument:
		maxSize = v.config.MaxDocumentSize
	default:
		maxSize = DefaultDocumentMaxSize
	}

	if size > maxSize {
		return &ValidationError{
			Field:   "size",
			Message: fmt.Sprintf("file size %s exceeds maximum allowed size %s", formatSize(size), formatSize(maxSize)),
		}
	}

	return nil
}

// validateContentType validates content type based on file type
func (v *FileValidator) validateContentType(contentType string, fileType FileType) error {
	var allowedTypes []string
	switch fileType {
	case FileTypeImage:
		allowedTypes = v.config.AllowedImageTypes
	case FileTypeVideo:
		allowedTypes = v.config.AllowedVideoTypes
	case FileTypeAudio:
		allowedTypes = v.config.AllowedAudioTypes
	case FileTypeDocument:
		allowedTypes = v.config.AllowedDocumentTypes
	default:
		return nil
	}

	// Normalize content type (remove parameters like charset)
	contentType = strings.Split(contentType, ";")[0]
	contentType = strings.TrimSpace(strings.ToLower(contentType))

	for _, allowed := range allowedTypes {
		if strings.ToLower(allowed) == contentType {
			return nil
		}
	}

	return &ValidationError{
		Field:   "content_type",
		Message: fmt.Sprintf("content type '%s' is not allowed for %s files", contentType, fileType),
	}
}

// validateExtension validates file extension based on file type
func (v *FileValidator) validateExtension(filename string, fileType FileType) error {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		return &ValidationError{
			Field:   "extension",
			Message: "file must have an extension",
		}
	}

	allowedExtensions := getExtensionsForType(fileType)
	for _, allowed := range allowedExtensions {
		if ext == allowed {
			return nil
		}
	}

	return &ValidationError{
		Field:   "extension",
		Message: fmt.Sprintf("file extension '%s' is not allowed for %s files", ext, fileType),
	}
}

// getExtensionsForType returns allowed extensions for a file type
func getExtensionsForType(fileType FileType) []string {
	switch fileType {
	case FileTypeImage:
		return []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp"}
	case FileTypeVideo:
		return []string{".mp4", ".mpeg", ".mov", ".avi", ".webm", ".flv", ".wmv"}
	case FileTypeAudio:
		return []string{".mp3", ".wav", ".ogg", ".aac", ".m4a"}
	case FileTypeDocument:
		return []string{".pdf", ".doc", ".docx", ".xls", ".xlsx", ".txt", ".csv"}
	default:
		return []string{}
	}
}

// DetectFileType detects the file type from content type or extension
func DetectFileType(contentType, filename string) FileType {
	contentType = strings.ToLower(contentType)

	if strings.HasPrefix(contentType, "image/") {
		return FileTypeImage
	}
	if strings.HasPrefix(contentType, "video/") {
		return FileTypeVideo
	}
	if strings.HasPrefix(contentType, "audio/") {
		return FileTypeAudio
	}
	if strings.HasPrefix(contentType, "application/pdf") ||
		strings.HasPrefix(contentType, "application/msword") ||
		strings.HasPrefix(contentType, "application/vnd.") ||
		strings.HasPrefix(contentType, "text/") {
		return FileTypeDocument
	}

	// Try to detect from extension
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp":
		return FileTypeImage
	case ".mp4", ".mpeg", ".mov", ".avi", ".webm", ".flv", ".wmv":
		return FileTypeVideo
	case ".mp3", ".wav", ".ogg", ".aac", ".m4a":
		return FileTypeAudio
	case ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".txt", ".csv":
		return FileTypeDocument
	}

	return FileTypeUnknown
}

// formatSize formats file size in human-readable format
func formatSize(size int64) string {
	if size >= GB {
		return fmt.Sprintf("%.2f GB", float64(size)/float64(GB))
	}
	if size >= MB {
		return fmt.Sprintf("%.2f MB", float64(size)/float64(MB))
	}
	if size >= KB {
		return fmt.Sprintf("%.2f KB", float64(size)/float64(KB))
	}
	return fmt.Sprintf("%d bytes", size)
}

// IsValidImageSize checks if the size is valid for an image
func IsValidImageSize(size int64) bool {
	return size <= DefaultImageMaxSize
}

// IsValidVideoSize checks if the size is valid for a video
func IsValidVideoSize(size int64) bool {
	return size <= DefaultVideoMaxSize
}

// GetMaxSizeForType returns the maximum allowed size for a file type
func GetMaxSizeForType(fileType FileType) int64 {
	switch fileType {
	case FileTypeImage:
		return DefaultImageMaxSize
	case FileTypeVideo:
		return DefaultVideoMaxSize
	case FileTypeAudio:
		return DefaultAudioMaxSize
	case FileTypeDocument:
		return DefaultDocumentMaxSize
	default:
		return DefaultDocumentMaxSize
	}
}
