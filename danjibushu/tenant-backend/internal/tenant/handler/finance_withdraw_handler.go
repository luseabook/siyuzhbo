package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// FinanceWithdrawHandler 财务提现处理器
type FinanceWithdrawHandler struct {
	withdrawService *service.FinanceWithdrawService
}

// NewFinanceWithdrawHandler creates a new finance withdraw handler
func NewFinanceWithdrawHandler(withdrawService *service.FinanceWithdrawService) *FinanceWithdrawHandler {
	return &FinanceWithdrawHandler{withdrawService: withdrawService}
}

// GetWithdrawList 获取提现列表
// GET /finance/withdraws
func (h *FinanceWithdrawHandler) GetWithdrawList(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	status := c.QueryParam("status")
	keyword := c.QueryParam("keyword")
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	list, total, stats, err := h.withdrawService.GetWithdrawList(c.Request().Context(), tenantID, status, keyword, startDate, endDate, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"list":    list,
		"total":   total,
		"stats":   stats,
	})
}

// GetWithdrawByID 获取提现详情
// GET /finance/withdraws/:id
func (h *FinanceWithdrawHandler) GetWithdrawByID(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")

	withdraw, err := h.withdrawService.GetWithdrawByID(c.Request().Context(), tenantID, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"code":    404,
			"message": "提现记录不存在",
		})
	}

	return c.JSON(http.StatusOK, withdraw)
}


// ApproveWithdraw 审核通过提现
// POST /finance/withdraws/:id/approve
func (h *FinanceWithdrawHandler) ApproveWithdraw(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	operatorID := middleware.GetUserID(c)

	var req struct {
		Remark string `json:"remark"`
	}
	c.Bind(&req)

	err := h.withdrawService.ApproveWithdraw(c.Request().Context(), tenantID, id, operatorID, req.Remark)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "审核通过",
	})
}

// RejectWithdraw 拒绝提现
// POST /finance/withdraws/:id/reject
func (h *FinanceWithdrawHandler) RejectWithdraw(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	operatorID := middleware.GetUserID(c)

	var req struct {
		RejectReason string `json:"reject_reason"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.RejectReason == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "请填写拒绝原因",
		})
	}

	err := h.withdrawService.RejectWithdraw(c.Request().Context(), tenantID, id, operatorID, req.RejectReason)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "已拒绝",
	})
}

// PayWithdraw 确认打款
// POST /finance/withdraws/:id/pay
func (h *FinanceWithdrawHandler) PayWithdraw(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Param("id")
	operatorID := middleware.GetUserID(c)

	var req struct {
		PaymentProof string `json:"payment_proof"`
	}
	c.Bind(&req)

	err := h.withdrawService.PayWithdraw(c.Request().Context(), tenantID, id, operatorID, req.PaymentProof)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "打款成功",
	})
}

// BatchApproveWithdraws 批量审核通过
// POST /finance/withdraws/batch-approve
func (h *FinanceWithdrawHandler) BatchApproveWithdraws(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	operatorID := middleware.GetUserID(c)

	var req struct {
		IDs []string `json:"ids"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if len(req.IDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "请选择要审核的记录",
		})
	}

	successCount, failedCount, failedIDs, totalAmount := h.withdrawService.BatchApprove(c.Request().Context(), tenantID, req.IDs, operatorID)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":          0,
		"message":       "批量审核完成",
		"success_count": successCount,
		"failed_count":  failedCount,
		"failed_ids":    failedIDs,
		"total_amount":  totalAmount,
	})
}

// GetWithdrawStatistics 获取提现统计
// GET /finance/withdraws/statistics
func (h *FinanceWithdrawHandler) GetWithdrawStatistics(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	stats, err := h.withdrawService.GetStatistics(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, stats)
}

// ExportWithdraws 导出提现记录
// GET /finance/withdraws/export
func (h *FinanceWithdrawHandler) ExportWithdraws(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	status := c.QueryParam("status")
	keyword := c.QueryParam("keyword")
	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")

	data, err := h.withdrawService.ExportWithdraws(c.Request().Context(), tenantID, status, keyword, startDate, endDate)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    data,
	})
}
