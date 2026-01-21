package models

import "time"

// Operator represents a tenant operator/admin
type Operator struct {
	ID          string     `json:"id"`
	Username    string     `json:"username"`
	Password    string     `json:"-"` // Never expose password
	Name        string     `json:"name"`
	Phone       string     `json:"phone"`
	Email       string     `json:"email"`
	Avatar      string     `json:"avatar"`
	Role        string     `json:"role"`   // admin, operator
	Status      string     `json:"status"` // active, disabled
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	LastLoginIP string     `json:"last_login_ip,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateOperatorRequest represents request to create operator
// 用户名和默认密码都是手机号
type CreateOperatorRequest struct {
	Phone string `json:"phone" validate:"required,min=11,max=20"` // 手机号作为用户名和默认密码
	Name  string `json:"name" validate:"required,max=100"`
	Email string `json:"email" validate:"omitempty,email"`
	Role  string `json:"role" validate:"omitempty,oneof=admin operator"`
}

// UpdateOperatorRequest represents request to update operator
type UpdateOperatorRequest struct {
	Name   string `json:"name" validate:"omitempty,max=100"`
	Phone  string `json:"phone" validate:"omitempty,max=20"`
	Email  string `json:"email" validate:"omitempty,email"`
	Role   string `json:"role" validate:"omitempty,oneof=admin operator"`
	Status string `json:"status" validate:"omitempty,oneof=active disabled"`
}

// ResetPasswordRequest represents request to reset password
type ResetPasswordRequest struct {
	NewPassword string `json:"new_password" validate:"required,min=6,max=50"`
}

// OperatorListResponse represents paginated operator list
type OperatorListResponse struct {
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
	Data    []*Operator `json:"data"`
}
