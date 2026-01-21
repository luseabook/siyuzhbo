package oss

import (
	"mime/multipart"
	"net/textproto"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 12: File Upload Validation**
// **Validates: Requirements 10.4, 10.5**
// For any file upload, the system should reject files exceeding size limits or with invalid types.
func TestFileUploadValidation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	validator := NewFileValidator(nil)

	// Property: Files exceeding image size limit are rejected
	properties.Property("files exceeding image size limit are rejected", prop.ForAll(
		func(sizeOverLimit int64) bool {
			size := DefaultImageMaxSize + sizeOverLimit + 1
			header := createMockFileHeader("test.jpg", "image/jpeg", size)
			err := validator.ValidateImage(header)
			return err != nil
		},
		gen.Int64Range(0, 100*MB),
	))

	// Property: Files within image size limit are accepted
	properties.Property("files within image size limit are accepted", prop.ForAll(
		func(size int64) bool {
			header := createMockFileHeader("test.jpg", "image/jpeg", size)
			err := validator.ValidateImage(header)
			return err == nil
		},
		gen.Int64Range(1, DefaultImageMaxSize),
	))

	// Property: Files exceeding video size limit are rejected
	properties.Property("files exceeding video size limit are rejected", prop.ForAll(
		func(sizeOverLimit int64) bool {
			size := DefaultVideoMaxSize + sizeOverLimit + 1
			header := createMockFileHeader("test.mp4", "video/mp4", size)
			err := validator.ValidateVideo(header)
			return err != nil
		},
		gen.Int64Range(0, 100*MB),
	))

	// Property: Files within video size limit are accepted
	properties.Property("files within video size limit are accepted", prop.ForAll(
		func(size int64) bool {
			header := createMockFileHeader("test.mp4", "video/mp4", size)
			err := validator.ValidateVideo(header)
			return err == nil
		},
		gen.Int64Range(1, DefaultVideoMaxSize),
	))

	// Property: Invalid image content types are rejected
	properties.Property("invalid image content types are rejected", prop.ForAll(
		func(invalidType string) bool {
			header := createMockFileHeader("test.jpg", invalidType, 1*MB)
			err := validator.ValidateImage(header)
			return err != nil
		},
		gen.OneConstOf("text/plain", "application/json", "video/mp4", "audio/mpeg"),
	))

	// Property: Valid image content types are accepted
	properties.Property("valid image content types are accepted", prop.ForAll(
		func(validType string) bool {
			ext := getExtensionForContentType(validType)
			header := createMockFileHeader("test"+ext, validType, 1*MB)
			err := validator.ValidateImage(header)
			return err == nil
		},
		gen.OneConstOf("image/jpeg", "image/png", "image/gif", "image/webp"),
	))

	// Property: Invalid video content types are rejected
	properties.Property("invalid video content types are rejected", prop.ForAll(
		func(invalidType string) bool {
			header := createMockFileHeader("test.mp4", invalidType, 1*MB)
			err := validator.ValidateVideo(header)
			return err != nil
		},
		gen.OneConstOf("text/plain", "application/json", "image/jpeg", "audio/mpeg"),
	))

	// Property: Valid video content types are accepted
	properties.Property("valid video content types are accepted", prop.ForAll(
		func(validType string) bool {
			ext := getExtensionForContentType(validType)
			header := createMockFileHeader("test"+ext, validType, 1*MB)
			err := validator.ValidateVideo(header)
			return err == nil
		},
		gen.OneConstOf("video/mp4", "video/mpeg", "video/webm"),
	))

	// Property: Files without extension are rejected
	properties.Property("files without extension are rejected", prop.ForAll(
		func(filename string) bool {
			header := createMockFileHeader(filename, "image/jpeg", 1*MB)
			err := validator.ValidateImage(header)
			return err != nil
		},
		gen.RegexMatch(`[a-z]{1,10}`), // filenames without extension
	))

	// Property: IsValidImageSize correctly validates sizes
	properties.Property("IsValidImageSize correctly validates sizes", prop.ForAll(
		func(size int64) bool {
			isValid := IsValidImageSize(size)
			return isValid == (size <= DefaultImageMaxSize)
		},
		gen.Int64Range(0, DefaultImageMaxSize*2),
	))

	// Property: IsValidVideoSize correctly validates sizes
	properties.Property("IsValidVideoSize correctly validates sizes", prop.ForAll(
		func(size int64) bool {
			isValid := IsValidVideoSize(size)
			return isValid == (size <= DefaultVideoMaxSize)
		},
		gen.Int64Range(0, DefaultVideoMaxSize+100*MB),
	))

	properties.TestingRun(t)
}

