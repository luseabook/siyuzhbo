package handler

import (
	"net/http"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

type UserCartHandler struct {
	service *service.UserCartService
}

func NewUserCartHandler(svc *service.UserCartService) *UserCartHandler {
	return &UserCartHandler{service: svc}
}

func (h *UserCartHandler) List(c echo.Context) error {
	userID := c.Get("user_id").(string)
	summary, err := h.service.List(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": summary,
	})
}

func (h *UserCartHandler) Add(c echo.Context) error {
	userID := c.Get("user_id").(string)
	var req service.AddToCartRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"})
	}
	
	// 处理空字符串 sku_id，转为 nil
	if req.SkuID != nil && *req.SkuID == "" {
		req.SkuID = nil
	}
	
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	
	item, err := h.service.Add(c.Request().Context(), userID, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "添加成功",
		"data":    item,
	})
}

func (h *UserCartHandler) Update(c echo.Context) error {
	userID := c.Get("user_id").(string)
	itemID := c.Param("id")
	
	var req service.UpdateCartRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"})
	}
	
	err := h.service.Update(c.Request().Context(), userID, itemID, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "更新成功",
	})
}

func (h *UserCartHandler) Delete(c echo.Context) error {
	userID := c.Get("user_id").(string)
	itemID := c.Param("id")
	
	err := h.service.Delete(c.Request().Context(), userID, itemID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "删除成功",
	})
}

func (h *UserCartHandler) Clear(c echo.Context) error {
	userID := c.Get("user_id").(string)
	
	err := h.service.Clear(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "清空成功",
	})
}

func (h *UserCartHandler) SelectAll(c echo.Context) error {
	userID := c.Get("user_id").(string)
	var req struct {
		Selected bool `json:"selected"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"})
	}
	
	err := h.service.SelectAll(c.Request().Context(), userID, req.Selected)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "操作成功",
	})
}

// Count returns the total number of items in the cart
func (h *UserCartHandler) Count(c echo.Context) error {
	userID := c.Get("user_id").(string)
	count, err := h.service.Count(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"count": count,
		},
	})
}
