package service

import (
	"context"
	"errors"
	"time"

	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GrouponServiceV2 struct {
	db *gorm.DB
}

func NewGrouponServiceV2(db *gorm.DB) *GrouponServiceV2 {
	return &GrouponServiceV2{db: db}
}

type GrouponActivityV2 struct {
	ID            string    `gorm:"primaryKey" json:"id"`
	Name          string    `json:"name"`
	ProductID     string    `json:"product_id"`
	SkuID         string    `json:"sku_id"`
	GrouponPrice  float64   `json:"groupon_price"`
	OriginalPrice float64   `json:"original_price"`
	GroupSize     int       `json:"group_size"`
	TimeLimit     int       `json:"time_limit"`
	Stock         int       `json:"stock"`
	Sold          int       `json:"sold"`
	LimitPerUser  int       `json:"limit_per_user"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (GrouponActivityV2) TableName() string {
	return "groupon_activities"
}

type GrouponGroupV2 struct {
	ID           string     `gorm:"primaryKey" json:"id"`
	ActivityID   string     `json:"activity_id"`
	LeaderID     string     `json:"leader_id"`
	CurrentCount int        `json:"current_count"`
	TargetCount  int        `json:"target_count"`
	Status       string     `json:"status"`
	ExpireAt     time.Time  `json:"expire_at"`
	SuccessAt    *time.Time `json:"success_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (GrouponGroupV2) TableName() string {
	return "groupon_groups"
}

type GrouponMemberV2 struct {
	ID       string    `gorm:"primaryKey" json:"id"`
	GroupID  string    `json:"group_id"`
	MemberID string    `json:"member_id"`
	OrderID  string    `json:"order_id"`
	IsLeader bool      `json:"is_leader"`
	JoinedAt time.Time `json:"joined_at"`
}

func (GrouponMemberV2) TableName() string {
	return "groupon_members"
}

type CreateGrouponActivityInput struct {
	Name          string
	ProductID     string
	SkuID         string
	GrouponPrice  float64
	OriginalPrice float64
	GroupSize     int
	TimeLimit     int
	Stock         int
	LimitPerUser  int
	StartTime     time.Time
	EndTime       time.Time
}

type CreateGrouponGroupInput struct {
	MemberID string
	OrderID  string
}

type grouponTableNames struct {
	activities string
	groups     string
	members    string
	products   string
	users      string
}

func (s *GrouponServiceV2) tableNames(tenantID string) (grouponTableNames, error) {
	activities, err := database.TenantGormTableName(tenantID, (GrouponActivityV2{}).TableName())
	if err != nil {
		return grouponTableNames{}, err
	}
	groups, err := database.TenantGormTableName(tenantID, (GrouponGroupV2{}).TableName())
	if err != nil {
		return grouponTableNames{}, err
	}
	members, err := database.TenantGormTableName(tenantID, (GrouponMemberV2{}).TableName())
	if err != nil {
		return grouponTableNames{}, err
	}
	products, err := database.TenantGormTableName(tenantID, "products")
	if err != nil {
		return grouponTableNames{}, err
	}
	users, err := database.TenantGormTableName(tenantID, "members")
	if err != nil {
		return grouponTableNames{}, err
	}
	return grouponTableNames{activities: activities, groups: groups, members: members, products: products, users: users}, nil
}

func (s *GrouponServiceV2) CreateActivity(ctx context.Context, tenantID string, input CreateGrouponActivityInput) (*GrouponActivityV2, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, err
	}
	activity := &GrouponActivityV2{
		ID:            uuid.New().String(),
		Name:          input.Name,
		ProductID:     input.ProductID,
		SkuID:         input.SkuID,
		GrouponPrice:  input.GrouponPrice,
		OriginalPrice: input.OriginalPrice,
		GroupSize:     input.GroupSize,
		TimeLimit:     input.TimeLimit,
		Stock:         input.Stock,
		LimitPerUser:  input.LimitPerUser,
		StartTime:     input.StartTime,
		EndTime:       input.EndTime,
		Status:        "pending",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := s.db.WithContext(ctx).Table(tables.activities).Create(activity).Error; err != nil {
		return nil, err
	}
	return activity, nil
}

func (s *GrouponServiceV2) GetActivities(ctx context.Context, tenantID, status string) ([]map[string]interface{}, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, err
	}
	var results []map[string]interface{}
	query := s.db.WithContext(ctx).Table(tables.activities + " ga").
		Select(`
			ga.*,
			COALESCE(p.name, '') as product_name,
			COALESCE(p.main_image, '') as product_image
		`).
		Joins("LEFT JOIN " + tables.products + " p ON p.id = ga.product_id")
	if status != "" {
		query = query.Where("ga.status = ?", status)
	}
	err = query.Order("ga.start_time DESC").Scan(&results).Error
	if err == nil {
		return results, nil
	}
	results = []map[string]interface{}{}
	query = s.db.WithContext(ctx).Table(tables.activities).Select("*")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Order("start_time DESC").Scan(&results).Error; err != nil {
		return []map[string]interface{}{}, nil
	}
	return results, nil
}