// Helper function to create mock file header
func createMockFileHeader(filename, contentType string, size int64) *multipart.FileHeader {
	header := &multipart.FileHeader{
		Filename: filename,
		Size:     size,
		Header:   make(textproto.MIMEHeader),
	}
	header.Header.Set("Content-Type", contentType)
	return header
}

// Helper function to get extension for content type
func getExtensionForContentType(contentType string) string {
	switch contentType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "video/mp4":
		return ".mp4"
	case "video/mpeg":
		return ".mpeg"
	case "video/webm":
		return ".webm"
	default:
		return ".bin"
	}
}

func TestDetectFileType(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		filename    string
		want        FileType
	}{
		{"jpeg image", "image/jpeg", "test.jpg", FileTypeImage},
		{"png image", "image/png", "test.png", FileTypeImage},
		{"mp4 video", "video/mp4", "test.mp4", FileTypeVideo},
		{"webm video", "video/webm", "test.webm", FileTypeVideo},
		{"mp3 audio", "audio/mpeg", "test.mp3", FileTypeAudio},
		{"pdf document", "application/pdf", "test.pdf", FileTypeDocument},
		{"unknown type", "application/octet-stream", "test.bin", FileTypeUnknown},
		{"detect from extension", "application/octet-stream", "test.jpg", FileTypeImage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetectFileType(tt.contentType, tt.filename)
			if got != tt.want {
				t.Errorf("DetectFileType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatSize(t *testing.T) {
	tests := []struct {
		size int64
		want string
	}{
		{500, "500 bytes"},
		{1024, "1.00 KB"},
		{1536, "1.50 KB"},
		{1048576, "1.00 MB"},
		{10485760, "10.00 MB"},
		{1073741824, "1.00 GB"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := formatSize(tt.size)
			if got != tt.want {
				t.Errorf("formatSize(%d) = %v, want %v", tt.size, got, tt.want)
			}
		})
	}
}

func TestGetMaxSizeForType(t *testing.T) {
	tests := []struct {
		fileType FileType
		want     int64
	}{
		{FileTypeImage, DefaultImageMaxSize},
		{FileTypeVideo, DefaultVideoMaxSize},
		{FileTypeAudio, DefaultAudioMaxSize},
		{FileTypeDocument, DefaultDocumentMaxSize},
		{FileTypeUnknown, DefaultDocumentMaxSize},
	}

	for _, tt := range tests {
		t.Run(string(tt.fileType), func(t *testing.T) {
			got := GetMaxSizeForType(tt.fileType)
			if got != tt.want {
				t.Errorf("GetMaxSizeForType(%v) = %v, want %v", tt.fileType, got, tt.want)
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	err := &ValidationError{
		Field:   "size",
		Message: "file too large",
	}

	expected := "size: file too large"
	if err.Error() != expected {
		t.Errorf("ValidationError.Error() = %v, want %v", err.Error(), expected)
	}
}

func TestValidateImageSizeLimit(t *testing.T) {
	validator := NewFileValidator(nil)

	// Test file at exactly the limit
	header := createMockFileHeader("test.jpg", "image/jpeg", DefaultImageMaxSize)
	err := validator.ValidateImage(header)
	if err != nil {
		t.Errorf("File at size limit should be accepted, got error: %v", err)
	}

	// Test file over the limit
	header = createMockFileHeader("test.jpg", "image/jpeg", DefaultImageMaxSize+1)
	err = validator.ValidateImage(header)
	if err == nil {
		t.Error("File over size limit should be rejected")
	}
}

func TestValidateVideoSizeLimit(t *testing.T) {
	validator := NewFileValidator(nil)

	// Test file at exactly the limit
	header := createMockFileHeader("test.mp4", "video/mp4", DefaultVideoMaxSize)
	err := validator.ValidateVideo(header)
	if err != nil {
		t.Errorf("File at size limit should be accepted, got error: %v", err)
	}

	// Test file over the limit
	header = createMockFileHeader("test.mp4", "video/mp4", DefaultVideoMaxSize+1)
	err = validator.ValidateVideo(header)
	if err == nil {
		t.Error("File over size limit should be rejected")
	}
}
