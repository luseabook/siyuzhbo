package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrOperatorNotFound    = errors.New("operator not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrOperatorDisabled    = errors.New("operator is disabled")
)

// Operator represents a tenant operator
type Operator struct {
	ID          string
	Username    string
	Password    string
	Name        string
	Phone       string
	Email       string
	Avatar      string
	Role        string
	Status      string
	LastLoginAt *time.Time
	LastLoginIP string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// OperatorRepository handles operator database operations
type OperatorRepository struct {
	db *database.PostgresPool
}

// NewOperatorRepository creates a new OperatorRepository
func NewOperatorRepository(db *database.PostgresPool) *OperatorRepository {
	return &OperatorRepository{db: db}
}

// GetByUsername gets an operator by username (phone)
func (r *OperatorRepository) GetByUsername(ctx context.Context, schema, username string) (*Operator, error) {
	query := fmt.Sprintf(`
		SELECT id, username, password, name, phone, email, avatar, role, status, 
		       last_login_at, last_login_ip, created_at, updated_at
		FROM %s.operators WHERE username = $1
	`, schema)

	return r.scanOperator(ctx, query, username)
}

// GetByID gets an operator by ID
func (r *OperatorRepository) GetByID(ctx context.Context, schema, operatorID string) (*Operator, error) {
	query := fmt.Sprintf(`
		SELECT id, username, password, name, phone, email, avatar, role, status, 
		       last_login_at, last_login_ip, created_at, updated_at
		FROM %s.operators WHERE id = $1
	`, schema)

	return r.scanOperator(ctx, query, operatorID)
}

// scanOperator scans a single operator from query result
func (r *OperatorRepository) scanOperator(ctx context.Context, query string, arg interface{}) (*Operator, error) {
	operator := &Operator{}
	var phone, email, avatar, lastLoginIP sql.NullString
	var lastLoginAt sql.NullTime

	err := r.db.Pool().QueryRow(ctx, query, arg).Scan(
		&operator.ID, &operator.Username, &operator.Password, &operator.Name,
		&phone, &email, &avatar, &operator.Role, &operator.Status,
		&lastLoginAt, &lastLoginIP, &operator.CreatedAt, &operator.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOperatorNotFound
		}
		return nil, fmt.Errorf("failed to get operator: %w", err)
	}

	if phone.Valid {
		operator.Phone = phone.String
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

// ValidatePassword validates operator password
func (r *OperatorRepository) ValidatePassword(operator *Operator, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(operator.Password), []byte(password))
	if err != nil {
		return ErrInvalidCredentials
	}
	return nil
}

// UpdateLastLogin updates operator's last login info
func (r *OperatorRepository) UpdateLastLogin(ctx context.Context, schema, operatorID, ip string) error {
	query := fmt.Sprintf(`
		UPDATE %s.operators SET last_login_at = $1, last_login_ip = $2, updated_at = $3 WHERE id = $4
	`, schema)
	_, err := r.db.Pool().Exec(ctx, query, time.Now(), ip, time.Now(), operatorID)
	return err
}

// UpdatePassword updates operator password
func (r *OperatorRepository) UpdatePassword(ctx context.Context, schema, operatorID, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	query := fmt.Sprintf(`UPDATE %s.operators SET password = $1, updated_at = $2 WHERE id = $3`, schema)
	_, err = r.db.Pool().Exec(ctx, query, string(hashedPassword), time.Now(), operatorID)
	return err
}
