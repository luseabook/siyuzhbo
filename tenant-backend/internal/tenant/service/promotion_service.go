package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

var (
	ErrPromotionNotFound = errors.New("promotion not found")
	ErrPromotionExpired  = errors.New("promotion has expired")
)

// Promotion model
type Promotion struct {
	ID        string          `json:"id" gorm:"primaryKey"`
	Name      string          `json:"name"`
	Type      string          `json:"type"` // full_reduce/full_discount/full_gift/n_piece_n_price
	Rules     json.RawMessage `json:"rules" gorm:"type:jsonb"`
	Scope     string          `json:"scope"` // all/category/product
	ScopeIDs  []string        `json:"scope_ids" gorm:"type:text[]"`
	Status    string          `json:"status"` // draft/active/paused/ended
	StartTime *time.Time      `json:"start_time"`
	EndTime   *time.Time      `json:"end_time"`
	Priority  int             `json:"priority"`
	Stackable bool            `json:"stackable"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func (Promotion) TableName() string { return "promotions" }

// PromotionFilter for listing
type PromotionFilter struct {
	Type    string `json:"type" query:"type"`
	Status  string `json:"status" query:"status"`
	Keyword string `json:"keyword" query:"keyword"`
	Page    int    `json:"page" query:"page"`
	PerPage int    `json:"per_page" query:"per_page"`
}

// PromotionListResult paginated
type PromotionListResult struct {
	Data    []Promotion `json:"data"`
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
}

// CreatePromotionRequest request
type CreatePromotionRequest struct {
	Name      string          `json:"name"`
	Type      string          `json:"type"`
	Rules     json.RawMessage `json:"rules"`
	Scope     string          `json:"scope"`
	ScopeIDs  []string        `json:"scope_ids"`
	StartTime *time.Time      `json:"start_time"`
	EndTime   *time.Time      `json:"end_time"`
	Priority  int             `json:"priority"`
	Stackable bool            `json:"stackable"`
}

// PromotionService handles promotion business logic
type PromotionService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewPromotionService creates a new service
func NewPromotionService(db *database.PostgresPool, log *logger.Logger) *PromotionService {
	return &PromotionService{db: db, log: log}
}

func promotionTableName(tenantID string) (string, error) {
	return database.TenantGormTableName(tenantID, (Promotion{}).TableName())
}

// List promotions
func (s *PromotionService) List(ctx context.Context, tenantID string, filter *PromotionFilter) (*PromotionListResult, error) {
	promoTable, err := promotionTableName(tenantID)
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB().Table(promoTable)

	if filter.Type != "" {
		db = db.Where("type = ?", filter.Type)
	}
	if filter.Status != "" {
		db = db.Where("status = ?", filter.Status)
	}
	if filter.Keyword != "" {
		db = db.Where("name ILIKE ?", "%"+filter.Keyword+"%")
	}

	var total int64
	db.Count(&total)

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PerPage <= 0 {
		filter.PerPage = 20
	}

	var list []Promotion
	offset := (filter.Page - 1) * filter.PerPage
	err = db.Order("priority DESC, created_at DESC").Offset(offset).Limit(filter.PerPage).Find(&list).Error
	if err != nil {
		return nil, err
	}

	return &PromotionListResult{Data: list, Total: total, Page: filter.Page, PerPage: filter.PerPage}, nil
}

// Create promotion
func (s *PromotionService) Create(ctx context.Context, tenantID string, req *CreatePromotionRequest) (*Promotion, error) {
	promoTable, err := promotionTableName(tenantID)
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB()

	promo := &Promotion{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Type:      req.Type,
		Rules:     req.Rules,
		Scope:     req.Scope,
		ScopeIDs:  req.ScopeIDs,
		Status:    "draft",
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Priority:  req.Priority,
		Stackable: req.Stackable,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if promo.Scope == "" {
		promo.Scope = "all"
	}
	if promo.Rules == nil {
		promo.Rules = json.RawMessage("[]")
	}

	err = db.Table(promoTable).Create(promo).Error
	return promo, err
}

// Update promotion
func (s *PromotionService) Update(ctx context.Context, tenantID string, id string, req *CreatePromotionRequest) (*Promotion, error) {
	promoTable, err := promotionTableName(tenantID)
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB().Table(promoTable)

	updates := map[string]interface{}{
		"name":       req.Name,
		"type":       req.Type,
		"rules":      req.Rules,
		"scope":      req.Scope,
		"scope_ids":  req.ScopeIDs,
		"start_time": req.StartTime,
		"end_time":   req.EndTime,
		"priority":   req.Priority,
		"stackable":  req.Stackable,
		"updated_at": time.Now(),
	}

	result := db.Where("id = ?", id).Updates(updates)
	if result.RowsAffected == 0 {
		return nil, ErrPromotionNotFound
	}

	var promo Promotion
	db.Where("id = ?", id).First(&promo)
	return &promo, result.Error
}

// UpdateStatus changes promotion status
func (s *PromotionService) UpdateStatus(ctx context.Context, tenantID string, id string, status string) error {
	promoTable, err := promotionTableName(tenantID)
	if err != nil {
		return err
	}
	db := s.db.GetGormDB().Table(promoTable)

	result := db.Where("id = ?", id).Updates(map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	})
	if result.RowsAffected == 0 {
		return ErrPromotionNotFound
	}
	return result.Error
}

// Delete promotion
func (s *PromotionService) Delete(ctx context.Context, tenantID string, id string) error {
	promoTable, err := promotionTableName(tenantID)
	if err != nil {
		return err
	}
	db := s.db.GetGormDB().Table(promoTable)

	result := db.Where("id = ?", id).Delete(&Promotion{})
	if result.RowsAffected == 0 {
		return ErrPromotionNotFound
	}
	return result.Error
}

// GetByID get single promotion
func (s *PromotionService) GetByID(ctx context.Context, tenantID string, id string) (*Promotion, error) {
	promoTable, err := promotionTableName(tenantID)
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB().Table(promoTable)

	var promo Promotion
	err = db.Where("id = ?", id).First(&promo).Error
	if err != nil {
		return nil, ErrPromotionNotFound
	}
	return &promo, nil
}

// CalculateDiscount calculates discount for given order amount
func (s *PromotionService) CalculateDiscount(ctx context.Context, tenantID string, promotionID string, orderAmount float64) (float64, error) {
	promo, err := s.GetByID(ctx, tenantID, promotionID)
	if err != nil {
		return 0, err
	}

	if promo.Status != "active" {
		return 0, ErrPromotionExpired
	}

	now := time.Now()
	if promo.StartTime != nil && now.Before(*promo.StartTime) {
		return 0, ErrPromotionExpired
	}
	if promo.EndTime != nil && now.After(*promo.EndTime) {
		return 0, ErrPromotionExpired
	}

	switch promo.Type {
	case "full_reduce":
		return s.calcFullReduce(promo.Rules, orderAmount)
	case "full_discount":
		return s.calcFullDiscount(promo.Rules, orderAmount)
	default:
		return 0, nil
	}
}

// calcFullReduce 满减计算
func (s *PromotionService) calcFullReduce(rules json.RawMessage, amount float64) (float64, error) {
	type Rule struct {
		Threshold float64 `json:"threshold"`
		Discount  float64 `json:"discount"`
	}
	var ruleList []Rule
	if err := json.Unmarshal(rules, &ruleList); err != nil {
		return 0, err
	}

	var bestDiscount float64
	for _, r := range ruleList {
		if amount >= r.Threshold && r.Discount > bestDiscount {
			bestDiscount = r.Discount
		}
	}
	return bestDiscount, nil
}

// calcFullDiscount 满折计算
func (s *PromotionService) calcFullDiscount(rules json.RawMessage, amount float64) (float64, error) {
	type Rule struct {
		Threshold float64 `json:"threshold"`
		Discount  float64 `json:"discount"` // 0.9 = 9折
	}
	var ruleList []Rule
	if err := json.Unmarshal(rules, &ruleList); err != nil {
		return 0, err
	}

	var bestRate float64 = 1.0
	for _, r := range ruleList {
		if amount >= r.Threshold && r.Discount < bestRate {
			bestRate = r.Discount
		}
	}
	if bestRate < 1.0 {
		return amount * (1 - bestRate), nil
	}
	return 0, nil
}
