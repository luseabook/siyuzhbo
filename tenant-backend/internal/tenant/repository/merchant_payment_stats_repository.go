package repository

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// MerchantPaymentStatsRepository handles merchant payment statistics data operations
// Requirements 6.1, 6.2, 6.4: Track payment success rate and statistics
type MerchantPaymentStatsRepository struct {
	db *database.PostgresPool
}

// NewMerchantPaymentStatsRepository creates a new MerchantPaymentStatsRepository
func NewMerchantPaymentStatsRepository(db *database.PostgresPool) *MerchantPaymentStatsRepository {
	return &MerchantPaymentStatsRepository{db: db}
}

// getSchemaName returns the schema name for a tenant
// Note: If tenantID already starts with "tenant_", use it directly
func (r *MerchantPaymentStatsRepository) getSchemaName(tenantID string) string {
	if len(tenantID) > 7 && tenantID[:7] == "tenant_" {
		return tenantID
	}
	return database.GetSchemaName(tenantID)
}

// GetByMerchantAndDate retrieves stats for a merchant on a specific date
func (r *MerchantPaymentStatsRepository) GetByMerchantAndDate(ctx context.Context, merchantID, date string) (*models.MerchantPaymentStats, error) {
	// Extract tenant ID from context or use default schema
	tenantID := getTenantIDFromContext(ctx)
	schemaName := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT id, merchant_id, date, total_count, success_count, failure_count,
			total_amount, success_amount, success_rate, daily_limit_usage,
			COALESCE(last_fail_reason, ''), risk_score, created_at, updated_at
		FROM %s.merchant_payment_stats
		WHERE merchant_id = $1 AND date = $2
	`, schemaName)

	stats := &models.MerchantPaymentStats{}
	err := r.db.Pool().QueryRow(ctx, query, merchantID, date).Scan(
		&stats.ID, &stats.MerchantID, &stats.Date, &stats.TotalCount,
		&stats.SuccessCount, &stats.FailureCount, &stats.TotalAmount,
		&stats.SuccessAmount, &stats.SuccessRate, &stats.DailyLimitUsage,
		&stats.LastFailReason, &stats.RiskScore, &stats.CreatedAt, &stats.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

// GetByMerchantAndDateWithTenant retrieves stats for a merchant on a specific date with explicit tenant ID
func (r *MerchantPaymentStatsRepository) GetByMerchantAndDateWithTenant(ctx context.Context, tenantID, merchantID, date string) (*models.MerchantPaymentStats, error) {
	schemaName := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT id, merchant_id, date, total_count, success_count, failure_count,
			total_amount, success_amount, success_rate, daily_limit_usage,
			COALESCE(last_fail_reason, ''), risk_score, created_at, updated_at
		FROM %s.merchant_payment_stats
		WHERE merchant_id = $1 AND date = $2
	`, schemaName)

	stats := &models.MerchantPaymentStats{}
	err := r.db.Pool().QueryRow(ctx, query, merchantID, date).Scan(
		&stats.ID, &stats.MerchantID, &stats.Date, &stats.TotalCount,
		&stats.SuccessCount, &stats.FailureCount, &stats.TotalAmount,
		&stats.SuccessAmount, &stats.SuccessRate, &stats.DailyLimitUsage,
		&stats.LastFailReason, &stats.RiskScore, &stats.CreatedAt, &stats.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

// Upsert creates or updates merchant payment stats
func (r *MerchantPaymentStatsRepository) Upsert(ctx context.Context, tenantID string, stats *models.MerchantPaymentStats) error {
	if stats.ID == "" {
		stats.ID = uuid.New().String()
	}
	now := time.Now()
	stats.UpdatedAt = now

	schemaName := r.getSchemaName(tenantID)

	// Use upsert with ON CONFLICT
	query := fmt.Sprintf(`
		INSERT INTO %s.merchant_payment_stats (
			id, merchant_id, date, total_count, success_count, failure_count,
			total_amount, success_amount, success_rate, daily_limit_usage,
			last_fail_reason, risk_score, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (merchant_id, date) DO UPDATE SET
			total_count = EXCLUDED.total_count,
			success_count = EXCLUDED.success_count,
			failure_count = EXCLUDED.failure_count,
			total_amount = EXCLUDED.total_amount,
			success_amount = EXCLUDED.success_amount,
			success_rate = EXCLUDED.success_rate,
			daily_limit_usage = EXCLUDED.daily_limit_usage,
			last_fail_reason = EXCLUDED.last_fail_reason,
			risk_score = EXCLUDED.risk_score,
			updated_at = EXCLUDED.updated_at
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		stats.ID, stats.MerchantID, stats.Date, stats.TotalCount,
		stats.SuccessCount, stats.FailureCount, stats.TotalAmount,
		stats.SuccessAmount, stats.SuccessRate, stats.DailyLimitUsage,
		stats.LastFailReason, stats.RiskScore, now, now,
	)
	return err
}

// IncrementSuccess increments success count for a merchant
func (r *MerchantPaymentStatsRepository) IncrementSuccess(ctx context.Context, tenantID, merchantID string, amount float64) error {
	date := time.Now().Format("2006-01-02")
	schemaName := r.getSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.merchant_payment_stats (
			id, merchant_id, date, total_count, success_count, failure_count,
			total_amount, success_amount, success_rate, created_at, updated_at
		) VALUES ($1, $2, $3, 1, 1, 0, $4, $4, 1.0, $5, $5)
		ON CONFLICT (merchant_id, date) DO UPDATE SET
			total_count = merchant_payment_stats.total_count + 1,
			success_count = merchant_payment_stats.success_count + 1,
			total_amount = merchant_payment_stats.total_amount + EXCLUDED.total_amount,
			success_amount = merchant_payment_stats.success_amount + EXCLUDED.success_amount,
			success_rate = (merchant_payment_stats.success_count + 1)::decimal / (merchant_payment_stats.total_count + 1),
			updated_at = EXCLUDED.updated_at
	`, schemaName)

	now := time.Now()
	_, err := r.db.Pool().Exec(ctx, query, uuid.New().String(), merchantID, date, amount, now)
	return err
}

// IncrementFailure increments failure count for a merchant
func (r *MerchantPaymentStatsRepository) IncrementFailure(ctx context.Context, tenantID, merchantID string, amount float64, reason string) error {
	date := time.Now().Format("2006-01-02")
	schemaName := r.getSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.merchant_payment_stats (
			id, merchant_id, date, total_count, success_count, failure_count,
			total_amount, success_amount, success_rate, last_fail_reason, created_at, updated_at
		) VALUES ($1, $2, $3, 1, 0, 1, $4, 0, 0.0, $5, $6, $6)
		ON CONFLICT (merchant_id, date) DO UPDATE SET
			total_count = merchant_payment_stats.total_count + 1,
			failure_count = merchant_payment_stats.failure_count + 1,
			total_amount = merchant_payment_stats.total_amount + EXCLUDED.total_amount,
			success_rate = merchant_payment_stats.success_count::decimal / (merchant_payment_stats.total_count + 1),
			last_fail_reason = EXCLUDED.last_fail_reason,
			updated_at = EXCLUDED.updated_at
	`, schemaName)

	now := time.Now()
	_, err := r.db.Pool().Exec(ctx, query, uuid.New().String(), merchantID, date, amount, reason, now)
	return err
}

// GetStatsSummary retrieves aggregated stats for a merchant over a period
func (r *MerchantPaymentStatsRepository) GetStatsSummary(ctx context.Context, tenantID, merchantID string, days int) (*models.MerchantStatsSummary, error) {
	schemaName := r.getSchemaName(tenantID)
	startDate := time.Now().AddDate(0, 0, -days).Format("2006-01-02")

	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_days,
			COALESCE(SUM(total_count), 0) as total_count,
			COALESCE(SUM(success_count), 0) as success_count,
			COALESCE(SUM(failure_count), 0) as failure_count,
			COALESCE(SUM(total_amount), 0) as total_amount,
			COALESCE(AVG(success_rate), 0) as avg_success_rate,
			COALESCE(AVG(risk_score), 0) as avg_risk_score
		FROM %s.merchant_payment_stats
		WHERE merchant_id = $1 AND date >= $2
	`, schemaName)

	summary := &models.MerchantStatsSummary{MerchantID: merchantID}
	err := r.db.Pool().QueryRow(ctx, query, merchantID, startDate).Scan(
		&summary.TotalDays, &summary.TotalCount, &summary.SuccessCount,
		&summary.FailureCount, &summary.TotalAmount, &summary.AvgSuccessRate,
		&summary.AvgRiskScore,
	)
	if err != nil {
		return nil, err
	}

	// Determine health status
	summary.IsHealthy = summary.TotalCount < 10 || summary.AvgSuccessRate >= 0.80

	return summary, nil
}

