package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// SpecTemplateService handles spec template management operations
type SpecTemplateService struct {
	db   *database.PostgresPool
	repo *repository.SpecTemplateRepository
	log  *logger.Logger
}

// NewSpecTemplateService creates a new SpecTemplateService
func NewSpecTemplateService(db *database.PostgresPool, log *logger.Logger) *SpecTemplateService {
	return &SpecTemplateService{
		db:   db,
		repo: repository.NewSpecTemplateRepository(db),
		log:  log,
	}
}

// Create creates a new spec template
// Requirements 44.1: Create template with spec name and value list
func (s *SpecTemplateService) Create(ctx context.Context, tenantID string, req *models.CreateSpecTemplateRequest) (*models.SpecTemplate, error) {
	// Validate spec values
	if len(req.SpecValues) == 0 {
		return nil, fmt.Errorf("spec values are required")
	}
	for _, sv := range req.SpecValues {
		if sv.Name == "" {
			return nil, fmt.Errorf("spec name is required")
		}
		if len(sv.Values) == 0 {
			return nil, fmt.Errorf("spec values list cannot be empty for spec: %s", sv.Name)
		}
	}

	template := &models.SpecTemplate{
		Name:       req.Name,
		SpecValues: req.SpecValues,
	}

	if err := s.repo.Create(ctx, tenantID, template); err != nil {
		return nil, err
	}

	s.log.Info("Spec template created", "tenant_id", tenantID, "template_id", template.ID, "name", template.Name)
	return template, nil
}

// GetByID gets a spec template by ID
func (s *SpecTemplateService) GetByID(ctx context.Context, tenantID, id string) (*models.SpecTemplate, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Update updates a spec template
// Requirements 44.2: Update template information
func (s *SpecTemplateService) Update(ctx context.Context, tenantID, id string, req *models.UpdateSpecTemplateRequest) (*models.SpecTemplate, error) {
	// Validate spec values if provided
	if len(req.SpecValues) > 0 {
		for _, sv := range req.SpecValues {
			if sv.Name == "" {
				return nil, fmt.Errorf("spec name is required")
			}
			if len(sv.Values) == 0 {
				return nil, fmt.Errorf("spec values list cannot be empty for spec: %s", sv.Name)
			}
		}
	}

	template, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Spec template updated", "tenant_id", tenantID, "template_id", id)
	return template, nil
}

// Delete deletes a spec template
// Requirements 44.3: Delete template without affecting products that used it
func (s *SpecTemplateService) Delete(ctx context.Context, tenantID, id string) error {
	// Check if template exists first
	template, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Spec template deleted", "tenant_id", tenantID, "template_id", id, "name", template.Name)
	return nil
}

// List lists spec templates with pagination and filtering
func (s *SpecTemplateService) List(ctx context.Context, tenantID string, filter *models.SpecTemplateFilter) (*models.SpecTemplateListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// ListAll lists all spec templates without pagination
func (s *SpecTemplateService) ListAll(ctx context.Context, tenantID string) ([]*models.SpecTemplate, error) {
	return s.repo.ListAll(ctx, tenantID)
}
