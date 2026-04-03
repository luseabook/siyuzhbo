package handler

import (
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

func NewUploadHandler(ossClient *oss.Client) *UploadHandler {
	return &UploadHandler{ossClient: ossClient}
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

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".webp" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "only jpg, png, gif, webp formats are supported",
		})
	}

	category := c.QueryParam("category")
	if category == "" {
		category = "common"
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
		url, err = h.ossClient.UploadImage(c.Request().Context(), src, file.Filename, category)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"code":    1,
				"message": "upload failed: " + err.Error(),
			})
		}
	} else {
		url, err = h.saveToLocal(src, file.Filename, "images/"+category)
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
		if strings.HasPrefix(req.URL, "/uploads/") {
			localPath := filepath.Clean(filepath.Join("storage", strings.TrimPrefix(req.URL, "/")))
			if !strings.HasPrefix(localPath, filepath.Clean("storage"+string(filepath.Separator)+"uploads")) {
				return c.JSON(http.StatusBadRequest, map[string]interface{}{
					"code":    1,
					"message": "invalid file path",
				})
			}
			os.Remove(localPath)
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
	})
}

func (h *UploadHandler) saveToLocal(src io.Reader, filename string, category string) (string, error) {
	dateDir := time.Now().Format("2006/01/02")
	dir := filepath.Join("storage", "uploads", category, dateDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	ext := filepath.Ext(filename)
	newFilename := uuid.New().String() + ext
	filePath := filepath.Join(dir, newFilename)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return "/uploads/" + category + "/" + dateDir + "/" + newFilename, nil
}

// ListImages lists all uploaded images
func (h *UploadHandler) ListImages(c echo.Context) error {
	category := c.QueryParam("category")
	if category == "" {
		category = "images"
	}

	var images []map[string]interface{}

	if h.ossClient != nil {
		// List from OSS with detailed info
		prefix := category + "/"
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
		baseDir := filepath.Join("storage", "uploads", category)
		err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // Skip errors
			}
			if info.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".webp" {
				relPath := strings.TrimPrefix(path, "storage")
				relPath = strings.ReplaceAll(relPath, "\\", "/")
				images = append(images, map[string]interface{}{
					"url":       relPath,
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
