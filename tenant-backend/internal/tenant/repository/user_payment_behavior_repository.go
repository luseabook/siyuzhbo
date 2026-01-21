package repository

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// UserPaymentBehaviorRepository handles user payment behavior data operations
// Requirements 3.1, 3.2: Track user payment frequency and behavior for risk control
type UserPaymentBehaviorRepository struct {
	db *database.PostgresPool
}

// NewUserPaymentBehaviorRepository creates a new UserPaymentBehaviorRepository
func NewUserPaymentBehaviorRepository(db *database.PostgresPool) *UserPaymentBehaviorRepository {
	return &UserPaymentBehaviorRepository{db: db}
}

// getSchemaName returns the schema name for a tenant
// Note: If tenantID already starts with "tenant_", use it directly
func (r *UserPaymentBehaviorRepository) getSchemaName(tenantID string) string {
	if len(tenantID) > 7 && tenantID[:7] == "tenant_" {
		return tenantID
	}
	return database.GetSchemaName(tenantID)
}

// GetByUserAndDate gets user payment behavior for a specific date
// Requirements 3.1: Check user payment frequency
func (r *UserPaymentBehaviorRepository) GetByUserAndDate(ctx context.Context, tenantID, userID, date string) (*models.UserPaymentBehavior, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, user_id, date, payment_count, total_amount, last_payment_at, last_client_ip, created_at, updated_at
		FROM %s.user_payment_behavior
		WHERE user_id = $1 AND date = $2
	`, schemaName)

	behavior := &models.UserPaymentBehavior{}
	err := r.db.Pool().QueryRow(ctx, query, userID, date).Scan(
		&behavior.ID, &behavior.UserID, &behavior.Date, &behavior.PaymentCount,
		&behavior.TotalAmount, &behavior.LastPaymentAt, &behavior.LastClientIP,
		&behavior.CreatedAt, &behavior.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return behavior, nil
}

// GetOrCreate gets or creates user payment behavior for today
// Requirements 3.2: Record user payment behavior
func (r *UserPaymentBehaviorRepository) GetOrCreate(ctx context.Context, tenantID, userID string) (*models.UserPaymentBehavior, error) {
	today := time.Now().Format("2006-01-02")
	
	behavior, err := r.GetByUserAndDate(ctx, tenantID, userID, today)
	if err == nil {
		return behavior, nil
	}

	// Create new record
	behavior = &models.UserPaymentBehavior{
		ID:           uuid.New().String(),
		UserID:       userID,
		Date:         today,
		PaymentCount: 0,
		TotalAmount:  0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.user_payment_behavior (id, user_id, date, payment_count, total_amount, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, date) DO NOTHING
	`, schemaName)

	_, err = r.db.Pool().Exec(ctx, query,
		behavior.ID, behavior.UserID, behavior.Date, behavior.PaymentCount,
		behavior.TotalAmount, behavior.CreatedAt, behavior.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Re-fetch to get the actual record (in case of conflict)
	return r.GetByUserAndDate(ctx, tenantID, userID, today)
}

// IncrementPayment increments payment count and updates last payment info
// Requirements 3.2: Record user payment behavior
func (r *UserPaymentBehaviorRepository) IncrementPayment(ctx context.Context, tenantID, userID string, amount float64, clientIP string) error {
	today := time.Now().Format("2006-01-02")
	now := time.Now()

	schemaName := r.getSchemaName(tenantID)
	
	// Try to update existing record
	updateQuery := fmt.Sprintf(`
		UPDATE %s.user_payment_behavior SET
			payment_count = payment_count + 1,
			total_amount = total_amount + $1,
			last_payment_at = $2,
			last_client_ip = $3,
			updated_at = $4
		WHERE user_id = $5 AND date = $6
	`, schemaName)

	result, err := r.db.Pool().Exec(ctx, updateQuery, amount, now, clientIP, now, userID, today)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		// Insert new record
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.user_payment_behavior (id, user_id, date, payment_count, total_amount, last_payment_at, last_client_ip, created_at, updated_at)
			VALUES ($1, $2, $3, 1, $4, $5, $6, $7, $8)
			ON CONFLICT (user_id, date) DO UPDATE SET
				payment_count = %s.user_payment_behavior.payment_count + 1,
				total_amount = %s.user_payment_behavior.total_amount + $4,
				last_payment_at = $5,
				last_client_ip = $6,
				updated_at = $8
		`, schemaName, schemaName, schemaName)

		_, err = r.db.Pool().Exec(ctx, insertQuery,
			uuid.New().String(), userID, today, amount, now, clientIP, now, now,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// GetTodayBehavior gets user payment behavior for today
func (r *UserPaymentBehaviorRepository) GetTodayBehavior(ctx context.Context, tenantID, userID string) (*models.UserPaymentBehavior, error) {
	today := time.Now().Format("2006-01-02")
	return r.GetByUserAndDate(ctx, tenantID, userID, today)
}

// CleanupOldRecords removes records older than specified days
func (r *UserPaymentBehaviorRepository) CleanupOldRecords(ctx context.Context, tenantID string, daysToKeep int) (int64, error) {
	cutoffDate := time.Now().AddDate(0, 0, -daysToKeep).Format("2006-01-02")
	
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		DELETE FROM %s.user_payment_behavior WHERE date < $1
	`, schemaName)

	result, err := r.db.Pool().Exec(ctx, query, cutoffDate)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}
