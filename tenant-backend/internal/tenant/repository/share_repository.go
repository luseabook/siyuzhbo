package repository

import (
	"context"
	"database/sql"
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
	ErrShareRecordNotFound = errors.New("share record not found")
)

// ShareRepository handles share record database operations
type ShareRepository struct {
	db *database.PostgresPool
}

// NewShareRepository creates a new ShareRepository
func NewShareRepository(db *database.PostgresPool) *ShareRepository {
	return &ShareRepository{db: db}
}

// CreateShareRecord creates a new share record
// Requirements 23.3: Record share behavior
func (r *ShareRepository) CreateShareRecord(ctx context.Context, tenantID string, record *models.ShareRecord) error {
	if record.ID == "" {
		record.ID = uuid.New().String()
	}
	record.CreatedAt = time.Now()
	record.UpdatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.share_records (
			id, promoter_id, share_type, target_id, share_channel,
			click_count, order_count, order_amount, commission_amount,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		record.ID, record.PromoterID, record.ShareType, record.TargetID, record.ShareChannel,
		record.ClickCount, record.OrderCount, record.OrderAmount, record.CommissionAmount,
		record.CreatedAt, record.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create share record: %w", err)
	}
	return nil
}

// GetShareRecordByID gets a share record by ID
func (r *ShareRepository) GetShareRecordByID(ctx context.Context, tenantID, id string) (*models.ShareRecord, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, promoter_id, share_type, target_id, share_channel,
			   click_count, order_count, order_amount, commission_amount,
			   created_at, updated_at
		FROM %s.share_records WHERE id = $1
	`, schema)

	record := &models.ShareRecord{}
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&record.ID, &record.PromoterID, &record.ShareType, &record.TargetID, &record.ShareChannel,
		&record.ClickCount, &record.OrderCount, &record.OrderAmount, &record.CommissionAmount,
		&record.CreatedAt, &record.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrShareRecordNotFound
		}
		return nil, fmt.Errorf("failed to get share record: %w", err)
	}
	return record, nil
}

// GetOrCreateShareRecord gets an existing share record or creates a new one
// Requirements 23.3: Record share behavior (upsert pattern)
func (r *ShareRepository) GetOrCreateShareRecord(ctx context.Context, tenantID string, promoterID string, shareType models.ShareType, targetID string, shareChannel models.ShareChannel) (*models.ShareRecord, error) {
	schema := database.GetSchemaName(tenantID)

	// Try to find existing record
	query := fmt.Sprintf(`
		SELECT id, promoter_id, share_type, target_id, share_channel,
			   click_count, order_count, order_amount, commission_amount,
			   created_at, updated_at
		FROM %s.share_records 
		WHERE promoter_id = $1 AND share_type = $2 AND target_id = $3 AND share_channel = $4
	`, schema)

	record := &models.ShareRecord{}
	err := r.db.Pool().QueryRow(ctx, query, promoterID, shareType, targetID, shareChannel).Scan(
		&record.ID, &record.PromoterID, &record.ShareType, &record.TargetID, &record.ShareChannel,
		&record.ClickCount, &record.OrderCount, &record.OrderAmount, &record.CommissionAmount,
		&record.CreatedAt, &record.UpdatedAt,
	)
	if err == nil {
		return record, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to get share record: %w", err)
	}

	// Create new record
	record = &models.ShareRecord{
		ID:           uuid.New().String(),
		PromoterID:   promoterID,
		ShareType:    shareType,
		TargetID:     targetID,
		ShareChannel: shareChannel,
		ClickCount:   0,
		OrderCount:   0,
		OrderAmount:  0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.share_records (
			id, promoter_id, share_type, target_id, share_channel,
			click_count, order_count, order_amount, commission_amount,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, schema)

	_, err = r.db.Pool().Exec(ctx, insertQuery,
		record.ID, record.PromoterID, record.ShareType, record.TargetID, record.ShareChannel,
		record.ClickCount, record.OrderCount, record.OrderAmount, record.CommissionAmount,
		record.CreatedAt, record.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create share record: %w", err)
	}

	return record, nil
}

// IncrementClickCount increments the click count for a share record
func (r *ShareRepository) IncrementClickCount(ctx context.Context, tenantID string, promoterID string, shareType models.ShareType, targetID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.share_records 
		SET click_count = click_count + 1, updated_at = $1
		WHERE promoter_id = $2 AND share_type = $3 AND target_id = $4
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, time.Now(), promoterID, shareType, targetID)
	if err != nil {
		return fmt.Errorf("failed to increment click count: %w", err)
	}
	return nil
}

// UpdateOrderStats updates order statistics for a share record
// Requirements 23.4: Track order and commission from shares
func (r *ShareRepository) UpdateOrderStats(ctx context.Context, tenantID string, promoterID string, shareType models.ShareType, targetID string, orderAmount, commissionAmount float64) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.share_records 
		SET order_count = order_count + 1, 
			order_amount = order_amount + $1, 
			commission_amount = commission_amount + $2,
			updated_at = $3
		WHERE promoter_id = $4 AND share_type = $5 AND target_id = $6
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, orderAmount, commissionAmount, time.Now(), promoterID, shareType, targetID)
	if err != nil {
		return fmt.Errorf("failed to update order stats: %w", err)
	}
	return nil
}

// ListShareRecords lists share records with pagination and filtering
func (r *ShareRepository) ListShareRecords(ctx context.Context, tenantID string, filter *models.ShareRecordFilter) (*models.ShareRecordListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.PromoterID != "" {
		conditions = append(conditions, fmt.Sprintf("promoter_id = $%d", argIndex))
		args = append(args, filter.PromoterID)
		argIndex++
	}
	if filter.ShareType != "" {
		conditions = append(conditions, fmt.Sprintf("share_type = $%d", argIndex))
		args = append(args, filter.ShareType)
		argIndex++
	}
	if filter.TargetID != "" {
		conditions = append(conditions, fmt.Sprintf("target_id = $%d", argIndex))
		args = append(args, filter.TargetID)
		argIndex++
	}
	if filter.ShareChannel != "" {
		conditions = append(conditions, fmt.Sprintf("share_channel = $%d", argIndex))
		args = append(args, filter.ShareChannel)
		argIndex++
	}
	if filter.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, filter.EndDate)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.share_records %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count share records: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, promoter_id, share_type, target_id, share_channel,
			   click_count, order_count, order_amount, commission_amount,
			   created_at, updated_at
		FROM %s.share_records %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list share records: %w", err)
	}
	defer rows.Close()

	records := []*models.ShareRecord{}
	for rows.Next() {
		record := &models.ShareRecord{}
		err := rows.Scan(
			&record.ID, &record.PromoterID, &record.ShareType, &record.TargetID, &record.ShareChannel,
			&record.ClickCount, &record.OrderCount, &record.OrderAmount, &record.CommissionAmount,
			&record.CreatedAt, &record.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan share record: %w", err)
		}
		records = append(records, record)
	}

	return &models.ShareRecordListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    records,
	}, nil
}

// GetShareStats gets share statistics for a promoter
// Requirements 23.4: Share statistics for promoter
func (r *ShareRepository) GetShareStats(ctx context.Context, tenantID, promoterID string) (*models.ShareStatsResponse, error) {
	schema := database.GetSchemaName(tenantID)
	
	// 先检查表是否存在
	checkTableQuery := fmt.Sprintf(`
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = '%s' AND table_name = 'share_records'
		)
	`, schema)
	var tableExists bool
	r.db.Pool().QueryRow(ctx, checkTableQuery).Scan(&tableExists)
	
	// 如果表不存在，返回错误提示需要创建表
	if !tableExists {
		return nil, fmt.Errorf("share_records 表不存在，请执行数据库迁移: tenant-backend/migrations/037_feedbacks_and_share_records.sql")
	}
	
	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_shares,
			COALESCE(SUM(click_count), 0) as total_clicks,
			COALESCE(SUM(order_count), 0) as total_orders,
			COALESCE(SUM(order_amount), 0) as total_amount,
			COALESCE(SUM(commission_amount), 0) as total_commission
		FROM %s.share_records 
		WHERE promoter_id = $1
	`, schema)

	stats := &models.ShareStatsResponse{}
	var totalShares sql.NullInt64
	var totalClicks, totalOrders sql.NullInt64
	var totalAmount, totalCommission sql.NullFloat64

	err := r.db.Pool().QueryRow(ctx, query, promoterID).Scan(
		&totalShares, &totalClicks, &totalOrders, &totalAmount, &totalCommission,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get share stats: %w", err)
	}

	if totalShares.Valid {
		stats.TotalShares = int(totalShares.Int64)
	}
	if totalClicks.Valid {
		stats.TotalClicks = int(totalClicks.Int64)
	}
	if totalOrders.Valid {
		stats.TotalOrders = int(totalOrders.Int64)
	}
	if totalAmount.Valid {
		stats.TotalAmount = totalAmount.Float64
	}
	if totalCommission.Valid {
		stats.TotalCommission = totalCommission.Float64
	}

	return stats, nil
}
