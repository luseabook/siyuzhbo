package repository

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// GlobalUserStatusRepository handles global mute and ban database operations
// Requirements 8.1, 9.1: Global mute and ban management
type GlobalUserStatusRepository struct {
	db *database.PostgresPool
}

// NewGlobalUserStatusRepository creates a new GlobalUserStatusRepository
func NewGlobalUserStatusRepository(db *database.PostgresPool) *GlobalUserStatusRepository {
	return &GlobalUserStatusRepository{db: db}
}

// CreateGlobalMuteRecord creates a global mute record for a user
// Requirements 8.1, 8.2: Global mute with duration options
func (r *GlobalUserStatusRepository) CreateGlobalMuteRecord(ctx context.Context, tenantID string, req *models.GlobalMuteUserRequest, operatorID, nickname, avatar string) (*models.UserMuteRecord, error) {
	// Delete existing record first (upsert behavior)
	deleteQuery := `DELETE FROM public.user_mute_records WHERE tenant_id = $1 AND member_id = $2`
	r.db.Pool().Exec(ctx, deleteQuery, tenantID, req.MemberID)

	id := uuid.New().String()
	now := time.Now()

	// Calculate expiration time based on duration type
	var expiresAt *time.Time
	durationType := req.DurationType
	if durationType == "" {
		durationType = models.MuteDurationPermanent
	}

	minutes := durationType.GetMuteDurationMinutes()
	if minutes > 0 {
		expTime := now.Add(time.Duration(minutes) * time.Minute)
		expiresAt = &expTime
	}

	query := `
		INSERT INTO public.user_mute_records 
		(id, tenant_id, member_id, nickname, avatar, duration_type, muted_at, expires_at, reason, operator_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	_, err := r.db.Pool().Exec(ctx, query,
		id, tenantID, req.MemberID, nickname, avatar,
		string(durationType), now, expiresAt, req.Reason, operatorID, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create global mute record: %w", err)
	}

	return &models.UserMuteRecord{
		ID:           id,
		TenantID:     tenantID,
		MemberID:     req.MemberID,
		Nickname:     nickname,
		Avatar:       avatar,
		DurationType: durationType,
		MutedAt:      now,
		ExpiresAt:    expiresAt,
		Reason:       req.Reason,
		OperatorID:   operatorID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// GetGlobalMuteRecord gets a global mute record for a user
func (r *GlobalUserStatusRepository) GetGlobalMuteRecord(ctx context.Context, tenantID, memberID string) (*models.UserMuteRecord, error) {
	query := `
		SELECT id, tenant_id, member_id, nickname, avatar, duration_type, 
		       muted_at, expires_at, reason, operator_id, created_at, updated_at
		FROM public.user_mute_records 
		WHERE tenant_id = $1 AND member_id = $2
	`

	record := &models.UserMuteRecord{}
	var nickname, avatar, reason, operatorID *string

	err := r.db.Pool().QueryRow(ctx, query, tenantID, memberID).Scan(
		&record.ID, &record.TenantID, &record.MemberID, &nickname, &avatar,
		&record.DurationType, &record.MutedAt, &record.ExpiresAt, &reason,
		&operatorID, &record.CreatedAt, &record.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if nickname != nil {
		record.Nickname = *nickname
	}
	if avatar != nil {
		record.Avatar = *avatar
	}
	if reason != nil {
		record.Reason = *reason
	}
	if operatorID != nil {
		record.OperatorID = *operatorID
	}

	return record, nil
}

// DeleteGlobalMuteRecord deletes a global mute record
// Requirements 8.8: Unmute user
func (r *GlobalUserStatusRepository) DeleteGlobalMuteRecord(ctx context.Context, tenantID, memberID string) error {
	query := `DELETE FROM public.user_mute_records WHERE tenant_id = $1 AND member_id = $2`
	_, err := r.db.Pool().Exec(ctx, query, tenantID, memberID)
	return err
}

// ListGlobalMutedUsers lists all globally muted users for a tenant
// Requirements 8.7: Display muted user list
func (r *GlobalUserStatusRepository) ListGlobalMutedUsers(ctx context.Context, filter *models.GlobalMuteListFilter) (*models.GlobalMuteListResponse, error) {
	// Count total (excluding expired)
	countQuery := `
		SELECT COUNT(*) FROM public.user_mute_records 
		WHERE tenant_id = $1 AND (expires_at IS NULL OR expires_at > NOW())
	`
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, filter.TenantID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count muted users: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	query := `
		SELECT id, tenant_id, member_id, nickname, avatar, duration_type,
		       muted_at, expires_at, reason, operator_id, created_at, updated_at
		FROM public.user_mute_records 
		WHERE tenant_id = $1 AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY muted_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool().Query(ctx, query, filter.TenantID, filter.PerPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list muted users: %w", err)
	}
	defer rows.Close()

	var records []*models.UserMuteRecord
	for rows.Next() {
		record := &models.UserMuteRecord{}
		var nickname, avatar, reason, operatorID *string

		err := rows.Scan(
			&record.ID, &record.TenantID, &record.MemberID, &nickname, &avatar,
			&record.DurationType, &record.MutedAt, &record.ExpiresAt, &reason,
			&operatorID, &record.CreatedAt, &record.UpdatedAt,
		)
		if err != nil {
			continue
		}

		if nickname != nil {
			record.Nickname = *nickname
		}
		if avatar != nil {
			record.Avatar = *avatar
		}
		if reason != nil {
			record.Reason = *reason
		}
		if operatorID != nil {
			record.OperatorID = *operatorID
		}

		records = append(records, record)
	}

	return &models.GlobalMuteListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    records,
	}, nil
}

