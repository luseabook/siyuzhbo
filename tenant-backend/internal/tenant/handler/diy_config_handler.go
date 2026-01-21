package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// DIYConfigHandler handles DIY configuration requests
type DIYConfigHandler struct {
	diyService *service.DIYService
}

// NewDIYConfigHandler creates a new DIY config handler
func NewDIYConfigHandler(diyService *service.DIYService) *DIYConfigHandler {
	return &DIYConfigHandler{
		diyService: diyService,
	}
}

// GetThemeConfig returns theme configuration
func (h *DIYConfigHandler) GetThemeConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	config, err := h.diyService.GetThemeConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"data": config})
}

// SaveThemeConfig saves theme configuration
func (h *DIYConfigHandler) SaveThemeConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var config service.ThemeConfig
	if err := c.Bind(&config); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.diyService.SaveThemeConfig(c.Request().Context(), tenantSchema, &config); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "保存成功"})
}

// GetFloatingMenuConfig returns floating menu configuration
func (h *DIYConfigHandler) GetFloatingMenuConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	config, err := h.diyService.GetFloatingMenuConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"data": config})
}

// SaveFloatingMenuConfig saves floating menu configuration
func (h *DIYConfigHandler) SaveFloatingMenuConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var config service.FloatingMenuConfig
	if err := c.Bind(&config); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.diyService.SaveFloatingMenuConfig(c.Request().Context(), tenantSchema, &config); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "保存成功"})
}

// GetUserCenterConfig returns user center configuration
func (h *DIYConfigHandler) GetUserCenterConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	config, err := h.diyService.GetUserCenterConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"data": config})
}

// SaveUserCenterConfig saves user center configuration
func (h *DIYConfigHandler) SaveUserCenterConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var config service.UserCenterConfig
	if err := c.Bind(&config); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.diyService.SaveUserCenterConfig(c.Request().Context(), tenantSchema, &config); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "保存成功"})
}

// GetCategoryConfig returns category page configuration
func (h *DIYConfigHandler) GetCategoryConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	config, err := h.diyService.GetCategoryConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"data": config})
}

// SaveCategoryConfig saves category page configuration
func (h *DIYConfigHandler) SaveCategoryConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var config service.CategoryConfig
	if err := c.Bind(&config); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.diyService.SaveCategoryConfig(c.Request().Context(), tenantSchema, &config); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "保存成功"})
}

// GetProductDetailConfig returns product detail page configuration
func (h *DIYConfigHandler) GetProductDetailConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	config, err := h.diyService.GetProductDetailConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"data": config})
}

// SaveProductDetailConfig saves product detail page configuration
func (h *DIYConfigHandler) SaveProductDetailConfig(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var config service.ProductDetailConfig
	if err := c.Bind(&config); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.diyService.SaveProductDetailConfig(c.Request().Context(), tenantSchema, &config); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "保存成功"})
}


// ============ DIY Pages CRUD ============

// ListDiyPages returns paginated list of DIY pages
func (h *DIYConfigHandler) ListDiyPages(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	pageType := c.QueryParam("type")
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

	result, err := h.diyService.ListDiyPages(c.Request().Context(), tenantSchema, pageType, page, perPage)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result})
}

// GetDiyPage returns a DIY page by ID
func (h *DIYConfigHandler) GetDiyPage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	page, err := h.diyService.GetDiyPage(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"code": 1, "error": "页面不存在"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": page})
}

// CreateDiyPage creates a new DIY page
func (h *DIYConfigHandler) CreateDiyPage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var page service.DiyPage
	if err := c.Bind(&page); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	result, err := h.diyService.CreateDiyPage(c.Request().Context(), tenantSchema, &page)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result})
}

// UpdateDiyPage updates a DIY page
func (h *DIYConfigHandler) UpdateDiyPage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	var page service.DiyPage
	if err := c.Bind(&page); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	result, err := h.diyService.UpdateDiyPage(c.Request().Context(), tenantSchema, id, &page)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result})
}

// DeleteDiyPage deletes a DIY page
func (h *DIYConfigHandler) DeleteDiyPage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	err := h.diyService.DeleteDiyPage(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// CopyDiyPage creates a copy of an existing DIY page
func (h *DIYConfigHandler) CopyDiyPage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	result, err := h.diyService.CopyDiyPage(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result})
}

// PublishDiyPage publishes a DIY page
func (h *DIYConfigHandler) PublishDiyPage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	result, err := h.diyService.PublishDiyPage(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result})
}

// SetHomePage sets a DIY page as home page
func (h *DIYConfigHandler) SetHomePage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	result, err := h.diyService.SetHomePage(c.Request().Context(), tenantSchema, id)
	if err != nil {
		// Return 400 for validation errors, 500 for system errors
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": result})
}

// GetHomePage returns the current home page
func (h *DIYConfigHandler) GetHomePage(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	page, err := h.diyService.GetHomePageConfig(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": page})
}
