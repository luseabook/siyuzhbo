package repository

import (
	"context"
	"database/sql"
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
	ErrFreightTemplateNotFound     = errors.New("freight template not found")
	ErrFreightTemplateHasProducts  = errors.New("freight template has associated products")
	ErrExpressCompanyNotFound      = errors.New("express company not found")
)

// FreightRepository handles freight template database operations
type FreightRepository struct {
	db *database.PostgresPool
}

// NewFreightRepository creates a new FreightRepository
func NewFreightRepository(db *database.PostgresPool) *FreightRepository {
	return &FreightRepository{db: db}
}

// CreateTemplate creates a new freight template
// Requirements 40.1: Create freight template with name and charge type
func (r *FreightRepository) CreateTemplate(ctx context.Context, tenantID string, template *models.FreightTemplate) error {
	if template.ID == "" {
		template.ID = uuid.New().String()
	}
	template.CreatedAt = time.Now()
	template.UpdatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)
	noDeliveryJSON, _ := json.Marshal(template.NoDelivery)

	// If this is set as default, unset other defaults first
	if template.IsDefault {
		unsetQuery := fmt.Sprintf(`UPDATE %s.freight_templates SET is_default = FALSE WHERE is_default = TRUE`, schema)
		r.db.Pool().Exec(ctx, unsetQuery)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.freight_templates (id, name, charge_type, is_default, sort, no_delivery, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		template.ID, template.Name, template.ChargeType, template.IsDefault,
		template.Sort, noDeliveryJSON, template.CreatedAt, template.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create freight template: %w", err)
	}

	// Create regions
	for _, region := range template.Regions {
		if err := r.createRegion(ctx, tenantID, template.ID, region); err != nil {
			return err
		}
	}

	// Create free rules
	for _, rule := range template.FreeRules {
		if err := r.createFreeRule(ctx, tenantID, template.ID, rule); err != nil {
			return err
		}
	}

	return nil
}

// createRegion creates a freight region
func (r *FreightRepository) createRegion(ctx context.Context, tenantID, templateID string, region *models.FreightRegion) error {
	if region.ID == "" {
		region.ID = uuid.New().String()
	}
	region.TemplateID = templateID
	region.CreatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)
	regionsJSON, _ := json.Marshal(region.Regions)

	query := fmt.Sprintf(`
		INSERT INTO %s.freight_regions (id, template_id, regions, first_unit, first_price, continue_unit, continue_price, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		region.ID, region.TemplateID, regionsJSON, region.FirstUnit,
		region.FirstPrice, region.ContinueUnit, region.ContinuePrice, region.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create freight region: %w", err)
	}
	return nil
}

// createFreeRule creates a freight free rule
func (r *FreightRepository) createFreeRule(ctx context.Context, tenantID, templateID string, rule *models.FreightFreeRule) error {
	if rule.ID == "" {
		rule.ID = uuid.New().String()
	}
	rule.TemplateID = templateID
	rule.CreatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)
	regionsJSON, _ := json.Marshal(rule.Regions)

	query := fmt.Sprintf(`
		INSERT INTO %s.freight_free_rules (id, template_id, regions, free_type, free_value, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		rule.ID, rule.TemplateID, regionsJSON, rule.FreeType, rule.FreeValue, rule.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create freight free rule: %w", err)
	}
	return nil
}

