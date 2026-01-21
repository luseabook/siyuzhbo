package service

import (
	"context"
	"errors"
	"fmt"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"

	"github.com/google/uuid"
)

var (
	ErrPasswordMismatch = errors.New("old password is incorrect")
)

// AdminUserService handles admin user operations
type AdminUserService struct {
	userRepo *repository.AdminUserRepository
}

// NewAdminUserService creates a new AdminUserService
func NewAdminUserService(userRepo *repository.AdminUserRepository) *AdminUserService {
	return &AdminUserService{userRepo: userRepo}
}

// Create creates a new admin user
func (s *AdminUserService) Create(ctx context.Context, req *models.CreateAdminUserRequest) (*models.AdminUser, error) {
	// Hash password
	passwordHash, err := HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.AdminUser{
		ID:           uuid.New().String(),
		Username:     req.Username,
		PasswordHash: passwordHash,
		Email:        req.Email,
		Phone:        req.Phone,
		RealName:     req.RealName,
		Status:       "active",
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Assign roles if provided
	if len(req.RoleIDs) > 0 {
		if err := s.userRepo.AssignRoles(ctx, user.ID, req.RoleIDs); err != nil {
			return nil, fmt.Errorf("failed to assign roles: %w", err)
		}
	}

	// Clear password hash before returning
	user.PasswordHash = ""
	return user, nil
}

// GetByID gets an admin user by ID
func (s *AdminUserService) GetByID(ctx context.Context, id string) (*models.AdminUserWithRoles, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	roles, err := s.userRepo.GetUserRoles(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}

	user.PasswordHash = ""
	return &models.AdminUserWithRoles{
		AdminUser: *user,
		Roles:     roles,
	}, nil
}

// Update updates an admin user
func (s *AdminUserService) Update(ctx context.Context, id string, req *models.UpdateAdminUserRequest) (*models.AdminUser, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.RealName != "" {
		user.RealName = req.RealName
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Status != "" {
		user.Status = req.Status
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	// Update roles if provided
	if req.RoleIDs != nil {
		if err := s.userRepo.AssignRoles(ctx, id, req.RoleIDs); err != nil {
			return nil, fmt.Errorf("failed to assign roles: %w", err)
		}
	}

	user.PasswordHash = ""
	return user, nil
}

// Delete deletes an admin user
func (s *AdminUserService) Delete(ctx context.Context, id string) error {
	return s.userRepo.Delete(ctx, id)
}

// List lists admin users with pagination
func (s *AdminUserService) List(ctx context.Context, page, perPage int, status string) (*models.AdminUserListResponse, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return s.userRepo.List(ctx, page, perPage, status)
}

// ChangePassword changes user password
func (s *AdminUserService) ChangePassword(ctx context.Context, userID string, req *models.ChangePasswordRequest) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Verify old password
	if !CheckPassword(req.OldPassword, user.PasswordHash) {
		return ErrPasswordMismatch
	}

	// Hash new password
	newHash, err := HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	return s.userRepo.UpdatePassword(ctx, userID, newHash)
}

// AssignRoles assigns roles to a user
func (s *AdminUserService) AssignRoles(ctx context.Context, userID string, roleIDs []string) error {
	// Verify user exists
	_, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	return s.userRepo.AssignRoles(ctx, userID, roleIDs)
}

// GetUserPermissions gets all permissions for a user
func (s *AdminUserService) GetUserPermissions(ctx context.Context, userID string) ([]string, error) {
	return s.userRepo.GetUserPermissions(ctx, userID)
}

// ResetPassword resets user password to a new value
func (s *AdminUserService) ResetPassword(ctx context.Context, userID string, newPassword string) error {
	// Verify user exists
	_, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Hash new password
	newHash, err := HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	return s.userRepo.UpdatePassword(ctx, userID, newHash)
}
