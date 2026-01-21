package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-admin/internal/admin/model"
	"live-commerce-admin/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrConfigNotFound      = errors.New("config not found")
	ErrConfigAlreadyExists = errors.New("config already exists")
	ErrHistoryNotFound     = errors.New("history not found")
)

// SystemConfigRepository handles system configuration database operations
type SystemConfigRepository struct {
	db *database.PostgresPool
}

// NewSystemConfigRepository creates a new SystemConfigRepository
func NewSystemConfigRepository(db *database.PostgresPool) *SystemConfigRepository {
	return &SystemConfigRepository{db: db}
}

// ============================================================================
// CRUD Methods for SystemConfig
// ============================================================================

// Create creates a new system configuration
func (r *SystemConfigRepository) Create(ctx context.Context, config *model.SystemConfig) error {
	if config.ID == "" {
		config.ID = uuid.New().String()
	}
	config.CreatedAt = time.Now()
	config.UpdatedAt = time.Now()

	query := `
		INSERT INTO admin.system_configs (
			id, category, key, value, value_type, description,
			is_encrypted, is_required, is_readonly, default_value,
			validation, created_at, updated_at, created_by, updated_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`
	_, err := r.db.Pool().Exec(ctx, query,
		config.ID, config.Category, config.Key, config.Value, config.ValueType,
		config.Description, config.IsEncrypted, config.IsRequired, config.IsReadonly,
		config.DefaultValue, config.Validation, config.CreatedAt, config.UpdatedAt,
		config.CreatedBy, config.UpdatedBy,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return ErrConfigAlreadyExists
		}
		return fmt.Errorf("failed to create config: %w", err)
	}
	return nil
}

// GetByID retrieves a system configuration by ID
func (r *SystemConfigRepository) GetByID(ctx context.Context, id string) (*model.SystemConfig, error) {
	query := `
		SELECT id, category, key, value, value_type, description,
			is_encrypted, is_required, is_readonly, default_value,
			validation, created_at, updated_at, created_by, updated_by
		FROM admin.system_configs WHERE id = $1
	`
	return r.scanConfig(r.db.Pool().QueryRow(ctx, query, id))
}


// GetByKey retrieves a system configuration by category and key
func (r *SystemConfigRepository) GetByKey(ctx context.Context, category, key string) (*model.SystemConfig, error) {
	query := `
		SELECT id, category, key, value, value_type, description,
			is_encrypted, is_required, is_readonly, default_value,
			validation, created_at, updated_at, created_by, updated_by
		FROM admin.system_configs WHERE category = $1 AND key = $2
	`
	return r.scanConfig(r.db.Pool().QueryRow(ctx, query, category, key))
}

// Update updates a system configuration
func (r *SystemConfigRepository) Update(ctx context.Context, id string, updates map[string]interface{}) (*model.SystemConfig, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIndex := 1

	// Build dynamic update query
	for field, value := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", field, argIndex))
		args = append(args, value)
		argIndex++
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	// Always update updated_at
	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	// Add ID to args
	args = append(args, id)
	query := fmt.Sprintf(
		"UPDATE admin.system_configs SET %s WHERE id = $%d",
		strings.Join(setClauses, ", "),
		argIndex,
	)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update config: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrConfigNotFound
	}

	return r.GetByID(ctx, id)
}

// Delete deletes a system configuration by ID
func (r *SystemConfigRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM admin.system_configs WHERE id = $1`
	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete config: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrConfigNotFound
	}
	return nil
}

// ============================================================================
// Query Methods for SystemConfig
// ============================================================================

// List retrieves system configurations with pagination and optional filtering
func (r *SystemConfigRepository) List(ctx context.Context, category, keyFilter string, page, perPage int) (*model.SystemConfigListResponse, error) {
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, category)
		argIndex++
	}

	if keyFilter != "" {
		conditions = append(conditions, fmt.Sprintf("(key ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+keyFilter+"%")
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM admin.system_configs %s", whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count configs: %w", err)
	}

	// Set defaults for pagination
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	// Get paginated results
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	query := fmt.Sprintf(`
		SELECT id, category, key, value, value_type, description,
			is_encrypted, is_required, is_readonly, default_value,
			validation, created_at, updated_at, created_by, updated_by
		FROM admin.system_configs %s
		ORDER BY category, key
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list configs: %w", err)
	}
	defer rows.Close()

	configs := []*model.SystemConfig{}
	for rows.Next() {
		config, err := r.scanConfigFromRows(rows)
		if err != nil {
			return nil, err
		}
		configs = append(configs, config)
	}

	return &model.SystemConfigListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    configs,
	}, nil
}


