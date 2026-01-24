package repository

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// PaymentRouterConfigRepository handles payment router configuration data operations
// Requirements 2.4: Payment routing configuration management
type PaymentRouterConfigRepository struct {
	db *database.PostgresPool
}

// NewPaymentRouterConfigRepository creates a new PaymentRouterConfigRepository
func NewPaymentRouterConfigRepository(db *database.PostgresPool) *PaymentRouterConfigRepository {
	return &PaymentRouterConfigRepository{db: db}
}

// getSchemaName returns the schema name for a tenant
// Note: If tenantID already starts with "tenant_", use it directly
func (r *PaymentRouterConfigRepository) getSchemaName(tenantID string) string {
	if len(tenantID) > 7 && tenantID[:7] == "tenant_" {
		return tenantID
	}
	return database.GetSchemaName(tenantID)
}

// Get retrieves the router configuration for a tenant
func (r *PaymentRouterConfigRepository) Get(ctx context.Context, tenantID string) (*models.PaymentRouterConfig, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, selection_strategy, random_amount_enabled, random_amount_min, random_amount_max,
			random_amount_mode, auto_disable_enabled, auto_disable_threshold, cooldown_enabled,
			cooldown_seconds, daily_limit_per_user, new_merchant_protection, new_merchant_days,
			new_merchant_max_amount, new_merchant_daily_limit, night_mode_enabled, night_mode_start,
			night_mode_end, night_mode_max_amount, huifu_multi_enabled, wechat_multi_enabled,
			max_retry_count, round_robin_index, created_at, updated_at
		FROM %s.payment_router_config
		LIMIT 1
	`, schemaName)

	config := &models.PaymentRouterConfig{}
	err := r.db.Pool().QueryRow(ctx, query).Scan(
		&config.ID, &config.SelectionStrategy, &config.RandomAmountEnabled, &config.RandomAmountMin,
		&config.RandomAmountMax, &config.RandomAmountMode, &config.AutoDisableEnabled,
		&config.AutoDisableThreshold, &config.CooldownEnabled, &config.CooldownSeconds,
		&config.DailyLimitPerUser, &config.NewMerchantProtection, &config.NewMerchantDays,
		&config.NewMerchantMaxAmount, &config.NewMerchantDailyLimit, &config.NightModeEnabled,
		&config.NightModeStart, &config.NightModeEnd, &config.NightModeMaxAmount,
		&config.HuifuMultiEnabled, &config.WechatMultiEnabled,
		&config.MaxRetryCount, &config.RoundRobinIndex, &config.CreatedAt, &config.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return config, nil
}

// Upsert creates or updates the router configuration
func (r *PaymentRouterConfigRepository) Upsert(ctx context.Context, tenantID string, config *models.PaymentRouterConfig) error {
	if config.ID == "" {
		config.ID = uuid.New().String()
	}
	now := time.Now()
	config.UpdatedAt = now

	schemaName := r.getSchemaName(tenantID)

	// Try to update first
	updateQuery := fmt.Sprintf(`
		UPDATE %s.payment_router_config SET
			selection_strategy = $1, random_amount_enabled = $2, random_amount_min = $3,
			random_amount_max = $4, random_amount_mode = $5, auto_disable_enabled = $6,
			auto_disable_threshold = $7, cooldown_enabled = $8, cooldown_seconds = $9,
			daily_limit_per_user = $10, new_merchant_protection = $11, new_merchant_days = $12,
			new_merchant_max_amount = $13, new_merchant_daily_limit = $14, night_mode_enabled = $15,
			night_mode_start = $16, night_mode_end = $17, night_mode_max_amount = $18,
			huifu_multi_enabled = $19, wechat_multi_enabled = $20,
			max_retry_count = $21, updated_at = $22
		WHERE id = $23
	`, schemaName)

	result, err := r.db.Pool().Exec(ctx, updateQuery,
		config.SelectionStrategy, config.RandomAmountEnabled, config.RandomAmountMin,
		config.RandomAmountMax, config.RandomAmountMode, config.AutoDisableEnabled,
		config.AutoDisableThreshold, config.CooldownEnabled, config.CooldownSeconds,
		config.DailyLimitPerUser, config.NewMerchantProtection, config.NewMerchantDays,
		config.NewMerchantMaxAmount, config.NewMerchantDailyLimit, config.NightModeEnabled,
		config.NightModeStart, config.NightModeEnd, config.NightModeMaxAmount,
		config.HuifuMultiEnabled, config.WechatMultiEnabled,
		config.MaxRetryCount, now, config.ID,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		// Insert new record
		config.CreatedAt = now
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.payment_router_config (
				id, selection_strategy, random_amount_enabled, random_amount_min, random_amount_max,
				random_amount_mode, auto_disable_enabled, auto_disable_threshold, cooldown_enabled,
				cooldown_seconds, daily_limit_per_user, new_merchant_protection, new_merchant_days,
				new_merchant_max_amount, new_merchant_daily_limit, night_mode_enabled, night_mode_start,
				night_mode_end, night_mode_max_amount, huifu_multi_enabled, wechat_multi_enabled,
				max_retry_count, round_robin_index, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25)
		`, schemaName)

		_, err = r.db.Pool().Exec(ctx, insertQuery,
			config.ID, config.SelectionStrategy, config.RandomAmountEnabled, config.RandomAmountMin,
			config.RandomAmountMax, config.RandomAmountMode, config.AutoDisableEnabled,
			config.AutoDisableThreshold, config.CooldownEnabled, config.CooldownSeconds,
			config.DailyLimitPerUser, config.NewMerchantProtection, config.NewMerchantDays,
			config.NewMerchantMaxAmount, config.NewMerchantDailyLimit, config.NightModeEnabled,
			config.NightModeStart, config.NightModeEnd, config.NightModeMaxAmount,
			config.HuifuMultiEnabled, config.WechatMultiEnabled,
			config.MaxRetryCount, config.RoundRobinIndex, config.CreatedAt, config.UpdatedAt,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// UpdateRoundRobinIndex updates the round-robin index
// Requirements 2.3: Maintain round-robin index state
func (r *PaymentRouterConfigRepository) UpdateRoundRobinIndex(ctx context.Context, tenantID string, index int) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.payment_router_config SET
			round_robin_index = $1, updated_at = $2
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query, index, time.Now())
	return err
}

// Delete deletes the router configuration
func (r *PaymentRouterConfigRepository) Delete(ctx context.Context, tenantID string) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.payment_router_config`, schemaName)
	_, err := r.db.Pool().Exec(ctx, query)
	return err
}
