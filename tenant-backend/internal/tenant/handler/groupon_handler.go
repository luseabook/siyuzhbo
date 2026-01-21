package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// GrouponHandler 拼团活动处理器
type GrouponHandler struct {
	db *gorm.DB
}

// NewGrouponHandler 创建拼团处理器
func NewGrouponHandler(db *gorm.DB) *GrouponHandler {
	return &GrouponHandler{db: db}
}

// GrouponActivity 拼团活动
type GrouponActivity struct {
	ID            string    `gorm:"primaryKey" json:"id"`
	Name          string    `json:"name"`
	ProductID     string    `json:"product_id"`
	SkuID         string    `json:"sku_id"`
	GrouponPrice  float64   `json:"groupon_price"`
	OriginalPrice float64   `json:"original_price"`
	GroupSize     int       `json:"group_size"`
	TimeLimit     int       `json:"time_limit"` // 小时
	Stock         int       `json:"stock"`
	Sold          int       `json:"sold"`
	LimitPerUser  int       `json:"limit_per_user"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (GrouponActivity) TableName() string {
	return "groupon_activities"
}

// GrouponGroup 拼团
type GrouponGroup struct {
	ID           string     `gorm:"primaryKey" json:"id"`
	ActivityID   string     `json:"activity_id"`
	LeaderID     string     `json:"leader_id"`
	CurrentCount int        `json:"current_count"`
	TargetCount  int        `json:"target_count"`
	Status       string     `json:"status"` // pending, success, failed
	ExpireAt     time.Time  `json:"expire_at"`
	SuccessAt    *time.Time `json:"success_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (GrouponGroup) TableName() string {
	return "groupon_groups"
}

// GrouponMember 拼团成员
type GrouponMember struct {
	ID       string    `gorm:"primaryKey" json:"id"`
	GroupID  string    `json:"group_id"`
	MemberID string    `json:"member_id"`
	OrderID  string    `json:"order_id"`
	IsLeader bool      `json:"is_leader"`
	JoinedAt time.Time `json:"joined_at"`
}

func (GrouponMember) TableName() string {
	return "groupon_members"
}

// CreateGrouponActivityRequest 创建拼团活动请求
type CreateGrouponActivityRequest struct {
	Name          string    `json:"name" validate:"required"`
	ProductID     string    `json:"product_id" validate:"required"`
	SkuID         string    `json:"sku_id"`
	GrouponPrice  float64   `json:"groupon_price" validate:"required"`
	OriginalPrice float64   `json:"original_price" validate:"required"`
	GroupSize     int       `json:"group_size" validate:"required,min=2"`
	TimeLimit     int       `json:"time_limit" validate:"required,min=1"` // 小时
	Stock         int       `json:"stock" validate:"required,min=1"`
	LimitPerUser  int       `json:"limit_per_user"`
	StartTime     time.Time `json:"start_time" validate:"required"`
	EndTime       time.Time `json:"end_time" validate:"required"`
}

// CreateActivity 创建拼团活动
func (h *GrouponHandler) CreateActivity(c echo.Context) error {
	var req CreateGrouponActivityRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	if req.LimitPerUser <= 0 {
		req.LimitPerUser = 1
	}

	activity := &GrouponActivity{
		ID:            uuid.New().String(),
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
		Status:        "pending",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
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

// GetActivities 获取拼团活动列表
func (h *GrouponHandler) GetActivities(c echo.Context) error {
	status := c.QueryParam("status")

	var results []map[string]interface{}
	
	// 先尝试带 products 表的查询
	query := h.db.Table("groupon_activities ga").
		Select(`
			ga.*,
			COALESCE(p.name, '') as product_name,
			COALESCE(p.main_image, '') as product_image
		`).
		Joins("LEFT JOIN products p ON p.id = ga.product_id")

	if status != "" {
		query = query.Where("ga.status = ?", status)
	}

	err := query.Order("ga.start_time DESC").Scan(&results).Error
	
	// 如果查询失败（可能是 products 表不存在），尝试不带 JOIN 的查询
	if err != nil {
		results = []map[string]interface{}{}
		query2 := h.db.Table("groupon_activities").
			Select("*")
		
		if status != "" {
			query2 = query2.Where("status = ?", status)
		}
		
		if err2 := query2.Order("start_time DESC").Scan(&results).Error; err2 != nil {
			// 如果还是失败，返回空列表
			return c.JSON(http.StatusOK, map[string]interface{}{
				"code": 0,
				"data": []interface{}{},
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": results,
	})
}

// GetActivityDetail 获取活动详情
func (h *GrouponHandler) GetActivityDetail(c echo.Context) error {
	activityID := c.Param("id")

	var result map[string]interface{}
	err := h.db.Table("groupon_activities ga").
		Select(`
			ga.*,
			p.name as product_name,
			p.main_image as product_image,
			p.images as product_images,
			p.description as product_description
		`).
		Joins("LEFT JOIN products p ON p.id = ga.product_id").
		Where("ga.id = ?", activityID).
		Scan(&result).Error

	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"code":    404,
			"message": "Activity not found",
		})
	}

	// 获取进行中的拼团
	var groups []map[string]interface{}
	h.db.Table("groupon_groups gg").
		Select(`
			gg.*,
			m.nickname as leader_nickname,
			m.avatar as leader_avatar
		`).
		Joins("LEFT JOIN members m ON m.id = gg.leader_id").
		Where("gg.activity_id = ? AND gg.status = ?", activityID, "pending").
		Order("gg.created_at DESC").
		Limit(10).
		Scan(&groups)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"activity":       result,
			"pending_groups": groups,
		},
	})
}

