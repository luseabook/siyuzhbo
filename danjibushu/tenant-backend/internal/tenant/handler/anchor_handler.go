package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// AnchorHandler handles anchor-related requests
type AnchorHandler struct {
	service *service.AnchorService
}

// NewAnchorHandler creates a new anchor handler
func NewAnchorHandler(svc *service.AnchorService) *AnchorHandler {
	return &AnchorHandler{service: svc}
}

// ListAll returns all active anchors for dropdown selection
func (h *AnchorHandler) ListAll(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	anchors, err := h.service.ListAll(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取主播列表失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": anchors,
	})
}

// List returns anchors with pagination
func (h *AnchorHandler) List(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	keyword := c.QueryParam("keyword")

	anchors, total, err := h.service.List(c.Request().Context(), tenantSchema, page, pageSize, keyword)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取主播列表失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  anchors,
			"total": total,
		},
	})
}

// GetByID returns an anchor by ID
func (h *AnchorHandler) GetByID(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	anchor, err := h.service.GetByID(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取主播失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": anchor,
	})
}

// Create creates a new anchor
func (h *AnchorHandler) Create(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var req service.CreateAnchorRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	anchor, err := h.service.Create(c.Request().Context(), tenantSchema, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "创建失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "创建成功",
		"data":    anchor,
	})
}

// Update updates an anchor
func (h *AnchorHandler) Update(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	var req service.UpdateAnchorRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "参数错误",
		})
	}

	err := h.service.Update(c.Request().Context(), tenantSchema, id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "更新失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "更新成功",
	})
}

// Delete deletes an anchor
func (h *AnchorHandler) Delete(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	err := h.service.Delete(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "删除失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "删除成功",
	})
}


// GetLiveRooms returns live rooms for an anchor
func (h *AnchorHandler) GetLiveRooms(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	rooms, err := h.service.GetLiveRooms(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "获取直播间列表失败: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": rooms,
	})
}