// IsUserGloballyMuted checks if a user is globally muted (and not expired)
// Requirements 8.4: Check mute status before sending message
func (r *GlobalUserStatusRepository) IsUserGloballyMuted(ctx context.Context, tenantID, memberID string) (bool, *models.UserMuteRecord, error) {
	record, err := r.GetGlobalMuteRecord(ctx, tenantID, memberID)
	if err != nil {
		return false, nil, nil // Not found means not muted
	}

	// Check if expired
	if record.IsExpired() {
		// Auto-delete expired record
		r.DeleteGlobalMuteRecord(ctx, tenantID, memberID)
		return false, nil, nil
	}

	return true, record, nil
}


// CreateGlobalBanRecord creates a global ban record for a user
// Requirements 9.1: Global ban
func (r *GlobalUserStatusRepository) CreateGlobalBanRecord(ctx context.Context, tenantID string, req *models.GlobalBanUserRequest, operatorID, nickname, avatar string) (*models.UserBanRecord, error) {
	// Delete existing record first (upsert behavior)
	deleteQuery := `DELETE FROM public.user_ban_records WHERE tenant_id = $1 AND member_id = $2`
	r.db.Pool().Exec(ctx, deleteQuery, tenantID, req.MemberID)

	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO public.user_ban_records 
		(id, tenant_id, member_id, nickname, avatar, banned_at, reason, operator_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.Pool().Exec(ctx, query,
		id, tenantID, req.MemberID, nickname, avatar, now, req.Reason, operatorID, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create global ban record: %w", err)
	}

	return &models.UserBanRecord{
		ID:         id,
		TenantID:   tenantID,
		MemberID:   req.MemberID,
		Nickname:   nickname,
		Avatar:     avatar,
		BannedAt:   now,
		Reason:     req.Reason,
		OperatorID: operatorID,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

// GetGlobalBanRecord gets a global ban record for a user
func (r *GlobalUserStatusRepository) GetGlobalBanRecord(ctx context.Context, tenantID, memberID string) (*models.UserBanRecord, error) {
	query := `
		SELECT id, tenant_id, member_id, nickname, avatar, banned_at, reason, operator_id, created_at, updated_at
		FROM public.user_ban_records 
		WHERE tenant_id = $1 AND member_id = $2
	`

	record := &models.UserBanRecord{}
	var nickname, avatar, reason, operatorID *string

	err := r.db.Pool().QueryRow(ctx, query, tenantID, memberID).Scan(
		&record.ID, &record.TenantID, &record.MemberID, &nickname, &avatar,
		&record.BannedAt, &reason, &operatorID, &record.CreatedAt, &record.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if nickname != nil {
		record.Nickname = *nickname
	}
	if avatar != nil {
		record.Avatar = *avatar
	}
	if reason != nil {
		record.Reason = *reason
	}
	if operatorID != nil {
		record.OperatorID = *operatorID
	}

	return record, nil
}

// DeleteGlobalBanRecord deletes a global ban record
// Requirements 9.5: Unban user
func (r *GlobalUserStatusRepository) DeleteGlobalBanRecord(ctx context.Context, tenantID, memberID string) error {
	query := `DELETE FROM public.user_ban_records WHERE tenant_id = $1 AND member_id = $2`
	_, err := r.db.Pool().Exec(ctx, query, tenantID, memberID)
	return err
}

// ListGlobalBannedUsers lists all globally banned users for a tenant
// Requirements 9.4: Display banned user list
func (r *GlobalUserStatusRepository) ListGlobalBannedUsers(ctx context.Context, filter *models.GlobalBanListFilter) (*models.GlobalBanListResponse, error) {
	// Count total
	countQuery := `SELECT COUNT(*) FROM public.user_ban_records WHERE tenant_id = $1`
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, filter.TenantID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count banned users: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	query := `
		SELECT id, tenant_id, member_id, nickname, avatar, banned_at, reason, operator_id, created_at, updated_at
		FROM public.user_ban_records 
		WHERE tenant_id = $1
		ORDER BY banned_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool().Query(ctx, query, filter.TenantID, filter.PerPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list banned users: %w", err)
	}
	defer rows.Close()

	var records []*models.UserBanRecord
	for rows.Next() {
		record := &models.UserBanRecord{}
		var nickname, avatar, reason, operatorID *string

		err := rows.Scan(
			&record.ID, &record.TenantID, &record.MemberID, &nickname, &avatar,
			&record.BannedAt, &reason, &operatorID, &record.CreatedAt, &record.UpdatedAt,
		)
		if err != nil {
			continue
		}

		if nickname != nil {
			record.Nickname = *nickname
		}
		if avatar != nil {
			record.Avatar = *avatar
		}
		if reason != nil {
			record.Reason = *reason
		}
		if operatorID != nil {
			record.OperatorID = *operatorID
		}

		records = append(records, record)
	}

	return &models.GlobalBanListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    records,
	}, nil
}

// IsUserGloballyBanned checks if a user is globally banned
// Requirements 9.3: Check ban status before connecting
func (r *GlobalUserStatusRepository) IsUserGloballyBanned(ctx context.Context, tenantID, memberID string) (bool, error) {
	query := `SELECT COUNT(*) FROM public.user_ban_records WHERE tenant_id = $1 AND member_id = $2`
	var count int
	err := r.db.Pool().QueryRow(ctx, query, tenantID, memberID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// RecordUserConnection records user connection to room_users table
// Requirements 6.1: Record user connection info
func (r *GlobalUserStatusRepository) RecordUserConnection(ctx context.Context, tenantID, roomID, memberID, nickname, avatar string) error {
	schema := database.GetSchemaName(tenantID)

	// Upsert: update if exists, insert if not
	query := fmt.Sprintf(`
		INSERT INTO %s.room_users (id, room_id, member_id, is_online, joined_at, created_at)
		VALUES ($1, $2, $3, true, NOW(), NOW())
		ON CONFLICT (room_id, member_id) 
		DO UPDATE SET is_online = true, joined_at = NOW()
	`, schema)

	id := uuid.New().String()
	_, err := r.db.Pool().Exec(ctx, query, id, roomID, memberID)
	return err
}

// RecordUserDisconnection updates user disconnection in room_users table
// Requirements 6.2: Update user online status on disconnect
func (r *GlobalUserStatusRepository) RecordUserDisconnection(ctx context.Context, tenantID, roomID, memberID string) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.room_users 
		SET is_online = false, left_at = NOW()
		WHERE room_id = $1 AND member_id = $2
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, roomID, memberID)
	return err
}

// GetOnlineUserCount gets the count of online users from room_users table
// Requirements 6.4: Fallback to database for online count
func (r *GlobalUserStatusRepository) GetOnlineUserCount(ctx context.Context, tenantID, roomID string) (int, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_users WHERE room_id = $1 AND is_online = true
	`, schema)

	var count int
	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(&count)
	return count, err
}
