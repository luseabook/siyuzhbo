package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/middleware"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
)

// CommissionPolicyHandler 分佣政策处理器
type CommissionPolicyHandler struct {
	policyService *service.CommissionPolicyService
}

// NewCommissionPolicyHandler creates a new commission policy handler
func NewCommissionPolicyHandler(policyService *service.CommissionPolicyService) *CommissionPolicyHandler {
	return &CommissionPolicyHandler{policyService: policyService}
}

// CreatePolicyRequest 创建政策请求
type CreatePolicyRequest struct {
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Level1Rate   float64 `json:"level1_rate"`
	Level2Rate   float64 `json:"level2_rate"`
	TeamRate     float64 `json:"team_rate"`
	DirectorRate float64 `json:"director_rate"`
	IsDefault    bool    `json:"is_default"`
}

// UpdatePolicyRequest 更新政策请求
type UpdatePolicyRequest struct {
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Level1Rate   float64 `json:"level1_rate"`
	Level2Rate   float64 `json:"level2_rate"`
	TeamRate     float64 `json:"team_rate"`
	DirectorRate float64 `json:"director_rate"`
	IsDefault    bool    `json:"is_default"`
	Status       int     `json:"status"`
}

// AssociatePolicyRequest 关联政策请求
type AssociatePolicyRequest struct {
	PolicyID string `json:"policy_id"`
}

// CreatePolicy 创建分佣政策
// POST /distribution/commission-policies
func (h *CommissionPolicyHandler) CreatePolicy(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	var req CreatePolicyRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "政策名称不能为空",
		})
	}

	serviceReq := &service.CreatePolicyRequest{
		Name:         req.Name,
		Description:  req.Description,
		Level1Rate:   decimal.NewFromFloat(req.Level1Rate),
		Level2Rate:   decimal.NewFromFloat(req.Level2Rate),
		TeamRate:     decimal.NewFromFloat(req.TeamRate),
		DirectorRate: decimal.NewFromFloat(req.DirectorRate),
		IsDefault:    req.IsDefault,
	}

	policy, err := h.policyService.CreatePolicy(c.Request().Context(), tenantID, serviceReq)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "创建成功",
		"data":    policy,
	})
}

// UpdatePolicy 更新分佣政策
// PUT /distribution/commission-policies/:id
func (h *CommissionPolicyHandler) UpdatePolicy(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	policyID := c.Param("id")

	var req UpdatePolicyRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "政策名称不能为空",
		})
	}

	serviceReq := &service.UpdatePolicyRequest{
		Name:         req.Name,
		Description:  req.Description,
		Level1Rate:   decimal.NewFromFloat(req.Level1Rate),
		Level2Rate:   decimal.NewFromFloat(req.Level2Rate),
		TeamRate:     decimal.NewFromFloat(req.TeamRate),
		DirectorRate: decimal.NewFromFloat(req.DirectorRate),
		IsDefault:    req.IsDefault,
		Status:       req.Status,
	}

	err := h.policyService.UpdatePolicy(c.Request().Context(), tenantID, policyID, serviceReq)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "更新成功",
	})
}

// DeletePolicy 删除分佣政策
// DELETE /distribution/commission-policies/:id
func (h *CommissionPolicyHandler) DeletePolicy(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	policyID := c.Param("id")

	err := h.policyService.DeletePolicy(c.Request().Context(), tenantID, policyID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "删除成功",
	})
}

// GetPolicy 获取分佣政策详情
// GET /distribution/commission-policies/:id
func (h *CommissionPolicyHandler) GetPolicy(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	policyID := c.Param("id")

	policy, err := h.policyService.GetPolicyByID(c.Request().Context(), tenantID, policyID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"code":    404,
			"message": "政策不存在",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    policy,
	})
}

// ListPolicies 获取分佣政策列表
// GET /distribution/commission-policies
func (h *CommissionPolicyHandler) ListPolicies(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	list, total, err := h.policyService.GetPolicyList(c.Request().Context(), tenantID, page, pageSize)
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

// ListAllPolicies 获取所有分佣政策（下拉选择用）
// GET /distribution/commission-policies/all
func (h *CommissionPolicyHandler) ListAllPolicies(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)

	list, err := h.policyService.GetAllPolicies(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    list,
	})
}

// SetDefaultPolicy 设置默认政策
// POST /distribution/commission-policies/:id/default
func (h *CommissionPolicyHandler) SetDefaultPolicy(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	policyID := c.Param("id")

	err := h.policyService.SetDefaultPolicy(c.Request().Context(), tenantID, policyID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "设置成功",
	})
}

// AssociatePromoterPolicy 关联推广员与政策
// POST /distribution/promoters/:id/policy
func (h *CommissionPolicyHandler) AssociatePromoterPolicy(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	promoterID := c.Param("id")

	var req AssociatePolicyRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "参数错误",
		})
	}

	if req.PolicyID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "请选择分佣政策",
		})
	}

	err := h.policyService.AssociatePromoterPolicy(c.Request().Context(), tenantID, promoterID, req.PolicyID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "关联成功",
	})
}

// GetPromoterPolicy 获取推广员的分佣政策
// GET /distribution/promoters/:id/policy
func (h *CommissionPolicyHandler) GetPromoterPolicy(c echo.Context) error {
	tenantID := middleware.GetTenantID(c)
	promoterID := c.Param("id")

	policy, err := h.policyService.GetPromoterPolicy(c.Request().Context(), tenantID, promoterID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    policy,
	})
}
