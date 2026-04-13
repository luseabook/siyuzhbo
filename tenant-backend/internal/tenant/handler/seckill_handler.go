package handler

import (
	"net/http"
	"time"

	tenantservice "live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// SeckillHandler 秒杀活动处理器
type SeckillHandler struct {
	service *tenantservice.SeckillServiceV2
}

// NewSeckillHandler 创建秒杀处理器
func NewSeckillHandler(svc *tenantservice.SeckillServiceV2) *SeckillHandler {
	return &SeckillHandler{service: svc}
}

// CreateActivityRequest 创建活动请求
type CreateActivityRequest struct {
	Name      string    `json:"name" validate:"required"`
	StartTime time.Time `json:"start_time" validate:"required"`
	EndTime   time.Time `json:"end_time" validate:"required"`
	SortOrder int       `json:"sort_order"`
}

// AddSeckillProductRequest 添加秒杀商品请求
type AddSeckillProductRequest struct {
	ProductID     string  `json:"product_id" validate:"required"`
	SkuID         string  `json:"sku_id"`
	SeckillPrice  float64 `json:"seckill_price" validate:"required"`
	OriginalPrice float64 `json:"original_price" validate:"required"`
	Stock         int     `json:"stock" validate:"required,min=1"`
	LimitPerUser  int     `json:"limit_per_user"`
	SortOrder     int     `json:"sort_order"`
}

// CreateActivity 创建秒杀活动
func (h *SeckillHandler) CreateActivity(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	var req CreateActivityRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "Invalid request"})
	}

	activity, err := h.service.CreateActivity(c.Request().Context(), tenantID, tenantservice.CreateSeckillActivityInput{
		Name:      req.Name,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		SortOrder: req.SortOrder,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 500, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": activity})
}

// GetActivities 获取秒杀活动列表
func (h *SeckillHandler) GetActivities(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	activities, err := h.service.GetActivities(c.Request().Context(), tenantID, c.QueryParam("status"))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 500, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": activities})
}

// GetActivityDetail 获取活动详情（含商品）
func (h *SeckillHandler) GetActivityDetail(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	activity, products, err := h.service.GetActivityDetail(c.Request().Context(), tenantID, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"code": 404, "message": "Activity not found"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"activity": activity,
			"products": products,
		},
	})
}

// AddProduct 添加秒杀商品
func (h *SeckillHandler) AddProduct(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	var req AddSeckillProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "Invalid request"})
	}
	if req.LimitPerUser <= 0 {
		req.LimitPerUser = 1
	}

	product, err := h.service.AddProduct(c.Request().Context(), tenantID, c.Param("id"), tenantservice.AddSeckillProductInput{
		ProductID:     req.ProductID,
		SkuID:         req.SkuID,
		SeckillPrice:  req.SeckillPrice,
		OriginalPrice: req.OriginalPrice,
		Stock:         req.Stock,
		LimitPerUser:  req.LimitPerUser,
		SortOrder:     req.SortOrder,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 500, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "data": product})
}

// UpdateActivityStatus 更新活动状态
func (h *SeckillHandler) UpdateActivityStatus(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "tenant context not found"})
	}

	status := c.QueryParam("status")
	if status == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "Status is required"})
	}

	if err := h.service.UpdateActivityStatus(c.Request().Context(), tenantID, c.Param("id"), status); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"code": 500, "message": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"code": 0, "message": "Status updated"})
}
