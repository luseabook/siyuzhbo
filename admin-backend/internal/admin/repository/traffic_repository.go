package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrTrafficPoolNotFound      = errors.New("traffic pool not found")
	ErrTrafficAllocationNotFound = errors.New("traffic allocation not found")
	ErrInsufficientTraffic      = errors.New("insufficient traffic in pool")
	ErrInsufficientTenantTraffic = errors.New("insufficient tenant traffic")
)

// TrafficRepository handles traffic database operations
type TrafficRepository struct {
	db *database.PostgresPool
}

// NewTrafficRepository creates a new TrafficRepository
func NewTrafficRepository(db *database.PostgresPool) *TrafficRepository {
	return &TrafficRepository{db: db}
}

// GetTrafficPool gets the main traffic pool
func (r *TrafficRepository) GetTrafficPool(ctx context.Context) (*models.TrafficPool, error) {
	query := `
		SELECT id, total_traffic, allocated_traffic, updated_at
		FROM admin.traffic_pool WHERE id = 'main'
	`
	pool := &models.TrafficPool{}
	err := r.db.Pool().QueryRow(ctx, query).Scan(
		&pool.ID, &pool.TotalTraffic, &pool.AllocatedTraffic, &pool.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTrafficPoolNotFound
		}
		return nil, fmt.Errorf("failed to get traffic pool: %w", err)
	}
	return pool, nil
}

// UpdateTrafficPool updates the traffic pool
func (r *TrafficRepository) UpdateTrafficPool(ctx context.Context, totalTraffic, allocatedTraffic float64) error {
	query := `
		UPDATE admin.traffic_pool 
		SET total_traffic = $1, allocated_traffic = $2, updated_at = $3
		WHERE id = 'main'
	`
	result, err := r.db.Pool().Exec(ctx, query, totalTraffic, allocatedTraffic, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update traffic pool: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrTrafficPoolNotFound
	}
	return nil
}


// AddTrafficToPool adds traffic to the pool (purchase)
func (r *TrafficRepository) AddTrafficToPool(ctx context.Context, amount float64) error {
	query := `
		UPDATE admin.traffic_pool 
		SET total_traffic = total_traffic + $1, updated_at = $2
		WHERE id = 'main'
	`
	result, err := r.db.Pool().Exec(ctx, query, amount, time.Now())
	if err != nil {
		return fmt.Errorf("failed to add traffic to pool: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrTrafficPoolNotFound
	}
	return nil
}

// CreateTrafficPurchaseLog creates a traffic purchase log
func (r *TrafficRepository) CreateTrafficPurchaseLog(ctx context.Context, amount float64, note string) error {
	id := uuid.New().String()
	query := `
		INSERT INTO admin.traffic_purchase_logs (id, amount, note, created_at)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.Pool().Exec(ctx, query, id, amount, note, time.Now())
	if err != nil {
		return fmt.Errorf("failed to create traffic purchase log: %w", err)
	}
	return nil
}

// ListTrafficPurchaseLogs lists traffic purchase logs with pagination
func (r *TrafficRepository) ListTrafficPurchaseLogs(ctx context.Context, page, perPage int) ([]*models.TrafficPurchaseLog, int, error) {
	// Get total count
	countQuery := `SELECT COUNT(*) FROM admin.traffic_purchase_logs`
	var total int
	err := r.db.Pool().QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count traffic purchase logs: %w", err)
	}

	// Get logs with pagination
	offset := (page - 1) * perPage
	query := `
		SELECT id, amount, note, created_at
		FROM admin.traffic_purchase_logs
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Pool().Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list traffic purchase logs: %w", err)
	}
	defer rows.Close()

	var logs []*models.TrafficPurchaseLog
	for rows.Next() {
		log := &models.TrafficPurchaseLog{}
		var note sql.NullString
		err := rows.Scan(&log.ID, &log.Amount, &note, &log.CreatedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan traffic purchase log: %w", err)
		}
		if note.Valid {
			log.Note = note.String
		}
		logs = append(logs, log)
	}
	return logs, total, nil
}

