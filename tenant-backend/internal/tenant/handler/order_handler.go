package handler

import (
	"net/http"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// OrderHandler handles order HTTP requests
type OrderHandler struct {
	service *service.OrderService
}

// NewOrderHandler creates a new OrderHandler
func NewOrderHandler(service *service.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

// List handles GET /orders - list orders with pagination
// Requirements 10.1, 10.2: Filter and search orders
func (h *OrderHandler) List(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	filter := &models.OrderFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid filter parameters"})
	}

	result, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		// 返回详细错误信息用于调试
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error":     err.Error(),
			"tenant_id": tenantID,
		})
	}

	return c.JSON(http.StatusOK, result)
}

// GetByID handles GET /orders/:id - get order by ID
// Requirements 10.3: View order details
func (h *OrderHandler) GetByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")

	order, err := h.service.GetByID(c.Request().Context(), tenantID, id)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, order)
}

// Create handles POST /orders - create a new order
// Requirements 32.1, 32.2, 32.3: Create order with items, address, and coupon
func (h *OrderHandler) Create(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)

	req := &models.CreateOrderRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if len(req.Items) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order must have at least one item"})
	}

	result, err := h.service.Create(c.Request().Context(), tenantID, memberID, req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, result)
}

// Ship handles POST /orders/:id/ship - ship an order
// Requirements 10.4: Ship order with logistics info
func (h *OrderHandler) Ship(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	req := &models.ShipOrderRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if !req.NoLogistics && (req.ExpressCompany == "" || req.ExpressNo == "") {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Express company and tracking number are required"})
	}

	if err := h.service.Ship(c.Request().Context(), tenantID, orderID, operator, req); err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		if err == service.ErrInvalidOrderStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order cannot be shipped in current status"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Order shipped successfully"})
}

// BatchShip handles POST /orders/batch/ship - batch ship orders
// Requirements 10.5: Batch ship orders
func (h *OrderHandler) BatchShip(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operator := middleware.GetOperatorName(c)

	req := &models.BatchShipOrderRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if len(req.Orders) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "No orders to ship"})
	}

	success, failed, err := h.service.BatchShip(c.Request().Context(), tenantID, operator, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": success,
		"failed":  failed,
		"message": "Batch ship completed",
	})
}

// Complete handles POST /orders/:id/complete - mark order as completed
func (h *OrderHandler) Complete(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	if err := h.service.Complete(c.Request().Context(), tenantID, orderID, operator); err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		if err == service.ErrInvalidOrderStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order cannot be completed in current status"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Order completed successfully"})
}

// Cancel handles POST /orders/:id/cancel - cancel an order
func (h *OrderHandler) Cancel(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := h.service.Cancel(c.Request().Context(), tenantID, orderID, operator, req.Reason); err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		if err == service.ErrInvalidOrderStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order cannot be cancelled in current status"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Order cancelled successfully"})
}


// UpdateReceiver handles PUT /orders/:id/receiver - update receiver info
// Requirements 10.10: Update receiver info before shipping
func (h *OrderHandler) UpdateReceiver(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")

	req := &models.UpdateReceiverRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := h.service.UpdateReceiver(c.Request().Context(), tenantID, orderID, req); err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		if err == service.ErrInvalidOrderStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cannot update receiver info after shipping"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Receiver info updated successfully"})
}

// UpdateSellerRemark handles PUT /orders/:id/remark - update seller remark
// Requirements 10.22: Add seller remark
func (h *OrderHandler) UpdateSellerRemark(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")

	req := &models.UpdateSellerRemarkRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := h.service.UpdateSellerRemark(c.Request().Context(), tenantID, orderID, req.SellerRemark); err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Seller remark updated successfully"})
}

// GetStatistics handles GET /orders/statistics - get order statistics
// Requirements 10.29: Order count by status
func (h *OrderHandler) GetStatistics(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	stats, err := h.service.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, stats)
}

