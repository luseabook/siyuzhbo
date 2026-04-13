package service

import (
	"context"
	"time"

	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SeckillServiceV2 struct {
	db *gorm.DB
}

func NewSeckillServiceV2(db *gorm.DB) *SeckillServiceV2 {
	return &SeckillServiceV2{db: db}
}

type SeckillActivityV2 struct {
	ID        string    `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Status    string    `json:"status"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (SeckillActivityV2) TableName() string {
	return "seckill_activities"
}

type SeckillProductV2 struct {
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

func (SeckillProductV2) TableName() string {
	return "seckill_products"
}

type CreateSeckillActivityInput struct {
	Name      string
	StartTime time.Time
	EndTime   time.Time
	SortOrder int
}

type AddSeckillProductInput struct {
	ProductID     string
	SkuID         string
	SeckillPrice  float64
	OriginalPrice float64
	Stock         int
	LimitPerUser  int
	SortOrder     int
}

type seckillTableNames struct {
	activities string
	products   string
	items      string
}

func (s *SeckillServiceV2) tableNames(tenantID string) (seckillTableNames, error) {
	activities, err := database.TenantGormTableName(tenantID, (SeckillActivityV2{}).TableName())
	if err != nil {
		return seckillTableNames{}, err
	}
	products, err := database.TenantGormTableName(tenantID, (SeckillProductV2{}).TableName())
	if err != nil {
		return seckillTableNames{}, err
	}
	items, err := database.TenantGormTableName(tenantID, "products")
	if err != nil {
		return seckillTableNames{}, err
	}
	return seckillTableNames{activities: activities, products: products, items: items}, nil
}

func (s *SeckillServiceV2) CreateActivity(ctx context.Context, tenantID string, input CreateSeckillActivityInput) (*SeckillActivityV2, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, err
	}
	activity := &SeckillActivityV2{
		ID:        uuid.New().String(),
		Name:      input.Name,
		StartTime: input.StartTime,
		EndTime:   input.EndTime,
		Status:    "pending",
		SortOrder: input.SortOrder,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.db.WithContext(ctx).Table(tables.activities).Create(activity).Error; err != nil {
		return nil, err
	}
	return activity, nil
}

func (s *SeckillServiceV2) GetActivities(ctx context.Context, tenantID, status string) ([]SeckillActivityV2, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, err
	}
	var activities []SeckillActivityV2
	query := s.db.WithContext(ctx).Table(tables.activities)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	err = query.Order("sort_order ASC, start_time ASC").Find(&activities).Error
	if err == nil {
		return activities, nil
	}

	activities = nil
	query = s.db.WithContext(ctx).Table(tables.activities)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Order("start_time ASC").Find(&activities).Error; err != nil {
		return []SeckillActivityV2{}, nil
	}
	return activities, nil
}

func (s *SeckillServiceV2) GetActivityDetail(ctx context.Context, tenantID, activityID string) (*SeckillActivityV2, []map[string]interface{}, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, nil, err
	}
	var activity SeckillActivityV2
	if err := s.db.WithContext(ctx).Table(tables.activities).Where("id = ?", activityID).First(&activity).Error; err != nil {
		return nil, nil, err
	}

	var products []map[string]interface{}
	err = s.db.WithContext(ctx).Table(tables.products+" sp").
		Select(`
			sp.*,
			COALESCE(p.name, '') as product_name,
			COALESCE(p.main_image, '') as product_image,
			COALESCE(p.stock, 0) as product_stock
		`).
		Joins("LEFT JOIN "+tables.items+" p ON p.id = sp.product_id").
		Where("sp.activity_id = ?", activityID).
		Order("sp.sort_order ASC").
		Scan(&products).Error
	if err != nil {
		products = []map[string]interface{}{}
		s.db.WithContext(ctx).Table(tables.products).Where("activity_id = ?", activityID).Scan(&products)
	}
	return &activity, products, nil
}

func (s *SeckillServiceV2) AddProduct(ctx context.Context, tenantID, activityID string, input AddSeckillProductInput) (*SeckillProductV2, error) {
	tables, err := s.tableNames(tenantID)
	if err != nil {
		return nil, err
	}
	product := &SeckillProductV2{
		ID:            uuid.New().String(),
		ActivityID:    activityID,
		ProductID:     input.ProductID,
		SkuID:         input.SkuID,
		SeckillPrice:  input.SeckillPrice,
		OriginalPrice: input.OriginalPrice,
		Stock:         input.Stock,
		LimitPerUser:  input.LimitPerUser,
		SortOrder:     input.SortOrder,
	}
	if err := s.db.WithContext(ctx).Table(tables.products).Create(product).Error; err != nil {
		return nil, err
	}
	return product, nil
}

func (s *SeckillServiceV2) UpdateActivityStatus(ctx context.Context, tenantID, activityID, status string) error {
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