// GetTemplateByID gets a freight template by ID
func (r *FreightRepository) GetTemplateByID(ctx context.Context, tenantID, id string) (*models.FreightTemplate, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, charge_type, is_default, sort, no_delivery, created_at, updated_at
		FROM %s.freight_templates WHERE id = $1
	`, schema)

	template := &models.FreightTemplate{}
	var noDeliveryJSON []byte

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&template.ID, &template.Name, &template.ChargeType, &template.IsDefault,
		&template.Sort, &noDeliveryJSON, &template.CreatedAt, &template.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrFreightTemplateNotFound
		}
		return nil, fmt.Errorf("failed to get freight template: %w", err)
	}

	if len(noDeliveryJSON) > 0 {
		json.Unmarshal(noDeliveryJSON, &template.NoDelivery)
	}

	// Load regions
	regions, err := r.getRegionsByTemplateID(ctx, tenantID, id)
	if err == nil {
		template.Regions = regions
	}

	// Load free rules
	freeRules, err := r.getFreeRulesByTemplateID(ctx, tenantID, id)
	if err == nil {
		template.FreeRules = freeRules
	}

	return template, nil
}

// getRegionsByTemplateID gets all regions for a template
func (r *FreightRepository) getRegionsByTemplateID(ctx context.Context, tenantID, templateID string) ([]*models.FreightRegion, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, template_id, regions, first_unit, first_price, continue_unit, continue_price, created_at
		FROM %s.freight_regions WHERE template_id = $1 ORDER BY created_at ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get freight regions: %w", err)
	}
	defer rows.Close()

	regions := []*models.FreightRegion{}
	for rows.Next() {
		region := &models.FreightRegion{}
		var regionsJSON []byte

		err := rows.Scan(
			&region.ID, &region.TemplateID, &regionsJSON, &region.FirstUnit,
			&region.FirstPrice, &region.ContinueUnit, &region.ContinuePrice, &region.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan freight region: %w", err)
		}

		if len(regionsJSON) > 0 {
			json.Unmarshal(regionsJSON, &region.Regions)
		}
		regions = append(regions, region)
	}

	return regions, nil
}

// getFreeRulesByTemplateID gets all free rules for a template
func (r *FreightRepository) getFreeRulesByTemplateID(ctx context.Context, tenantID, templateID string) ([]*models.FreightFreeRule, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, template_id, regions, free_type, free_value, created_at
		FROM %s.freight_free_rules WHERE template_id = $1 ORDER BY created_at ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get freight free rules: %w", err)
	}
	defer rows.Close()

	rules := []*models.FreightFreeRule{}
	for rows.Next() {
		rule := &models.FreightFreeRule{}
		var regionsJSON []byte

		err := rows.Scan(
			&rule.ID, &rule.TemplateID, &regionsJSON, &rule.FreeType, &rule.FreeValue, &rule.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan freight free rule: %w", err)
		}

		if len(regionsJSON) > 0 {
			json.Unmarshal(regionsJSON, &rule.Regions)
		}
		rules = append(rules, rule)
	}

	return rules, nil
}

// UpdateTemplate updates a freight template
// Requirements 40.5: Update template configuration
func (r *FreightRepository) UpdateTemplate(ctx context.Context, tenantID, id string, req *models.UpdateFreightTemplateRequest) (*models.FreightTemplate, error) {
	schema := database.GetSchemaName(tenantID)

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *req.Name)
		argIndex++
	}
	if req.ChargeType != nil {
		updates = append(updates, fmt.Sprintf("charge_type = $%d", argIndex))
		args = append(args, *req.ChargeType)
		argIndex++
	}
	if req.IsDefault != nil {
		// If setting as default, unset other defaults first
		if *req.IsDefault {
			unsetQuery := fmt.Sprintf(`UPDATE %s.freight_templates SET is_default = FALSE WHERE is_default = TRUE AND id != $1`, schema)
			r.db.Pool().Exec(ctx, unsetQuery, id)
		}
		updates = append(updates, fmt.Sprintf("is_default = $%d", argIndex))
		args = append(args, *req.IsDefault)
		argIndex++
	}
	if req.Sort != nil {
		updates = append(updates, fmt.Sprintf("sort = $%d", argIndex))
		args = append(args, *req.Sort)
		argIndex++
	}
	if req.NoDelivery != nil {
		noDeliveryJSON, _ := json.Marshal(req.NoDelivery)
		updates = append(updates, fmt.Sprintf("no_delivery = $%d", argIndex))
		args = append(args, noDeliveryJSON)
		argIndex++
	}

	if len(updates) > 0 {
		updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
		args = append(args, time.Now())
		argIndex++

		args = append(args, id)
		query := fmt.Sprintf("UPDATE %s.freight_templates SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

		result, err := r.db.Pool().Exec(ctx, query, args...)
		if err != nil {
			return nil, fmt.Errorf("failed to update freight template: %w", err)
		}
		if result.RowsAffected() == 0 {
			return nil, ErrFreightTemplateNotFound
		}
	}

	// Update regions if provided
	if req.Regions != nil {
		// Delete existing regions
		deleteQuery := fmt.Sprintf(`DELETE FROM %s.freight_regions WHERE template_id = $1`, schema)
		r.db.Pool().Exec(ctx, deleteQuery, id)

		// Create new regions
		for _, regionReq := range req.Regions {
			region := &models.FreightRegion{
				Regions:       regionReq.Regions,
				FirstUnit:     regionReq.FirstUnit,
				FirstPrice:    regionReq.FirstPrice,
				ContinueUnit:  regionReq.ContinueUnit,
				ContinuePrice: regionReq.ContinuePrice,
			}
			if err := r.createRegion(ctx, tenantID, id, region); err != nil {
				return nil, err
			}
		}
	}

	// Update free rules if provided
	if req.FreeRules != nil {
		// Delete existing free rules
		deleteQuery := fmt.Sprintf(`DELETE FROM %s.freight_free_rules WHERE template_id = $1`, schema)
		r.db.Pool().Exec(ctx, deleteQuery, id)

		// Create new free rules
		for _, ruleReq := range req.FreeRules {
			rule := &models.FreightFreeRule{
				Regions:   ruleReq.Regions,
				FreeType:  ruleReq.FreeType,
				FreeValue: ruleReq.FreeValue,
			}
			if err := r.createFreeRule(ctx, tenantID, id, rule); err != nil {
				return nil, err
			}
		}
	}

	return r.GetTemplateByID(ctx, tenantID, id)
}

// DeleteTemplate deletes a freight template
// Requirements 40.6: Check if template has associated products before deletion
func (r *FreightRepository) DeleteTemplate(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	// Check if template has associated products
	checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.products WHERE freight_tpl_id = $1 AND status != 'deleted'`, schema)
	var count int64
	err := r.db.Pool().QueryRow(ctx, checkQuery, id).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check template usage: %w", err)
	}
	if count > 0 {
		return ErrFreightTemplateHasProducts
	}

	// Delete regions
	deleteRegionsQuery := fmt.Sprintf(`DELETE FROM %s.freight_regions WHERE template_id = $1`, schema)
	r.db.Pool().Exec(ctx, deleteRegionsQuery, id)

	// Delete free rules
	deleteFreeRulesQuery := fmt.Sprintf(`DELETE FROM %s.freight_free_rules WHERE template_id = $1`, schema)
	r.db.Pool().Exec(ctx, deleteFreeRulesQuery, id)

	// Delete template
	query := fmt.Sprintf(`DELETE FROM %s.freight_templates WHERE id = $1`, schema)
	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete freight template: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrFreightTemplateNotFound
	}

	return nil
}