// GetStatusLogs handles GET /orders/:id/logs - get order status logs
// Requirements 10.32: View order status change history
func (h *OrderHandler) GetStatusLogs(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")

	logs, err := h.service.GetStatusLogs(c.Request().Context(), tenantID, orderID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, logs)
}

// Export handles POST /orders/export - export orders with commission data
// Requirements 10.25: Export orders to Excel
// Requirements 5.1, 5.2, 5.3: Include commission information
func (h *OrderHandler) Export(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	filter := &models.OrderExportFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid filter parameters"})
	}

	// Use ExportOrders which includes commission data
	rows, err := h.service.ExportOrders(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Return orders with commission data as JSON
	return c.JSON(http.StatusOK, map[string]interface{}{
		"total": len(rows),
		"data":  rows,
	})
}

// UserList handles GET /user/orders - list user's orders
func (h *OrderHandler) UserList(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)

	filter := &models.OrderFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid filter parameters"})
	}
	filter.MemberID = memberID

	result, err := h.service.List(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// UserGetByID handles GET /user/orders/:id - get user's order by ID
func (h *OrderHandler) UserGetByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	orderID := c.Param("id")

	order, err := h.service.GetByID(c.Request().Context(), tenantID, orderID)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Verify order belongs to user
	if order.MemberID != memberID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	return c.JSON(http.StatusOK, order)
}

// UserCreate handles POST /user/orders - create order for user
func (h *OrderHandler) UserCreate(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)

	req := &models.CreateOrderRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if len(req.Items) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order must have at least one item"})
	}

	result, err := h.service.Create(c.Request().Context(), tenantID, memberID, req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, result)
}

// UserConfirm handles POST /user/orders/:id/confirm - user confirms receipt
func (h *OrderHandler) UserConfirm(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	orderID := c.Param("id")

	// Verify order belongs to user
	order, err := h.service.GetByID(c.Request().Context(), tenantID, orderID)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	if order.MemberID != memberID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	if err := h.service.Complete(c.Request().Context(), tenantID, orderID, "user"); err != nil {
		if err == service.ErrInvalidOrderStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order cannot be confirmed in current status"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Order confirmed successfully"})
}


// SplitShip handles POST /orders/:id/split-ship - split ship an order
// Requirements 10.6: Split order into multiple packages
func (h *OrderHandler) SplitShip(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	req := &models.SplitShipRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if len(req.Packages) < 2 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Split ship requires at least 2 packages"})
	}

	if err := h.service.SplitShip(c.Request().Context(), tenantID, orderID, operator, req); err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		if err == service.ErrInvalidOrderStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order cannot be shipped in current status"})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Order split shipped successfully"})
}

// MergeShip handles POST /orders/merge-ship - merge ship multiple orders
// Requirements 10.7: Merge multiple orders into one package
func (h *OrderHandler) MergeShip(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operator := middleware.GetOperatorName(c)

	req := &models.MergeShipRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if len(req.OrderIDs) < 2 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Merge ship requires at least 2 orders"})
	}

	if req.ExpressCompany == "" || req.ExpressNo == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Express company and tracking number are required"})
	}

	if err := h.service.MergeShip(c.Request().Context(), tenantID, operator, req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Orders merge shipped successfully"})
}

// GetShipments handles GET /orders/:id/shipments - get order shipments
func (h *OrderHandler) GetShipments(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")

	shipments, err := h.service.GetShipments(c.Request().Context(), tenantID, orderID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, shipments)
}

// AddShipment handles POST /orders/:id/shipments - add a shipment to an order
// Supports adding multiple packages to a single order
func (h *OrderHandler) AddShipment(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	req := &models.AddShipmentRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.ExpressCompany == "" || req.ExpressNo == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "快递公司和运单号不能为空"})
	}

	shipment, err := h.service.AddShipment(c.Request().Context(), tenantID, orderID, operator, req)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "订单不存在"})
		}
		if err == service.ErrInvalidOrderStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "当前订单状态不允许添加包裹"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, shipment)
}


