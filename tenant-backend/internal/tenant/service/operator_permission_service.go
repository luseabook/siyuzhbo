package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// OperatorPermissionService handles operator and permission management
type OperatorPermissionService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewOperatorPermissionService creates a new OperatorPermissionService
func NewOperatorPermissionService(db *database.PostgresPool, log *logger.Logger) *OperatorPermissionService {
	return &OperatorPermissionService{db: db, log: log}
}

// Operator represents an operator entity
type OperatorEntity struct {
	ID          string     `json:"id"`
	TenantID    string     `json:"tenant_id"`
	Username    string     `json:"username"`
	Name        string     `json:"name"`
	Phone       string     `json:"phone"`
	Email       string     `json:"email"`
	Avatar      string     `json:"avatar"`
	RoleID      string     `json:"role_id"`
	RoleName    string     `json:"role_name"`
	Status      int        `json:"status"` // 1: active, 0: disabled
	LastLoginAt *time.Time `json:"last_login_at"`
	LastLoginIP string     `json:"last_login_ip"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Role represents a role entity
type Role struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
	IsSystem    bool      `json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateOperatorRequest represents the request to create an operator
type CreateOperatorRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	RoleID   string `json:"role_id"`
}

// UpdateOperatorRequest represents the request to update an operator
type UpdateOperatorRequest struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
	RoleID string `json:"role_id"`
	Status int    `json:"status"`
}


