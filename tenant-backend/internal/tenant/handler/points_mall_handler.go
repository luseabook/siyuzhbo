package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// PointsMallHandler 积分商城 Handler
type PointsMallHandler struct {
	service *service.PointsMallService
}

// NewPointsMallHandler 创建积分商城 Handler
func NewPointsMallHandler(svc *service.PointsMallService) *PointsMallHandler {
	return &PointsMallHandler{service: svc}
}

// ListGoods 积分商品列表
func (h *PointsMallHandler) ListGoods(c echo.Context) error {
	schema := middleware.GetSchema(c)
	status := c.QueryParam("status")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	items, total, err := h.service.ListGoods(c.Request().Context(), schema, status, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "查询失败",
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{"items": items, "total": total},
	})
}

// CreateGoods 创建积分商品
func (h *PointsMallHandler) CreateGoods(c echo.Context) error {
	schema := middleware.GetSchema(c)
	var req service.CreatePointsGoodsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误",
		})
	}
	if req.Name == "" || req.PointsPrice <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "商品名称和积分价格为必填",
		})
	}
	item, err := h.service.CreateGoods(c.Request().Context(), schema, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "创建失败",
		})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": 0, "data": item})
}

// UpdateGoods 更新积分商品
func (h *PointsMallHandler) UpdateGoods(c echo.Context) error {
	schema := middleware.GetSchema(c)
	id := c.Param("id")
	var req service.UpdatePointsGoodsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code": 1, "message": "参数错误",
		})
	}
	if err := h.service.UpdateGoods(c.Request().Context(), schema, id, req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "更新失败",
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "更新成功"})
}

// DeleteGoods 删除积分商品
func (h *PointsMallHandler) DeleteGoods(c echo.Context) error {
	schema := middleware.GetSchema(c)
	id := c.Param("id")
	if err := h.service.DeleteGoods(c.Request().Context(), schema, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "删除失败",
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "删除成功"})
}

// ListExchangeRecords 兑换记录
func (h *PointsMallHandler) ListExchangeRecords(c echo.Context) error {
	schema := middleware.GetSchema(c)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	items, total, err := h.service.ListExchangeRecords(c.Request().Context(), schema, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code": 1, "message": "查询失败",
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{"items": items, "total": total},
	})
}
