package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"live-commerce-tenant/internal/tenant/service"
)

// StockHandler 库存处理器
type StockHandler struct {
	stockService *service.StockService
}

// NewStockHandler 创建库存处理器
func NewStockHandler(stockService *service.StockService) *StockHandler {
	return &StockHandler{stockService: stockService}
}

// LockStockRequest 锁定库存请求
type LockStockRequest struct {
	ProductID     string `json:"product_id" validate:"required"`
	SkuID         string `json:"sku_id"`
	MemberID      string `json:"member_id" validate:"required"`
	OrderID       string `json:"order_id" validate:"required"`
	Quantity      int    `json:"quantity" validate:"required,min=1"`
	ExpireMinutes int    `json:"expire_minutes"`
}

// LockStock 锁定库存
func (h *StockHandler) LockStock(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	var req LockStockRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	err := h.stockService.LockStock(
		c.Request().Context(),
		req.ProductID,
		req.SkuID,
		req.MemberID,
		req.OrderID,
		req.Quantity,
		req.ExpireMinutes,
	)

	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Stock locked successfully",
	})
}

// ConfirmStock 确认库存扣减
func (h *StockHandler) ConfirmStock(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	orderID := c.Param("order_id")
	if orderID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Order ID is required",
		})
	}

	err := h.stockService.ConfirmStock(c.Request().Context(), orderID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Stock confirmed successfully",
	})
}

// ReleaseStockRequest 释放库存请求
type ReleaseStockRequest struct {
	OrderID string `json:"order_id" validate:"required"`
	Reason  string `json:"reason" validate:"required"`
}

// ReleaseStock 释放库存
func (h *StockHandler) ReleaseStock(c echo.Context) error {
	if getTenantID(c) == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "tenant context not found",
		})
	}

	var req ReleaseStockRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	err := h.stockService.ReleaseStock(c.Request().Context(), req.OrderID, req.Reason)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Stock released successfully",
	})
}