// CreateOperator creates a new operator with hashed password
// **Validates: Requirements 3.1**
func (s *OperatorPermissionService) CreateOperator(ctx context.Context, tenantID string, req *CreateOperatorRequest) (*OperatorEntity, error) {
	schema := database.GetSchemaName(tenantID)

	// Validate required fields
	if req.Username == "" {
		return nil, fmt.Errorf("用户名不能为空")
	}
	if req.Password == "" {
		return nil, fmt.Errorf("密码不能为空")
	}
	if len(req.Password) < 6 {
		return nil, fmt.Errorf("密码长度不能少于6位")
	}

	// Check if username already exists
	var count int
	checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.operators WHERE username = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, req.Username).Scan(&count)
	if err != nil {
		return nil, fmt.Errorf("检查用户名失败: %w", err)
	}
	if count > 0 {
		return nil, fmt.Errorf("用户名已存在")
	}

	// Validate role exists if provided
	if req.RoleID != "" {
		var roleExists bool
		roleQuery := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.roles WHERE id = $1)`, schema)
		err = s.db.Pool().QueryRow(ctx, roleQuery, req.RoleID).Scan(&roleExists)
		if err != nil || !roleExists {
			return nil, fmt.Errorf("角色不存在")
		}
	}

	// Hash password using bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	id := uuid.New().String()
	now := time.Now()

	// Insert operator
	query := fmt.Sprintf(`
		INSERT INTO %s.operators (id, tenant_id, username, password, name, phone, email, role_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 1, $9, $10)
	`, schema)

	var roleID interface{} = nil
	if req.RoleID != "" {
		roleID = req.RoleID
	}

	_, err = s.db.Pool().Exec(ctx, query, id, tenantID, req.Username, string(hashedPassword), req.Name, req.Phone, req.Email, roleID, now, now)
	if err != nil {
		return nil, fmt.Errorf("创建操作员失败: %w", err)
	}

	s.log.Info("Operator created", "tenant_id", tenantID, "operator_id", id, "username", req.Username)

	return &OperatorEntity{
		ID:        id,
		TenantID:  tenantID,
		Username:  req.Username,
		Name:      req.Name,
		Phone:     req.Phone,
		Email:     req.Email,
		RoleID:    req.RoleID,
		Status:    1,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}


// UpdateOperator updates an operator's information
// Records permission change log if role changed
// **Validates: Requirements 3.5**
func (s *OperatorPermissionService) UpdateOperator(ctx context.Context, tenantID, operatorID string, req *UpdateOperatorRequest) error {
	schema := database.GetSchemaName(tenantID)

	// Check if operator exists and get current role
	var currentRoleID sql.NullString
	checkQuery := fmt.Sprintf(`SELECT role_id FROM %s.operators WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, operatorID).Scan(&currentRoleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("操作员不存在")
		}
		return fmt.Errorf("查询操作员失败: %w", err)
	}

	// Validate role exists if provided
	if req.RoleID != "" {
		var roleExists bool
		roleQuery := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.roles WHERE id = $1)`, schema)
		err = s.db.Pool().QueryRow(ctx, roleQuery, req.RoleID).Scan(&roleExists)
		if err != nil || !roleExists {
			return fmt.Errorf("角色不存在")
		}
	}

	now := time.Now()

	// Update operator
	var roleID interface{} = nil
	if req.RoleID != "" {
		roleID = req.RoleID
	}

	query := fmt.Sprintf(`
		UPDATE %s.operators SET name = $1, phone = $2, email = $3, role_id = $4, status = $5, updated_at = $6
		WHERE id = $7
	`, schema)

	_, err = s.db.Pool().Exec(ctx, query, req.Name, req.Phone, req.Email, roleID, req.Status, now, operatorID)
	if err != nil {
		return fmt.Errorf("更新操作员失败: %w", err)
	}

	// Log permission change if role changed
	oldRoleID := ""
	if currentRoleID.Valid {
		oldRoleID = currentRoleID.String
	}
	if oldRoleID != req.RoleID {
		s.logPermissionChange(ctx, schema, operatorID, oldRoleID, req.RoleID)
	}

	s.log.Info("Operator updated", "tenant_id", tenantID, "operator_id", operatorID)
	return nil
}

// logPermissionChange logs permission changes for audit
func (s *OperatorPermissionService) logPermissionChange(ctx context.Context, schema, operatorID, oldRoleID, newRoleID string) {
	// Log to spread_rebind_logs table with operation_type = "permission_change"
	id := uuid.New().String()
	query := fmt.Sprintf(`
		INSERT INTO %s.spread_rebind_logs (id, tenant_id, operation_type, operator_id, operator_name, target_ids, old_value, new_value, affected_count, remark, created_at)
		VALUES ($1, $2, 'permission_change', $3, '', $4, $5, $6, 1, '角色权限变更', $7)
	`, schema)
	s.db.Pool().Exec(ctx, query, id, schema, operatorID, []string{operatorID}, oldRoleID, newRoleID, time.Now())
}


// AssignPermissions assigns a role to an operator
// **Validates: Requirements 3.2**
func (s *OperatorPermissionService) AssignPermissions(ctx context.Context, tenantID, operatorID, roleID string) error {
	schema := database.GetSchemaName(tenantID)

	// Check if operator exists and get current role
	var currentRoleID sql.NullString
	checkQuery := fmt.Sprintf(`SELECT role_id FROM %s.operators WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, operatorID).Scan(&currentRoleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("操作员不存在")
		}
		return fmt.Errorf("查询操作员失败: %w", err)
	}

	// Validate role exists
	if roleID != "" {
		var roleExists bool
		roleQuery := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.roles WHERE id = $1)`, schema)
		err = s.db.Pool().QueryRow(ctx, roleQuery, roleID).Scan(&roleExists)
		if err != nil || !roleExists {
			return fmt.Errorf("角色不存在")
		}
	}

	now := time.Now()

	// Update operator's role
	var roleIDValue interface{} = nil
	if roleID != "" {
		roleIDValue = roleID
	}

	query := fmt.Sprintf(`UPDATE %s.operators SET role_id = $1, updated_at = $2 WHERE id = $3`, schema)
	_, err = s.db.Pool().Exec(ctx, query, roleIDValue, now, operatorID)
	if err != nil {
		return fmt.Errorf("分配权限失败: %w", err)
	}

	// Log permission change
	oldRoleID := ""
	if currentRoleID.Valid {
		oldRoleID = currentRoleID.String
	}
	if oldRoleID != roleID {
		s.logPermissionChange(ctx, schema, operatorID, oldRoleID, roleID)
	}

	s.log.Info("Permissions assigned", "tenant_id", tenantID, "operator_id", operatorID, "role_id", roleID)
	return nil
}


// CheckPermission checks if an operator has a specific permission
// Returns true if the operator has the permission, false otherwise
// **Validates: Requirements 3.4**
func (s *OperatorPermissionService) CheckPermission(ctx context.Context, tenantID, operatorID, permission string) bool {
	schema := database.GetSchemaName(tenantID)

	// Get operator's role_id and status
	var roleID sql.NullString
	var status int
	query := fmt.Sprintf(`SELECT role_id, status FROM %s.operators WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, query, operatorID).Scan(&roleID, &status)
	if err != nil {
		s.log.Error("Failed to get operator", "error", err, "operator_id", operatorID)
		return false
	}

	// Check if operator is disabled
	if status != 1 {
		return false
	}

	// If no role assigned, no permissions
	if !roleID.Valid || roleID.String == "" {
		return false
	}

	// Get role's permissions
	var permissionsJSON []byte
	roleQuery := fmt.Sprintf(`SELECT permissions FROM %s.roles WHERE id = $1`, schema)
	err = s.db.Pool().QueryRow(ctx, roleQuery, roleID.String).Scan(&permissionsJSON)
	if err != nil {
		s.log.Error("Failed to get role permissions", "error", err, "role_id", roleID.String)
		return false
	}

	// Parse permissions JSON
	var permissions []string
	if err := json.Unmarshal(permissionsJSON, &permissions); err != nil {
		s.log.Error("Failed to parse permissions", "error", err)
		return false
	}

	// Check if permission exists in the list
	for _, p := range permissions {
		if p == permission || p == "*" {
			return true
		}
	}

	return false
}