// ListByMerchant retrieves all stats for a merchant
func (r *MerchantPaymentStatsRepository) ListByMerchant(ctx context.Context, tenantID, merchantID string, limit int) ([]*models.MerchantPaymentStats, error) {
	schemaName := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT id, merchant_id, date, total_count, success_count, failure_count,
			total_amount, success_amount, success_rate, daily_limit_usage,
			COALESCE(last_fail_reason, ''), risk_score, created_at, updated_at
		FROM %s.merchant_payment_stats
		WHERE merchant_id = $1
		ORDER BY date DESC
		LIMIT $2
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query, merchantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var statsList []*models.MerchantPaymentStats
	for rows.Next() {
		stats := &models.MerchantPaymentStats{}
		err := rows.Scan(
			&stats.ID, &stats.MerchantID, &stats.Date, &stats.TotalCount,
			&stats.SuccessCount, &stats.FailureCount, &stats.TotalAmount,
			&stats.SuccessAmount, &stats.SuccessRate, &stats.DailyLimitUsage,
			&stats.LastFailReason, &stats.RiskScore, &stats.CreatedAt, &stats.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		statsList = append(statsList, stats)
	}

	return statsList, nil
}

// UpdateRiskScore updates the risk score for a merchant on a specific date
func (r *MerchantPaymentStatsRepository) UpdateRiskScore(ctx context.Context, tenantID, merchantID, date string, riskScore int) error {
	schemaName := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		UPDATE %s.merchant_payment_stats SET
			risk_score = $1, updated_at = $2
		WHERE merchant_id = $3 AND date = $4
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query, riskScore, time.Now(), merchantID, date)
	return err
}