// ListTemplates lists freight templates with pagination
func (r *FreightRepository) ListTemplates(ctx context.Context, tenantID string, filter *models.FreightTemplateFilter) (*models.FreightTemplateListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.freight_templates %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count freight templates: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, name, charge_type, is_default, sort, no_delivery, created_at, updated_at
		FROM %s.freight_templates %s
		ORDER BY sort ASC, created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list freight templates: %w", err)
	}
	defer rows.Close()

	templates := []*models.FreightTemplate{}
	for rows.Next() {
		template := &models.FreightTemplate{}
		var noDeliveryJSON []byte

		err := rows.Scan(
			&template.ID, &template.Name, &template.ChargeType, &template.IsDefault,
			&template.Sort, &noDeliveryJSON, &template.CreatedAt, &template.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan freight template: %w", err)
		}

		if len(noDeliveryJSON) > 0 {
			json.Unmarshal(noDeliveryJSON, &template.NoDelivery)
		}

		// Load regions and free rules for each template
		regions, _ := r.getRegionsByTemplateID(ctx, tenantID, template.ID)
		template.Regions = regions

		freeRules, _ := r.getFreeRulesByTemplateID(ctx, tenantID, template.ID)
		template.FreeRules = freeRules

		templates = append(templates, template)
	}

	return &models.FreightTemplateListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    templates,
	}, nil
}

