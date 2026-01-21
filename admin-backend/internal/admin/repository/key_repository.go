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
)

var (
	ErrKeyNotFound      = errors.New("key not found")
	ErrKeyAlreadyExists = errors.New("key already exists")
)

// KeyRepository handles system key database operations
type KeyRepository struct {
	db *database.PostgresPool
}

// NewKeyRepository creates a new KeyRepository
func NewKeyRepository(db *database.PostgresPool) *KeyRepository {
	return &KeyRepository{db: db}
}

// Create creates a new system key
func (r *KeyRepository) Create(ctx context.Context, key *models.SystemKey) error {
	if key.ID == "" {
		key.ID = uuid.New().String()
	}
	key.CreatedAt = time.Now()
	key.UpdatedAt = time.Now()

	query := `
		INSERT INTO admin.system_keys (id, key_type, key_name, key_value, description, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Pool().Exec(ctx, query,
		key.ID, key.KeyType, key.KeyName, key.KeyValue,
		key.Description, key.IsActive, key.CreatedAt, key.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return ErrKeyAlreadyExists
		}
		return fmt.Errorf("failed to create key: %w", err)
	}
	return nil
}

// GetByID gets a system key by ID
func (r *KeyRepository) GetByID(ctx context.Context, id string) (*models.SystemKey, error) {
	query := `
		SELECT id, key_type, key_name, key_value, description, is_active, created_at, updated_at
		FROM admin.system_keys WHERE id = $1
	`
	key := &models.SystemKey{}
	var description sql.NullString
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&key.ID, &key.KeyType, &key.KeyName, &key.KeyValue,
		&description, &key.IsActive, &key.CreatedAt, &key.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrKeyNotFound
		}
		return nil, fmt.Errorf("failed to get key: %w", err)
	}
	if description.Valid {
		key.Description = description.String
	}
	return key, nil
}

// GetByTypeAndName gets a system key by type and name
func (r *KeyRepository) GetByTypeAndName(ctx context.Context, keyType, keyName string) (*models.SystemKey, error) {
	query := `
		SELECT id, key_type, key_name, key_value, description, is_active, created_at, updated_at
		FROM admin.system_keys WHERE key_type = $1 AND key_name = $2
	`
	key := &models.SystemKey{}
	var description sql.NullString
	err := r.db.Pool().QueryRow(ctx, query, keyType, keyName).Scan(
		&key.ID, &key.KeyType, &key.KeyName, &key.KeyValue,
		&description, &key.IsActive, &key.CreatedAt, &key.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrKeyNotFound
		}
		return nil, fmt.Errorf("failed to get key: %w", err)
	}
	if description.Valid {
		key.Description = description.String
	}
	return key, nil
}

// GetByType gets all system keys by type
func (r *KeyRepository) GetByType(ctx context.Context, keyType string) ([]*models.SystemKey, error) {
	query := `
		SELECT id, key_type, key_name, key_value, description, is_active, created_at, updated_at
		FROM admin.system_keys WHERE key_type = $1 AND is_active = true
		ORDER BY key_name
	`
	rows, err := r.db.Pool().Query(ctx, query, keyType)
	if err != nil {
		return nil, fmt.Errorf("failed to get keys by type: %w", err)
	}
	defer rows.Close()

	keys := []*models.SystemKey{}
	for rows.Next() {
		key := &models.SystemKey{}
		var description sql.NullString
		err := rows.Scan(
			&key.ID, &key.KeyType, &key.KeyName, &key.KeyValue,
			&description, &key.IsActive, &key.CreatedAt, &key.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan key: %w", err)
		}
		if description.Valid {
			key.Description = description.String
		}
		keys = append(keys, key)
	}
	return keys, nil
}

// Update updates a system key
func (r *KeyRepository) Update(ctx context.Context, id string, req *models.UpdateKeyRequest) (*models.SystemKey, error) {
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.KeyName != "" {
		updates = append(updates, fmt.Sprintf("key_name = $%d", argIndex))
		args = append(args, req.KeyName)
		argIndex++
	}
	if req.KeyValue != "" {
		updates = append(updates, fmt.Sprintf("key_value = $%d", argIndex))
		args = append(args, req.KeyValue)
		argIndex++
	}
	if req.Description != "" {
		updates = append(updates, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, req.Description)
		argIndex++
	}
	if req.IsActive != nil {
		updates = append(updates, fmt.Sprintf("is_active = $%d", argIndex))
		args = append(args, *req.IsActive)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE admin.system_keys SET %s WHERE id = $%d", strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update key: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrKeyNotFound
	}

	return r.GetByID(ctx, id)
}

// Delete deletes a system key
func (r *KeyRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM admin.system_keys WHERE id = $1`
	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete key: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrKeyNotFound
	}
	return nil
}

// List lists system keys with pagination
func (r *KeyRepository) List(ctx context.Context, keyType string, page, perPage int) (*models.KeyListResponse, error) {
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if keyType != "" {
		conditions = append(conditions, fmt.Sprintf("key_type = $%d", argIndex))
		args = append(args, keyType)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM admin.system_keys %s", whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count keys: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	query := fmt.Sprintf(`
		SELECT id, key_type, key_name, description, is_active, created_at, updated_at
		FROM admin.system_keys %s
		ORDER BY key_type, key_name
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list keys: %w", err)
	}
	defer rows.Close()

	keys := []*models.SystemKey{}
	for rows.Next() {
		key := &models.SystemKey{}
		var description sql.NullString
		err := rows.Scan(
			&key.ID, &key.KeyType, &key.KeyName,
			&description, &key.IsActive, &key.CreatedAt, &key.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan key: %w", err)
		}
		if description.Valid {
			key.Description = description.String
		}
		keys = append(keys, key)
	}

	return &models.KeyListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    keys,
	}, nil
}

// UpsertByTypeAndName creates or updates a key by type and name
func (r *KeyRepository) UpsertByTypeAndName(ctx context.Context, key *models.SystemKey) error {
	query := `
		INSERT INTO admin.system_keys (id, key_type, key_name, key_value, description, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (key_type, key_name) DO UPDATE SET
			key_value = EXCLUDED.key_value,
			description = EXCLUDED.description,
			is_active = EXCLUDED.is_active,
			updated_at = EXCLUDED.updated_at
	`
	if key.ID == "" {
		key.ID = uuid.New().String()
	}
	key.CreatedAt = time.Now()
	key.UpdatedAt = time.Now()

	_, err := r.db.Pool().Exec(ctx, query,
		key.ID, key.KeyType, key.KeyName, key.KeyValue,
		key.Description, key.IsActive, key.CreatedAt, key.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert key: %w", err)
	}
	return nil
}