// GetTrafficPurchaseLog gets a traffic purchase log by ID
func (r *TrafficRepository) GetTrafficPurchaseLog(ctx context.Context, id string) (*models.TrafficPurchaseLog, error) {
	query := `SELECT id, amount, note, created_at FROM admin.traffic_purchase_logs WHERE id = $1`
	log := &models.TrafficPurchaseLog{}
	var note sql.NullString
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(&log.ID, &log.Amount, &note, &log.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("purchase log not found")
		}
		return nil, fmt.Errorf("failed to get traffic purchase log: %w", err)
	}
	if note.Valid {
		log.Note = note.String
	}
	return log, nil
}

// DeleteTrafficPurchaseLog deletes a traffic purchase log and adjusts the pool
func (r *TrafficRepository) DeleteTrafficPurchaseLog(ctx context.Context, id string, amount float64) error {
	// Start transaction
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Delete the log
	deleteQuery := `DELETE FROM admin.traffic_purchase_logs WHERE id = $1`
	result, err := tx.Exec(ctx, deleteQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete traffic purchase log: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("purchase log not found")
	}

	// Subtract from pool
	updateQuery := `UPDATE admin.traffic_pool SET total_traffic = total_traffic - $1, updated_at = $2 WHERE id = 'main'`
	_, err = tx.Exec(ctx, updateQuery, amount, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update traffic pool: %w", err)
	}

	return tx.Commit(ctx)
}

// GetTrafficOverview gets the traffic overview
func (r *TrafficRepository) GetTrafficOverview(ctx context.Context) (*models.TrafficOverview, error) {
	pool, err := r.GetTrafficPool(ctx)
	if err != nil {
		return nil, err
	}

	// Calculate used traffic from all allocations
	var usedTraffic float64
	query := `SELECT COALESCE(SUM(used), 0) FROM admin.traffic_allocations`
	err = r.db.Pool().QueryRow(ctx, query).Scan(&usedTraffic)
	if err != nil {
		return nil, fmt.Errorf("failed to get used traffic: %w", err)
	}

	return &models.TrafficOverview{
		TotalTraffic:       pool.TotalTraffic,
		AllocatedTraffic:   pool.AllocatedTraffic,
		UnallocatedTraffic: pool.TotalTraffic - pool.AllocatedTraffic,
		UsedTraffic:        usedTraffic,
	}, nil
}

