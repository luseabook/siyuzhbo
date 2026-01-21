package handler

import (
	"net/http"
	"strconv"
	"time"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
)

// SpreadRebindHandler 推广关系换绑处理器
type SpreadRebindHandler struct {
	rebindService *service.SpreadRebindService
	policyService *service.CommissionPolicyService
}

// NewSpreadRebindHandler creates a new spread rebind handler
func NewSpreadRebindHandler(rebindService *service.SpreadRebindService, policyService *service.CommissionPolicyService) *SpreadRebindHandler {
	return &SpreadRebindHandler{
		rebindService: rebindService,
		policyService: policyService,
	}
}

// RebindCustomerRequest 单个客户换绑请求
type RebindCustomerRequest struct {
	NewPromoterID string `json:"new_promoter_id"`
	Remark        string `json:"remark"`
}

// BatchRebindRequest 批量换绑请求
type BatchRebindRequest struct {
	CustomerIDs   []string `json:"customer_ids"`
	NewPromoterID string   `json:"new_promoter_id"`
	Remark        string   `json:"remark"`
}

// BatchClearRequest 批量清除请求
type BatchClearRequest struct {
	CustomerIDs []string `json:"customer_ids"`
	Remark      string   `json:"remark"`
}

// RebindPromoterParentRequest 推广员换绑上级请求
type RebindPromoterParentRequest struct {
	NewParentID string `json:"new_parent_id"`
	Remark      string `json:"remark"`
}

// RebindCustomer 单个客户换绑
// POST /distribution/customers/:id/rebind
func (h *SpreadRebindHandler) RebindCustomer(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	customerID := c.Param("id")

	var req RebindCustomerRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.NewPromoterID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "请选择新推广员",
		})
	}

	// 获取当前操作员信息
	operatorID := middleware.GetUserID(c)
	operatorName := middleware.GetOperatorName(c)

	err := h.rebindService.RebindCustomer(c.Request().Context(), tenantID, customerID, req.NewPromoterID, operatorID, operatorName, req.Remark)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "换绑成功",
	})
}

// BatchRebindCustomers 批量客户换绑
// POST /distribution/customers/batch-rebind
func (h *SpreadRebindHandler) BatchRebindCustomers(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	var req BatchRebindRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if len(req.CustomerIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "请选择要换绑的客户",
		})
	}

	if req.NewPromoterID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "请选择新推广员",
		})
	}

	operatorID := middleware.GetUserID(c)
	operatorName := middleware.GetOperatorName(c)

	count, err := h.rebindService.BatchRebindCustomers(c.Request().Context(), tenantID, req.CustomerIDs, req.NewPromoterID, operatorID, operatorName, req.Remark)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "批量换绑成功",
		"data": map[string]interface{}{
			"affected_count": count,
		},
	})
}

// ClearCustomerBinding 清除单个客户绑定
// POST /distribution/customers/:id/clear
func (h *SpreadRebindHandler) ClearCustomerBinding(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	customerID := c.Param("id")

	var req struct {
		Remark string `json:"remark"`
	}
	c.Bind(&req)

	operatorID := middleware.GetUserID(c)
	operatorName := middleware.GetOperatorName(c)

	err := h.rebindService.ClearCustomerBinding(c.Request().Context(), tenantID, customerID, operatorID, operatorName, req.Remark)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "清除绑定成功",
	})
}

// BatchClearCustomerBindings 批量清除客户绑定
// POST /distribution/customers/batch-clear
func (h *SpreadRebindHandler) BatchClearCustomerBindings(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	var req BatchClearRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if len(req.CustomerIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "请选择要清除绑定的客户",
		})
	}

	operatorID := middleware.GetUserID(c)
	operatorName := middleware.GetOperatorName(c)

	count, err := h.rebindService.BatchClearCustomerBindings(c.Request().Context(), tenantID, req.CustomerIDs, operatorID, operatorName, req.Remark)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "批量清除绑定成功",
		"data": map[string]interface{}{
			"affected_count": count,
		},
	})
}