func (s *GrouponServiceV2) GetActivityDetail(ctx context.Context, tenantID, activityID string) (map[string]interface{}, []map[string]interface{}, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, nil, err
	}
	var activity map[string]interface{}
	err = s.db.WithContext(ctx).Table(tables.activities+" ga").
		Select(`
			ga.*,
			p.name as product_name,
			p.main_image as product_image,
			p.images as product_images,
			p.description as product_description
		`).
		Joins("LEFT JOIN "+tables.products+" p ON p.id = ga.product_id").
		Where("ga.id = ?", activityID).
		Scan(&activity).Error
	if err != nil {
		return nil, nil, err
	}

	var groups []map[string]interface{}
	s.db.WithContext(ctx).Table(tables.groups+" gg").
		Select(`
			gg.*,
			m.nickname as leader_nickname,
			m.avatar as leader_avatar
		`).
		Joins("LEFT JOIN "+tables.users+" m ON m.id = gg.leader_id").
		Where("gg.activity_id = ? AND gg.status = ?", activityID, "pending").
		Order("gg.created_at DESC").
		Limit(10).
		Scan(&groups)
	return activity, groups, nil
}

func (s *GrouponServiceV2) CreateGroup(ctx context.Context, tenantID, activityID string, input CreateGrouponGroupInput) (*GrouponGroupV2, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, err
	}
	var activity GrouponActivityV2
	if err := s.db.WithContext(ctx).Table(tables.activities).Where("id = ? AND status = ?", activityID, "active").First(&activity).Error; err != nil {
		return nil, err
	}

	now := time.Now()
	group := &GrouponGroupV2{
		ID:           uuid.New().String(),
		ActivityID:   activityID,
		LeaderID:     input.MemberID,
		CurrentCount: 1,
		TargetCount:  activity.GroupSize,
		Status:       "pending",
		ExpireAt:     now.Add(time.Duration(activity.TimeLimit) * time.Hour),
		CreatedAt:    now,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tables.groups).Create(group).Error; err != nil {
			return err
		}
		member := &GrouponMemberV2{
			ID:       uuid.New().String(),
			GroupID:  group.ID,
			MemberID: input.MemberID,
			OrderID:  input.OrderID,
			IsLeader: true,
			JoinedAt: now,
		}
		return tx.Table(tables.members).Create(member).Error
	})
	if err != nil {
		return nil, err
	}
	return group, nil
}

func (s *GrouponServiceV2) JoinGroup(ctx context.Context, tenantID, groupID string, input CreateGrouponGroupInput) error {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var group GrouponGroupV2
		if err := tx.Table(tables.groups).Where("id = ? AND status = ?", groupID, "pending").First(&group).Error; err != nil {
			return errors.New("group not found or already completed")
		}
		if time.Now().After(group.ExpireAt) {
			return errors.New("group has expired")
		}
		if group.CurrentCount >= group.TargetCount {
			return errors.New("group is full")
		}
		var count int64
		tx.Table(tables.members).Where("group_id = ? AND member_id = ?", groupID, input.MemberID).Count(&count)
		if count > 0 {
			return errors.New("already joined this group")
		}
		member := &GrouponMemberV2{
			ID:       uuid.New().String(),
			GroupID:  groupID,
			MemberID: input.MemberID,
			OrderID:  input.OrderID,
			IsLeader: false,
			JoinedAt: time.Now(),
		}
		if err := tx.Table(tables.members).Create(member).Error; err != nil {
			return err
		}
		newCount := group.CurrentCount + 1
		updates := map[string]interface{}{"current_count": newCount}
		if newCount >= group.TargetCount {
			now := time.Now()
			updates["status"] = "success"
			updates["success_at"] = now
		}
		return tx.Table(tables.groups).Where("id = ?", groupID).Updates(updates).Error
	})
}

func (s *GrouponServiceV2) GetGroupDetail(ctx context.Context, tenantID, groupID string) (*GrouponGroupV2, []map[string]interface{}, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, nil, err
	}
	var group GrouponGroupV2
	if err := s.db.WithContext(ctx).Table(tables.groups).Where("id = ?", groupID).First(&group).Error; err != nil {
		return nil, nil, err
	}
	var members []map[string]interface{}
	s.db.WithContext(ctx).Table(tables.members+" gm").
		Select(`
			gm.*,
			m.nickname,
			m.avatar
		`).
		Joins("LEFT JOIN "+tables.users+" m ON m.id = gm.member_id").
		Where("gm.group_id = ?", groupID).
		Order("gm.joined_at ASC").
		Scan(&members)
	return &group, members, nil
}

func (s *GrouponServiceV2) UpdateActivityStatus(ctx context.Context, tenantID, activityID, status string) error {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Table(tables.activities).
		Where("id = ?", activityID).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error
}

func (s *GrouponServiceV2) GetGroupsByActivity(ctx context.Context, tenantID, activityID, status string) ([]map[string]interface{}, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, err
	}
	var groups []map[string]interface{}
	query := s.db.WithContext(ctx).Table(tables.groups+" gg").
		Select(`
			gg.*,
			m.nickname as leader_nickname,
			m.avatar as leader_avatar
		`).
		Joins("LEFT JOIN "+tables.users+" m ON m.id = gg.leader_id").
		Where("gg.activity_id = ?", activityID)
	if status != "" {
		query = query.Where("gg.status = ?", status)
	}
	if err := query.Order("gg.created_at DESC").Scan(&groups).Error; err != nil {
		return nil, err
	}
	return groups, nil
}
