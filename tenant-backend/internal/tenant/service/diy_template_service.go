package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// DiyTemplate represents a DIY template
type DiyTemplate struct {
	ID        string         `json:"id"`
	TenantID  *string        `json:"tenant_id,omitempty"`
	Name      string         `json:"name"`
	Category  string         `json:"category"`
	Thumbnail string         `json:"thumbnail"`
	Config    *DiyPageConfig `json:"config"`
	IsSystem  bool           `json:"is_system"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// DiyTemplateListResponse represents paginated list response
type DiyTemplateListResponse struct {
	Total   int           `json:"total"`
	Page    int           `json:"page"`
	PerPage int           `json:"per_page"`
	Data    []DiyTemplate `json:"data"`
}

// CreateTemplateRequest represents the request to create a template
type CreateTemplateRequest struct {
	Name      string         `json:"name"`
	Category  string         `json:"category"`
	Thumbnail string         `json:"thumbnail"`
	Config    *DiyPageConfig `json:"config"`
}

// ApplyTemplateRequest represents the request to apply a template
type ApplyTemplateRequest struct {
	TemplateID string `json:"template_id"`
}

// DiyTemplateService handles DIY template operations
type DiyTemplateService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewDiyTemplateService creates a new DIY template service
func NewDiyTemplateService(db *database.PostgresPool, log *logger.Logger) *DiyTemplateService {
	return &DiyTemplateService{
		db:  db,
		log: log,
	}
}

// ListTemplates returns paginated list of DIY templates
func (s *DiyTemplateService) ListTemplates(ctx context.Context, tenantSchema string, category string, page, perPage int) (*DiyTemplateListResponse, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	offset := (page - 1) * perPage

	// Count total - include system templates and tenant's own templates
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.diy_templates 
		WHERE is_system = true OR tenant_id = $1
	`, tenantSchema)
	args := []interface{}{tenantSchema}
	argIndex := 2

	if category != "" {
		countQuery = fmt.Sprintf(`
			SELECT COUNT(*) FROM %s.diy_templates 
			WHERE (is_system = true OR tenant_id = $1) AND category = $%d
		`, tenantSchema, argIndex)
		args = append(args, category)
		argIndex++
	}

	var total int
	err := s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		// Table might not exist, return empty list
		return &DiyTemplateListResponse{
			Total:   0,
			Page:    page,
			PerPage: perPage,
			Data:    []DiyTemplate{},
		}, nil
	}

	// Get templates
	query := fmt.Sprintf(`
		SELECT id, tenant_id, name, category, thumbnail, config, is_system, created_at, updated_at 
		FROM %s.diy_templates 
		WHERE is_system = true OR tenant_id = $1
	`, tenantSchema)
	queryArgs := []interface{}{tenantSchema}
	queryArgIndex := 2

	if category != "" {
		query = fmt.Sprintf(`
			SELECT id, tenant_id, name, category, thumbnail, config, is_system, created_at, updated_at 
			FROM %s.diy_templates 
			WHERE (is_system = true OR tenant_id = $1) AND category = $%d
		`, tenantSchema, queryArgIndex)
		queryArgs = append(queryArgs, category)
		queryArgIndex++
	}

	query += fmt.Sprintf(` ORDER BY is_system DESC, created_at DESC LIMIT $%d OFFSET $%d`, queryArgIndex, queryArgIndex+1)
	queryArgs = append(queryArgs, perPage, offset)

	rows, err := s.db.Pool().Query(ctx, query, queryArgs...)
	if err != nil {
		return &DiyTemplateListResponse{
			Total:   0,
			Page:    page,
			PerPage: perPage,
			Data:    []DiyTemplate{},
		}, nil
	}
	defer rows.Close()

	var templates []DiyTemplate
	for rows.Next() {
		var t DiyTemplate
		var configJSON string
		var tenantID *string
		err := rows.Scan(&t.ID, &tenantID, &t.Name, &t.Category, &t.Thumbnail, &configJSON, &t.IsSystem, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			continue
		}
		t.TenantID = tenantID
		var config DiyPageConfig
		if err := json.Unmarshal([]byte(configJSON), &config); err == nil {
			t.Config = &config
		}
		templates = append(templates, t)
	}

	if templates == nil {
		templates = []DiyTemplate{}
	}

	return &DiyTemplateListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    templates,
	}, nil
}