// CreateGroupRequest 创建拼团请求
type CreateGroupRequest struct {
	MemberID string `json:"member_id" validate:"required"`
	OrderID  string `json:"order_id" validate:"required"`
}

// CreateGroup 发起拼团
func (h *GrouponHandler) CreateGroup(c echo.Context) error {
	activityID := c.Param("id")

	var req CreateGroupRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	// 获取活动信息
	var activity GrouponActivity
	if err := h.db.Where("id = ? AND status = ?", activityID, "active").First(&activity).Error; err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Activity not found or not active",
		})
	}

	// 创建拼团
	now := time.Now()
	group := &GrouponGroup{
		ID:           uuid.New().String(),
		ActivityID:   activityID,
		LeaderID:     req.MemberID,
		CurrentCount: 1,
		TargetCount:  activity.GroupSize,
		Status:       "pending",
		ExpireAt:     now.Add(time.Duration(activity.TimeLimit) * time.Hour),
		CreatedAt:    now,
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(group).Error; err != nil {
			return err
		}

		// 添加团长为成员
		member := &GrouponMember{
			ID:       uuid.New().String(),
			GroupID:  group.ID,
			MemberID: req.MemberID,
			OrderID:  req.OrderID,
			IsLeader: true,
			JoinedAt: now,
		}
		return tx.Create(member).Error
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": group,
	})
}

// JoinGroupRequest 加入拼团请求
type JoinGroupRequest struct {
	MemberID string `json:"member_id" validate:"required"`
	OrderID  string `json:"order_id" validate:"required"`
}

// JoinGroup 加入拼团
func (h *GrouponHandler) JoinGroup(c echo.Context) error {
	groupID := c.Param("group_id")

	var req JoinGroupRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		// 获取拼团信息
		var group GrouponGroup
		if err := tx.Where("id = ? AND status = ?", groupID, "pending").First(&group).Error; err != nil {
			return errors.New("group not found or already completed")
		}

		// 检查是否已过期
		if time.Now().After(group.ExpireAt) {
			return errors.New("group has expired")
		}

		// 检查是否已满
		if group.CurrentCount >= group.TargetCount {
			return errors.New("group is full")
		}

		// 检查是否已加入
		var count int64
		tx.Model(&GrouponMember{}).Where("group_id = ? AND member_id = ?", groupID, req.MemberID).Count(&count)
		if count > 0 {
			return errors.New("already joined this group")
		}

		// 添加成员
		member := &GrouponMember{
			ID:       uuid.New().String(),
			GroupID:  groupID,
			MemberID: req.MemberID,
			OrderID:  req.OrderID,
			IsLeader: false,
			JoinedAt: time.Now(),
		}
		if err := tx.Create(member).Error; err != nil {
			return err
		}

		// 更新拼团人数
		newCount := group.CurrentCount + 1
		updates := map[string]interface{}{
			"current_count": newCount,
		}

		// 检查是否成团
		if newCount >= group.TargetCount {
			now := time.Now()
			updates["status"] = "success"
			updates["success_at"] = now
		}

		return tx.Model(&GrouponGroup{}).Where("id = ?", groupID).Updates(updates).Error
	})

	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "Joined group successfully",
	})
}

// GetGroupDetail 获取拼团详情
func (h *GrouponHandler) GetGroupDetail(c echo.Context) error {
	groupID := c.Param("group_id")

	var group GrouponGroup
	if err := h.db.Where("id = ?", groupID).First(&group).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"code":    404,
			"message": "Group not found",
		})
	}

	// 获取成员列表
	var members []map[string]interface{}
	h.db.Table("groupon_members gm").
		Select(`
			gm.*,
			m.nickname,
			m.avatar
		`).
		Joins("LEFT JOIN members m ON m.id = gm.member_id").
		Where("gm.group_id = ?", groupID).
		Order("gm.joined_at ASC").
		Scan(&members)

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
	activityID := c.Param("id")
	
	var req struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&req); err != nil {
		status := c.QueryParam("status")
		if status == "" {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    400,
				"message": "Status is required",
			})
		}
		req.Status = status
	}

	if err := h.db.Model(&GrouponActivity{}).
		Where("id = ?", activityID).
		Updates(map[string]interface{}{
			"status":     req.Status,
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

// GetGroupsByActivity 获取活动下的拼团列表
func (h *GrouponHandler) GetGroupsByActivity(c echo.Context) error {
	activityID := c.Param("id")
	status := c.QueryParam("status")

	var groups []map[string]interface{}
	query := h.db.Table("groupon_groups gg").
		Select(`
			gg.*,
			m.nickname as leader_nickname,
			m.avatar as leader_avatar
		`).
		Joins("LEFT JOIN members m ON m.id = gg.leader_id").
		Where("gg.activity_id = ?", activityID)

	if status != "" {
		query = query.Where("gg.status = ?", status)
	}

	if err := query.Order("gg.created_at DESC").Scan(&groups).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": map[string]interface{}{
			"list":  groups,
			"total": len(groups),
		},
	})
}