// RebindPromoterParent 推广员换绑上级
// PUT /distribution/promoters/:id/parent
func (h *SpreadRebindHandler) RebindPromoterParent(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	promoterID := c.Param("id")

	var req RebindPromoterParentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.NewParentID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "请选择新上级",
		})
	}

	operatorID := middleware.GetUserID(c)
	operatorName := middleware.GetOperatorName(c)

	err := h.rebindService.RebindPromoterParent(c.Request().Context(), tenantID, promoterID, req.NewParentID, operatorID, operatorName, req.Remark)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "换绑上级成功",
	})
}

// ClearPromoterParent 清除推广员上级
// DELETE /distribution/promoters/:id/parent
func (h *SpreadRebindHandler) ClearPromoterParent(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	promoterID := c.Param("id")

	var req struct {
		Remark string `json:"remark"`
	}
	c.Bind(&req)

	operatorID := middleware.GetUserID(c)
	operatorName := middleware.GetOperatorName(c)

	err := h.rebindService.ClearPromoterParent(c.Request().Context(), tenantID, promoterID, operatorID, operatorName, req.Remark)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "清除上级成功",
	})
}

// GetSpreadCustomers 获取推广客户列表
// GET /distribution/spread-customers
func (h *SpreadRebindHandler) GetSpreadCustomers(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	keyword := c.QueryParam("keyword")
	promoterID := c.QueryParam("promoter_id")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	var startTime, endTime *time.Time
	if st := c.QueryParam("start_time"); st != "" {
		if t, err := time.Parse("2006-01-02", st); err == nil {
			startTime = &t
		}
	}
	if et := c.QueryParam("end_time"); et != "" {
		if t, err := time.Parse("2006-01-02", et); err == nil {
			t = t.Add(24*time.Hour - time.Second)
			endTime = &t
		}
	}

	list, total, err := h.rebindService.GetSpreadCustomerList(c.Request().Context(), tenantID, keyword, promoterID, startTime, endTime, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data": map[string]interface{}{
			"list":  list,
			"total": total,
		},
	})
}

// GetRebindLogs 获取换绑日志
// GET /distribution/rebind-logs
func (h *SpreadRebindHandler) GetRebindLogs(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	opType := c.QueryParam("operation_type")
	operatorID := c.QueryParam("operator_id")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	var startTime, endTime *time.Time
	if st := c.QueryParam("start_time"); st != "" {
		if t, err := time.Parse("2006-01-02", st); err == nil {
			startTime = &t
		}
	}
	if et := c.QueryParam("end_time"); et != "" {
		if t, err := time.Parse("2006-01-02", et); err == nil {
			t = t.Add(24*time.Hour - time.Second)
			endTime = &t
		}
	}

	list, total, err := h.rebindService.GetRebindLogs(c.Request().Context(), tenantID, opType, operatorID, startTime, endTime, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data": map[string]interface{}{
			"list":  list,
			"total": total,
		},
	})
}

// ExportRebindLogs 导出换绑日志
// POST /distribution/rebind-logs/export
// Requirements 6.3: Export rebind logs to Excel
func (h *SpreadRebindHandler) ExportRebindLogs(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	var req struct {
		OperationType string `json:"operation_type"`
		OperatorID    string `json:"operator_id"`
		StartTime     string `json:"start_time"`
		EndTime       string `json:"end_time"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	var startTime, endTime *time.Time
	if req.StartTime != "" {
		if t, err := time.Parse("2006-01-02", req.StartTime); err == nil {
			startTime = &t
		}
	}
	if req.EndTime != "" {
		if t, err := time.Parse("2006-01-02", req.EndTime); err == nil {
			t = t.Add(24*time.Hour - time.Second)
			endTime = &t
		}
	}

	rows, err := h.rebindService.ExportLogs(c.Request().Context(), tenantID, req.OperationType, req.OperatorID, startTime, endTime)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	// Return as JSON with column headers for client-side Excel generation
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data": map[string]interface{}{
			"total": len(rows),
			"rows":  rows,
			"columns": []string{
				"操作时间", "操作人", "操作类型", "原推广员", "新推广员", "影响人数", "受影响用户ID", "备注",
			},
		},
	})
}
