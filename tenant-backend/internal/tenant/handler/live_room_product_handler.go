package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"live-commerce-tenant/internal/tenant/service"
)

// LiveRoomProductHandler 直播间商品处理器
type LiveRoomProductHandler struct {
	roomProductService *service.RoomProductServiceV2
}

// NewLiveRoomProductHandler 创建直播间商品处理器
func NewLiveRoomProductHandler(roomProductService *service.RoomProductServiceV2) *LiveRoomProductHandler {
	return &LiveRoomProductHandler{roomProductService: roomProductService}
}

// AddProductRequest 添加商品请求
type AddProductRequest struct {
	ProductID  string `json:"product_id" validate:"required"`
	SortOrder  int    `json:"sort_order"`
	IsFeatured bool   `json:"is_featured"`
}

// AddProduct 添加商品到直播间
func (h *LiveRoomProductHandler) AddProduct(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	roomID := c.Param("room_id")
	if roomID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Room ID is required",
		})
	}

	var req AddProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	err := h.roomProductService.AddProductToRoom(
		c.Request().Context(),
		roomID,
		req.ProductID,
		req.SortOrder,
		req.IsFeatured,
	)

	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Product added successfully",
	})
}

// RemoveProduct 从直播间移除商品
func (h *LiveRoomProductHandler) RemoveProduct(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	roomID := c.Param("room_id")
	productID := c.Param("product_id")

	if roomID == "" || productID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Room ID and Product ID are required",
		})
	}

	err := h.roomProductService.RemoveProductFromRoom(c.Request().Context(), roomID, productID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Product removed successfully",
	})
}

// GetProducts 获取直播间商品列表
func (h *LiveRoomProductHandler) GetProducts(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	roomID := c.Param("room_id")
	if roomID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Room ID is required",
		})
	}

	products, err := h.roomProductService.GetRoomProducts(c.Request().Context(), roomID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": products,
	})
}

// StartExplaining 开始讲解商品
func (h *LiveRoomProductHandler) StartExplaining(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	roomID := c.Param("room_id")
	productID := c.Param("product_id")

	if roomID == "" || productID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Room ID and Product ID are required",
		})
	}

	err := h.roomProductService.StartExplaining(c.Request().Context(), roomID, productID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Started explaining product",
	})
}

// StopExplaining 停止讲解商品
func (h *LiveRoomProductHandler) StopExplaining(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	roomID := c.Param("room_id")
	if roomID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Room ID is required",
		})
	}

	err := h.roomProductService.StopExplaining(c.Request().Context(), roomID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Stopped explaining product",
	})
}

// GetCurrentExplaining 获取当前正在讲解的商品
func (h *LiveRoomProductHandler) GetCurrentExplaining(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	roomID := c.Param("room_id")
	if roomID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Room ID is required",
		})
	}

	product, err := h.roomProductService.GetCurrentExplaining(c.Request().Context(), roomID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": product,
	})
}

// GetExplainLogs 获取商品讲解记录（用于回放跳转）
func (h *LiveRoomProductHandler) GetExplainLogs(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	roomID := c.Param("room_id")
	if roomID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Room ID is required",
		})
	}

	logs, err := h.roomProductService.GetExplainLogs(c.Request().Context(), roomID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": logs,
	})
}

// RecordClick 记录商品点击
func (h *LiveRoomProductHandler) RecordClick(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	roomID := c.Param("room_id")
	productID := c.Param("product_id")

	if roomID == "" || productID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Room ID and Product ID are required",
		})
	}

	err := h.roomProductService.RecordProductClick(c.Request().Context(), roomID, productID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Click recorded",
	})
}