// GetTemplate returns a DIY template by ID
func (s *DiyTemplateService) GetTemplate(ctx context.Context, tenantSchema, id string) (*DiyTemplate, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, name, category, thumbnail, config, is_system, created_at, updated_at 
		FROM %s.diy_templates 
		WHERE id = $1 AND (is_system = true OR tenant_id = $2)
	`, tenantSchema)

	var t DiyTemplate
	var configJSON string
	var tenantID *string
	err := s.db.Pool().QueryRow(ctx, query, id, tenantSchema).Scan(
		&t.ID, &tenantID, &t.Name, &t.Category, &t.Thumbnail, &configJSON, &t.IsSystem, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	t.TenantID = tenantID
	var config DiyPageConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err == nil {
		t.Config = &config
	}

	return &t, nil
}

// CreateTemplate creates a new DIY template
func (s *DiyTemplateService) CreateTemplate(ctx context.Context, tenantSchema string, req *CreateTemplateRequest) (*DiyTemplate, error) {
	template := &DiyTemplate{
		ID:        uuid.New().String(),
		TenantID:  &tenantSchema,
		Name:      req.Name,
		Category:  req.Category,
		Thumbnail: req.Thumbnail,
		Config:    req.Config,
		IsSystem:  false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if template.Config == nil {
		template.Config = &DiyPageConfig{
			Page: PageSettings{
				Title:           template.Name,
				BackgroundColor: "#f5f5f5",
				BackgroundImage: "",
			},
			Components: []DIYComponent{},
		}
	}

	configJSON, err := json.Marshal(template.Config)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.diy_templates (id, tenant_id, name, category, thumbnail, config, is_system, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, tenantSchema)

	_, err = s.db.Pool().Exec(ctx, query,
		template.ID, template.TenantID, template.Name, template.Category, template.Thumbnail,
		configJSON, template.IsSystem, template.CreatedAt, template.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return template, nil
}

// DeleteTemplate deletes a DIY template (only non-system templates owned by tenant)
func (s *DiyTemplateService) DeleteTemplate(ctx context.Context, tenantSchema, id string) error {
	query := fmt.Sprintf(`
		DELETE FROM %s.diy_templates 
		WHERE id = $1 AND tenant_id = $2 AND is_system = false
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, query, id, tenantSchema)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("cannot delete system template or template not found")
	}
	return nil
}

// ApplyTemplate applies a template to a page
func (s *DiyTemplateService) ApplyTemplate(ctx context.Context, tenantSchema, pageID, templateID string) (*DiyPage, error) {
	// Get the template
	template, err := s.GetTemplate(ctx, tenantSchema, templateID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Get the page
	diyService := NewDIYService(s.db, s.log)
	page, err := diyService.GetDiyPage(ctx, tenantSchema, pageID)
	if err != nil {
		return nil, fmt.Errorf("page not found: %w", err)
	}

	// Apply template config to page
	page.Config = template.Config
	page.UpdatedAt = time.Now()

	// Update the page
	configJSON, err := json.Marshal(page.Config)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		UPDATE %s.diy_pages 
		SET config = $1, updated_at = $2
		WHERE id = $3
	`, tenantSchema)

	_, err = s.db.Pool().Exec(ctx, query, configJSON, page.UpdatedAt, pageID)
	if err != nil {
		return nil, err
	}

	return page, nil
}

// SavePageAsTemplate saves a page configuration as a new template
func (s *DiyTemplateService) SavePageAsTemplate(ctx context.Context, tenantSchema, pageID string, name, category, thumbnail string) (*DiyTemplate, error) {
	// Get the page
	diyService := NewDIYService(s.db, s.log)
	page, err := diyService.GetDiyPage(ctx, tenantSchema, pageID)
	if err != nil {
		return nil, fmt.Errorf("page not found: %w", err)
	}

	// Create template from page config
	req := &CreateTemplateRequest{
		Name:      name,
		Category:  category,
		Thumbnail: thumbnail,
		Config:    page.Config,
	}

	return s.CreateTemplate(ctx, tenantSchema, req)
}
