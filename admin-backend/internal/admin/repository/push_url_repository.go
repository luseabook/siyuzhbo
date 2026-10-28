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
	ErrPushURLLogNotFound = errors.New("push URL log not found")
	ErrPushPermissionNotFound = errors.New("push permission not found")
)

// PushURLRepository handles push URL log database operations
type PushURLRepository struct {
	db *database.PostgresPool
}

// NewPushURLRepository creates a new PushURLRepository
func NewPushURLRepository(db *database.PostgresPool) *PushURLRepository {
	return &PushURLRepository{db: db}
}

// CreateLog creates a new push URL log
func (r *PushURLRepository) CreateLog(ctx context.Context, log *models.PushURLLog) error {
	if log.ID == "" {
		log.ID = uuid.New().String()
	}
	log.CreatedAt = time.Now()

	query := `
		INSERT INTO admin.push_url_logs (id, tenant_id, room_id, push_url, play_url, rts_url, stream_name, expire_time, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.Pool().Exec(ctx, query,
		log.ID, log.TenantID, log.RoomID, log.PushURL,
		log.PlayURL, log.RtsURL,
		log.StreamName, log.ExpireTime, log.Status, log.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create push URL log: %w", err)
	}
	return nil
}

// GetLogByID gets a push URL log by ID
func (r *PushURLRepository) GetLogByID(ctx context.Context, id string) (*models.PushURLLog, error) {
	query := `
		SELECT id, tenant_id, room_id, push_url, stream_name, expire_time, used_at, status, traffic_consumed, created_at
		FROM admin.push_url_logs WHERE id = $1
	`
	log := &models.PushURLLog{}
	var usedAt sql.NullTime
	var streamName sql.NullString
	var trafficConsumed sql.NullFloat64
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&log.ID, &log.TenantID, &log.RoomID, &log.PushURL,
		&streamName, &log.ExpireTime, &usedAt, &log.Status, &trafficConsumed, &log.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPushURLLogNotFound
		}
		return nil, fmt.Errorf("failed to get push URL log: %w", err)
	}
	if usedAt.Valid {
		log.UsedAt = &usedAt.Time
	}
	if streamName.Valid {
		log.StreamName = streamName.String
	}
	return log, nil
}

// UpdateLogStatus updates a push URL log status
func (r *PushURLRepository) UpdateLogStatus(ctx context.Context, id string, status string) error {
	query := `UPDATE admin.push_url_logs SET status = $1 WHERE id = $2`
	result, err := r.db.Pool().Exec(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update push URL log status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrPushURLLogNotFound
	}
	return nil
}

// MarkLogAsUsed marks a push URL log as used
func (r *PushURLRepository) MarkLogAsUsed(ctx context.Context, id string) error {
	query := `UPDATE admin.push_url_logs SET status = 'used', used_at = $1 WHERE id = $2`
	result, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to mark push URL log as used: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrPushURLLogNotFound
	}
	return nil
}

// UpdateLogTrafficConsumed updates traffic consumed for a push URL log
func (r *PushURLRepository) UpdateLogTrafficConsumed(ctx context.Context, id string, trafficGB float64) error {
	query := `UPDATE admin.push_url_logs SET traffic_consumed = $1 WHERE id = $2`
	result, err := r.db.Pool().Exec(ctx, query, trafficGB, id)
	if err != nil {
		return fmt.Errorf("failed to update traffic consumed: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrPushURLLogNotFound
	}
	return nil
}

// ExpireOldLogs marks old logs as expired
func (r *PushURLRepository) ExpireOldLogs(ctx context.Context) (int64, error) {
	query := `
		UPDATE admin.push_url_logs 
		SET status = 'expired' 
		WHERE status = 'generated' AND expire_time < $1
	`
	result, err := r.db.Pool().Exec(ctx, query, time.Now())
	if err != nil {
		return 0, fmt.Errorf("failed to expire old logs: %w", err)
	}
	return result.RowsAffected(), nil
}

// InvalidateTenantLogs invalidates all active push URL logs for a tenant
func (r *PushURLRepository) InvalidateTenantLogs(ctx context.Context, tenantID string) (int64, error) {
	query := `
		UPDATE admin.push_url_logs 
		SET status = 'invalidated' 
		WHERE tenant_id = $1 AND status = 'generated'
	`
	result, err := r.db.Pool().Exec(ctx, query, tenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to invalidate tenant logs: %w", err)
	}
	return result.RowsAffected(), nil
}

// ListLogs lists push URL logs with filtering and pagination
func (r *PushURLRepository) ListLogs(ctx context.Context, filter *models.PushURLLogFilter) (*models.PushURLLogListResponse, error) {
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filter.TenantID != "" {
		conditions = append(conditions, fmt.Sprintf("tenant_id = $%d", argIndex))
		args = append(args, filter.TenantID)
		argIndex++
	}
	if filter.RoomID != "" {
		conditions = append(conditions, fmt.Sprintf("room_id = $%d", argIndex))
		args = append(args, filter.RoomID)
		argIndex++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.StartTime != "" {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, filter.StartTime)
		argIndex++
	}
	if filter.EndTime != "" {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, filter.EndTime)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM admin.push_url_logs %s", whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count push URL logs: %w", err)
	}

	// Get paginated results
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, tenant_id, room_id, push_url, stream_name, expire_time, used_at, status, created_at
		FROM admin.push_url_logs %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list push URL logs: %w", err)
	}
	defer rows.Close()

	logs := []*models.PushURLLog{}
	for rows.Next() {
		log := &models.PushURLLog{}
		var usedAt sql.NullTime
		var streamName sql.NullString
		err := rows.Scan(
			&log.ID, &log.TenantID, &log.RoomID, &log.PushURL,
			&streamName, &log.ExpireTime, &usedAt, &log.Status, &log.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan push URL log: %w", err)
		}
		if usedAt.Valid {
			log.UsedAt = &usedAt.Time
		}
		if streamName.Valid {
			log.StreamName = streamName.String
		}
		logs = append(logs, log)
	}

	return &models.PushURLLogListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    logs,
	}, nil
}

// GetTenantPushPermission gets tenant push permission
func (r *PushURLRepository) GetTenantPushPermission(ctx context.Context, tenantID string) (*models.TenantPushPermission, error) {
	query := `
		SELECT tenant_id, is_enabled, disabled_at, disabled_by, reason
		FROM admin.tenant_push_permissions WHERE tenant_id = $1
	`
	perm := &models.TenantPushPermission{}
	var disabledAt sql.NullTime
	var disabledBy, reason sql.NullString
	err := r.db.Pool().QueryRow(ctx, query, tenantID).Scan(
		&perm.TenantID, &perm.IsEnabled, &disabledAt, &disabledBy, &reason,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Return default enabled permission if not found
			return &models.TenantPushPermission{
				TenantID:  tenantID,
				IsEnabled: true,
			}, nil
		}
		return nil, fmt.Errorf("failed to get tenant push permission: %w", err)
	}
	if disabledAt.Valid {
		perm.DisabledAt = &disabledAt.Time
	}
	if disabledBy.Valid {
		perm.DisabledBy = disabledBy.String
	}
	if reason.Valid {
		perm.Reason = reason.String
	}
	return perm, nil
}

// DisableTenantPush disables push permission for a tenant
func (r *PushURLRepository) DisableTenantPush(ctx context.Context, tenantID, disabledBy, reason string) error {
	query := `
		INSERT INTO admin.tenant_push_permissions (tenant_id, is_enabled, disabled_at, disabled_by, reason, updated_at)
		VALUES ($1, false, $2, $3, $4, $5)
		ON CONFLICT (tenant_id) DO UPDATE SET
			is_enabled = false,
			disabled_at = EXCLUDED.disabled_at,
			disabled_by = EXCLUDED.disabled_by,
			reason = EXCLUDED.reason,
			updated_at = EXCLUDED.updated_at
	`
	now := time.Now()
	_, err := r.db.Pool().Exec(ctx, query, tenantID, now, disabledBy, reason, now)
	if err != nil {
		return fmt.Errorf("failed to disable tenant push: %w", err)
	}
	return nil
}

// EnableTenantPush enables push permission for a tenant
func (r *PushURLRepository) EnableTenantPush(ctx context.Context, tenantID string) error {
	query := `
		INSERT INTO admin.tenant_push_permissions (tenant_id, is_enabled, updated_at)
		VALUES ($1, true, $2)
		ON CONFLICT (tenant_id) DO UPDATE SET
			is_enabled = true,
			disabled_at = NULL,
			disabled_by = NULL,
			reason = NULL,
			updated_at = EXCLUDED.updated_at
	`
	_, err := r.db.Pool().Exec(ctx, query, tenantID, time.Now())
	if err != nil {
		return fmt.Errorf("failed to enable tenant push: %w", err)
	}
	return nil
}

// GetLatestLogByTenantAndRoom gets the latest push URL log for a tenant and room
func (r *PushURLRepository) GetLatestLogByTenantAndRoom(ctx context.Context, tenantID, roomID string) (*models.PushURLLog, error) {
	query := `
		SELECT id, tenant_id, room_id, push_url, stream_name, expire_time, used_at, status, created_at
		FROM admin.push_url_logs 
		WHERE tenant_id = $1 AND room_id = $2
		ORDER BY created_at DESC
		LIMIT 1
	`
	log := &models.PushURLLog{}
	var usedAt sql.NullTime
	var streamName sql.NullString
	err := r.db.Pool().QueryRow(ctx, query, tenantID, roomID).Scan(
		&log.ID, &log.TenantID, &log.RoomID, &log.PushURL,
		&streamName, &log.ExpireTime, &usedAt, &log.Status, &log.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPushURLLogNotFound
		}
		return nil, fmt.Errorf("failed to get latest push URL log: %w", err)
	}
	if usedAt.Valid {
		log.UsedAt = &usedAt.Time
	}
	if streamName.Valid {
		log.StreamName = streamName.String
	}
	return log, nil
}