// ExportExcel handles POST /orders/export/excel - export orders to Excel format
// Requirements 10.25: Export orders to Excel
func (h *OrderHandler) ExportExcel(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	filter := &models.OrderExportFilter{}
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid filter parameters"})
	}

	rows, err := h.service.ExportOrders(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Return as JSON (actual Excel generation would be done client-side or with a library)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"total": len(rows),
		"rows":  rows,
		"columns": []string{
			"订单号", "状态", "会员昵称", "会员手机", "收件人", "收件电话", "收件地址",
			"商品信息", "商品金额", "运费", "优惠金额", "实付金额", "支付方式",
			"支付时间", "发货时间", "快递公司", "快递单号", "买家备注", "商家备注", "下单时间",
		},
	})
}

// GetPrintData handles GET /orders/:id/print - get print data for an order
// Requirements 10.23, 10.24: Print order receipt and shipping label
func (h *OrderHandler) GetPrintData(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")
	printType := c.QueryParam("type")
	if printType == "" {
		printType = "receipt"
	}

	printData, err := h.service.GetPrintData(c.Request().Context(), tenantID, orderID, printType)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, printData)
}

// BatchPrint handles POST /orders/batch/print - batch get print data
// Requirements 10.33: Batch print orders
func (h *OrderHandler) BatchPrint(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	req := &models.BatchPrintRequest{}
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if len(req.OrderIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "No orders to print"})
	}

	if req.PrintType == "" {
		req.PrintType = "receipt"
	}

	printDataList, err := h.service.BatchGetPrintData(c.Request().Context(), tenantID, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"total": len(printDataList),
		"data":  printDataList,
	})
}

// GetPendingShipmentOrders handles GET /orders/batch/pending - get pending shipment orders
// Requirements 10.5: Get orders ready for batch shipment
func (h *OrderHandler) GetPendingShipmentOrders(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	orders, err := h.service.GetPendingShipmentOrders(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, orders)
}


// UserCancel handles POST /user/orders/:id/cancel - user cancels an order
func (h *OrderHandler) UserCancel(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	orderID := c.Param("id")

	// Verify order belongs to user
	order, err := h.service.GetByID(c.Request().Context(), tenantID, orderID)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	if order.MemberID != memberID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	var req struct {
		Reason string `json:"reason"`
	}
	c.Bind(&req)

	if err := h.service.Cancel(c.Request().Context(), tenantID, orderID, "user", req.Reason); err != nil {
		if err == service.ErrInvalidOrderStatus {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Order cannot be cancelled in current status"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Order cancelled successfully"})
}

// UserGetCounts handles GET /user/orders/counts - get order counts by status
func (h *OrderHandler) UserGetCounts(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)

	counts, err := h.service.GetUserOrderCounts(c.Request().Context(), tenantID, memberID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, counts)
}

// UserDelete handles DELETE /user/orders/:id - user deletes an order (soft delete)
func (h *OrderHandler) UserDelete(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	memberID := middleware.GetUserID(c)
	orderID := c.Param("id")

	// Verify order belongs to user
	order, err := h.service.GetByID(c.Request().Context(), tenantID, orderID)
	if err != nil {
		if err == service.ErrOrderNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Order not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	if order.MemberID != memberID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	// Only allow deleting cancelled or completed orders
	if order.Status != "cancelled" && order.Status != "completed" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Only cancelled or completed orders can be deleted"})
	}

	if err := h.service.UserDelete(c.Request().Context(), tenantID, orderID, memberID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Order deleted successfully"})
}

// PartialRefund handles POST /orders/:id/partial-refund - create partial refund for an order
// Requirements: Operator can initiate partial refund for paid/shipped/completed orders
func (h *OrderHandler) PartialRefund(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	orderID := c.Param("id")
	operator := middleware.GetOperatorName(c)

	var req struct {
		Amount      float64 `json:"amount"`
		Reason      string  `json:"reason"`
		Description string  `json:"description"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.Amount <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Refund amount must be greater than 0"})
	}

	if req.Reason == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Refund reason is required"})
	}

	result, err := h.service.PartialRefund(c.Request().Context(), tenantID, orderID, req.Amount, req.Reason, req.Description, operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}
