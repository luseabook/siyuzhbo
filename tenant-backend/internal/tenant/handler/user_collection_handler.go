package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

type UserCollectionHandler struct {
	service *service.UserCollectionService
}

func NewUserCollectionHandler(svc *service.UserCollectionService) *UserCollectionHandler {
	return &UserCollectionHandler{service: svc}
}

func (h *UserCollectionHandler) List(c echo.Context) error {
	userID := c.Get("user_id").(string)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	collections, total, err := h.service.List(c.Request().Context(), userID, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  collections,
			"total": total,
		},
	})
}

func (h *UserCollectionHandler) Add(c echo.Context) error {
	userID := c.Get("user_id").(string)
	var req struct {
		ProductID string `json:"productId"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "参数错误"})
	}
	
	collection, err := h.service.Add(c.Request().Context(), userID, req.ProductID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "收藏成功",
		"data":    collection,
	})
}

func (h *UserCollectionHandler) Remove(c echo.Context) error {
	userID := c.Get("user_id").(string)
	collectionID := c.Param("id")
	
	err := h.service.Remove(c.Request().Context(), userID, collectionID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "取消收藏成功",
	})
}

func (h *UserCollectionHandler) Check(c echo.Context) error {
	userID := c.Get("user_id").(string)
	productID := c.QueryParam("productId")
	
	isCollected, err := h.service.IsCollected(c.Request().Context(), userID, productID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"isCollected": isCollected,
		},
	})
}
