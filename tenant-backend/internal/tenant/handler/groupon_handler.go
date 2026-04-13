package handler

import (
	"net/http"
	"time"

	tenantservice "live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// GrouponHandler 拼团活动处理器
type GrouponHandler struct {
	service *tenantservice.GrouponServiceV2
}

// NewGrouponHandler 创建拼团处理器
func NewGrouponHandler(svc *tenantservice.GrouponServiceV2) *GrouponHandler {
	return &GrouponHandler{service: svc}
}

// CreateGrouponActivityRequest 创建拼团活动请求
type CreateGrouponActivityRequest struct {
	Name          string    `json:"name" validate:"required"`
	ProductID     string    `json:"product_id" validate:"required"`
	SkuID         string    `json:"sku_id"`
	GrouponPrice  float64   `json:"groupon_price" validate:"required"`
	OriginalPrice float64   `json:"original_price" validate:"required"`
	GroupSize     int       `json:"group_size" validate:"required,min=2"`
	TimeLimit     int       `json:"time_limit" validate:"required,min=1"`
	Stock         int       `json:"stock" validate:"required,min=1"`
	LimitPerUser  int       `json:"limit_per_user"`
	StartTime     time.Time `json:"start_time" validate:"required"`
	EndTime       time.Time `json:"end_time" validate:"required"`
}

// CreateGroupRequest 创建拼团请求
type CreateGroupRequest struct {
	MemberID string `json:"member_id" validate:"required"`
	OrderID  string `json:"order_id" validate:"required"`
}

// JoinGroupRequest 加入拼团请求
type JoinGroupRequest struct {
	MemberID string `json:"member_id" validate:"required"`
	OrderID  string `json:"order_id" validate:"required"`
}

// CreateActivity 创建拼团活动
func (h *GrouponHandler) CreateActivity(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	var req CreateGrouponActivityRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "Invalid request"})
	}
	if req.LimitPerUser <= 0 {
		req.LimitPerUser = 1
	}

	activity, err := h.service.CreateActivity(c.Request().Context(), tenantID, tenantservice.CreateGrouponActivityInput{
		Name:          req.Name,
		ProductID:     req.ProductID,
		SkuID:         req.SkuID,
		GrouponPrice:  req.GrouponPrice,
		OriginalPrice: req.OriginalPrice,
		GroupSize:     req.GroupSize,
		TimeLimit:     req.TimeLimit,
		Stock:         req.Stock,
		LimitPerUser:  req.LimitPerUser,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 500, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": activity})
}

// GetActivities 获取拼团活动列表
func (h *GrouponHandler) GetActivities(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	results, err := h.service.GetActivities(c.Request().Context(), tenantID, c.QueryParam("status"))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 500, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": results})
}

// GetActivityDetail 获取活动详情
func (h *GrouponHandler) GetActivityDetail(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	activity, groups, err := h.service.GetActivityDetail(c.Request().Context(), tenantID, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"code": 404, "message": "Activity not found"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"activity":       activity,
			"pending_groups": groups,
		},
	})
}

// CreateGroup 发起拼团
func (h *GrouponHandler) CreateGroup(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	var req CreateGroupRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "Invalid request"})
	}

	group, err := h.service.CreateGroup(c.Request().Context(), tenantID, c.Param("id"), tenantservice.CreateGrouponGroupInput{
		MemberID: req.MemberID,
		OrderID:  req.OrderID,
	})
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": group})
}

// JoinGroup 加入拼团
func (h *GrouponHandler) JoinGroup(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	var req JoinGroupRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "Invalid request"})
	}

	if err := h.service.JoinGroup(c.Request().Context(), tenantID, c.Param("group_id"), tenantservice.CreateGrouponGroupInput{
		MemberID: req.MemberID,
		OrderID:  req.OrderID,
	}); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "Joined group successfully"})
}

// GetGroupDetail 获取拼团详情
func (h *GrouponHandler) GetGroupDetail(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	group, members, err := h.service.GetGroupDetail(c.Request().Context(), tenantID, c.Param("group_id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"code": 404, "message": "Group not found"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"group":   group,
			"members": members,
		},
	})
}

// UpdateActivityStatus 更新活动状态
func (h *GrouponHandler) UpdateActivityStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&req); err != nil {
		req.Status = c.QueryParam("status")
	}
	if req.Status == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "Status is required"})
	}

	if err := h.service.UpdateActivityStatus(c.Request().Context(), tenantID, c.Param("id"), req.Status); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 500, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "Status updated"})
}

// GetGroupsByActivity 获取活动下的拼团列表
func (h *GrouponHandler) GetGroupsByActivity(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	groups, err := h.service.GetGroupsByActivity(c.Request().Context(), tenantID, c.Param("id"), c.QueryParam("status"))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 500, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  groups,
			"total": len(groups),
		},
	})
}
