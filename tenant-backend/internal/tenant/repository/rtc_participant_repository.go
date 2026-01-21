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
	ErrRTCParticipantNotFound = errors.New("RTC participant not found")
)

// RTCParticipantRepository handles RTC participant database operations
// Requirements 3.5, 4.2: Participant management
type RTCParticipantRepository struct {
	db *database.PostgresPool
}

// NewRTCParticipantRepository creates a new RTCParticipantRepository
func NewRTCParticipantRepository(db *database.PostgresPool) *RTCParticipantRepository {
	return &RTCParticipantRepository{db: db}
}

// Create creates a new RTC participant
func (r *RTCParticipantRepository) Create(ctx context.Context, tenantID string, participant *models.RTCParticipant) error {
	if participant.ID == "" {
		participant.ID = uuid.New().String()
	}
	participant.CreatedAt = time.Now()
	participant.UpdatedAt = time.Now()
	if participant.Status == "" {
		participant.Status = models.RTCParticipantStatusInvited
	}

	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.live_rtc_participants (
			id, session_id, user_id, role, stream_id, status,
			video_enabled, audio_enabled, joined_at, left_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12
		)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		participant.ID, participant.SessionID, participant.UserID, participant.Role, participant.StreamID, participant.Status,
		participant.VideoEnabled, participant.AudioEnabled, participant.JoinedAt, participant.LeftAt, participant.CreatedAt, participant.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create RTC participant: %w", err)
	}
	return nil
}

// GetByID gets an RTC participant by ID
func (r *RTCParticipantRepository) GetByID(ctx context.Context, tenantID, id string) (*models.RTCParticipant, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, session_id, user_id, role, stream_id, status,
			   video_enabled, audio_enabled, joined_at, left_at, created_at, updated_at
		FROM %s.live_rtc_participants WHERE id = $1
	`, schema)

	participant := &models.RTCParticipant{}
	var (
		streamID       sql.NullString
		joinedAt, leftAt *time.Time
	)

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&participant.ID, &participant.SessionID, &participant.UserID, &participant.Role, &streamID, &participant.Status,
		&participant.VideoEnabled, &participant.AudioEnabled, &joinedAt, &leftAt, &participant.CreatedAt, &participant.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRTCParticipantNotFound
		}
		return nil, fmt.Errorf("failed to get RTC participant: %w", err)
	}

	if streamID.Valid {
		participant.StreamID = streamID.String
	}
	participant.JoinedAt = joinedAt
	participant.LeftAt = leftAt

	return participant, nil
}

// GetBySessionAndUser gets a participant by session ID and user ID
func (r *RTCParticipantRepository) GetBySessionAndUser(ctx context.Context, tenantID, sessionID, userID string) (*models.RTCParticipant, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, session_id, user_id, role, stream_id, status,
			   video_enabled, audio_enabled, joined_at, left_at, created_at, updated_at
		FROM %s.live_rtc_participants 
		WHERE session_id = $1 AND user_id = $2
		ORDER BY created_at DESC
		LIMIT 1
	`, schema)

	participant := &models.RTCParticipant{}
	var (
		streamID       sql.NullString
		joinedAt, leftAt *time.Time
	)

	err := r.db.Pool().QueryRow(ctx, query, sessionID, userID).Scan(
		&participant.ID, &participant.SessionID, &participant.UserID, &participant.Role, &streamID, &participant.Status,
		&participant.VideoEnabled, &participant.AudioEnabled, &joinedAt, &leftAt, &participant.CreatedAt, &participant.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRTCParticipantNotFound
		}
		return nil, fmt.Errorf("failed to get RTC participant: %w", err)
	}

	if streamID.Valid {
		participant.StreamID = streamID.String
	}
	participant.JoinedAt = joinedAt
	participant.LeftAt = leftAt

	return participant, nil
}

// GetParticipantsBySessionID gets all participants for a session
// Requirements 4.2: Get participants for session management
func (r *RTCParticipantRepository) GetParticipantsBySessionID(ctx context.Context, tenantID, sessionID string) ([]*models.RTCParticipant, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, session_id, user_id, role, stream_id, status,
			   video_enabled, audio_enabled, joined_at, left_at, created_at, updated_at
		FROM %s.live_rtc_participants 
		WHERE session_id = $1
		ORDER BY created_at ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get participants: %w", err)
	}
	defer rows.Close()

	participants := []*models.RTCParticipant{}
	for rows.Next() {
		participant := &models.RTCParticipant{}
		var (
			streamID       sql.NullString
			joinedAt, leftAt *time.Time
		)

		err := rows.Scan(
			&participant.ID, &participant.SessionID, &participant.UserID, &participant.Role, &streamID, &participant.Status,
			&participant.VideoEnabled, &participant.AudioEnabled, &joinedAt, &leftAt, &participant.CreatedAt, &participant.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan participant: %w", err)
		}

		if streamID.Valid {
			participant.StreamID = streamID.String
		}
		participant.JoinedAt = joinedAt
		participant.LeftAt = leftAt

		participants = append(participants, participant)
	}

	return participants, nil
}

