package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// DiyTemplateHandler handles DIY template requests
type DiyTemplateHandler struct {
	templateService *service.DiyTemplateService
}

// NewDiyTemplateHandler creates a new DIY template handler
func NewDiyTemplateHandler(templateService *service.DiyTemplateService) *DiyTemplateHandler {
	return &DiyTemplateHandler{
		templateService: templateService,
	}
}

// ListTemplates returns paginated list of DIY templates
// GET /api/v1/operator/diy/templates
func (h *DiyTemplateHandler) ListTemplates(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	category := c.QueryParam("category")
	page := 1
	perPage := 10

	if p := c.QueryParam("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			page = v
		}
	}
	if pp := c.QueryParam("per_page"); pp != "" {
		if v, err := strconv.Atoi(pp); err == nil {
			perPage = v
		}
	}

	result, err := h.templateService.ListTemplates(c.Request().Context(), tenantSchema, category, page, perPage)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result})
}

// GetTemplate returns a DIY template by ID
// GET /api/v1/operator/diy/templates/:id
func (h *DiyTemplateHandler) GetTemplate(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	template, err := h.templateService.GetTemplate(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"code": 1, "error": "模板不存在"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": template})
}

// CreateTemplate creates a new DIY template
// POST /api/v1/operator/diy/templates
func (h *DiyTemplateHandler) CreateTemplate(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var req service.CreateTemplateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "error": "模板名称不能为空"})
	}

	result, err := h.templateService.CreateTemplate(c.Request().Context(), tenantSchema, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result, "message": "创建成功"})
}

// DeleteTemplate deletes a DIY template
// DELETE /api/v1/operator/diy/templates/:id
func (h *DiyTemplateHandler) DeleteTemplate(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	err := h.templateService.DeleteTemplate(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// ApplyTemplate applies a template to a page
// POST /api/v1/operator/diy/pages/:id/apply-template
func (h *DiyTemplateHandler) ApplyTemplate(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	pageID := c.Param("id")

	var req service.ApplyTemplateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	if req.TemplateID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "error": "模板ID不能为空"})
	}

	result, err := h.templateService.ApplyTemplate(c.Request().Context(), tenantSchema, pageID, req.TemplateID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result, "message": "应用模板成功"})
}

// SaveAsTemplateRequest represents the request to save a page as template
type SaveAsTemplateRequest struct {
	Name      string `json:"name"`
	Category  string `json:"category"`
	Thumbnail string `json:"thumbnail"`
}

// SavePageAsTemplate saves a page configuration as a new template
// POST /api/v1/operator/diy/pages/:id/save-as-template
func (h *DiyTemplateHandler) SavePageAsTemplate(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	pageID := c.Param("id")

	var req SaveAsTemplateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "error": "模板名称不能为空"})
	}

	result, err := h.templateService.SavePageAsTemplate(c.Request().Context(), tenantSchema, pageID, req.Name, req.Category, req.Thumbnail)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result, "message": "保存为模板成功"})
}