// CreateTrafficAllocation creates a new traffic allocation for a tenant
func (r *TrafficRepository) CreateTrafficAllocation(ctx context.Context, tenantID string, amount float64) (*models.TrafficAllocation, error) {
	allocation := &models.TrafficAllocation{
		ID:          uuid.New().String(),
		TenantID:    tenantID,
		Amount:      amount,
		Used:        0,
		AllocatedAt: time.Now(),
	}

	query := `
		INSERT INTO admin.traffic_allocations (id, tenant_id, amount, used, allocated_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.Pool().Exec(ctx, query,
		allocation.ID, allocation.TenantID, allocation.Amount, allocation.Used, allocation.AllocatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create traffic allocation: %w", err)
	}
	return allocation, nil
}

// GetTenantTrafficAllocation gets the total traffic allocation for a tenant
func (r *TrafficRepository) GetTenantTrafficAllocation(ctx context.Context, tenantID string) (*models.TrafficAllocation, error) {
	query := `
		SELECT COALESCE(SUM(amount), 0), COALESCE(SUM(used), 0)
		FROM admin.traffic_allocations
		WHERE tenant_id = $1
	`
	var totalAmount, totalUsed float64
	err := r.db.Pool().QueryRow(ctx, query, tenantID).Scan(&totalAmount, &totalUsed)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant traffic allocation: %w", err)
	}

	return &models.TrafficAllocation{
		TenantID: tenantID,
		Amount:   totalAmount,
		Used:     totalUsed,
	}, nil
}

// ListTrafficAllocations lists all traffic allocations for a tenant
func (r *TrafficRepository) ListTrafficAllocations(ctx context.Context, tenantID string) ([]*models.TrafficAllocation, error) {
	query := `
		SELECT id, tenant_id, amount, used, allocated_at, expires_at
		FROM admin.traffic_allocations
		WHERE tenant_id = $1
		ORDER BY allocated_at DESC
	`
	rows, err := r.db.Pool().Query(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list traffic allocations: %w", err)
	}
	defer rows.Close()

	var allocations []*models.TrafficAllocation
	for rows.Next() {
		allocation := &models.TrafficAllocation{}
		var expiresAt sql.NullTime
		err := rows.Scan(
			&allocation.ID, &allocation.TenantID, &allocation.Amount,
			&allocation.Used, &allocation.AllocatedAt, &expiresAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan traffic allocation: %w", err)
		}
		if expiresAt.Valid {
			allocation.ExpiresAt = &expiresAt.Time
		}
		allocations = append(allocations, allocation)
	}
	return allocations, nil
}


// UpdateAllocatedTraffic updates the allocated traffic in the pool
func (r *TrafficRepository) UpdateAllocatedTraffic(ctx context.Context, delta float64) error {
	query := `
		UPDATE admin.traffic_pool 
		SET allocated_traffic = allocated_traffic + $1, updated_at = $2
		WHERE id = 'main'
	`
	result, err := r.db.Pool().Exec(ctx, query, delta, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update allocated traffic: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrTrafficPoolNotFound
	}
	return nil
}

// CreateTrafficAdjustmentLog creates a traffic adjustment log
func (r *TrafficRepository) CreateTrafficAdjustmentLog(ctx context.Context, tenantID string, delta float64, reason string) error {
	id := uuid.New().String()
	query := `
		INSERT INTO admin.traffic_adjustment_logs (id, tenant_id, delta, reason, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.Pool().Exec(ctx, query, id, tenantID, delta, reason, time.Now())
	if err != nil {
		return fmt.Errorf("failed to create traffic adjustment log: %w", err)
	}
	return nil
}

// AdjustTenantTraffic adjusts a tenant's traffic allocation
func (r *TrafficRepository) AdjustTenantTraffic(ctx context.Context, tenantID string, delta float64) error {
	// 同时更新 traffic_allocations 和 tenant_configs 表
	
	// 1. 更新 traffic_allocations 表（保持兼容）
	query := `
		SELECT id, amount, used FROM admin.traffic_allocations
		WHERE tenant_id = $1
		ORDER BY allocated_at DESC
		LIMIT 1
	`
	var id string
	var amount, used float64
	err := r.db.Pool().QueryRow(ctx, query, tenantID).Scan(&id, &amount, &used)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// No allocation exists, create one if delta is positive
			if delta > 0 {
				_, err = r.CreateTrafficAllocation(ctx, tenantID, delta)
				if err != nil {
					return err
				}
			} else {
				return ErrTrafficAllocationNotFound
			}
		} else {
			return fmt.Errorf("failed to get tenant allocation: %w", err)
		}
	} else {
		// Check if adjustment would result in negative remaining traffic
		remaining := amount - used
		if remaining+delta < 0 {
			return ErrInsufficientTenantTraffic
		}

		// Update the allocation
		updateQuery := `
			UPDATE admin.traffic_allocations
			SET amount = amount + $1
			WHERE id = $2
		`
		_, err = r.db.Pool().Exec(ctx, updateQuery, delta, id)
		if err != nil {
			return fmt.Errorf("failed to adjust tenant traffic: %w", err)
		}
	}

	// 2. 同步更新 tenant_configs.traffic_quota
	syncQuery := `
		UPDATE public.tenant_configs
		SET traffic_quota = traffic_quota + $1, updated_at = NOW()
		WHERE tenant_id = $2
	`
	_, err = r.db.Pool().Exec(ctx, syncQuery, delta, tenantID)
	if err != nil {
		return fmt.Errorf("failed to sync tenant_configs traffic_quota: %w", err)
	}

	return nil
}