// CheckPermissionWithRole checks if a role has a specific permission
// This is a helper function for permission checking without operator context
func (s *OperatorPermissionService) CheckPermissionWithRole(ctx context.Context, tenantID, roleID, permission string) bool {
	schema := database.GetSchemaName(tenantID)

	// Get role's permissions
	var permissionsJSON []byte
	roleQuery := fmt.Sprintf(`SELECT permissions FROM %s.roles WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, roleQuery, roleID).Scan(&permissionsJSON)
	if err != nil {
		return false
	}

	// Parse permissions JSON
	var permissions []string
	if err := json.Unmarshal(permissionsJSON, &permissions); err != nil {
		return false
	}

	// Check if permission exists in the list
	for _, p := range permissions {
		if p == permission || p == "*" {
			return true
		}
	}

	return false
}


// DisableOperator disables an operator account
// **Validates: Requirements 3.6**
func (s *OperatorPermissionService) DisableOperator(ctx context.Context, tenantID, operatorID string) error {
	schema := database.GetSchemaName(tenantID)

	// Check if operator exists
	var exists bool
	checkQuery := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.operators WHERE id = $1)`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, operatorID).Scan(&exists)
	if err != nil || !exists {
		return fmt.Errorf("操作员不存在")
	}

	now := time.Now()

	// Disable operator
	query := fmt.Sprintf(`UPDATE %s.operators SET status = 0, updated_at = $1 WHERE id = $2`, schema)
	_, err = s.db.Pool().Exec(ctx, query, now, operatorID)
	if err != nil {
		return fmt.Errorf("禁用操作员失败: %w", err)
	}

	// Terminate all active sessions (by invalidating tokens)
	// In a real implementation, this would involve:
	// 1. Adding the operator to a blacklist in Redis
	// 2. Or updating a session table to mark all sessions as invalid
	// For now, we log the action - the JWT validation should check operator status
	s.log.Info("Operator disabled", "tenant_id", tenantID, "operator_id", operatorID)

	return nil
}

// EnableOperator enables a disabled operator account
func (s *OperatorPermissionService) EnableOperator(ctx context.Context, tenantID, operatorID string) error {
	schema := database.GetSchemaName(tenantID)

	// Check if operator exists
	var exists bool
	checkQuery := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.operators WHERE id = $1)`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, operatorID).Scan(&exists)
	if err != nil || !exists {
		return fmt.Errorf("操作员不存在")
	}

	now := time.Now()

	// Enable operator
	query := fmt.Sprintf(`UPDATE %s.operators SET status = 1, updated_at = $1 WHERE id = $2`, schema)
	_, err = s.db.Pool().Exec(ctx, query, now, operatorID)
	if err != nil {
		return fmt.Errorf("启用操作员失败: %w", err)
	}

	s.log.Info("Operator enabled", "tenant_id", tenantID, "operator_id", operatorID)
	return nil
}


// GetOperatorPermissions returns the list of permissions for an operator
// **Validates: Requirements 3.3**
func (s *OperatorPermissionService) GetOperatorPermissions(ctx context.Context, tenantID, operatorID string) ([]string, error) {
	schema := database.GetSchemaName(tenantID)

	// Get operator's role_id
	var roleID sql.NullString
	var status int
	query := fmt.Sprintf(`SELECT role_id, status FROM %s.operators WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, query, operatorID).Scan(&roleID, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("操作员不存在")
		}
		return nil, fmt.Errorf("查询操作员失败: %w", err)
	}

	// Check if operator is disabled
	if status != 1 {
		return []string{}, nil // Disabled operators have no permissions
	}

	// If no role assigned, return empty permissions
	if !roleID.Valid || roleID.String == "" {
		return []string{}, nil
	}

	// Get role's permissions
	var permissionsJSON []byte
	roleQuery := fmt.Sprintf(`SELECT permissions FROM %s.roles WHERE id = $1`, schema)
	err = s.db.Pool().QueryRow(ctx, roleQuery, roleID.String).Scan(&permissionsJSON)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("查询角色权限失败: %w", err)
	}

	// Parse permissions JSON
	var permissions []string
	if err := json.Unmarshal(permissionsJSON, &permissions); err != nil {
		return nil, fmt.Errorf("解析权限失败: %w", err)
	}

	return permissions, nil
}


