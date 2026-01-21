package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
)

// UserAddress represents a user's shipping address
type UserAddress struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Name      string    `json:"name" db:"name"`
	Phone     string    `json:"phone" db:"phone"`
	Province  string    `json:"province" db:"province"`
	City      string    `json:"city" db:"city"`
	District  string    `json:"district" db:"district"`
	Detail    string    `json:"detail" db:"detail"`
	IsDefault bool      `json:"is_default" db:"is_default"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type UserAddressService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewUserAddressService(db *database.PostgresPool, log *logger.Logger) *UserAddressService {
	return &UserAddressService{db: db, log: log}
}

// List returns all addresses for a user
func (s *UserAddressService) List(ctx context.Context, userID string) ([]*UserAddress, error) {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`
		SELECT id, user_id, name, phone, province, city, district, detail, is_default, created_at, updated_at
		FROM %s.user_addresses
		WHERE user_id = $1
		ORDER BY is_default DESC, created_at DESC
	`, schema)

	rows, err := s.db.Pool().Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*UserAddress
	for rows.Next() {
		var addr UserAddress
		err := rows.Scan(&addr.ID, &addr.UserID, &addr.Name, &addr.Phone, &addr.Province, &addr.City, &addr.District, &addr.Detail, &addr.IsDefault, &addr.CreatedAt, &addr.UpdatedAt)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, &addr)
	}
	return addresses, nil
}

// Create creates a new address
func (s *UserAddressService) Create(ctx context.Context, userID string, req *CreateAddressRequest) (*UserAddress, error) {
	schema := ctx.Value("tenant_schema").(string)
	id := uuid.New().String()
	now := time.Now()

	// If this is the default address, unset other defaults
	if req.IsDefault {
		unsetQuery := fmt.Sprintf(`UPDATE %s.user_addresses SET is_default = false WHERE user_id = $1`, schema)
		_, _ = s.db.Pool().Exec(ctx, unsetQuery, userID)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.user_addresses (id, user_id, name, phone, province, city, district, detail, is_default, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, schema)

	_, err := s.db.Pool().Exec(ctx, query, id, userID, req.Name, req.Phone, req.Province, req.City, req.District, req.Detail, req.IsDefault, now, now)
	if err != nil {
		return nil, err
	}

	return &UserAddress{
		ID:        id,
		UserID:    userID,
		Name:      req.Name,
		Phone:     req.Phone,
		Province:  req.Province,
		City:      req.City,
		District:  req.District,
		Detail:    req.Detail,
		IsDefault: req.IsDefault,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Update updates an existing address
func (s *UserAddressService) Update(ctx context.Context, userID, addressID string, req *UpdateAddressRequest) (*UserAddress, error) {
	schema := ctx.Value("tenant_schema").(string)
	now := time.Now()

	// If setting as default, unset other defaults
	if req.IsDefault {
		unsetQuery := fmt.Sprintf(`UPDATE %s.user_addresses SET is_default = false WHERE user_id = $1 AND id != $2`, schema)
		_, _ = s.db.Pool().Exec(ctx, unsetQuery, userID, addressID)
	}

	query := fmt.Sprintf(`
		UPDATE %s.user_addresses
		SET name = $1, phone = $2, province = $3, city = $4, district = $5, detail = $6, is_default = $7, updated_at = $8
		WHERE id = $9 AND user_id = $10
	`, schema)

	_, err := s.db.Pool().Exec(ctx, query, req.Name, req.Phone, req.Province, req.City, req.District, req.Detail, req.IsDefault, now, addressID, userID)
	if err != nil {
		return nil, err
	}

	return &UserAddress{
		ID:        addressID,
		UserID:    userID,
		Name:      req.Name,
		Phone:     req.Phone,
		Province:  req.Province,
		City:      req.City,
		District:  req.District,
		Detail:    req.Detail,
		IsDefault: req.IsDefault,
		UpdatedAt: now,
	}, nil
}

// Delete deletes an address
func (s *UserAddressService) Delete(ctx context.Context, userID, addressID string) error {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`DELETE FROM %s.user_addresses WHERE id = $1 AND user_id = $2`, schema)
	_, err := s.db.Pool().Exec(ctx, query, addressID, userID)
	return err
}

// GetByID gets an address by ID
func (s *UserAddressService) GetByID(ctx context.Context, userID, addressID string) (*UserAddress, error) {
	schema := ctx.Value("tenant_schema").(string)
	query := fmt.Sprintf(`
		SELECT id, user_id, name, phone, province, city, district, detail, is_default, created_at, updated_at
		FROM %s.user_addresses
		WHERE id = $1 AND user_id = $2
	`, schema)

	var addr UserAddress
	err := s.db.Pool().QueryRow(ctx, query, addressID, userID).Scan(
		&addr.ID, &addr.UserID, &addr.Name, &addr.Phone, &addr.Province, &addr.City, &addr.District, &addr.Detail, &addr.IsDefault, &addr.CreatedAt, &addr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &addr, nil
}

// GetDefault gets the default address for a user
// If no default address is set, returns the first address
func (s *UserAddressService) GetDefault(ctx context.Context, userID string) (*UserAddress, error) {
	schema := ctx.Value("tenant_schema").(string)
	
	// First try to get the default address
	query := fmt.Sprintf(`
		SELECT id, user_id, name, phone, province, city, district, detail, is_default, created_at, updated_at
		FROM %s.user_addresses
		WHERE user_id = $1 AND is_default = true
		LIMIT 1
	`, schema)

	var addr UserAddress
	err := s.db.Pool().QueryRow(ctx, query, userID).Scan(
		&addr.ID, &addr.UserID, &addr.Name, &addr.Phone, &addr.Province, &addr.City, &addr.District, &addr.Detail, &addr.IsDefault, &addr.CreatedAt, &addr.UpdatedAt,
	)
	if err == nil {
		return &addr, nil
	}
	
	// If no default address, get the first address
	fallbackQuery := fmt.Sprintf(`
		SELECT id, user_id, name, phone, province, city, district, detail, is_default, created_at, updated_at
		FROM %s.user_addresses
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, schema)
	
	err = s.db.Pool().QueryRow(ctx, fallbackQuery, userID).Scan(
		&addr.ID, &addr.UserID, &addr.Name, &addr.Phone, &addr.Province, &addr.City, &addr.District, &addr.Detail, &addr.IsDefault, &addr.CreatedAt, &addr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &addr, nil
}

// Request types
type CreateAddressRequest struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Province  string `json:"province"`
	City      string `json:"city"`
	District  string `json:"district"`
	Detail    string `json:"detail"`
	IsDefault bool   `json:"isDefault"`
}

type UpdateAddressRequest struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Province  string `json:"province"`
	City      string `json:"city"`
	District  string `json:"district"`
	Detail    string `json:"detail"`
	IsDefault bool   `json:"isDefault"`
}
