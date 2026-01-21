package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrRTCSessionNotFound      = errors.New("RTC session not found")
	ErrRTCSessionAlreadyExists = errors.New("active RTC session already exists for this room")
)

// RTCSessionRepository handles RTC session database operations
// Requirements 1.1, 1.2: RTC session management
type RTCSessionRepository struct {
	db *database.PostgresPool
}

// NewRTCSessionRepository creates a new RTCSessionRepository
func NewRTCSessionRepository(db *database.PostgresPool) *RTCSessionRepository {
	return &RTCSessionRepository{db: db}
}

// Create creates a new RTC session
// Requirements 1.1: Create RTC session when anchor enables RTC
func (r *RTCSessionRepository) Create(ctx context.Context, tenantID string, session *models.RTCSession) error {
	if session.ID == "" {
		session.ID = uuid.New().String()
	}
	session.CreatedAt = time.Now()
	session.UpdatedAt = time.Now()
	if session.Status == "" {
		session.Status = models.RTCSessionStatusWaiting
	}
	if session.SessionType == "" {
		session.SessionType = models.RTCSessionTypeOneToOne
	}
	if session.MaxParticipants == 0 {
		session.MaxParticipants = 2
	}

	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.live_rtc_sessions (
			id, tenant_id, room_id, session_type, max_participants, status,
			anchor_user_id, anchor_stream_id, invite_code, invite_code_expires_at,
			started_at, ended_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10,
			$11, $12, $13, $14
		)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		session.ID, session.TenantID, session.RoomID, session.SessionType, session.MaxParticipants, session.Status,
		session.AnchorUserID, session.AnchorStreamID, session.InviteCode, session.InviteCodeExpiresAt,
		session.StartedAt, session.EndedAt, session.CreatedAt, session.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create RTC session: %w", err)
	}
	return nil
}

// GetByID gets an RTC session by ID
func (r *RTCSessionRepository) GetByID(ctx context.Context, tenantID, id string) (*models.RTCSession, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, tenant_id, room_id, session_type, max_participants, status,
			   anchor_user_id, anchor_stream_id, invite_code, invite_code_expires_at,
			   started_at, ended_at, created_at, updated_at
		FROM %s.live_rtc_sessions WHERE id = $1
	`, schema)

	session := &models.RTCSession{}
	var (
		anchorStreamID, inviteCode sql.NullString
		inviteCodeExpiresAt        *time.Time
		startedAt, endedAt         *time.Time
	)

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&session.ID, &session.TenantID, &session.RoomID, &session.SessionType, &session.MaxParticipants, &session.Status,
		&session.AnchorUserID, &anchorStreamID, &inviteCode, &inviteCodeExpiresAt,
		&startedAt, &endedAt, &session.CreatedAt, &session.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRTCSessionNotFound
		}
		return nil, fmt.Errorf("failed to get RTC session: %w", err)
	}

	if anchorStreamID.Valid {
		session.AnchorStreamID = anchorStreamID.String
	}
	if inviteCode.Valid {
		session.InviteCode = inviteCode.String
	}
	session.InviteCodeExpiresAt = inviteCodeExpiresAt
	session.StartedAt = startedAt
	session.EndedAt = endedAt

	return session, nil
}

// GetActiveSessionByRoomID gets the active RTC session for a room
// Requirements 1.1, 1.2: Get active session for room operations
func (r *RTCSessionRepository) GetActiveSessionByRoomID(ctx context.Context, tenantID, roomID string) (*models.RTCSession, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, tenant_id, room_id, session_type, max_participants, status,
			   anchor_user_id, anchor_stream_id, invite_code, invite_code_expires_at,
			   started_at, ended_at, created_at, updated_at
		FROM %s.live_rtc_sessions 
		WHERE room_id = $1 AND status != 'ended'
		ORDER BY created_at DESC
		LIMIT 1
	`, schema)

	session := &models.RTCSession{}
	var (
		anchorStreamID, inviteCode sql.NullString
		inviteCodeExpiresAt        *time.Time
		startedAt, endedAt         *time.Time
	)

	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(
		&session.ID, &session.TenantID, &session.RoomID, &session.SessionType, &session.MaxParticipants, &session.Status,
		&session.AnchorUserID, &anchorStreamID, &inviteCode, &inviteCodeExpiresAt,
		&startedAt, &endedAt, &session.CreatedAt, &session.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRTCSessionNotFound
		}
		return nil, fmt.Errorf("failed to get active RTC session: %w", err)
	}

	if anchorStreamID.Valid {
		session.AnchorStreamID = anchorStreamID.String
	}
	if inviteCode.Valid {
		session.InviteCode = inviteCode.String
	}
	session.InviteCodeExpiresAt = inviteCodeExpiresAt
	session.StartedAt = startedAt
	session.EndedAt = endedAt

	return session, nil
}