// ListAllTemplates lists all freight templates (for dropdowns)
func (r *FreightRepository) ListAllTemplates(ctx context.Context, tenantID string) ([]*models.FreightTemplate, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, charge_type, is_default, sort, no_delivery, created_at, updated_at
		FROM %s.freight_templates ORDER BY sort ASC, created_at DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list all freight templates: %w", err)
	}
	defer rows.Close()

	templates := []*models.FreightTemplate{}
	for rows.Next() {
		template := &models.FreightTemplate{}
		var noDeliveryJSON []byte

		err := rows.Scan(
			&template.ID, &template.Name, &template.ChargeType, &template.IsDefault,
			&template.Sort, &noDeliveryJSON, &template.CreatedAt, &template.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan freight template: %w", err)
		}

		if len(noDeliveryJSON) > 0 {
			json.Unmarshal(noDeliveryJSON, &template.NoDelivery)
		}

		templates = append(templates, template)
	}

	return templates, nil
}


// Express Company Operations

// CreateExpressCompany creates a new express company
// Requirements 41.1: Express company management
func (r *FreightRepository) CreateExpressCompany(ctx context.Context, tenantID string, company *models.ExpressCompany) error {
	if company.ID == "" {
		company.ID = uuid.New().String()
	}
	company.CreatedAt = time.Now()
	company.UpdatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)

	// If this is set as default, unset other defaults first
	if company.IsDefault {
		unsetQuery := fmt.Sprintf(`UPDATE %s.express_companies SET is_default = FALSE WHERE is_default = TRUE`, schema)
		r.db.Pool().Exec(ctx, unsetQuery)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.express_companies (id, name, code, logo, is_enabled, is_default, sort, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		company.ID, company.Name, company.Code, company.Logo, company.IsEnabled,
		company.IsDefault, company.Sort, company.CreatedAt, company.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create express company: %w", err)
	}
	return nil
}

