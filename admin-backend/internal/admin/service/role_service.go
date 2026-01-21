package service

import (
	"context"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
)

// RoleService handles role operations
type RoleService struct {
	roleRepo *repository.RoleRepository
}

// NewRoleService creates a new RoleService
func NewRoleService(roleRepo *repository.RoleRepository) *RoleService {
	return &RoleService{roleRepo: roleRepo}
}

// Create creates a new role
func (s *RoleService) Create(ctx context.Context, req *models.CreateRoleRequest) (*models.Role, error) {
	role := &models.Role{
		Name:        req.Name,
		Description: req.Description,
		Permissions: req.Permissions,
	}

	if err := s.roleRepo.Create(ctx, role); err != nil {
		return nil, err
	}

	return role, nil
}

// GetByID gets a role by ID
func (s *RoleService) GetByID(ctx context.Context, id string) (*models.Role, error) {
	return s.roleRepo.GetByID(ctx, id)
}

// Update updates a role
func (s *RoleService) Update(ctx context.Context, id string, req *models.UpdateRoleRequest) (*models.Role, error) {
	role, err := s.roleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		role.Name = req.Name
	}
	if req.Description != "" {
		role.Description = req.Description
	}
	if req.Permissions != nil {
		role.Permissions = req.Permissions
	}

	if err := s.roleRepo.Update(ctx, role); err != nil {
		return nil, err
	}

	return role, nil
}

// Delete deletes a role
func (s *RoleService) Delete(ctx context.Context, id string) error {
	return s.roleRepo.Delete(ctx, id)
}

// List lists roles with pagination
func (s *RoleService) List(ctx context.Context, page, perPage int) (*models.RoleListResponse, error) {
	return s.roleRepo.List(ctx, page, perPage)
}

// GetAllPermissions returns all available permissions
func (s *RoleService) GetAllPermissions() []*models.Permission {
	return s.roleRepo.GetAllPermissions()
}

// UpdatePermissions updates permissions for a role
func (s *RoleService) UpdatePermissions(ctx context.Context, id string, permissionIDs []string) error {
	role, err := s.roleRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	role.Permissions = permissionIDs
	return s.roleRepo.Update(ctx, role)
}