// GetOperatorByID gets an operator by ID
func (s *OperatorPermissionService) GetOperatorByID(ctx context.Context, tenantID, operatorID string) (*OperatorEntity, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT o.id, o.tenant_id, o.username, COALESCE(o.name, ''), COALESCE(o.phone, ''), 
			COALESCE(o.email, ''), COALESCE(o.avatar, ''), COALESCE(o.role_id::text, ''), 
			COALESCE(r.name, '') as role_name, o.status, o.last_login_at, 
			COALESCE(o.last_login_ip, ''), o.created_at, o.updated_at
		FROM %s.operators o
		LEFT JOIN %s.roles r ON o.role_id = r.id
		WHERE o.id = $1
	`, schema, schema)

	var op OperatorEntity
	var lastLoginAt sql.NullTime
	err := s.db.Pool().QueryRow(ctx, query, operatorID).Scan(
		&op.ID, &op.TenantID, &op.Username, &op.Name, &op.Phone, &op.Email, &op.Avatar,
		&op.RoleID, &op.RoleName, &op.Status, &lastLoginAt, &op.LastLoginIP, &op.CreatedAt, &op.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("操作员不存在")
		}
		return nil, fmt.Errorf("查询操作员失败: %w", err)
	}

	if lastLoginAt.Valid {
		op.LastLoginAt = &lastLoginAt.Time
	}

	return &op, nil
}

// GetOperatorList gets a paginated list of operators
func (s *OperatorPermissionService) GetOperatorList(ctx context.Context, tenantID string, keyword string, status int, page, pageSize int) ([]*OperatorEntity, int64, error) {
	schema := database.GetSchemaName(tenantID)

	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if keyword != "" {
		where += fmt.Sprintf(" AND (o.username ILIKE $%d OR o.name ILIKE $%d OR o.phone ILIKE $%d)", argIndex, argIndex, argIndex)
		args = append(args, "%"+keyword+"%")
		argIndex++
	}
	if status >= 0 {
		where += fmt.Sprintf(" AND o.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}

	// Count total
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.operators o %s`, schema, where)
	var total int64
	s.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)

	// Pagination
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT o.id, o.tenant_id, o.username, COALESCE(o.name, ''), COALESCE(o.phone, ''), 
			COALESCE(o.email, ''), COALESCE(o.avatar, ''), COALESCE(o.role_id::text, ''), 
			COALESCE(r.name, '') as role_name, o.status, o.last_login_at, 
			COALESCE(o.last_login_ip, ''), o.created_at, o.updated_at
		FROM %s.operators o
		LEFT JOIN %s.roles r ON o.role_id = r.id
		%s
		ORDER BY o.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := s.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*OperatorEntity
	for rows.Next() {
		var op OperatorEntity
		var lastLoginAt sql.NullTime
		if err := rows.Scan(&op.ID, &op.TenantID, &op.Username, &op.Name, &op.Phone, &op.Email, &op.Avatar,
			&op.RoleID, &op.RoleName, &op.Status, &lastLoginAt, &op.LastLoginIP, &op.CreatedAt, &op.UpdatedAt); err != nil {
			continue
		}
		if lastLoginAt.Valid {
			op.LastLoginAt = &lastLoginAt.Time
		}
		list = append(list, &op)
	}

	return list, total, nil
}