// GetActiveParticipantsBySessionID gets active (connected) participants for a session
func (r *RTCParticipantRepository) GetActiveParticipantsBySessionID(ctx context.Context, tenantID, sessionID string) ([]*models.RTCParticipant, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, session_id, user_id, role, stream_id, status,
			   video_enabled, audio_enabled, joined_at, left_at, created_at, updated_at
		FROM %s.live_rtc_participants 
		WHERE session_id = $1 AND status = 'connected'
		ORDER BY joined_at ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active participants: %w", err)
	}
	defer rows.Close()

	participants := []*models.RTCParticipant{}
	for rows.Next() {
		participant := &models.RTCParticipant{}
		var (
			streamID       sql.NullString
			joinedAt, leftAt *time.Time
		)

		err := rows.Scan(
			&participant.ID, &participant.SessionID, &participant.UserID, &participant.Role, &streamID, &participant.Status,
			&participant.VideoEnabled, &participant.AudioEnabled, &joinedAt, &leftAt, &participant.CreatedAt, &participant.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan participant: %w", err)
		}

		if streamID.Valid {
			participant.StreamID = streamID.String
		}
		participant.JoinedAt = joinedAt
		participant.LeftAt = leftAt

		participants = append(participants, participant)
	}

	return participants, nil
}

// CountActiveParticipants counts active participants in a session
// Requirements 3.5: Check capacity limit
func (r *RTCParticipantRepository) CountActiveParticipants(ctx context.Context, tenantID, sessionID string) (int, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.live_rtc_participants 
		WHERE session_id = $1 AND status = 'connected'
	`, schema)

	var count int
	err := r.db.Pool().QueryRow(ctx, query, sessionID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count active participants: %w", err)
	}
	return count, nil
}

// Update updates an RTC participant
func (r *RTCParticipantRepository) Update(ctx context.Context, tenantID string, participant *models.RTCParticipant) error {
	schema := database.GetSchemaName(tenantID)
	participant.UpdatedAt = time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_participants SET
			role = $1, stream_id = $2, status = $3,
			video_enabled = $4, audio_enabled = $5, joined_at = $6, left_at = $7, updated_at = $8
		WHERE id = $9
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query,
		participant.Role, participant.StreamID, participant.Status,
		participant.VideoEnabled, participant.AudioEnabled, participant.JoinedAt, participant.LeftAt, participant.UpdatedAt,
		participant.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update RTC participant: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCParticipantNotFound
	}
	return nil
}

// UpdateStatus updates the status of a participant
// Requirements 4.2: Update participant status when kicked
func (r *RTCParticipantRepository) UpdateStatus(ctx context.Context, tenantID, id string, status models.RTCParticipantStatus) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_participants SET status = $1, updated_at = $2
		WHERE id = $3
	`, schema)

	// If disconnecting, also set left_at
	if status == models.RTCParticipantStatusDisconnected {
		query = fmt.Sprintf(`
			UPDATE %s.live_rtc_participants SET status = $1, left_at = $2, updated_at = $2
			WHERE id = $3
		`, schema)
	}

	result, err := r.db.Pool().Exec(ctx, query, status, now, id)
	if err != nil {
		return fmt.Errorf("failed to update participant status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCParticipantNotFound
	}
	return nil
}

// UpdateMediaStatus updates the media status of a participant
// Requirements 4.1: Update audio/video status
func (r *RTCParticipantRepository) UpdateMediaStatus(ctx context.Context, tenantID, id string, videoEnabled, audioEnabled bool) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_participants SET video_enabled = $1, audio_enabled = $2, updated_at = $3
		WHERE id = $4
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, videoEnabled, audioEnabled, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update media status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCParticipantNotFound
	}
	return nil
}

// DisconnectAllBySessionID disconnects all participants in a session
// Requirements 1.2, 4.3: Disconnect all when ending RTC
func (r *RTCParticipantRepository) DisconnectAllBySessionID(ctx context.Context, tenantID, sessionID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_participants 
		SET status = 'disconnected', left_at = $1, updated_at = $1
		WHERE session_id = $2 AND status = 'connected'
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, now, sessionID)
	if err != nil {
		return fmt.Errorf("failed to disconnect all participants: %w", err)
	}
	return nil
}

// Delete deletes an RTC participant
func (r *RTCParticipantRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.live_rtc_participants WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete RTC participant: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCParticipantNotFound
	}
	return nil
}

// DeleteBySessionID deletes all participants for a session
func (r *RTCParticipantRepository) DeleteBySessionID(ctx context.Context, tenantID, sessionID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.live_rtc_participants WHERE session_id = $1`, schema)

	_, err := r.db.Pool().Exec(ctx, query, sessionID)
	if err != nil {
		return fmt.Errorf("failed to delete participants: %w", err)
	}
	return nil
}
