package handler

import (
	"net/http"
	"path/filepath"
	"strings"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// AttachmentHandler handles attachment HTTP requests
type AttachmentHandler struct {
	service *service.AttachmentService
}

// NewAttachmentHandler creates
func NewAttachmentHandler(service *service.AttachmentService) *AttachmentHandler {
	return &AttachmentHandler{service: service}
}

// ListCategories handles GET /operator/attachment-categories
func (h *AttachmentHandler) ListCategories(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	cats, err := h.service.ListCategories(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, cats)
}

// CreateCategory handles POST /operator/attachment-categories
func (h *AttachmentHandler) CreateCategory(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Name     string `json:"name"`
		ParentID string `json:"parent_id"`
	}
	if err := c.Bind(&req); err != nil || req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "分类名称不能为空"})
	}
	cat, err := h.service.CreateCategory(c.Request().Context(), tenantID, req.Name, req.ParentID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, cat)
}

// DeleteCategory handles DELETE /operator/attachment-categories/:id
func (h *AttachmentHandler) DeleteCategory(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	if err := h.service.DeleteCategory(c.Request().Context(), tenantID, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "已删除"})
}

// ListAttachments handles GET /operator/attachments
func (h *AttachmentHandler) ListAttachments(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	filter := &service.AttachmentFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}
	result, err := h.service.ListAttachments(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

// CreateAttachment handles POST /operator/attachments (record metadata after upload)
func (h *AttachmentHandler) CreateAttachment(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		CategoryID string `json:"category_id"`
		Name       string `json:"name"`
		URL        string `json:"url"`
		FileSize   int64  `json:"file_size"`
		MimeType   string `json:"mime_type"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
	}
	if err := c.Bind(&req); err != nil || req.URL == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "URL不能为空"})
	}

	if req.Name == "" {
		req.Name = filepath.Base(req.URL)
	}

	fileType := "file"
	ext := strings.ToLower(filepath.Ext(req.Name))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".svg":
		fileType = "image"
	case ".mp4", ".avi", ".mov", ".wmv", ".flv", ".mkv":
		fileType = "video"
	}

	att := &service.Attachment{
		CategoryID: req.CategoryID,
		Name:       req.Name,
		URL:        req.URL,
		FileType:   fileType,
		FileSize:   req.FileSize,
		MimeType:   req.MimeType,
		Width:      req.Width,
		Height:     req.Height,
	}

	if err := h.service.CreateAttachment(c.Request().Context(), tenantID, att); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, att)
}

// DeleteAttachment handles DELETE /operator/attachments/:id
func (h *AttachmentHandler) DeleteAttachment(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	if err := h.service.DeleteAttachment(c.Request().Context(), tenantID, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "已删除"})
}

// MoveAttachment handles PUT /operator/attachments/:id/move
func (h *AttachmentHandler) MoveAttachment(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	var req struct {
		CategoryID string `json:"category_id"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "参数错误"})
	}
	if err := h.service.MoveAttachment(c.Request().Context(), tenantID, id, req.CategoryID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "已移动"})
}