// DeleteOperator deletes an operator
func (s *OperatorPermissionService) DeleteOperator(ctx context.Context, tenantID, operatorID string) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`DELETE FROM %s.operators WHERE id = $1`, schema)
	result, err := s.db.Pool().Exec(ctx, query, operatorID)
	if err != nil {
		return fmt.Errorf("删除操作员失败: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("操作员不存在")
	}

	s.log.Info("Operator deleted", "tenant_id", tenantID, "operator_id", operatorID)
	return nil
}

// ResetOperatorPassword resets an operator's password
func (s *OperatorPermissionService) ResetOperatorPassword(ctx context.Context, tenantID, operatorID, newPassword string) error {
	schema := database.GetSchemaName(tenantID)

	if len(newPassword) < 6 {
		return fmt.Errorf("密码长度不能少于6位")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	now := time.Now()
	query := fmt.Sprintf(`UPDATE %s.operators SET password = $1, updated_at = $2 WHERE id = $3`, schema)
	result, err := s.db.Pool().Exec(ctx, query, string(hashedPassword), now, operatorID)
	if err != nil {
		return fmt.Errorf("重置密码失败: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("操作员不存在")
	}

	s.log.Info("Operator password reset", "tenant_id", tenantID, "operator_id", operatorID)
	return nil
}


// CreateRoleRequest represents the request to create a role
type CreateRoleRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// UpdateRoleRequest represents the request to update a role
type UpdateRoleRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// CreateRole creates a new role
func (s *OperatorPermissionService) CreateRole(ctx context.Context, tenantID string, req *CreateRoleRequest) (*Role, error) {
	schema := database.GetSchemaName(tenantID)

	if req.Name == "" {
		return nil, fmt.Errorf("角色名称不能为空")
	}

	// Check if role name already exists
	var count int
	checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.roles WHERE name = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, req.Name).Scan(&count)
	if err != nil {
		return nil, fmt.Errorf("检查角色名称失败: %w", err)
	}
	if count > 0 {
		return nil, fmt.Errorf("角色名称已存在")
	}

	id := uuid.New().String()
	now := time.Now()

	// Convert permissions to JSON
	permissionsJSON, err := json.Marshal(req.Permissions)
	if err != nil {
		return nil, fmt.Errorf("序列化权限失败: %w", err)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.roles (id, tenant_id, name, description, permissions, is_system, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, false, $6, $7)
	`, schema)

	_, err = s.db.Pool().Exec(ctx, query, id, tenantID, req.Name, req.Description, permissionsJSON, now, now)
	if err != nil {
		return nil, fmt.Errorf("创建角色失败: %w", err)
	}

	s.log.Info("Role created", "tenant_id", tenantID, "role_id", id, "name", req.Name)

	return &Role{
		ID:          id,
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
		Permissions: req.Permissions,
		IsSystem:    false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// UpdateRole updates a role
func (s *OperatorPermissionService) UpdateRole(ctx context.Context, tenantID, roleID string, req *UpdateRoleRequest) error {
	schema := database.GetSchemaName(tenantID)

	// Check if role exists and is not system role
	var isSystem bool
	checkQuery := fmt.Sprintf(`SELECT is_system FROM %s.roles WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, roleID).Scan(&isSystem)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("角色不存在")
		}
		return fmt.Errorf("查询角色失败: %w", err)
	}

	if isSystem {
		return fmt.Errorf("系统角色不能修改")
	}

	now := time.Now()

	// Convert permissions to JSON
	permissionsJSON, err := json.Marshal(req.Permissions)
	if err != nil {
		return fmt.Errorf("序列化权限失败: %w", err)
	}

	query := fmt.Sprintf(`
		UPDATE %s.roles SET name = $1, description = $2, permissions = $3, updated_at = $4
		WHERE id = $5
	`, schema)

	_, err = s.db.Pool().Exec(ctx, query, req.Name, req.Description, permissionsJSON, now, roleID)
	if err != nil {
		return fmt.Errorf("更新角色失败: %w", err)
	}

	s.log.Info("Role updated", "tenant_id", tenantID, "role_id", roleID)
	return nil
}