// CreateTrafficConsumption creates a traffic consumption record
func (r *TrafficRepository) CreateTrafficConsumption(ctx context.Context, consumption *models.TrafficConsumption) error {
	if consumption.ID == "" {
		consumption.ID = uuid.New().String()
	}
	consumption.CreatedAt = time.Now()

	query := `
		INSERT INTO admin.traffic_consumptions (id, tenant_id, room_id, amount, duration, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.Pool().Exec(ctx, query,
		consumption.ID, consumption.TenantID, consumption.RoomID,
		consumption.Amount, consumption.Duration, consumption.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create traffic consumption: %w", err)
	}
	return nil
}

// UpdateTenantUsedTraffic updates the used traffic for a tenant
func (r *TrafficRepository) UpdateTenantUsedTraffic(ctx context.Context, tenantID string, amount float64) error {
	// Update the latest allocation's used traffic
	query := `
		UPDATE admin.traffic_allocations
		SET used = used + $1
		WHERE id = (
			SELECT id FROM admin.traffic_allocations
			WHERE tenant_id = $2
			ORDER BY allocated_at DESC
			LIMIT 1
		)
	`
	result, err := r.db.Pool().Exec(ctx, query, amount, tenantID)
	if err != nil {
		return fmt.Errorf("failed to update tenant used traffic: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrTrafficAllocationNotFound
	}
	return nil
}

// GetTenantRemainingTraffic gets the remaining traffic for a tenant
func (r *TrafficRepository) GetTenantRemainingTraffic(ctx context.Context, tenantID string) (float64, error) {
	query := `
		SELECT COALESCE(SUM(amount - used), 0)
		FROM admin.traffic_allocations
		WHERE tenant_id = $1
	`
	var remaining float64
	err := r.db.Pool().QueryRow(ctx, query, tenantID).Scan(&remaining)
	if err != nil {
		return 0, fmt.Errorf("failed to get tenant remaining traffic: %w", err)
	}
	return remaining, nil
}

// ListTrafficConsumptions lists traffic consumptions for a tenant
func (r *TrafficRepository) ListTrafficConsumptions(ctx context.Context, tenantID string, limit int) ([]*models.TrafficConsumption, error) {
	query := `
		SELECT id, tenant_id, room_id, amount, duration, created_at
		FROM admin.traffic_consumptions
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	rows, err := r.db.Pool().Query(ctx, query, tenantID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list traffic consumptions: %w", err)
	}
	defer rows.Close()

	var consumptions []*models.TrafficConsumption
	for rows.Next() {
		consumption := &models.TrafficConsumption{}
		err := rows.Scan(
			&consumption.ID, &consumption.TenantID, &consumption.RoomID,
			&consumption.Amount, &consumption.Duration, &consumption.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan traffic consumption: %w", err)
		}
		consumptions = append(consumptions, consumption)
	}
	return consumptions, nil
}


// GetTenantPrepaidBalance gets the prepaid balance for a tenant
func (r *TrafficRepository) GetTenantPrepaidBalance(ctx context.Context, tenantID string) (*models.PrepaidBalance, error) {
	query := `
		SELECT tenant_id, prepaid_balance, updated_at
		FROM public.tenant_configs
		WHERE tenant_id = $1
	`
	balance := &models.PrepaidBalance{}
	err := r.db.Pool().QueryRow(ctx, query, tenantID).Scan(
		&balance.TenantID, &balance.Balance, &balance.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Return zero balance if no config exists
			return &models.PrepaidBalance{
				TenantID:  tenantID,
				Balance:   0,
				UpdatedAt: time.Now(),
			}, nil
		}
		return nil, fmt.Errorf("failed to get tenant prepaid balance: %w", err)
	}
	return balance, nil
}

