package handler

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// SeckillHandler 秒杀活动处理器
type SeckillHandler struct {
	db *gorm.DB
}

// NewSeckillHandler 创建秒杀处理器
func NewSeckillHandler(db *gorm.DB) *SeckillHandler {
	return &SeckillHandler{db: db}
}

// SeckillActivity 秒杀活动
type SeckillActivity struct {
	ID        string    `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Status    string    `json:"status"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (SeckillActivity) TableName() string {
	return "seckill_activities"
}

// SeckillProduct 秒杀商品
type SeckillProduct struct {
	ID            string  `gorm:"primaryKey" json:"id"`
	ActivityID    string  `json:"activity_id"`
	ProductID     string  `json:"product_id"`
	SkuID         string  `json:"sku_id"`
	SeckillPrice  float64 `json:"seckill_price"`
	OriginalPrice float64 `json:"original_price"`
	Stock         int     `json:"stock"`
	Sold          int     `json:"sold"`
	LimitPerUser  int     `json:"limit_per_user"`
	SortOrder     int     `json:"sort_order"`
}

func (SeckillProduct) TableName() string {
	return "seckill_products"
}

// CreateActivityRequest 创建活动请求
type CreateActivityRequest struct {
	Name      string    `json:"name" validate:"required"`
	StartTime time.Time `json:"start_time" validate:"required"`
	EndTime   time.Time `json:"end_time" validate:"required"`
	SortOrder int       `json:"sort_order"`
}

// CreateActivity 创建秒杀活动
func (h *SeckillHandler) CreateActivity(c echo.Context) error {
	var req CreateActivityRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	activity := &SeckillActivity{
		ID:        uuid.New().String(),
		Name:      req.Name,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Status:    "pending",
		SortOrder: req.SortOrder,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.db.Create(activity).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": activity,
	})
}

// GetActivities 获取秒杀活动列表
func (h *SeckillHandler) GetActivities(c echo.Context) error {
	status := c.QueryParam("status")

	var activities []SeckillActivity
	query := h.db.Model(&SeckillActivity{})

	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 先尝试带 sort_order 排序
	err := query.Order("sort_order ASC, start_time ASC").Find(&activities).Error
	if err != nil {
		// 如果失败（可能是 sort_order 列不存在），尝试只用 start_time 排序
		activities = []SeckillActivity{}
		query2 := h.db.Model(&SeckillActivity{})
		if status != "" {
			query2 = query2.Where("status = ?", status)
		}
		if err2 := query2.Order("start_time ASC").Find(&activities).Error; err2 != nil {
			// 如果还是失败，返回空列表
			return c.JSON(http.StatusOK, map[string]interface{}{
				"code": 0,
				"data": []SeckillActivity{},
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": activities,
	})
}

// GetActivityDetail 获取活动详情（含商品）
func (h *SeckillHandler) GetActivityDetail(c echo.Context) error {
	activityID := c.Param("id")

	var activity SeckillActivity
	if err := h.db.Where("id = ?", activityID).First(&activity).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"code":    404,
			"message": "Activity not found",
		})
	}

	var products []map[string]interface{}
	
	// 先尝试带 products 表的查询
	err := h.db.Table("seckill_products sp").
		Select(`
			sp.*, 
			COALESCE(p.name, '') as product_name, 
			COALESCE(p.main_image, '') as product_image,
			COALESCE(p.stock, 0) as product_stock
		`).
		Joins("LEFT JOIN products p ON p.id = sp.product_id").
		Where("sp.activity_id = ?", activityID).
		Order("sp.sort_order ASC").
		Scan(&products).Error
	
	// 如果查询失败，尝试不带 JOIN 的查询
	if err != nil {
		products = []map[string]interface{}{}
		h.db.Table("seckill_products").
			Where("activity_id = ?", activityID).
			Scan(&products)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"activity": activity,
			"products": products,
		},
	})
}

// AddProductRequest 添加秒杀商品请求
type AddSeckillProductRequest struct {
	ProductID     string  `json:"product_id" validate:"required"`
	SkuID         string  `json:"sku_id"`
	SeckillPrice  float64 `json:"seckill_price" validate:"required"`
	OriginalPrice float64 `json:"original_price" validate:"required"`
	Stock         int     `json:"stock" validate:"required,min=1"`
	LimitPerUser  int     `json:"limit_per_user"`
	SortOrder     int     `json:"sort_order"`
}

// AddProduct 添加秒杀商品
func (h *SeckillHandler) AddProduct(c echo.Context) error {
	activityID := c.Param("id")

	var req AddSeckillProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	if req.LimitPerUser <= 0 {
		req.LimitPerUser = 1
	}

	product := &SeckillProduct{
		ID:            uuid.New().String(),
		ActivityID:    activityID,
		ProductID:     req.ProductID,
		SkuID:         req.SkuID,
		SeckillPrice:  req.SeckillPrice,
		OriginalPrice: req.OriginalPrice,
		Stock:         req.Stock,
		LimitPerUser:  req.LimitPerUser,
		SortOrder:     req.SortOrder,
	}

	if err := h.db.Create(product).Error; err != nil {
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

// UpdateActivityStatus 更新活动状态
func (h *SeckillHandler) UpdateActivityStatus(c echo.Context) error {
	activityID := c.Param("id")
	status := c.QueryParam("status")

	if status == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Status is required",
		})
	}

	if err := h.db.Model(&SeckillActivity{}).
		Where("id = ?", activityID).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Status updated",
	})
}
