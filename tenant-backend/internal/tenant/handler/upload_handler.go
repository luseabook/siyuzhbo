package handler

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"live-commerce-tenant/pkg/oss"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type UploadHandler struct {
	ossClient *oss.Client
}

var (
	ErrInvalidUploadCategory = errors.New("invalid upload category")
	allowedUploadCategories  = map[string]struct{}{
		"common":     {},
		"images":     {},
		"files":      {},
		"videos":     {},
		"product":    {},
		"live":       {},
		"avatar":     {},
		"cover":      {},
		"background": {},
		"icon":       {},
		"logo":       {},
		"banner":     {},
		"qrcode":     {},
		"share":      {},
	}
)

func NewUploadHandler(ossClient *oss.Client) *UploadHandler {
	return &UploadHandler{ossClient: ossClient}
}

func NormalizeUploadCategory(category string, fallback string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(category))
	if normalized == "" {
		normalized = strings.ToLower(strings.TrimSpace(fallback))
	}
	if strings.HasPrefix(normalized, "images/") {
		normalized = strings.TrimPrefix(normalized, "images/")
	}
	if normalized == "" {
		return "", ErrInvalidUploadCategory
	}
	if _, ok := allowedUploadCategories[normalized]; !ok {
		return "", ErrInvalidUploadCategory
	}
	return normalized, nil
}

func BuildImageCategoryPath(category string) string {
	if category == "images" {
		return "images"
	}
	return filepath.Join("images", category)
}

func uploadStorageRootPath() (string, error) {
	return filepath.Abs(filepath.Join("storage", "uploads"))
}

func ResolveUploadStoragePath(relativePath string) (string, error) {
	rootAbs, err := uploadStorageRootPath()
	if err != nil {
		return "", err
	}

	rel := filepath.Clean(filepath.FromSlash(relativePath))
	if rel == "." || rel == "" || rel == string(filepath.Separator) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("invalid upload path")
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid upload path")
	}

	targetAbs, err := filepath.Abs(filepath.Join(rootAbs, rel))
	if err != nil {
		return "", err
	}
	checkRel, err := filepath.Rel(rootAbs, targetAbs)
	if err != nil {
		return "", err
	}
	if checkRel == ".." || strings.HasPrefix(checkRel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid upload path")
	}
	return targetAbs, nil
}

func ResolveUploadURLPath(urlPath string) (string, error) {
	if !strings.HasPrefix(urlPath, "/uploads/") {
		return "", fmt.Errorf("invalid upload url")
	}
	relativePath := strings.TrimPrefix(urlPath, "/uploads/")
	return ResolveUploadStoragePath(relativePath)
}

func UploadURLFromStoragePath(storagePath string) (string, error) {
	rootAbs, err := uploadStorageRootPath()
	if err != nil {
		return "", err
	}
	absPath, err := filepath.Abs(storagePath)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(rootAbs, absPath)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid upload path")
	}
	return "/uploads/" + filepath.ToSlash(rel), nil
}

func isAllowedImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		return true
	default:
		return false
	}
}

func extFromImageMIME(mimeType string) string {
	switch mimeType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	default:
		return ""
	}
}

// resolveUploadedImageStream inspects up to the first 512 bytes to detect image
// MIME type for extensionless files (such as WeChat chooseAvatar temp files),
// rejects disguised HTML/XML payloads, and returns a rewound io.Reader plus a
// normalized filename guaranteed to carry an allowed image extension.
func resolveUploadedImageStream(src io.Reader, originalFilename string) (io.Reader, string, error) {
	var header [512]byte
	n, readErr := io.ReadFull(src, header[:])
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return nil, "", fmt.Errorf("failed to read file")
	}

	rewound := io.MultiReader(bytes.NewReader(header[:n]), src)
	sniffed := ""
	if n > 0 {
		sniffed = http.DetectContentType(header[:n])
	}
	detectedExt := extFromImageMIME(sniffed)
	ext := strings.ToLower(filepath.Ext(originalFilename))

	if detectedExt != "" {
		if isAllowedImageExt(ext) {
			return rewound, originalFilename, nil
		}
		base := strings.TrimSuffix(strings.TrimSpace(originalFilename), filepath.Ext(originalFilename))
		if base == "" {
			base = "image"
		}
		return rewound, base + detectedExt, nil
	}

	if !isAllowedImageExt(ext) {
		return nil, "", fmt.Errorf("only jpg, png, gif, webp formats are supported")
	}
	if strings.HasPrefix(sniffed, "text/html") || strings.HasPrefix(sniffed, "text/xml") || strings.HasPrefix(sniffed, "application/xml") {
		return nil, "", fmt.Errorf("only jpg, png, gif, webp formats are supported")
	}

	return rewound, originalFilename, nil
}

