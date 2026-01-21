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
	ErrRTCRequestNotFound = errors.New("RTC request not found")
)

// RTCRequestRepository handles RTC request database operations
// Requirements 3.1, 3.2, 3.3: Request management
type RTCRequestRepository struct {
	db *database.PostgresPool
}

// NewRTCRequestRepository creates a new RTCRequestRepository
func NewRTCRequestRepository(db *database.PostgresPool) *RTCRequestRepository {
	return &RTCRequestRepository{db: db}
}

// Create creates a new RTC request
// Requirements 3.1: Create request when viewer applies
func (r *RTCRequestRepository) Create(ctx context.Context, tenantID string, request *models.RTCRequest) error {
	if request.ID == "" {
		request.ID = uuid.New().String()
	}
	request.CreatedAt = time.Now()
	request.UpdatedAt = time.Now()
	if request.Status == "" {
		request.Status = models.RTCRequestStatusPending
	}

	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.live_rtc_requests (
			id, tenant_id, room_id, user_id, request_type, invite_code, status,
			processed_by, processed_at, reject_reason, expires_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13
		)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		request.ID, request.TenantID, request.RoomID, request.UserID, request.RequestType, request.InviteCode, request.Status,
		request.ProcessedBy, request.ProcessedAt, request.RejectReason, request.ExpiresAt, request.CreatedAt, request.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create RTC request: %w", err)
	}
	return nil
}

// GetByID gets an RTC request by ID
func (r *RTCRequestRepository) GetByID(ctx context.Context, tenantID, id string) (*models.RTCRequest, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, tenant_id, room_id, user_id, request_type, invite_code, status,
			   processed_by, processed_at, reject_reason, expires_at, created_at, updated_at
		FROM %s.live_rtc_requests WHERE id = $1
	`, schema)

	request := &models.RTCRequest{}
	var (
		inviteCode, processedBy, rejectReason sql.NullString
		processedAt, expiresAt                *time.Time
	)

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&request.ID, &request.TenantID, &request.RoomID, &request.UserID, &request.RequestType, &inviteCode, &request.Status,
		&processedBy, &processedAt, &rejectReason, &expiresAt, &request.CreatedAt, &request.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRTCRequestNotFound
		}
		return nil, fmt.Errorf("failed to get RTC request: %w", err)
	}

	if inviteCode.Valid {
		request.InviteCode = inviteCode.String
	}
	if processedBy.Valid {
		request.ProcessedBy = processedBy.String
	}
	if rejectReason.Valid {
		request.RejectReason = rejectReason.String
	}
	request.ProcessedAt = processedAt
	request.ExpiresAt = expiresAt

	return request, nil
}

// GetPendingRequestsByRoomID gets pending requests for a room
// Requirements 3.1: Get pending requests for anchor to review
func (r *RTCRequestRepository) GetPendingRequestsByRoomID(ctx context.Context, tenantID, roomID string) ([]*models.RTCRequest, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, tenant_id, room_id, user_id, request_type, invite_code, status,
			   processed_by, processed_at, reject_reason, expires_at, created_at, updated_at
		FROM %s.live_rtc_requests 
		WHERE room_id = $1 AND status = 'pending'
		ORDER BY created_at ASC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending requests: %w", err)
	}
	defer rows.Close()

	requests := []*models.RTCRequest{}
	for rows.Next() {
		request := &models.RTCRequest{}
		var (
			inviteCode, processedBy, rejectReason sql.NullString
			processedAt, expiresAt                *time.Time
		)

		err := rows.Scan(
			&request.ID, &request.TenantID, &request.RoomID, &request.UserID, &request.RequestType, &inviteCode, &request.Status,
			&processedBy, &processedAt, &rejectReason, &expiresAt, &request.CreatedAt, &request.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan request: %w", err)
		}

		if inviteCode.Valid {
			request.InviteCode = inviteCode.String
		}
		if processedBy.Valid {
			request.ProcessedBy = processedBy.String
		}
		if rejectReason.Valid {
			request.RejectReason = rejectReason.String
		}
		request.ProcessedAt = processedAt
		request.ExpiresAt = expiresAt

		requests = append(requests, request)
	}

	return requests, nil
}

// GetPendingRequestByUserAndRoom gets a pending request for a specific user in a room
func (r *RTCRequestRepository) GetPendingRequestByUserAndRoom(ctx context.Context, tenantID, roomID, userID string) (*models.RTCRequest, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, tenant_id, room_id, user_id, request_type, invite_code, status,
			   processed_by, processed_at, reject_reason, expires_at, created_at, updated_at
		FROM %s.live_rtc_requests 
		WHERE room_id = $1 AND user_id = $2 AND status = 'pending'
		ORDER BY created_at DESC
		LIMIT 1
	`, schema)

	request := &models.RTCRequest{}
	var (
		inviteCode, processedBy, rejectReason sql.NullString
		processedAt, expiresAt                *time.Time
	)

	err := r.db.Pool().QueryRow(ctx, query, roomID, userID).Scan(
		&request.ID, &request.TenantID, &request.RoomID, &request.UserID, &request.RequestType, &inviteCode, &request.Status,
		&processedBy, &processedAt, &rejectReason, &expiresAt, &request.CreatedAt, &request.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRTCRequestNotFound
		}
		return nil, fmt.Errorf("failed to get pending request: %w", err)
	}

	if inviteCode.Valid {
		request.InviteCode = inviteCode.String
	}
	if processedBy.Valid {
		request.ProcessedBy = processedBy.String
	}
	if rejectReason.Valid {
		request.RejectReason = rejectReason.String
	}
	request.ProcessedAt = processedAt
	request.ExpiresAt = expiresAt

	return request, nil
}