// ListByCategory retrieves all system configurations for a specific category
func (r *SystemConfigRepository) ListByCategory(ctx context.Context, category string) ([]*model.SystemConfig, error) {
	query := `
		SELECT id, category, key, value, value_type, description,
			is_encrypted, is_required, is_readonly, default_value,
			validation, created_at, updated_at, created_by, updated_by
		FROM admin.system_configs
		WHERE category = $1
		ORDER BY key
	`
	rows, err := r.db.Pool().Query(ctx, query, category)
	if err != nil {
		return nil, fmt.Errorf("failed to list configs by category: %w", err)
	}
	defer rows.Close()

	configs := []*model.SystemConfig{}
	for rows.Next() {
		config, err := r.scanConfigFromRows(rows)
		if err != nil {
			return nil, err
		}
		configs = append(configs, config)
	}

	return configs, nil
}

// GetCategories retrieves all distinct categories with their counts and last update times
func (r *SystemConfigRepository) GetCategories(ctx context.Context) ([]*model.ConfigCategoryInfo, error) {
	query := `
		SELECT category, COUNT(*) as count, MAX(updated_at) as last_updated
		FROM admin.system_configs
		GROUP BY category
		ORDER BY category
	`
	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	defer rows.Close()

	categories := []*model.ConfigCategoryInfo{}
	for rows.Next() {
		info := &model.ConfigCategoryInfo{}
		var lastUpdated sql.NullTime
		err := rows.Scan(&info.Name, &info.Count, &lastUpdated)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category info: %w", err)
		}
		if lastUpdated.Valid {
			info.LastUpdated = lastUpdated.Time
		}
		info.Label = model.GetCategoryLabel(info.Name)
		categories = append(categories, info)
	}

	return categories, nil
}

// ============================================================================
// History Methods for SystemConfigHistory
// ============================================================================

// CreateHistory creates a new configuration change history record
func (r *SystemConfigRepository) CreateHistory(ctx context.Context, history *model.SystemConfigHistory) error {
	if history.ID == "" {
		history.ID = uuid.New().String()
	}
	history.ChangedAt = time.Now()

	query := `
		INSERT INTO admin.system_config_histories (
			id, config_id, old_value, new_value, change_reason,
			changed_by, changed_at, ip_address, user_agent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Pool().Exec(ctx, query,
		history.ID, history.ConfigID, history.OldValue, history.NewValue,
		history.ChangeReason, history.ChangedBy, history.ChangedAt,
		history.IPAddress, history.UserAgent,
	)
	if err != nil {
		return fmt.Errorf("failed to create history: %w", err)
	}
	return nil
}

// GetHistoryByConfigID retrieves all history records for a specific configuration
// Results are ordered by changed_at descending (most recent first)
func (r *SystemConfigRepository) GetHistoryByConfigID(ctx context.Context, configID string, page, perPage int) (*model.SystemConfigHistoryListResponse, error) {
	// Count total
	countQuery := `SELECT COUNT(*) FROM admin.system_config_histories WHERE config_id = $1`
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, configID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count history: %w", err)
	}

	// Set defaults for pagination
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	// Get paginated results ordered by changed_at DESC
	offset := (page - 1) * perPage
	query := `
		SELECT id, config_id, old_value, new_value, change_reason,
			changed_by, changed_at, ip_address, user_agent
		FROM admin.system_config_histories
		WHERE config_id = $1
		ORDER BY changed_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Pool().Query(ctx, query, configID, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get history: %w", err)
	}
	defer rows.Close()

	histories := []*model.SystemConfigHistory{}
	for rows.Next() {
		history, err := r.scanHistoryFromRows(rows)
		if err != nil {
			return nil, err
		}
		histories = append(histories, history)
	}

	return &model.SystemConfigHistoryListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    histories,
	}, nil
}

// GetHistoryByID retrieves a specific history record by ID
func (r *SystemConfigRepository) GetHistoryByID(ctx context.Context, id string) (*model.SystemConfigHistory, error) {
	query := `
		SELECT id, config_id, old_value, new_value, change_reason,
			changed_by, changed_at, ip_address, user_agent
		FROM admin.system_config_histories WHERE id = $1
	`
	return r.scanHistory(r.db.Pool().QueryRow(ctx, query, id))
}