// UpdateTenantPrepaidBalance updates the prepaid balance for a tenant
func (r *TrafficRepository) UpdateTenantPrepaidBalance(ctx context.Context, tenantID string, amount float64) error {
	query := `
		UPDATE public.tenant_configs
		SET prepaid_balance = prepaid_balance + $1, updated_at = $2
		WHERE tenant_id = $3
	`
	result, err := r.db.Pool().Exec(ctx, query, amount, time.Now(), tenantID)
	if err != nil {
		return fmt.Errorf("failed to update tenant prepaid balance: %w", err)
	}
	if result.RowsAffected() == 0 {
		// Create config if it doesn't exist
		insertQuery := `
			INSERT INTO public.tenant_configs (tenant_id, prepaid_balance, traffic_quota, used_traffic, max_rooms, max_products, max_members, updated_at)
			VALUES ($1, $2, 0, 0, 10, 1000, 100000, $3)
		`
		_, err = r.db.Pool().Exec(ctx, insertQuery, tenantID, amount, time.Now())
		if err != nil {
			return fmt.Errorf("failed to create tenant config: %w", err)
		}
	}
	return nil
}

// SetTenantPrepaidBalance sets the prepaid balance for a tenant (absolute value)
func (r *TrafficRepository) SetTenantPrepaidBalance(ctx context.Context, tenantID string, balance float64) error {
	query := `
		UPDATE public.tenant_configs
		SET prepaid_balance = $1, updated_at = $2
		WHERE tenant_id = $3
	`
	result, err := r.db.Pool().Exec(ctx, query, balance, time.Now(), tenantID)
	if err != nil {
		return fmt.Errorf("failed to set tenant prepaid balance: %w", err)
	}
	if result.RowsAffected() == 0 {
		// Create config if it doesn't exist
		insertQuery := `
			INSERT INTO public.tenant_configs (tenant_id, prepaid_balance, traffic_quota, used_traffic, max_rooms, max_products, max_members, updated_at)
			VALUES ($1, $2, 0, 0, 10, 1000, 100000, $3)
		`
		_, err = r.db.Pool().Exec(ctx, insertQuery, tenantID, balance, time.Now())
		if err != nil {
			return fmt.Errorf("failed to create tenant config: %w", err)
		}
	}
	return nil
}

// CreatePrepaidRechargeLog creates a prepaid recharge log
func (r *TrafficRepository) CreatePrepaidRechargeLog(ctx context.Context, tenantID string, amount float64, note string) error {
	id := uuid.New().String()
	query := `
		INSERT INTO admin.prepaid_recharge_logs (id, tenant_id, amount, note, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.Pool().Exec(ctx, query, id, tenantID, amount, note, time.Now())
	if err != nil {
		return fmt.Errorf("failed to create prepaid recharge log: %w", err)
	}
	return nil
}

// ListPrepaidRechargeLogs lists prepaid recharge logs for a tenant
func (r *TrafficRepository) ListPrepaidRechargeLogs(ctx context.Context, tenantID string, limit int) ([]*models.PrepaidRechargeLog, error) {
	query := `
		SELECT id, tenant_id, amount, note, created_at
		FROM admin.prepaid_recharge_logs
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	rows, err := r.db.Pool().Query(ctx, query, tenantID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list prepaid recharge logs: %w", err)
	}
	defer rows.Close()

	var logs []*models.PrepaidRechargeLog
	for rows.Next() {
		log := &models.PrepaidRechargeLog{}
		var note sql.NullString
		err := rows.Scan(&log.ID, &log.TenantID, &log.Amount, &note, &log.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan prepaid recharge log: %w", err)
		}
		if note.Valid {
			log.Note = note.String
		}
		logs = append(logs, log)
	}
	return logs, nil
}
