package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// FinanceHandler handles finance-related requests
type FinanceHandler struct {
	service *service.FinanceService
}

// NewFinanceHandler creates a new finance handler
func NewFinanceHandler(svc *service.FinanceService) *FinanceHandler {
	return &FinanceHandler{service: svc}
}

// GetCapitalFlowList returns a list of capital flows
// GET /api/v1/operator/finance/capital-flows
func (h *FinanceHandler) GetCapitalFlowList(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	filter := service.CapitalFlowFilter{
		Type:        c.QueryParam("type"),
		TradingType: c.QueryParam("trading_type"),
		Keyword:     c.QueryParam("keyword"),
		OrderNo:     c.QueryParam("order_no"),
		StartDate:   c.QueryParam("start_date"),
		EndDate:     c.QueryParam("end_date"),
	}
	filter.Page, _ = strconv.Atoi(c.QueryParam("page"))
	filter.PageSize, _ = strconv.Atoi(c.QueryParam("page_size"))

	result, err := h.service.GetCapitalFlowList(c.Request().Context(), tenantSchema, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get capital flows: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": result,
	})
}

// GetCapitalFlowStatistics returns capital flow statistics
// GET /api/v1/operator/finance/capital-flows/statistics
func (h *FinanceHandler) GetCapitalFlowStatistics(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	stats, err := h.service.GetCapitalFlowStatistics(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get statistics: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}


// GetCommissionList returns a list of commissions
// GET /api/v1/operator/finance/commissions
func (h *FinanceHandler) GetCommissionList(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	filter := service.CommissionFilter{
		PromoterID: c.QueryParam("promoter_id"),
		OrderID:    c.QueryParam("order_id"),
		OrderNo:    c.QueryParam("order_no"),
		Status:     c.QueryParam("status"),
		StartDate:  c.QueryParam("start_date"),
		EndDate:    c.QueryParam("end_date"),
	}
	filter.Page, _ = strconv.Atoi(c.QueryParam("page"))
	filter.PageSize, _ = strconv.Atoi(c.QueryParam("page_size"))
	filter.Level, _ = strconv.Atoi(c.QueryParam("level"))

	result, err := h.service.GetCommissionList(c.Request().Context(), tenantSchema, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get commissions: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": result,
	})
}

// GetCommissionStatistics returns commission statistics
// GET /api/v1/operator/finance/commissions/statistics
func (h *FinanceHandler) GetCommissionStatistics(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	promoterID := c.QueryParam("promoter_id")

	stats, err := h.service.GetCommissionStatistics(c.Request().Context(), tenantSchema, promoterID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get statistics: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}

// SettleCommission settles a commission
// POST /api/v1/operator/finance/commissions/:id/settle
func (h *FinanceHandler) SettleCommission(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	err := h.service.SettleCommission(c.Request().Context(), tenantSchema, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "结算成功",
	})
}

// BatchSettleCommissions settles multiple commissions
// POST /api/v1/operator/finance/commissions/batch-settle
func (h *FinanceHandler) BatchSettleCommissions(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	var req struct {
		IDs []string `json:"ids"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid request",
		})
	}

	successCount, failedCount, failedIDs, totalAmount := h.service.BatchSettleCommissions(c.Request().Context(), tenantSchema, req.IDs)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"success_count": successCount,
			"failed_count":  failedCount,
			"failed_ids":    failedIDs,
			"total_amount":  totalAmount,
		},
	})
}


// GetWithdrawList returns a list of withdraws
// GET /api/v1/operator/finance/withdraws
func (h *FinanceHandler) GetWithdrawList(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	filter := service.WithdrawFilter{
		PromoterID: c.QueryParam("promoter_id"),
		Status:     c.QueryParam("status"),
		Keyword:    c.QueryParam("keyword"),
		StartDate:  c.QueryParam("start_date"),
		EndDate:    c.QueryParam("end_date"),
	}
	filter.Page, _ = strconv.Atoi(c.QueryParam("page"))
	filter.PageSize, _ = strconv.Atoi(c.QueryParam("page_size"))

	result, err := h.service.GetWithdrawList(c.Request().Context(), tenantSchema, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get withdraws: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": result,
	})
}

// GetWithdrawStatistics returns withdraw statistics
// GET /api/v1/operator/finance/withdraws/statistics
func (h *FinanceHandler) GetWithdrawStatistics(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)

	stats, err := h.service.GetWithdrawStatistics(c.Request().Context(), tenantSchema)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": "failed to get statistics: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": stats,
	})
}

// ApproveWithdraw approves a withdraw request
// POST /api/v1/operator/finance/withdraws/:id/approve
func (h *FinanceHandler) ApproveWithdraw(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")
	operatorID := middleware.GetOperatorID(c)

	var req struct {
		Remark string `json:"remark"`
	}
	c.Bind(&req)

	err := h.service.ApproveWithdraw(c.Request().Context(), tenantSchema, id, operatorID, req.Remark)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "审核通过",
	})
}

// RejectWithdraw rejects a withdraw request
// POST /api/v1/operator/finance/withdraws/:id/reject
func (h *FinanceHandler) RejectWithdraw(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")
	operatorID := middleware.GetOperatorID(c)

	var req struct {
		RejectReason string `json:"reject_reason"`
	}
	if err := c.Bind(&req); err != nil || req.RejectReason == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "请填写拒绝原因",
		})
	}

	err := h.service.RejectWithdraw(c.Request().Context(), tenantSchema, id, operatorID, req.RejectReason)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "已拒绝",
	})
}

// PayWithdraw marks a withdraw as paid
// POST /api/v1/operator/finance/withdraws/:id/pay
func (h *FinanceHandler) PayWithdraw(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	id := c.Param("id")

	var req struct {
		PaymentProof string `json:"payment_proof"`
	}
	c.Bind(&req)

	err := h.service.PayWithdraw(c.Request().Context(), tenantSchema, id, req.PaymentProof)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "打款成功",
	})
}

// BatchApproveWithdraws approves multiple withdraws
// POST /api/v1/operator/finance/withdraws/batch-approve
func (h *FinanceHandler) BatchApproveWithdraws(c echo.Context) error {
	tenantSchema := middleware.GetSchema(c)
	operatorID := middleware.GetOperatorID(c)

	var req struct {
		IDs []string `json:"ids"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid request",
		})
	}

	successCount, failedCount, failedIDs, totalAmount := h.service.BatchApproveWithdraws(c.Request().Context(), tenantSchema, req.IDs, operatorID)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"success_count": successCount,
			"failed_count":  failedCount,
			"failed_ids":    failedIDs,
			"total_amount":  totalAmount,
		},
	})
}