// CountPendingRequestsByRoomID counts pending requests for a room
func (r *RTCRequestRepository) CountPendingRequestsByRoomID(ctx context.Context, tenantID, roomID string) (int, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.live_rtc_requests 
		WHERE room_id = $1 AND status = 'pending'
	`, schema)

	var count int
	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count pending requests: %w", err)
	}
	return count, nil
}

// Update updates an RTC request
func (r *RTCRequestRepository) Update(ctx context.Context, tenantID string, request *models.RTCRequest) error {
	schema := database.GetSchemaName(tenantID)
	request.UpdatedAt = time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_requests SET
			request_type = $1, invite_code = $2, status = $3,
			processed_by = $4, processed_at = $5, reject_reason = $6, expires_at = $7, updated_at = $8
		WHERE id = $9
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query,
		request.RequestType, request.InviteCode, request.Status,
		request.ProcessedBy, request.ProcessedAt, request.RejectReason, request.ExpiresAt, request.UpdatedAt,
		request.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update RTC request: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCRequestNotFound
	}
	return nil
}

// UpdateStatus updates the status of a request
// Requirements 3.2, 3.3: Update status when approving/rejecting
func (r *RTCRequestRepository) UpdateStatus(ctx context.Context, tenantID, id string, status models.RTCRequestStatus, processedBy string, rejectReason string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_requests 
		SET status = $1, processed_by = $2, processed_at = $3, reject_reason = $4, updated_at = $3
		WHERE id = $5
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, status, processedBy, now, rejectReason, id)
	if err != nil {
		return fmt.Errorf("failed to update request status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCRequestNotFound
	}
	return nil
}

// ExpireOldRequests expires requests that have passed their expiration time
// Requirements 3.4: Auto-expire requests after 60 seconds
func (r *RTCRequestRepository) ExpireOldRequests(ctx context.Context, tenantID, roomID string) (int64, error) {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_requests 
		SET status = 'expired', updated_at = $1
		WHERE room_id = $2 AND status = 'pending' AND expires_at < $1
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, now, roomID)
	if err != nil {
		return 0, fmt.Errorf("failed to expire old requests: %w", err)
	}
	return result.RowsAffected(), nil
}

// CancelPendingRequestsByUser cancels all pending requests for a user in a room
func (r *RTCRequestRepository) CancelPendingRequestsByUser(ctx context.Context, tenantID, roomID, userID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_requests 
		SET status = 'cancelled', updated_at = $1
		WHERE room_id = $2 AND user_id = $3 AND status = 'pending'
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, now, roomID, userID)
	if err != nil {
		return fmt.Errorf("failed to cancel pending requests: %w", err)
	}
	return nil
}

// CancelAllPendingRequestsByRoom cancels all pending requests for a room
func (r *RTCRequestRepository) CancelAllPendingRequestsByRoom(ctx context.Context, tenantID, roomID string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()

	query := fmt.Sprintf(`
		UPDATE %s.live_rtc_requests 
		SET status = 'cancelled', updated_at = $1
		WHERE room_id = $2 AND status = 'pending'
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, now, roomID)
	if err != nil {
		return fmt.Errorf("failed to cancel all pending requests: %w", err)
	}
	return nil
}

// Delete deletes an RTC request
func (r *RTCRequestRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.live_rtc_requests WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete RTC request: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRTCRequestNotFound
	}
	return nil
}

// DeleteByRoomID deletes all requests for a room
func (r *RTCRequestRepository) DeleteByRoomID(ctx context.Context, tenantID, roomID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.live_rtc_requests WHERE room_id = $1`, schema)

	_, err := r.db.Pool().Exec(ctx, query, roomID)
	if err != nil {
		return fmt.Errorf("failed to delete requests: %w", err)
	}
	return nil
}

// ListByRoomID lists all requests for a room with pagination
func (r *RTCRequestRepository) ListByRoomID(ctx context.Context, tenantID, roomID string, page, perPage int) (*models.RTCRequestListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Count total
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.live_rtc_requests WHERE room_id = $1`, schema)
	var total int
	err := r.db.Pool().QueryRow(ctx, countQuery, roomID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count requests: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * perPage
	query := fmt.Sprintf(`
		SELECT id, tenant_id, room_id, user_id, request_type, invite_code, status,
			   processed_by, processed_at, reject_reason, expires_at, created_at, updated_at
		FROM %s.live_rtc_requests 
		WHERE room_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list requests: %w", err)
	}
	defer rows.Close()

	requests := []*models.RTCRequest{}
	for rows.Next() {
		request := &models.RTCRequest{}
		var (
			inviteCode, processedBy, rejectReason sql.NullString
			processedAt, expiresAt                *time.Time
		)

		err := rows.Scan(
			&request.ID, &request.TenantID, &request.RoomID, &request.UserID, &request.RequestType, &inviteCode, &request.Status,
			&processedBy, &processedAt, &rejectReason, &expiresAt, &request.CreatedAt, &request.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan request: %w", err)
		}

		if inviteCode.Valid {
			request.InviteCode = inviteCode.String
		}
		if processedBy.Valid {
			request.ProcessedBy = processedBy.String
		}
		if rejectReason.Valid {
			request.RejectReason = rejectReason.String
		}
		request.ProcessedAt = processedAt
		request.ExpiresAt = expiresAt

		requests = append(requests, request)
	}

	return &models.RTCRequestListResponse{
		Total: total,
		Data:  requests,
	}, nil
}