// UploadImage handles image upload
func (h *UploadHandler) UploadImage(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "please select a file",
		})
	}

	if file.Size > 5*1024*1024 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "file size cannot exceed 5MB",
		})
	}

	category, err := NormalizeUploadCategory(c.QueryParam("category"), "common")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid category",
		})
	}

	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to read file",
		})
	}
	defer src.Close()

	imgReader, resolvedFilename, err := resolveUploadedImageStream(src, file.Filename)
	if err != nil {
		if err.Error() == "failed to read file" {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "failed to read file",
			})
		}
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "only jpg, png, gif, webp formats are supported",
		})
	}

	var url string
	if h.ossClient != nil {
		url, err = h.ossClient.UploadImage(c.Request().Context(), imgReader, resolvedFilename, category)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "upload failed: " + err.Error(),
			})
		}
	} else {
		url, err = h.saveToLocal(imgReader, resolvedFilename, BuildImageCategoryPath(category))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "upload failed: " + err.Error(),
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"url":      url,
			"filename": resolvedFilename,
			"size":     file.Size,
		},
	})
}

// UploadVideo handles video upload
func (h *UploadHandler) UploadVideo(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "please select a file",
		})
	}

	if file.Size > 100*1024*1024 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "file size cannot exceed 100MB",
		})
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".mp4" && ext != ".mov" && ext != ".avi" && ext != ".mkv" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "only mp4, mov, avi, mkv formats are supported",
		})
	}

	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to read file",
		})
	}
	defer src.Close()

	var url string
	if h.ossClient != nil {
		url, err = h.ossClient.UploadVideo(c.Request().Context(), src, file.Filename)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "upload failed: " + err.Error(),
			})
		}
	} else {
		url, err = h.saveToLocal(src, file.Filename, "videos")
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "upload failed: " + err.Error(),
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"url":      url,
			"filename": file.Filename,
			"size":     file.Size,
		},
	})
}

// UploadFile handles general file upload
func (h *UploadHandler) UploadFile(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "please select a file",
		})
	}

	if file.Size > 20*1024*1024 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "file size cannot exceed 20MB",
		})
	}

	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to read file",
		})
	}
	defer src.Close()

	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	var url string
	if h.ossClient != nil {
		url, err = h.ossClient.UploadFile(c.Request().Context(), src, file.Filename, contentType)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "upload failed: " + err.Error(),
			})
		}
	} else {
		url, err = h.saveToLocal(src, file.Filename, "files")
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "upload failed: " + err.Error(),
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"url":      url,
			"filename": file.Filename,
			"size":     file.Size,
		},
	})
}

// DeleteFile handles file deletion
func (h *UploadHandler) DeleteFile(c echo.Context) error {
	var req struct {
		URL string `json:"url"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid params",
		})
	}

	if req.URL == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "please provide file URL",
		})
	}

	if h.ossClient != nil {
		err := h.ossClient.DeleteFile(c.Request().Context(), req.URL)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "delete failed: " + err.Error(),
			})
		}
	} else {
		localPath, err := ResolveUploadURLPath(req.URL)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    1,
				"message": "invalid file path",
			})
		}
		if err := os.Remove(localPath); err != nil && !os.IsNotExist(err) {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "delete failed: " + err.Error(),
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

func (h *UploadHandler) saveToLocal(src io.Reader, filename string, category string) (string, error) {
	dateDir := time.Now().Format("2006/01/02")
	relativeDir := filepath.Join(category, dateDir)
	dir, err := ResolveUploadStoragePath(relativeDir)
	if err != nil {
		return "", fmt.Errorf("failed to resolve directory: %w", err)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	ext := filepath.Ext(filename)
	newFilename := uuid.New().String() + ext
	filePath, err := ResolveUploadStoragePath(filepath.Join(relativeDir, newFilename))
	if err != nil {
		return "", fmt.Errorf("failed to resolve file path: %w", err)
	}

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	url, err := UploadURLFromStoragePath(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to generate upload url: %w", err)
	}
	return url, nil
}

// ListImages lists all uploaded images
func (h *UploadHandler) ListImages(c echo.Context) error {
	category, err := NormalizeUploadCategory(c.QueryParam("category"), "images")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid category",
		})
	}
	imageCategoryPath := BuildImageCategoryPath(category)

	var images []map[string]interface{}

	if h.ossClient != nil {
		// List from OSS with detailed info
		prefix := imageCategoryPath + "/"
		files, err := h.ossClient.ListFilesWithInfo(c.Request().Context(), prefix, 200)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "failed to list images: " + err.Error(),
			})
		}
		for _, f := range files {
			// Filter only image files
			ext := strings.ToLower(filepath.Ext(f.Name))
			if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".webp" {
				images = append(images, map[string]interface{}{
					"url":       f.URL,
					"name":      f.Name,
					"size":      f.Size,
					"updatedAt": f.UpdatedAt.Format(time.RFC3339),
				})
			}
		}
	} else {
		// List from local storage
		baseDir, err := ResolveUploadStoragePath(imageCategoryPath)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    1,
				"message": "invalid category",
			})
		}
		err = filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // Skip errors
			}
			if info.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".webp" {
				url, err := UploadURLFromStoragePath(path)
				if err != nil {
					return nil
				}
				images = append(images, map[string]interface{}{
					"url":       url,
					"name":      info.Name(),
					"size":      info.Size(),
					"updatedAt": info.ModTime().Format(time.RFC3339),
				})
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "failed to list images",
			})
		}
	}

	// Sort by newest first (reverse order since walk is alphabetical)
	for i, j := 0, len(images)-1; i < j; i, j = i+1, j-1 {
		images[i], images[j] = images[j], images[i]
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"images": images,
			"total":  len(images),
		},
	})
}
