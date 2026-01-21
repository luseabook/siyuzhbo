package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrRoleNotFound      = errors.New("role not found")
)

// AdminUserRepository handles admin user database operations
type AdminUserRepository struct {
	db *database.PostgresPool
}

// NewAdminUserRepository creates a new AdminUserRepository
func NewAdminUserRepository(db *database.PostgresPool) *AdminUserRepository {
	return &AdminUserRepository{db: db}
}

// Create creates a new admin user
func (r *AdminUserRepository) Create(ctx context.Context, user *models.AdminUser) error {
	if user.ID == "" {
		user.ID = uuid.New().String()
	}
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	query := `
		INSERT INTO admin.users (id, username, password_hash, email, phone, real_name, avatar, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.Pool().Exec(ctx, query,
		user.ID, user.Username, user.PasswordHash, user.Email, user.Phone,
		user.RealName, user.Avatar, user.Status, user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrUserAlreadyExists
		}
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

// isUniqueViolation checks if the error is a unique constraint violation
func isUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505" // unique_violation
	}
	return false
}

// GetByID gets an admin user by ID
func (r *AdminUserRepository) GetByID(ctx context.Context, id string) (*models.AdminUser, error) {
	query := `
		SELECT id, username, password_hash, email, phone, real_name, avatar, status, 
		       last_login_at, last_login_ip, created_at, updated_at
		FROM admin.users WHERE id = $1
	`
	user := &models.AdminUser{}
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone,
		&user.RealName, &user.Avatar, &user.Status, &user.LastLoginAt, &user.LastLoginIP,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

// GetByUsername gets an admin user by username
func (r *AdminUserRepository) GetByUsername(ctx context.Context, username string) (*models.AdminUser, error) {
	query := `
		SELECT id, username, password_hash, 
		       COALESCE(email, ''), COALESCE(phone, ''), COALESCE(real_name, ''), 
		       COALESCE(avatar, ''), status, last_login_at, 
		       COALESCE(last_login_ip, ''), created_at, updated_at
		FROM admin.users WHERE username = $1
	`
	user := &models.AdminUser{}
	err := r.db.Pool().QueryRow(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone,
		&user.RealName, &user.Avatar, &user.Status, &user.LastLoginAt, &user.LastLoginIP,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}
	return user, nil
}


// Update updates an admin user
func (r *AdminUserRepository) Update(ctx context.Context, user *models.AdminUser) error {
	user.UpdatedAt = time.Now()
	query := `
		UPDATE admin.users 
		SET email = $2, phone = $3, real_name = $4, avatar = $5, status = $6, updated_at = $7
		WHERE id = $1
	`
	result, err := r.db.Pool().Exec(ctx, query,
		user.ID, user.Email, user.Phone, user.RealName, user.Avatar, user.Status, user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// UpdatePassword updates user password
func (r *AdminUserRepository) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	query := `UPDATE admin.users SET password_hash = $2, updated_at = $3 WHERE id = $1`
	result, err := r.db.Pool().Exec(ctx, query, userID, passwordHash, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// UpdateLoginInfo updates user login information
func (r *AdminUserRepository) UpdateLoginInfo(ctx context.Context, userID, ip string) error {
	query := `UPDATE admin.users SET last_login_at = $2, last_login_ip = $3, updated_at = $4 WHERE id = $1`
	now := time.Now()
	_, err := r.db.Pool().Exec(ctx, query, userID, now, ip, now)
	if err != nil {
		return fmt.Errorf("failed to update login info: %w", err)
	}
	return nil
}

// Delete deletes an admin user
func (r *AdminUserRepository) Delete(ctx context.Context, id string) error {
	// First delete user roles
	_, err := r.db.Pool().Exec(ctx, `DELETE FROM admin.user_roles WHERE user_id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete user roles: %w", err)
	}

	// Then delete user
	result, err := r.db.Pool().Exec(ctx, `DELETE FROM admin.users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// List lists admin users with pagination
func (r *AdminUserRepository) List(ctx context.Context, page, perPage int, status string) (*models.AdminUserListResponse, error) {
	offset := (page - 1) * perPage

	// Count total
	countQuery := `SELECT COUNT(*) FROM admin.users WHERE ($1 = '' OR status = $1)`
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, status).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// Get users
	query := `
		SELECT id, username, password_hash, email, phone, real_name, avatar, status,
		       last_login_at, last_login_ip, created_at, updated_at
		FROM admin.users 
		WHERE ($1 = '' OR status = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Pool().Query(ctx, query, status, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	users := make([]*models.AdminUser, 0)
	for rows.Next() {
		user := &models.AdminUser{}
		err := rows.Scan(
			&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Phone,
			&user.RealName, &user.Avatar, &user.Status, &user.LastLoginAt, &user.LastLoginIP,
			&user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		user.PasswordHash = "" // Clear password hash
		users = append(users, user)
	}

	return &models.AdminUserListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    users,
	}, nil
}

// GetUserRoles gets roles for a user
func (r *AdminUserRepository) GetUserRoles(ctx context.Context, userID string) ([]*models.Role, error) {
	query := `
		SELECT r.id, r.name, COALESCE(r.description, ''), r.created_at, r.updated_at
		FROM admin.roles r
		INNER JOIN admin.user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`
	rows, err := r.db.Pool().Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	defer rows.Close()

	roles := make([]*models.Role, 0)
	for rows.Next() {
		role := &models.Role{}
		err := rows.Scan(&role.ID, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan role: %w", err)
		}
		
		// Get permissions for this role
		permQuery := `
			SELECT p.code FROM admin.permissions p
			INNER JOIN admin.role_permissions rp ON p.id = rp.permission_id
			WHERE rp.role_id = $1
		`
		permRows, err := r.db.Pool().Query(ctx, permQuery, role.ID)
		if err == nil {
			defer permRows.Close()
			for permRows.Next() {
				var code string
				if permRows.Scan(&code) == nil {
					role.Permissions = append(role.Permissions, code)
				}
			}
		}
		
		roles = append(roles, role)
	}
	return roles, nil
}

// AssignRoles assigns roles to a user
func (r *AdminUserRepository) AssignRoles(ctx context.Context, userID string, roleIDs []string) error {
	// Delete existing roles
	_, err := r.db.Pool().Exec(ctx, `DELETE FROM admin.user_roles WHERE user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("failed to delete existing roles: %w", err)
	}

	// Insert new roles
	for _, roleID := range roleIDs {
		_, err := r.db.Pool().Exec(ctx, 
			`INSERT INTO admin.user_roles (user_id, role_id) VALUES ($1, $2)`,
			userID, roleID,
		)
		if err != nil {
			return fmt.Errorf("failed to assign role: %w", err)
		}
	}
	return nil
}

// GetUserPermissions gets all permissions for a user (from all roles)
func (r *AdminUserRepository) GetUserPermissions(ctx context.Context, userID string) ([]string, error) {
	roles, err := r.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}

	permissionSet := make(map[string]bool)
	for _, role := range roles {
		for _, perm := range role.Permissions {
			permissionSet[perm] = true
		}
	}

	permissions := make([]string, 0, len(permissionSet))
	for perm := range permissionSet {
		permissions = append(permissions, perm)
	}
	return permissions, nil
}
