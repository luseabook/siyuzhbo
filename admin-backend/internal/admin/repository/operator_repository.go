package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrOperatorNotFound      = errors.New("operator not found")
	ErrOperatorAlreadyExists = errors.New("operator already exists")
)

// OperatorRepository handles operator database operations
type OperatorRepository struct {
	db *database.PostgresPool
}

// NewOperatorRepository creates a new OperatorRepository
func NewOperatorRepository(db *database.PostgresPool) *OperatorRepository {
	return &OperatorRepository{db: db}
}

// getSchemaName returns the schema name for a tenant
func getSchemaName(tenantID string) string {
	// Replace hyphens with underscores for valid PostgreSQL schema name
	sanitizedID := strings.ReplaceAll(tenantID, "-", "_")
	return fmt.Sprintf("tenant_%s", sanitizedID)
}

// Create creates a new operator in tenant schema
func (r *OperatorRepository) Create(ctx context.Context, tenantID string, req *models.CreateOperatorRequest) (*models.Operator, error) {
	schema := getSchemaName(tenantID)
	
	// Hash password (default is phone number)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Phone), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	operator := &models.Operator{
		ID:        uuid.New().String(),
		Username:  req.Phone, // 用户名就是手机号
		Password:  string(hashedPassword),
		Name:      req.Name,
		Phone:     req.Phone,
		Email:     req.Email,
		Role:      req.Role,
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if operator.Role == "" {
		operator.Role = "admin"
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.operators (id, username, password, name, phone, email, role, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, schema)

	_, err = r.db.Pool().Exec(ctx, query,
		operator.ID, operator.Username, operator.Password, operator.Name,
		operator.Phone, operator.Email, operator.Role, operator.Status,
		operator.CreatedAt, operator.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrOperatorAlreadyExists
		}
		return nil, fmt.Errorf("failed to create operator: %w", err)
	}

	return operator, nil
}

// GetByID gets an operator by ID
func (r *OperatorRepository) GetByID(ctx context.Context, tenantID, operatorID string) (*models.Operator, error) {
	schema := getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, username, name, phone, email, avatar, role, status, last_login_at, last_login_ip, created_at, updated_at
		FROM %s.operators WHERE id = $1
	`, schema)

	operator := &models.Operator{}
	var email, avatar, lastLoginIP sql.NullString
	var lastLoginAt sql.NullTime

	err := r.db.Pool().QueryRow(ctx, query, operatorID).Scan(
		&operator.ID, &operator.Username, &operator.Name, &operator.Phone,
		&email, &avatar, &operator.Role, &operator.Status,
		&lastLoginAt, &lastLoginIP, &operator.CreatedAt, &operator.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOperatorNotFound
		}
		return nil, fmt.Errorf("failed to get operator: %w", err)
	}

	if email.Valid {
		operator.Email = email.String
	}
	if avatar.Valid {
		operator.Avatar = avatar.String
	}
	if lastLoginAt.Valid {
		operator.LastLoginAt = &lastLoginAt.Time
	}
	if lastLoginIP.Valid {
		operator.LastLoginIP = lastLoginIP.String
	}

	return operator, nil
}

// List lists operators for a tenant
func (r *OperatorRepository) List(ctx context.Context, tenantID string, page, perPage int) (*models.OperatorListResponse, error) {
	schema := getSchemaName(tenantID)

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.operators", schema)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count operators: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * perPage
	query := fmt.Sprintf(`
		SELECT id, username, name, phone, email, avatar, role, status, last_login_at, last_login_ip, created_at, updated_at
		FROM %s.operators
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list operators: %w", err)
	}
	defer rows.Close()

	operators := []*models.Operator{}
	for rows.Next() {
		operator := &models.Operator{}
		var email, avatar, lastLoginIP sql.NullString
		var lastLoginAt sql.NullTime

		err := rows.Scan(
			&operator.ID, &operator.Username, &operator.Name, &operator.Phone,
			&email, &avatar, &operator.Role, &operator.Status,
			&lastLoginAt, &lastLoginIP, &operator.CreatedAt, &operator.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan operator: %w", err)
		}

		if email.Valid {
			operator.Email = email.String
		}
		if avatar.Valid {
			operator.Avatar = avatar.String
		}
		if lastLoginAt.Valid {
			operator.LastLoginAt = &lastLoginAt.Time
		}
		if lastLoginIP.Valid {
			operator.LastLoginIP = lastLoginIP.String
		}

		operators = append(operators, operator)
	}

	return &models.OperatorListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    operators,
	}, nil
}

// Update updates an operator
func (r *OperatorRepository) Update(ctx context.Context, tenantID, operatorID string, req *models.UpdateOperatorRequest) (*models.Operator, error) {
	schema := getSchemaName(tenantID)

	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Name != "" {
		updates = append(updates, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, req.Name)
		argIndex++
	}
	if req.Phone != "" {
		updates = append(updates, fmt.Sprintf("phone = $%d", argIndex))
		args = append(args, req.Phone)
		argIndex++
	}
	if req.Email != "" {
		updates = append(updates, fmt.Sprintf("email = $%d", argIndex))
		args = append(args, req.Email)
		argIndex++
	}
	if req.Role != "" {
		updates = append(updates, fmt.Sprintf("role = $%d", argIndex))
		args = append(args, req.Role)
		argIndex++
	}
	if req.Status != "" {
		updates = append(updates, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, req.Status)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, operatorID)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, operatorID)
	query := fmt.Sprintf("UPDATE %s.operators SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update operator: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrOperatorNotFound
	}

	return r.GetByID(ctx, tenantID, operatorID)
}

// ResetPassword resets operator password
func (r *OperatorRepository) ResetPassword(ctx context.Context, tenantID, operatorID, newPassword string) error {
	schema := getSchemaName(tenantID)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	query := fmt.Sprintf("UPDATE %s.operators SET password = $1, updated_at = $2 WHERE id = $3", schema)
	result, err := r.db.Pool().Exec(ctx, query, string(hashedPassword), time.Now(), operatorID)
	if err != nil {
		return fmt.Errorf("failed to reset password: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrOperatorNotFound
	}

	return nil
}

// Delete deletes an operator
func (r *OperatorRepository) Delete(ctx context.Context, tenantID, operatorID string) error {
	schema := getSchemaName(tenantID)

	query := fmt.Sprintf("DELETE FROM %s.operators WHERE id = $1", schema)
	result, err := r.db.Pool().Exec(ctx, query, operatorID)
	if err != nil {
		return fmt.Errorf("failed to delete operator: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrOperatorNotFound
	}

	return nil
}