// ============================================================================
// Helper Methods
// ============================================================================

// scanConfig scans a single row into a SystemConfig
func (r *SystemConfigRepository) scanConfig(row pgx.Row) (*model.SystemConfig, error) {
	config := &model.SystemConfig{}
	var description, defaultValue, validation, createdBy, updatedBy sql.NullString

	err := row.Scan(
		&config.ID, &config.Category, &config.Key, &config.Value, &config.ValueType,
		&description, &config.IsEncrypted, &config.IsRequired, &config.IsReadonly,
		&defaultValue, &validation, &config.CreatedAt, &config.UpdatedAt,
		&createdBy, &updatedBy,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("failed to scan config: %w", err)
	}

	if description.Valid {
		config.Description = description.String
	}
	if defaultValue.Valid {
		config.DefaultValue = defaultValue.String
	}
	if validation.Valid {
		config.Validation = validation.String
	}
	if createdBy.Valid {
		config.CreatedBy = createdBy.String
	}
	if updatedBy.Valid {
		config.UpdatedBy = updatedBy.String
	}

	return config, nil
}

// scanConfigFromRows scans a row from pgx.Rows into a SystemConfig
func (r *SystemConfigRepository) scanConfigFromRows(rows pgx.Rows) (*model.SystemConfig, error) {
	config := &model.SystemConfig{}
	var description, defaultValue, validation, createdBy, updatedBy sql.NullString

	err := rows.Scan(
		&config.ID, &config.Category, &config.Key, &config.Value, &config.ValueType,
		&description, &config.IsEncrypted, &config.IsRequired, &config.IsReadonly,
		&defaultValue, &validation, &config.CreatedAt, &config.UpdatedAt,
		&createdBy, &updatedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan config: %w", err)
	}

	if description.Valid {
		config.Description = description.String
	}
	if defaultValue.Valid {
		config.DefaultValue = defaultValue.String
	}
	if validation.Valid {
		config.Validation = validation.String
	}
	if createdBy.Valid {
		config.CreatedBy = createdBy.String
	}
	if updatedBy.Valid {
		config.UpdatedBy = updatedBy.String
	}

	return config, nil
}

// scanHistory scans a single row into a SystemConfigHistory
func (r *SystemConfigRepository) scanHistory(row pgx.Row) (*model.SystemConfigHistory, error) {
	history := &model.SystemConfigHistory{}
	var oldValue, newValue, changeReason, ipAddress, userAgent sql.NullString

	err := row.Scan(
		&history.ID, &history.ConfigID, &oldValue, &newValue, &changeReason,
		&history.ChangedBy, &history.ChangedAt, &ipAddress, &userAgent,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHistoryNotFound
		}
		return nil, fmt.Errorf("failed to scan history: %w", err)
	}

	if oldValue.Valid {
		history.OldValue = oldValue.String
	}
	if newValue.Valid {
		history.NewValue = newValue.String
	}
	if changeReason.Valid {
		history.ChangeReason = changeReason.String
	}
	if ipAddress.Valid {
		history.IPAddress = ipAddress.String
	}
	if userAgent.Valid {
		history.UserAgent = userAgent.String
	}

	return history, nil
}

// scanHistoryFromRows scans a row from pgx.Rows into a SystemConfigHistory
func (r *SystemConfigRepository) scanHistoryFromRows(rows pgx.Rows) (*model.SystemConfigHistory, error) {
	history := &model.SystemConfigHistory{}
	var oldValue, newValue, changeReason, ipAddress, userAgent sql.NullString

	err := rows.Scan(
		&history.ID, &history.ConfigID, &oldValue, &newValue, &changeReason,
		&history.ChangedBy, &history.ChangedAt, &ipAddress, &userAgent,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan history: %w", err)
	}

	if oldValue.Valid {
		history.OldValue = oldValue.String
	}
	if newValue.Valid {
		history.NewValue = newValue.String
	}
	if changeReason.Valid {
		history.ChangeReason = changeReason.String
	}
	if ipAddress.Valid {
		history.IPAddress = ipAddress.String
	}
	if userAgent.Valid {
		history.UserAgent = userAgent.String
	}

	return history, nil
}

// ============================================================================
// Additional Query Methods
// ============================================================================

