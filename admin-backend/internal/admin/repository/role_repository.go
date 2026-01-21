package repository

import (
	"context"
	"encoding/json"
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
	ErrRoleAlreadyExists = errors.New("role already exists")
	ErrRoleInUse         = errors.New("role is in use by users")
)

// RoleRepository handles role database operations
type RoleRepository struct {
	db *database.PostgresPool
}

// NewRoleRepository creates a new RoleRepository
func NewRoleRepository(db *database.PostgresPool) *RoleRepository {
	return &RoleRepository{db: db}
}

// Create creates a new role
func (r *RoleRepository) Create(ctx context.Context, role *models.Role) error {
	if role.ID == "" {
		role.ID = uuid.New().String()
	}
	role.CreatedAt = time.Now()
	role.UpdatedAt = time.Now()

	permissionsJSON, err := json.Marshal(role.Permissions)
	if err != nil {
		return fmt.Errorf("failed to marshal permissions: %w", err)
	}

	query := `
		INSERT INTO admin.roles (id, name, description, permissions, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err = r.db.Pool().Exec(ctx, query,
		role.ID, role.Name, role.Description, permissionsJSON, role.CreatedAt, role.UpdatedAt,
	)
	if err != nil {
		if isRoleUniqueViolation(err) {
			return ErrRoleAlreadyExists
		}
		return fmt.Errorf("failed to create role: %w", err)
	}
	return nil
}

// isRoleUniqueViolation checks if the error is a unique constraint violation
func isRoleUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a role by ID
func (r *RoleRepository) GetByID(ctx context.Context, id string) (*models.Role, error) {
	query := `
		SELECT id, name, description, permissions, created_at, updated_at
		FROM admin.roles WHERE id = $1
	`
	role := &models.Role{}
	var permissionsJSON []byte
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&role.ID, &role.Name, &role.Description, &permissionsJSON, &role.CreatedAt, &role.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("failed to get role: %w", err)
	}
	if permissionsJSON != nil {
		json.Unmarshal(permissionsJSON, &role.Permissions)
	}
	return role, nil
}

// Update updates a role
func (r *RoleRepository) Update(ctx context.Context, role *models.Role) error {
	role.UpdatedAt = time.Now()

	permissionsJSON, err := json.Marshal(role.Permissions)
	if err != nil {
		return fmt.Errorf("failed to marshal permissions: %w", err)
	}

	query := `
		UPDATE admin.roles 
		SET name = $2, description = $3, permissions = $4, updated_at = $5
		WHERE id = $1
	`
	result, err := r.db.Pool().Exec(ctx, query,
		role.ID, role.Name, role.Description, permissionsJSON, role.UpdatedAt,
	)
	if err != nil {
		if isRoleUniqueViolation(err) {
			return ErrRoleAlreadyExists
		}
		return fmt.Errorf("failed to update role: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoleNotFound
	}
	return nil
}

// Delete deletes a role
func (r *RoleRepository) Delete(ctx context.Context, id string) error {
	// Check if role is in use
	var count int
	err := r.db.Pool().QueryRow(ctx, `SELECT COUNT(*) FROM admin.user_roles WHERE role_id = $1`, id).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check role usage: %w", err)
	}
	if count > 0 {
		return ErrRoleInUse
	}

	result, err := r.db.Pool().Exec(ctx, `DELETE FROM admin.roles WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete role: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoleNotFound
	}
	return nil
}

