package handler

import (
	"net/http"
	"strconv"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
)

type UserPromoterHandler struct {
	service *service.UserPromoterService
}

func NewUserPromoterHandler(svc *service.UserPromoterService) *UserPromoterHandler {
	return &UserPromoterHandler{service: svc}
}

func (h *UserPromoterHandler) GetInfo(c echo.Context) error {
	userID := c.Get("user_id").(string)
	
	info, err := h.service.GetPromoterInfo(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": info,
	})
}

func (h *UserPromoterHandler) GetCommissionList(c echo.Context) error {
	userID := c.Get("user_id").(string)
	status := c.QueryParam("status")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	records, total, err := h.service.GetCommissionList(c.Request().Context(), userID, status, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  records,
			"total": total,
		},
	})
}

func (h *UserPromoterHandler) GetTeamList(c echo.Context) error {
	userID := c.Get("user_id").(string)
	level, _ := strconv.Atoi(c.QueryParam("level"))
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))
	if level <= 0 {
		level = 1
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	members, total, err := h.service.GetTeamList(c.Request().Context(), userID, level, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  members,
			"total": total,
			"level": level,
		},
	})
}

func (h *UserPromoterHandler) ApplyWithdraw(c echo.Context) error {
	userID := c.Get("user_id").(string)
	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "invalid params"})
	}
	
	amount := decimal.NewFromFloat(req.Amount)
	record, err := h.service.ApplyWithdraw(c.Request().Context(), userID, amount)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "withdraw request submitted",
		"data":    record,
	})
}

func (h *UserPromoterHandler) GetWithdrawRecords(c echo.Context) error {
	userID := c.Get("user_id").(string)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	records, total, err := h.service.GetWithdrawRecords(c.Request().Context(), userID, page, pageSize)
	if err != nil {
		// 如果是"您还不是推广员"错误，返回空列表而不是错误
		return c.JSON(http.StatusOK, map[string]interface{}{
			"code": 0,
			"data": map[string]interface{}{
				"list":  []interface{}{},
				"total": 0,
			},
		})
	}
	
	// 确保返回空数组而不是 null
	if records == nil {
		records = []*service.WithdrawRecord{}
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  records,
			"total": total,
		},
	})
}

// Apply handles POST /user/promoter/apply - apply to become a promoter
func (h *UserPromoterHandler) Apply(c echo.Context) error {
	userID := c.Get("user_id").(string)
	var req struct {
		Name       string `json:"name"`
		Phone      string `json:"phone"`
		InviteCode string `json:"invite_code"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "invalid params"})
	}
	
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "请输入姓名"})
	}
	if req.Phone == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": "请输入手机号"})
	}
	
	result, err := h.service.ApplyPromoter(c.Request().Context(), userID, req.Name, req.Phone, req.InviteCode)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "申请已提交",
		"data":    result,
	})
}

// GetConfig handles GET /public/distribution/config - get distribution config
func (h *UserPromoterHandler) GetConfig(c echo.Context) error {
	config, err := h.service.GetDistributionConfig(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": config,
	})
}

// GetUserBasicInfo handles GET /user/promoter/user-info - get user basic info for apply form
func (h *UserPromoterHandler) GetUserBasicInfo(c echo.Context) error {
	userID := c.Get("user_id").(string)
	
	info, err := h.service.GetUserBasicInfo(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": info,
	})
}

// GenerateInviteCode handles POST /user/promoter/invite-code - generate invite code
func (h *UserPromoterHandler) GenerateInviteCode(c echo.Context) error {
	userID := c.Get("user_id").(string)
	
	code, err := h.service.GenerateInviteCode(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 1, "message": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]string{
			"invite_code": code,
		},
	})
}