// GetAllConfigs retrieves all system configurations (for export)
func (r *SystemConfigRepository) GetAllConfigs(ctx context.Context) ([]*model.SystemConfig, error) {
	query := `
		SELECT id, category, key, value, value_type, description,
			is_encrypted, is_required, is_readonly, default_value,
			validation, created_at, updated_at, created_by, updated_by
		FROM admin.system_configs
		ORDER BY category, key
	`
	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all configs: %w", err)
	}
	defer rows.Close()

	configs := []*model.SystemConfig{}
	for rows.Next() {
		config, err := r.scanConfigFromRows(rows)
		if err != nil {
			return nil, err
		}
		configs = append(configs, config)
	}

	return configs, nil
}

// ExistsByKey checks if a configuration with the given category and key exists
func (r *SystemConfigRepository) ExistsByKey(ctx context.Context, category, key string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM admin.system_configs WHERE category = $1 AND key = $2)`
	var exists bool
	err := r.db.Pool().QueryRow(ctx, query, category, key).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check config existence: %w", err)
	}
	return exists, nil
}

// DeleteHistoriesByConfigID deletes all history records for a specific configuration
// This is typically called before deleting a configuration
func (r *SystemConfigRepository) DeleteHistoriesByConfigID(ctx context.Context, configID string) error {
	query := `DELETE FROM admin.system_config_histories WHERE config_id = $1`
	_, err := r.db.Pool().Exec(ctx, query, configID)
	if err != nil {
		return fmt.Errorf("failed to delete histories: %w", err)
	}
	return nil
}

// ListAllHistories retrieves all history records with pagination and optional filtering
// Results are ordered by changed_at descending (most recent first)
// Validates: Requirements 10.1, 10.2
func (r *SystemConfigRepository) ListAllHistories(ctx context.Context, category, changedBy string, startTime, endTime *time.Time, page, perPage int) (*model.AllHistoriesListResponse, error) {
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	// Filter by category (requires join with system_configs)
	if category != "" {
		conditions = append(conditions, fmt.Sprintf("c.category = $%d", argIndex))
		args = append(args, category)
		argIndex++
	}

	// Filter by changed_by
	if changedBy != "" {
		conditions = append(conditions, fmt.Sprintf("h.changed_by ILIKE $%d", argIndex))
		args = append(args, "%"+changedBy+"%")
		argIndex++
	}

	// Filter by start time
	if startTime != nil {
		conditions = append(conditions, fmt.Sprintf("h.changed_at >= $%d", argIndex))
		args = append(args, *startTime)
		argIndex++
	}

	// Filter by end time
	if endTime != nil {
		conditions = append(conditions, fmt.Sprintf("h.changed_at <= $%d", argIndex))
		args = append(args, *endTime)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) 
		FROM admin.system_config_histories h
		LEFT JOIN admin.system_configs c ON h.config_id = c.id
		%s
	`, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count histories: %w", err)
	}

	// Set defaults for pagination
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	// Get paginated results ordered by changed_at DESC
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	query := fmt.Sprintf(`
		SELECT h.id, h.config_id, h.old_value, h.new_value, h.change_reason,
			h.changed_by, h.changed_at, h.ip_address, h.user_agent,
			COALESCE(c.category, '') as category, COALESCE(c.key, '') as config_key
		FROM admin.system_config_histories h
		LEFT JOIN admin.system_configs c ON h.config_id = c.id
		%s
		ORDER BY h.changed_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list histories: %w", err)
	}
	defer rows.Close()

	histories := []*model.HistoryWithConfig{}
	for rows.Next() {
		history := &model.HistoryWithConfig{}
		var oldValue, newValue, changeReason, ipAddress, userAgent sql.NullString

		err := rows.Scan(
			&history.ID, &history.ConfigID, &oldValue, &newValue, &changeReason,
			&history.ChangedBy, &history.ChangedAt, &ipAddress, &userAgent,
			&history.Category, &history.ConfigKey,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan history: %w", err)
		}

		if oldValue.Valid {
			history.OldValue = oldValue.String
		}
		if newValue.Valid {
			history.NewValue = newValue.String
		}
		if changeReason.Valid {
			history.ChangeReason = changeReason.String
		}
		if ipAddress.Valid {
			history.IPAddress = ipAddress.String
		}
		if userAgent.Valid {
			history.UserAgent = userAgent.String
		}

		histories = append(histories, history)
	}

	return &model.AllHistoriesListResponse{
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Data:    histories,
	}, nil
}
