package service

import (
	"context"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// AttachmentCategory model
type AttachmentCategory struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	ParentID  string    `json:"parent_id"`
	Sort      int       `json:"sort"`
	CreatedAt time.Time `json:"created_at"`
}

func (AttachmentCategory) TableName() string { return "attachment_categories" }

// Attachment model
type Attachment struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	CategoryID string    `json:"category_id"`
	Name       string    `json:"name"`
	URL        string    `json:"url"`
	FileType   string    `json:"file_type"` // image/video/file
	FileSize   int64     `json:"file_size"`
	MimeType   string    `json:"mime_type"`
	Width      int       `json:"width"`
	Height     int       `json:"height"`
	CreatedAt  time.Time `json:"created_at"`
}

func (Attachment) TableName() string { return "attachments" }

// AttachmentFilter filter
type AttachmentFilter struct {
	CategoryID string `json:"category_id" query:"category_id"`
	FileType   string `json:"file_type" query:"file_type"`
	Keyword    string `json:"keyword" query:"keyword"`
	Page       int    `json:"page" query:"page"`
	PerPage    int    `json:"per_page" query:"per_page"`
}

// AttachmentListResult paginated
type AttachmentListResult struct {
	Data    []Attachment `json:"data"`
	Total   int64        `json:"total"`
	Page    int          `json:"page"`
	PerPage int          `json:"per_page"`
}

// AttachmentService handles attachment business logic
type AttachmentService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewAttachmentService creates
func NewAttachmentService(db *database.PostgresPool, log *logger.Logger) *AttachmentService {
	return &AttachmentService{db: db, log: log}
}

func attachmentTableName(tenantID, tableName string) (string, error) {
	return database.TenantGormTableName(tenantID, tableName)
}

// ListCategories list all categories
func (s *AttachmentService) ListCategories(ctx context.Context, tenantID string) ([]AttachmentCategory, error) {
	categoryTable, err := attachmentTableName(tenantID, (AttachmentCategory{}).TableName())
	if err != nil {
		return nil, err
	}
	var cats []AttachmentCategory
	err = s.db.GetGormDB().Table(categoryTable).
		Order("sort ASC, created_at ASC").Find(&cats).Error
	return cats, err
}

// CreateCategory
func (s *AttachmentService) CreateCategory(ctx context.Context, tenantID string, name string, parentID string) (*AttachmentCategory, error) {
	categoryTable, err := attachmentTableName(tenantID, (AttachmentCategory{}).TableName())
	if err != nil {
		return nil, err
	}
	cat := &AttachmentCategory{
		ID:        uuid.New().String(),
		Name:      name,
		ParentID:  parentID,
		CreatedAt: time.Now(),
	}
	err = s.db.GetGormDB().Table(categoryTable).Create(cat).Error
	return cat, err
}

// DeleteCategory
func (s *AttachmentService) DeleteCategory(ctx context.Context, tenantID string, id string) error {
	attachmentTable, err := attachmentTableName(tenantID, (Attachment{}).TableName())
	if err != nil {
		return err
	}
	categoryTable, err := attachmentTableName(tenantID, (AttachmentCategory{}).TableName())
	if err != nil {
		return err
	}
	db := s.db.GetGormDB()
	// Move attachments to uncategorized
	db.Table(attachmentTable).Where("category_id = ?", id).
		Update("category_id", "")
	return db.Table(categoryTable).Where("id = ?", id).Delete(&AttachmentCategory{}).Error
}

// ListAttachments
func (s *AttachmentService) ListAttachments(ctx context.Context, tenantID string, filter *AttachmentFilter) (*AttachmentListResult, error) {
	attachmentTable, err := attachmentTableName(tenantID, (Attachment{}).TableName())
	if err != nil {
		return nil, err
	}
	db := s.db.GetGormDB().Table(attachmentTable)

	if filter.CategoryID != "" {
		db = db.Where("category_id = ?", filter.CategoryID)
	}
	if filter.FileType != "" {
		db = db.Where("file_type = ?", filter.FileType)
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
		filter.PerPage = 30
	}

	var list []Attachment
	offset := (filter.Page - 1) * filter.PerPage
	err = db.Order("created_at DESC").Offset(offset).Limit(filter.PerPage).Find(&list).Error
	return &AttachmentListResult{Data: list, Total: total, Page: filter.Page, PerPage: filter.PerPage}, err
}

// CreateAttachment records a new attachment
func (s *AttachmentService) CreateAttachment(ctx context.Context, tenantID string, att *Attachment) error {
	attachmentTable, err := attachmentTableName(tenantID, (Attachment{}).TableName())
	if err != nil {
		return err
	}
	att.ID = uuid.New().String()
	att.CreatedAt = time.Now()
	return s.db.GetGormDB().Table(attachmentTable).Create(att).Error
}

// DeleteAttachment
func (s *AttachmentService) DeleteAttachment(ctx context.Context, tenantID string, id string) error {
	attachmentTable, err := attachmentTableName(tenantID, (Attachment{}).TableName())
	if err != nil {
		return err
	}
	return s.db.GetGormDB().Table(attachmentTable).Where("id = ?", id).Delete(&Attachment{}).Error
}

// MoveAttachment
func (s *AttachmentService) MoveAttachment(ctx context.Context, tenantID string, id string, categoryID string) error {
	attachmentTable, err := attachmentTableName(tenantID, (Attachment{}).TableName())
	if err != nil {
		return err
	}
	return s.db.GetGormDB().Table(attachmentTable).Where("id = ?", id).
		Update("category_id", categoryID).Error
}