// GetExpressCompanyByID gets an express company by ID
func (r *FreightRepository) GetExpressCompanyByID(ctx context.Context, tenantID, id string) (*models.ExpressCompany, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, code, logo, is_enabled, is_default, sort, created_at, updated_at
		FROM %s.express_companies WHERE id = $1
	`, schema)

	company := &models.ExpressCompany{}
	var logo sql.NullString

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&company.ID, &company.Name, &company.Code, &logo, &company.IsEnabled,
		&company.IsDefault, &company.Sort, &company.CreatedAt, &company.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrExpressCompanyNotFound
		}
		return nil, fmt.Errorf("failed to get express company: %w", err)
	}

	if logo.Valid {
		company.Logo = logo.String
	}

	return company, nil
}

// UpdateExpressCompany updates an express company
func (r *FreightRepository) UpdateExpressCompany(ctx context.Context, tenantID, id string, req *models.UpdateExpressCompanyRequest) (*models.ExpressCompany, error) {
	schema := database.GetSchemaName(tenantID)

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *req.Name)
		argIndex++
	}
	if req.Code != nil {
		updates = append(updates, fmt.Sprintf("code = $%d", argIndex))
		args = append(args, *req.Code)
		argIndex++
	}
	if req.Logo != nil {
		updates = append(updates, fmt.Sprintf("logo = $%d", argIndex))
		args = append(args, *req.Logo)
		argIndex++
	}
	if req.IsEnabled != nil {
		updates = append(updates, fmt.Sprintf("is_enabled = $%d", argIndex))
		args = append(args, *req.IsEnabled)
		argIndex++
	}
	if req.IsDefault != nil {
		// If setting as default, unset other defaults first
		if *req.IsDefault {
			unsetQuery := fmt.Sprintf(`UPDATE %s.express_companies SET is_default = FALSE WHERE is_default = TRUE AND id != $1`, schema)
			r.db.Pool().Exec(ctx, unsetQuery, id)
		}
		updates = append(updates, fmt.Sprintf("is_default = $%d", argIndex))
		args = append(args, *req.IsDefault)
		argIndex++
	}
	if req.Sort != nil {
		updates = append(updates, fmt.Sprintf("sort = $%d", argIndex))
		args = append(args, *req.Sort)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetExpressCompanyByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.express_companies SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update express company: %w", err)
	}
	if result.RowsAffected() == 0 {
		return nil, ErrExpressCompanyNotFound
	}

	return r.GetExpressCompanyByID(ctx, tenantID, id)
}

// DeleteExpressCompany deletes an express company
func (r *FreightRepository) DeleteExpressCompany(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.express_companies WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete express company: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrExpressCompanyNotFound
	}
	return nil
}

// ListExpressCompanies lists express companies with pagination
// Requirements 41.1: View express company list
func (r *FreightRepository) ListExpressCompanies(ctx context.Context, tenantID string, filter *models.ExpressCompanyFilter) (*models.ExpressCompanyListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}
	if filter.IsEnabled != nil {
		conditions = append(conditions, fmt.Sprintf("is_enabled = $%d", argIndex))
		args = append(args, *filter.IsEnabled)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.express_companies %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count express companies: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, name, code, logo, is_enabled, is_default, sort, created_at, updated_at
		FROM %s.express_companies %s
		ORDER BY is_default DESC, sort ASC, created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list express companies: %w", err)
	}
	defer rows.Close()

	companies := []*models.ExpressCompany{}
	for rows.Next() {
		company := &models.ExpressCompany{}
		var logo sql.NullString

		err := rows.Scan(
			&company.ID, &company.Name, &company.Code, &logo, &company.IsEnabled,
			&company.IsDefault, &company.Sort, &company.CreatedAt, &company.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan express company: %w", err)
		}

		if logo.Valid {
			company.Logo = logo.String
		}

		companies = append(companies, company)
	}

	return &models.ExpressCompanyListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    companies,
	}, nil
}

// ListEnabledExpressCompanies lists all enabled express companies (for dropdowns)
func (r *FreightRepository) ListEnabledExpressCompanies(ctx context.Context, tenantID string) ([]*models.ExpressCompany, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, code, logo, is_enabled, is_default, sort, created_at, updated_at
		FROM %s.express_companies WHERE is_enabled = TRUE
		ORDER BY is_default DESC, sort ASC, name ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list enabled express companies: %w", err)
	}
	defer rows.Close()

	companies := []*models.ExpressCompany{}
	for rows.Next() {
		company := &models.ExpressCompany{}
		var logo sql.NullString

		err := rows.Scan(
			&company.ID, &company.Name, &company.Code, &logo, &company.IsEnabled,
			&company.IsDefault, &company.Sort, &company.CreatedAt, &company.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan express company: %w", err)
		}

		if logo.Valid {
			company.Logo = logo.String
		}

		companies = append(companies, company)
	}

	return companies, nil
}

// SetExpressCompanyEnabled enables or disables an express company
// Requirements 41.2, 41.3: Enable/disable express company
func (r *FreightRepository) SetExpressCompanyEnabled(ctx context.Context, tenantID, id string, enabled bool) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.express_companies SET is_enabled = $1, updated_at = $2 WHERE id = $3`, schema)

	result, err := r.db.Pool().Exec(ctx, query, enabled, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update express company enabled status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrExpressCompanyNotFound
	}
	return nil
}

// SetExpressCompanyDefault sets an express company as default
// Requirements 41.4: Set default express company
func (r *FreightRepository) SetExpressCompanyDefault(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)

	// Unset current default
	unsetQuery := fmt.Sprintf(`UPDATE %s.express_companies SET is_default = FALSE WHERE is_default = TRUE`, schema)
	r.db.Pool().Exec(ctx, unsetQuery)

	// Set new default
	query := fmt.Sprintf(`UPDATE %s.express_companies SET is_default = TRUE, updated_at = $1 WHERE id = $2`, schema)
	result, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to set express company as default: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrExpressCompanyNotFound
	}
	return nil
}
