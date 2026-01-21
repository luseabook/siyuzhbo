package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrSpecTemplateNotFound = errors.New("spec template not found")
)

// SpecTemplateRepository handles spec template database operations
type SpecTemplateRepository struct {
	db *database.PostgresPool
}

// NewSpecTemplateRepository creates a new SpecTemplateRepository
func NewSpecTemplateRepository(db *database.PostgresPool) *SpecTemplateRepository {
	return &SpecTemplateRepository{db: db}
}

// Create creates a new spec template
// Requirements 44.1: Create template with spec name and value list
func (r *SpecTemplateRepository) Create(ctx context.Context, tenantID string, template *models.SpecTemplate) error {
	if template.ID == "" {
		template.ID = uuid.New().String()
	}
	template.CreatedAt = time.Now()
	template.UpdatedAt = time.Now()

	specValuesJSON, err := json.Marshal(template.SpecValues)
	if err != nil {
		return fmt.Errorf("failed to marshal spec values: %w", err)
	}

	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.spec_templates (id, name, spec_values, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`, schema)

	_, err = r.db.Pool().Exec(ctx, query,
		template.ID, template.Name, specValuesJSON,
		template.CreatedAt, template.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create spec template: %w", err)
	}
	return nil
}

// GetByID gets a spec template by ID
func (r *SpecTemplateRepository) GetByID(ctx context.Context, tenantID, id string) (*models.SpecTemplate, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, spec_values, created_at, updated_at
		FROM %s.spec_templates WHERE id = $1
	`, schema)

	template := &models.SpecTemplate{}
	var specValuesJSON []byte
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&template.ID, &template.Name, &specValuesJSON,
		&template.CreatedAt, &template.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSpecTemplateNotFound
		}
		return nil, fmt.Errorf("failed to get spec template: %w", err)
	}

	if len(specValuesJSON) > 0 {
		if err := json.Unmarshal(specValuesJSON, &template.SpecValues); err != nil {
			return nil, fmt.Errorf("failed to unmarshal spec values: %w", err)
		}
	}

	return template, nil
}

// Update updates a spec template
// Requirements 44.2: Update template information
func (r *SpecTemplateRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateSpecTemplateRequest) (*models.SpecTemplate, error) {
	schema := database.GetSchemaName(tenantID)

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Name != "" {
		updates = append(updates, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, req.Name)
		argIndex++
	}
	if len(req.SpecValues) > 0 {
		specValuesJSON, err := json.Marshal(req.SpecValues)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal spec values: %w", err)
		}
		updates = append(updates, fmt.Sprintf("spec_values = $%d", argIndex))
		args = append(args, specValuesJSON)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.spec_templates SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update spec template: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrSpecTemplateNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Delete deletes a spec template
// Requirements 44.3: Delete template without affecting products that used it
func (r *SpecTemplateRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`DELETE FROM %s.spec_templates WHERE id = $1`, schema)
	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete spec template: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrSpecTemplateNotFound
	}
	return nil
}

// List lists spec templates with pagination and filtering
func (r *SpecTemplateRepository) List(ctx context.Context, tenantID string, filter *models.SpecTemplateFilter) (*models.SpecTemplateListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.spec_templates %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count spec templates: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, name, spec_values, created_at, updated_at
		FROM %s.spec_templates %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list spec templates: %w", err)
	}
	defer rows.Close()

	templates := []*models.SpecTemplate{}
	for rows.Next() {
		template := &models.SpecTemplate{}
		var specValuesJSON []byte
		err := rows.Scan(
			&template.ID, &template.Name, &specValuesJSON,
			&template.CreatedAt, &template.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan spec template: %w", err)
		}
		if len(specValuesJSON) > 0 {
			if err := json.Unmarshal(specValuesJSON, &template.SpecValues); err != nil {
				return nil, fmt.Errorf("failed to unmarshal spec values: %w", err)
			}
		}
		templates = append(templates, template)
	}

	return &models.SpecTemplateListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    templates,
	}, nil
}

// ListAll lists all spec templates without pagination (for dropdowns, etc.)
func (r *SpecTemplateRepository) ListAll(ctx context.Context, tenantID string) ([]*models.SpecTemplate, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT id, name, spec_values, created_at, updated_at
		FROM %s.spec_templates
		ORDER BY created_at DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list spec templates: %w", err)
	}
	defer rows.Close()

	templates := []*models.SpecTemplate{}
	for rows.Next() {
		template := &models.SpecTemplate{}
		var specValuesJSON []byte
		err := rows.Scan(
			&template.ID, &template.Name, &specValuesJSON,
			&template.CreatedAt, &template.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan spec template: %w", err)
		}
		if len(specValuesJSON) > 0 {
			if err := json.Unmarshal(specValuesJSON, &template.SpecValues); err != nil {
				return nil, fmt.Errorf("failed to unmarshal spec values: %w", err)
			}
		}
		templates = append(templates, template)
	}

	return templates, nil
}
