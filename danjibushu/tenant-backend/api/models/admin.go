package models

import "time"

// AdminUser represents an admin user in the system
type AdminUser struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"` // Hidden from JSON
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	RealName     string    `json:"real_name"`
	Avatar       string    `json:"avatar"`
	Status       string    `json:"status"` // active, disabled
	LastLoginAt  *time.Time `json:"last_login_at"`
	LastLoginIP  string    `json:"last_login_ip"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Role represents a role in the system
type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Permission represents a permission
type Permission struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Module      string `json:"module"`
}

// UserRole represents user-role association
type UserRole struct {
	UserID string `json:"user_id"`
	RoleID string `json:"role_id"`
}

// LoginRequest represents login request
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents login response
type LoginResponse struct {
	Token        string     `json:"token"`
	RefreshToken string     `json:"refresh_token"`
	ExpiresAt    time.Time  `json:"expires_at"`
	User         *AdminUser `json:"user"`
}

// RefreshTokenRequest represents token refresh request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// RefreshTokenResponse represents token refresh response
type RefreshTokenResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// CreateAdminUserRequest represents request to create admin user
type CreateAdminUserRequest struct {
	Username string   `json:"username" validate:"required,min=3,max=50"`
	Password string   `json:"password" validate:"required,min=6"`
	Email    string   `json:"email" validate:"omitempty,email"`
	Phone    string   `json:"phone"`
	RealName string   `json:"real_name"`
	RoleIDs  []string `json:"role_ids"`
}

// UpdateAdminUserRequest represents request to update admin user
type UpdateAdminUserRequest struct {
	Email    string   `json:"email" validate:"omitempty,email"`
	Phone    string   `json:"phone"`
	RealName string   `json:"real_name"`
	Avatar   string   `json:"avatar"`
	Status   string   `json:"status"`
	RoleIDs  []string `json:"role_ids"`
}

// ChangePasswordRequest represents password change request
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

// AdminUserListResponse represents paginated admin user list
type AdminUserListResponse struct {
	Total   int64        `json:"total"`
	Page    int          `json:"page"`
	PerPage int          `json:"per_page"`
	Data    []*AdminUser `json:"data"`
}

// AdminUserWithRoles represents admin user with roles
type AdminUserWithRoles struct {
	AdminUser
	Roles []*Role `json:"roles"`
}

// CreateRoleRequest represents request to create role
type CreateRoleRequest struct {
	Name        string   `json:"name" validate:"required"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// UpdateRoleRequest represents request to update role
type UpdateRoleRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// RoleListResponse represents paginated role list
type RoleListResponse struct {
	Total   int64   `json:"total"`
	Page    int     `json:"page"`
	PerPage int     `json:"per_page"`
	Data    []*Role `json:"data"`
}

// AssignRolesRequest represents request to assign roles to user
type AssignRolesRequest struct {
	RoleIDs []string `json:"role_ids" validate:"required"`
}

// OperationLog represents an operation log entry
type OperationLog struct {
	ID         string                 `json:"id"`
	UserID     string                 `json:"user_id"`
	Username   string                 `json:"username,omitempty"` // Populated from join
	Action     string                 `json:"action"`
	Resource   string                 `json:"resource"`
	ResourceID string                 `json:"resource_id"`
	Details    map[string]interface{} `json:"details"`
	IPAddress  string                 `json:"ip_address"`
	CreatedAt  time.Time              `json:"created_at"`
}

// LoginLog represents a login log entry
type LoginLog struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Success   bool      `json:"success"`
	Message   string    `json:"message,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// OperationLogListRequest represents request to list operation logs
type OperationLogListRequest struct {
	Page       int    `query:"page"`
	PerPage    int    `query:"per_page"`
	UserID     string `query:"user_id"`
	Action     string `query:"action"`
	Resource   string `query:"resource"`
	StartTime  string `query:"start_time"`
	EndTime    string `query:"end_time"`
}

// OperationLogListResponse represents paginated operation log list
type OperationLogListResponse struct {
	Total   int64           `json:"total"`
	Page    int             `json:"page"`
	PerPage int             `json:"per_page"`
	Data    []*OperationLog `json:"data"`
}

// LoginLogListRequest represents request to list login logs
type LoginLogListRequest struct {
	Page      int    `query:"page"`
	PerPage   int    `query:"per_page"`
	UserID    string `query:"user_id"`
	Username  string `query:"username"`
	Success   *bool  `query:"success"`
	StartTime string `query:"start_time"`
	EndTime   string `query:"end_time"`
}

// LoginLogListResponse represents paginated login log list
type LoginLogListResponse struct {
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
	Data    []*LoginLog `json:"data"`
}