// UpdateDailyLimitUsage updates the daily limit usage for a merchant
func (r *MerchantPaymentStatsRepository) UpdateDailyLimitUsage(ctx context.Context, tenantID, merchantID, date string, usage float64) error {
	schemaName := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		UPDATE %s.merchant_payment_stats SET
			daily_limit_usage = $1, updated_at = $2
		WHERE merchant_id = $3 AND date = $4
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query, usage, time.Now(), merchantID, date)
	return err
}

// getTenantIDFromContext extracts tenant ID from context
// This is a helper function - in real implementation, this would be set by middleware
func getTenantIDFromContext(ctx context.Context) string {
	if tenantID, ok := ctx.Value("tenant_id").(string); ok {
		return tenantID
	}
	return "default"
}

// GetByMerchantAndDateRange retrieves stats for a merchant within a date range
func (r *MerchantPaymentStatsRepository) GetByMerchantAndDateRange(ctx context.Context, tenantID, merchantID, startDate, endDate string) ([]*models.MerchantPaymentStats, error) {
	schemaName := r.getSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT id, merchant_id, date, total_count, success_count, failure_count,
			total_amount, success_amount, success_rate, daily_limit_usage,
			COALESCE(last_fail_reason, ''), risk_score, created_at, updated_at
		FROM %s.merchant_payment_stats
		WHERE merchant_id = $1 AND date >= $2 AND date <= $3
		ORDER BY date ASC
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query, merchantID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var statsList []*models.MerchantPaymentStats
	for rows.Next() {
		stats := &models.MerchantPaymentStats{}
		err := rows.Scan(
			&stats.ID, &stats.MerchantID, &stats.Date, &stats.TotalCount,
			&stats.SuccessCount, &stats.FailureCount, &stats.TotalAmount,
			&stats.SuccessAmount, &stats.SuccessRate, &stats.DailyLimitUsage,
			&stats.LastFailReason, &stats.RiskScore, &stats.CreatedAt, &stats.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		statsList = append(statsList, stats)
	}

	return statsList, nil
}