// DeleteRole deletes a role
func (s *OperatorPermissionService) DeleteRole(ctx context.Context, tenantID, roleID string) error {
	schema := database.GetSchemaName(tenantID)

	// Check if role is system role
	var isSystem bool
	checkQuery := fmt.Sprintf(`SELECT is_system FROM %s.roles WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, checkQuery, roleID).Scan(&isSystem)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("角色不存在")
		}
		return fmt.Errorf("查询角色失败: %w", err)
	}

	if isSystem {
		return fmt.Errorf("系统角色不能删除")
	}

	// Check if role is assigned to any operators
	var count int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.operators WHERE role_id = $1`, schema)
	s.db.Pool().QueryRow(ctx, countQuery, roleID).Scan(&count)
	if count > 0 {
		return fmt.Errorf("该角色已分配给操作员，无法删除")
	}

	query := fmt.Sprintf(`DELETE FROM %s.roles WHERE id = $1`, schema)
	_, err = s.db.Pool().Exec(ctx, query, roleID)
	if err != nil {
		return fmt.Errorf("删除角色失败: %w", err)
	}

	s.log.Info("Role deleted", "tenant_id", tenantID, "role_id", roleID)
	return nil
}

// GetRoleByID gets a role by ID
func (s *OperatorPermissionService) GetRoleByID(ctx context.Context, tenantID, roleID string) (*Role, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, tenant_id, name, COALESCE(description, ''), permissions, is_system, created_at, updated_at
		FROM %s.roles WHERE id = $1
	`, schema)

	var role Role
	var permissionsJSON []byte
	err := s.db.Pool().QueryRow(ctx, query, roleID).Scan(
		&role.ID, &role.TenantID, &role.Name, &role.Description, &permissionsJSON, &role.IsSystem, &role.CreatedAt, &role.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("角色不存在")
		}
		return nil, fmt.Errorf("查询角色失败: %w", err)
	}

	if err := json.Unmarshal(permissionsJSON, &role.Permissions); err != nil {
		role.Permissions = []string{}
	}

	return &role, nil
}

// GetRoleList gets a list of all roles
func (s *OperatorPermissionService) GetRoleList(ctx context.Context, tenantID string) ([]*Role, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, tenant_id, name, COALESCE(description, ''), permissions, is_system, created_at, updated_at
		FROM %s.roles
		ORDER BY is_system DESC, created_at DESC
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Role
	for rows.Next() {
		var role Role
		var permissionsJSON []byte
		if err := rows.Scan(&role.ID, &role.TenantID, &role.Name, &role.Description, &permissionsJSON, &role.IsSystem, &role.CreatedAt, &role.UpdatedAt); err != nil {
			continue
		}
		if err := json.Unmarshal(permissionsJSON, &role.Permissions); err != nil {
			role.Permissions = []string{}
		}
		list = append(list, &role)
	}

	return list, nil
}

// GetAllPermissions returns all available permissions in the system
func (s *OperatorPermissionService) GetAllPermissions() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"module":      "product",
			"module_name": "商品管理",
			"permissions": []map[string]string{
				{"key": "product:view", "name": "查看商品"},
				{"key": "product:create", "name": "创建商品"},
				{"key": "product:edit", "name": "编辑商品"},
				{"key": "product:delete", "name": "删除商品"},
			},
		},
		{
			"module":      "order",
			"module_name": "订单管理",
			"permissions": []map[string]string{
				{"key": "order:view", "name": "查看订单"},
				{"key": "order:ship", "name": "发货"},
				{"key": "order:refund", "name": "退款审核"},
			},
		},
		{
			"module":      "distribution",
			"module_name": "分销管理",
			"permissions": []map[string]string{
				{"key": "distribution:view", "name": "查看推广员"},
				{"key": "distribution:audit", "name": "审核推广员"},
				{"key": "distribution:rebind_customer", "name": "换绑客户"},
				{"key": "distribution:rebind_promoter", "name": "换绑推广员"},
				{"key": "distribution:policy", "name": "管理分佣政策"},
				{"key": "distribution:log", "name": "查看换绑日志"},
			},
		},
		{
			"module":      "finance",
			"module_name": "财务管理",
			"permissions": []map[string]string{
				{"key": "finance:view", "name": "查看佣金"},
				{"key": "finance:withdraw", "name": "提现审核"},
			},
		},
		{
			"module":      "settings",
			"module_name": "系统设置",
			"permissions": []map[string]string{
				{"key": "settings:operator", "name": "管理操作员"},
				{"key": "settings:role", "name": "管理角色"},
			},
		},
	}
}
