package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// NewcomerBenefit model
type NewcomerBenefit struct {
	ID        string          `json:"id" gorm:"primaryKey"`
	Type      string          `json:"type"`      // coupon/discount/gift
	Name      string          `json:"name"`
	Config    json.RawMessage `json:"config" gorm:"type:jsonb"`
	IsEnabled bool            `json:"is_enabled"`
	ValidDays int             `json:"valid_days"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func (NewcomerBenefit) TableName() string { return "newcomer_benefits" }

// NewcomerRecord model
type NewcomerRecord struct {
	ID         int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	MemberID   string     `json:"member_id"`
	BenefitID  string     `json:"benefit_id"`
	ReceivedAt time.Time  `json:"received_at"`
	UsedAt     *time.Time `json:"used_at"`
}

func (NewcomerRecord) TableName() string { return "newcomer_records" }

// CreateNewcomerBenefitReq request
type CreateNewcomerBenefitReq struct {
	Type      string          `json:"type"`
	Name      string          `json:"name"`
	Config    json.RawMessage `json:"config"`
	IsEnabled bool            `json:"is_enabled"`
	ValidDays int             `json:"valid_days"`
}

// NewcomerService handles newcomer benefit logic
type NewcomerService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewNewcomerService creates
func NewNewcomerService(db *database.PostgresPool, log *logger.Logger) *NewcomerService {
	return &NewcomerService{db: db, log: log}
}

// List all benefits
func (s *NewcomerService) List(ctx context.Context, tenantID string) ([]NewcomerBenefit, error) {
	schema := database.GetSchemaName(tenantID)
	var list []NewcomerBenefit
	err := s.db.GetGormDB().Table(fmt.Sprintf("%s.newcomer_benefits", schema)).
		Order("created_at DESC").Find(&list).Error
	return list, err
}

// Create benefit
func (s *NewcomerService) Create(ctx context.Context, tenantID string, req *CreateNewcomerBenefitReq) (*NewcomerBenefit, error) {
	schema := database.GetSchemaName(tenantID)
	benefit := &NewcomerBenefit{
		ID:        uuid.New().String(),
		Type:      req.Type,
		Name:      req.Name,
		Config:    req.Config,
		IsEnabled: req.IsEnabled,
		ValidDays: req.ValidDays,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if benefit.ValidDays <= 0 {
		benefit.ValidDays = 7
	}
	if benefit.Config == nil {
		benefit.Config = json.RawMessage("{}")
	}
	err := s.db.GetGormDB().Table(fmt.Sprintf("%s.newcomer_benefits", schema)).Create(benefit).Error
	return benefit, err
}

// Update benefit
func (s *NewcomerService) Update(ctx context.Context, tenantID string, id string, req *CreateNewcomerBenefitReq) error {
	schema := database.GetSchemaName(tenantID)
	updates := map[string]interface{}{
		"type":       req.Type,
		"name":       req.Name,
		"config":     req.Config,
		"is_enabled": req.IsEnabled,
		"valid_days": req.ValidDays,
		"updated_at": time.Now(),
	}
	return s.db.GetGormDB().Table(fmt.Sprintf("%s.newcomer_benefits", schema)).
		Where("id = ?", id).Updates(updates).Error
}

// UpdateStatus toggle enabled
func (s *NewcomerService) UpdateStatus(ctx context.Context, tenantID string, id string, isEnabled bool) error {
	schema := database.GetSchemaName(tenantID)
	return s.db.GetGormDB().Table(fmt.Sprintf("%s.newcomer_benefits", schema)).
		Where("id = ?", id).Updates(map[string]interface{}{
		"is_enabled": isEnabled,
		"updated_at": time.Now(),
	}).Error
}

// Delete
func (s *NewcomerService) Delete(ctx context.Context, tenantID string, id string) error {
	schema := database.GetSchemaName(tenantID)
	return s.db.GetGormDB().Table(fmt.Sprintf("%s.newcomer_benefits", schema)).
		Where("id = ?", id).Delete(&NewcomerBenefit{}).Error
}

// GetEnabledBenefits returns all enabled benefits for auto-granting on registration
func (s *NewcomerService) GetEnabledBenefits(ctx context.Context, tenantID string) ([]NewcomerBenefit, error) {
	schema := database.GetSchemaName(tenantID)
	var list []NewcomerBenefit
	err := s.db.GetGormDB().Table(fmt.Sprintf("%s.newcomer_benefits", schema)).
		Where("is_enabled = true").Find(&list).Error
	return list, err
}

// RecordGrant records that a member received a benefit
func (s *NewcomerService) RecordGrant(ctx context.Context, tenantID string, memberID string, benefitID string) error {
	schema := database.GetSchemaName(tenantID)
	record := &NewcomerRecord{
		MemberID:   memberID,
		BenefitID:  benefitID,
		ReceivedAt: time.Now(),
	}
	return s.db.GetGormDB().Table(fmt.Sprintf("%s.newcomer_records", schema)).Create(record).Error
}
