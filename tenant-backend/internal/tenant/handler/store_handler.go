package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// StoreHandler 门店管理 Handler
type StoreHandler struct {
	service *service.StoreService
}

// NewStoreHandler 创建门店 Handler
func NewStoreHandler(svc *service.StoreService) *StoreHandler {
	return &StoreHandler{service: svc}
}

// ==================== 门店 ====================

// ListStores 门店列表
func (h *StoreHandler) ListStores(c echo.Context) error {
	schema := middleware.GetSchema(c)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	items, total, err := h.service.ListStores(c.Request().Context(), schema, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "查询失败"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0, "data": map[string]interface{}{"items": items, "total": total},
	})
}

// CreateStore 创建门店
func (h *StoreHandler) CreateStore(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.CreateStoreRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"})
	}
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "门店名称必填"})
	}
	item, err := h.service.CreateStore(c.Request().Context(), schema, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "创建失败"})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": 0, "data": item})
}

// UpdateStore 更新门店
func (h *StoreHandler) UpdateStore(c echo.Context) error {
	schema := middleware.GetSchema(c)
	id := c.Param("id")
	var req service.UpdateStoreRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"})
	}
	if err := h.service.UpdateStore(c.Request().Context(), schema, id, req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "更新失败"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "更新成功"})
}

// DeleteStore 删除门店
func (h *StoreHandler) DeleteStore(c echo.Context) error {
	schema := middleware.GetSchema(c)
	id := c.Param("id")
	if err := h.service.DeleteStore(c.Request().Context(), schema, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "删除失败"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// ==================== 店员 ====================

// ListClerks 店员列表
func (h *StoreHandler) ListClerks(c echo.Context) error {
	schema := middleware.GetSchema(c)
	storeID := c.QueryParam("store_id")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	items, total, err := h.service.ListClerks(c.Request().Context(), schema, storeID, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "查询失败"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0, "data": map[string]interface{}{"items": items, "total": total},
	})
}

// CreateClerk 创建店员
func (h *StoreHandler) CreateClerk(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.CreateClerkRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"})
	}
	if req.StoreID == "" || req.Name == "" || req.Phone == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "门店、姓名、手机号必填"})
	}
	item, err := h.service.CreateClerk(c.Request().Context(), schema, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "创建失败"})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": 0, "data": item})
}

// DeleteClerk 删除店员
func (h *StoreHandler) DeleteClerk(c echo.Context) error {
	schema := middleware.GetSchema(c)
	id := c.Param("id")
	if err := h.service.DeleteClerk(c.Request().Context(), schema, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "删除失败"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// ==================== 核销 ====================

// ListVerifications 核销记录
func (h *StoreHandler) ListVerifications(c echo.Context) error {
	schema := middleware.GetSchema(c)
	storeID := c.QueryParam("store_id")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	items, total, err := h.service.ListVerifications(c.Request().Context(), schema, storeID, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": "查询失败"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0, "data": map[string]interface{}{"items": items, "total": total},
	})
}