// Update updates an RTC session
func (r *RTCSessionRepository) Update(ctx context.Context, tenantID string, session *models.RTCSession) error {
	schema := database.GetSchemaName(tenantID)
	session.UpdatedAt = time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_sessions SET
			session_type = $1, max_participants = $2, status = $3,
			anchor_stream_id = $4, invite_code = $5, invite_code_expires_at = $6,
			started_at = $7, ended_at = $8, updated_at = $9
		WHERE id = $10
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query,
		session.SessionType, session.MaxParticipants, session.Status,
		session.AnchorStreamID, session.InviteCode, session.InviteCodeExpiresAt,
		session.StartedAt, session.EndedAt, session.UpdatedAt,
		session.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update RTC session: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCSessionNotFound
	}
	return nil
}

// UpdateStatus updates the status of an RTC session
// Requirements 1.2: Update session status when disabling RTC
func (r *RTCSessionRepository) UpdateStatus(ctx context.Context, tenantID, id string, status models.RTCSessionStatus) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_sessions SET status = $1, updated_at = $2
		WHERE id = $3
	`, schema)

	// If ending, also set ended_at
	if status == models.RTCSessionStatusEnded {
		query = fmt.Sprintf(`
			UPDATE %s.live_rtc_sessions SET status = $1, ended_at = $2, updated_at = $2
			WHERE id = $3
		`, schema)
	}

	result, err := r.db.Pool().Exec(ctx, query, status, now, id)
	if err != nil {
		return fmt.Errorf("failed to update RTC session status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCSessionNotFound
	}
	return nil
}

// UpdateInviteCode updates the invite code for a session
// Requirements 2.1, 2.2, 2.4: Generate and update invite code
func (r *RTCSessionRepository) UpdateInviteCode(ctx context.Context, tenantID, id, code string, expiresAt time.Time) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_sessions SET invite_code = $1, invite_code_expires_at = $2, updated_at = $3
		WHERE id = $4
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, code, expiresAt, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update invite code: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCSessionNotFound
	}
	return nil
}

// GetByInviteCode gets an RTC session by invite code
// Requirements 2.3, 6.1: Validate invite code
func (r *RTCSessionRepository) GetByInviteCode(ctx context.Context, tenantID, code string) (*models.RTCSession, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, tenant_id, room_id, session_type, max_participants, status,
			   anchor_user_id, anchor_stream_id, invite_code, invite_code_expires_at,
			   started_at, ended_at, created_at, updated_at
		FROM %s.live_rtc_sessions 
		WHERE invite_code = $1 AND status != 'ended'
	`, schema)

	session := &models.RTCSession{}
	var (
		anchorStreamID, inviteCode sql.NullString
		inviteCodeExpiresAt        *time.Time
		startedAt, endedAt         *time.Time
	)

	err := r.db.Pool().QueryRow(ctx, query, code).Scan(
		&session.ID, &session.TenantID, &session.RoomID, &session.SessionType, &session.MaxParticipants, &session.Status,
		&session.AnchorUserID, &anchorStreamID, &inviteCode, &inviteCodeExpiresAt,
		&startedAt, &endedAt, &session.CreatedAt, &session.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRTCSessionNotFound
		}
		return nil, fmt.Errorf("failed to get RTC session by invite code: %w", err)
	}

	if anchorStreamID.Valid {
		session.AnchorStreamID = anchorStreamID.String
	}
	if inviteCode.Valid {
		session.InviteCode = inviteCode.String
	}
	session.InviteCodeExpiresAt = inviteCodeExpiresAt
	session.StartedAt = startedAt
	session.EndedAt = endedAt

	return session, nil
}

// Delete deletes an RTC session
func (r *RTCSessionRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.live_rtc_sessions WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete RTC session: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCSessionNotFound
	}
	return nil
}
