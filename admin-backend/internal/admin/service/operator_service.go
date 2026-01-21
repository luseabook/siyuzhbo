package service

import (
	"context"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
)

// OperatorService handles operator management operations
type OperatorService struct {
	db   *database.PostgresPool
	repo *repository.OperatorRepository
	log  *logger.Logger
}

// NewOperatorService creates a new OperatorService
func NewOperatorService(db *database.PostgresPool, log *logger.Logger) *OperatorService {
	return &OperatorService{
		db:   db,
		repo: repository.NewOperatorRepository(db),
		log:  log,
	}
}

// Create creates a new operator for a tenant
func (s *OperatorService) Create(ctx context.Context, tenantID string, req *models.CreateOperatorRequest) (*models.Operator, error) {
	operator, err := s.repo.Create(ctx, tenantID, req)
	if err != nil {
		return nil, err
	}
	s.log.Info("Operator created", "tenant_id", tenantID, "operator_id", operator.ID, "phone", req.Phone)
	return operator, nil
}

// GetByID gets an operator by ID
func (s *OperatorService) GetByID(ctx context.Context, tenantID, operatorID string) (*models.Operator, error) {
	return s.repo.GetByID(ctx, tenantID, operatorID)
}

// List lists operators for a tenant
func (s *OperatorService) List(ctx context.Context, tenantID string, page, perPage int) (*models.OperatorListResponse, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return s.repo.List(ctx, tenantID, page, perPage)
}

// Update updates an operator
func (s *OperatorService) Update(ctx context.Context, tenantID, operatorID string, req *models.UpdateOperatorRequest) (*models.Operator, error) {
	operator, err := s.repo.Update(ctx, tenantID, operatorID, req)
	if err != nil {
		return nil, err
	}
	s.log.Info("Operator updated", "tenant_id", tenantID, "operator_id", operatorID)
	return operator, nil
}

// ResetPassword resets operator password to phone number (or default "123456" if phone is empty)
func (s *OperatorService) ResetPassword(ctx context.Context, tenantID, operatorID string) error {
	// Get operator to get phone number
	operator, err := s.repo.GetByID(ctx, tenantID, operatorID)
	if err != nil {
		return err
	}

	// Reset password to phone number, or default "123456" if phone is empty
	newPassword := operator.Phone
	if newPassword == "" {
		newPassword = "123456"
	}
	if err := s.repo.ResetPassword(ctx, tenantID, operatorID, newPassword); err != nil {
		return err
	}

	s.log.Info("Operator password reset", "tenant_id", tenantID, "operator_id", operatorID, "password_type", func() string {
		if operator.Phone == "" {
			return "default"
		}
		return "phone"
	}())
	return nil
}

// Delete deletes an operator
func (s *OperatorService) Delete(ctx context.Context, tenantID, operatorID string) error {
	if err := s.repo.Delete(ctx, tenantID, operatorID); err != nil {
		return err
	}
	s.log.Info("Operator deleted", "tenant_id", tenantID, "operator_id", operatorID)
	return nil
}