// List lists roles with pagination
func (r *RoleRepository) List(ctx context.Context, page, perPage int) (*models.RoleListResponse, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	// Count total
	var total int64
	err := r.db.Pool().QueryRow(ctx, `SELECT COUNT(*) FROM admin.roles`).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count roles: %w", err)
	}

	// Get roles
	query := `
		SELECT id, name, description, permissions, created_at, updated_at
		FROM admin.roles
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Pool().Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list roles: %w", err)
	}
	defer rows.Close()

	roles := make([]*models.Role, 0)
	for rows.Next() {
		role := &models.Role{}
		var permissionsJSON []byte
		err := rows.Scan(&role.ID, &role.Name, &role.Description, &permissionsJSON, &role.CreatedAt, &role.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan role: %w", err)
		}
		if permissionsJSON != nil {
			json.Unmarshal(permissionsJSON, &role.Permissions)
		}
		roles = append(roles, role)
	}

	return &models.RoleListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    roles,
	}, nil
}

// GetAllPermissions returns all available permissions
func (r *RoleRepository) GetAllPermissions() []*models.Permission {
	// Define all available permissions in the system
	return []*models.Permission{
		// System management
		{ID: "sys:user:list", Name: "查看用户列表", Code: "sys:user:list", Module: "system", Description: "查看管理员用户列表"},
		{ID: "sys:user:create", Name: "创建用户", Code: "sys:user:create", Module: "system", Description: "创建管理员用户"},
		{ID: "sys:user:update", Name: "编辑用户", Code: "sys:user:update", Module: "system", Description: "编辑管理员用户"},
		{ID: "sys:user:delete", Name: "删除用户", Code: "sys:user:delete", Module: "system", Description: "删除管理员用户"},
		{ID: "sys:role:list", Name: "查看角色列表", Code: "sys:role:list", Module: "system", Description: "查看角色列表"},
		{ID: "sys:role:create", Name: "创建角色", Code: "sys:role:create", Module: "system", Description: "创建角色"},
		{ID: "sys:role:update", Name: "编辑角色", Code: "sys:role:update", Module: "system", Description: "编辑角色"},
		{ID: "sys:role:delete", Name: "删除角色", Code: "sys:role:delete", Module: "system", Description: "删除角色"},
		{ID: "sys:log:operation", Name: "查看操作日志", Code: "sys:log:operation", Module: "system", Description: "查看操作日志"},
		{ID: "sys:log:login", Name: "查看登录日志", Code: "sys:log:login", Module: "system", Description: "查看登录日志"},
		{ID: "sys:config:view", Name: "查看系统配置", Code: "sys:config:view", Module: "system", Description: "查看系统配置"},
		{ID: "sys:config:update", Name: "修改系统配置", Code: "sys:config:update", Module: "system", Description: "修改系统配置"},

		// Tenant management
		{ID: "tenant:list", Name: "查看租户列表", Code: "tenant:list", Module: "tenant", Description: "查看租户列表"},
		{ID: "tenant:create", Name: "创建租户", Code: "tenant:create", Module: "tenant", Description: "创建租户"},
		{ID: "tenant:update", Name: "编辑租户", Code: "tenant:update", Module: "tenant", Description: "编辑租户"},
		{ID: "tenant:delete", Name: "删除租户", Code: "tenant:delete", Module: "tenant", Description: "删除租户"},
		{ID: "tenant:approve", Name: "审核租户", Code: "tenant:approve", Module: "tenant", Description: "审核租户"},
		{ID: "tenant:disable", Name: "禁用租户", Code: "tenant:disable", Module: "tenant", Description: "禁用租户"},
		{ID: "tenant:monitor", Name: "监控租户", Code: "tenant:monitor", Module: "tenant", Description: "查看租户监控数据"},

		// Traffic management
		{ID: "traffic:view", Name: "查看流量", Code: "traffic:view", Module: "traffic", Description: "查看流量概览"},
		{ID: "traffic:purchase", Name: "采购流量", Code: "traffic:purchase", Module: "traffic", Description: "采购流量资源包"},
		{ID: "traffic:allocate", Name: "分配流量", Code: "traffic:allocate", Module: "traffic", Description: "分配流量给租户"},
		{ID: "traffic:adjust", Name: "调节流量", Code: "traffic:adjust", Module: "traffic", Description: "手动调节租户流量"},

		// Key management
		{ID: "key:list", Name: "查看密钥", Code: "key:list", Module: "key", Description: "查看密钥列表"},
		{ID: "key:create", Name: "创建密钥", Code: "key:create", Module: "key", Description: "创建密钥"},
		{ID: "key:delete", Name: "删除密钥", Code: "key:delete", Module: "key", Description: "删除密钥"},
	}
}
