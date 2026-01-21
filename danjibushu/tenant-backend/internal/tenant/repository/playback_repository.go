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
	ErrPlaybackNotFound = errors.New("playback not found")
)

// PlaybackRepository handles playback database operations
type PlaybackRepository struct {
	db *database.PostgresPool
}

// NewPlaybackRepository creates a new PlaybackRepository
func NewPlaybackRepository(db *database.PostgresPool) *PlaybackRepository {
	return &PlaybackRepository{db: db}
}

// Create creates a new playback record
// Requirements 18.1: Auto-generate playback after live ends
func (r *PlaybackRepository) Create(ctx context.Context, tenantID string, playback *models.Playback) error {
	if playback.ID == "" {
		playback.ID = uuid.New().String()
	}
	playback.CreatedAt = time.Now()
	playback.UpdatedAt = time.Now()
	if playback.Status == "" {
		playback.Status = models.PlaybackStatusProcessing
	}
	if playback.Visibility == "" {
		playback.Visibility = models.PlaybackVisibilityPublic
	}

	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.playbacks (
			id, room_id, title, cover, description, video_url,
			duration, file_size, status, visibility, view_count,
			live_start_at, live_end_at, error_message, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16
		)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		playback.ID, playback.RoomID, playback.Title, playback.Cover, playback.Description, playback.VideoURL,
		playback.Duration, playback.FileSize, playback.Status, playback.Visibility, playback.ViewCount,
		playback.LiveStartAt, playback.LiveEndAt, playback.ErrorMessage, playback.CreatedAt, playback.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create playback: %w", err)
	}
	return nil
}

// GetByID gets a playback by ID
func (r *PlaybackRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Playback, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT p.id, p.room_id, COALESCE(lr.name, '') as room_name, p.title, p.cover, p.description, p.video_url,
			   p.duration, p.file_size, p.status, p.visibility, p.view_count,
			   p.live_start_at, p.live_end_at, p.error_message, p.created_at, p.updated_at
		FROM %s.playbacks p
		LEFT JOIN %s.live_rooms lr ON p.room_id = lr.id
		WHERE p.id = $1 AND p.status != 'deleted'
	`, schema, schema)

	playback := &models.Playback{}
	var (
		cover, description, videoURL, errorMessage sql.NullString
		liveStartAt, liveEndAt                     *time.Time
	)

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&playback.ID, &playback.RoomID, &playback.RoomName, &playback.Title, &cover, &description, &videoURL,
		&playback.Duration, &playback.FileSize, &playback.Status, &playback.Visibility, &playback.ViewCount,
		&liveStartAt, &liveEndAt, &errorMessage, &playback.CreatedAt, &playback.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlaybackNotFound
		}
		return nil, fmt.Errorf("failed to get playback: %w", err)
	}

	if cover.Valid {
		playback.Cover = cover.String
	}
	if description.Valid {
		playback.Description = description.String
	}
	if videoURL.Valid {
		playback.VideoURL = videoURL.String
	}
	if errorMessage.Valid {
		playback.ErrorMessage = errorMessage.String
	}
	playback.LiveStartAt = liveStartAt
	playback.LiveEndAt = liveEndAt

	return playback, nil
}

// GetByRoomID gets playback by room ID
func (r *PlaybackRepository) GetByRoomID(ctx context.Context, tenantID, roomID string) (*models.Playback, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT p.id, p.room_id, COALESCE(lr.name, '') as room_name, p.title, p.cover, p.description, p.video_url,
			   p.duration, p.file_size, p.status, p.visibility, p.view_count,
			   p.live_start_at, p.live_end_at, p.error_message, p.created_at, p.updated_at
		FROM %s.playbacks p
		LEFT JOIN %s.live_rooms lr ON p.room_id = lr.id
		WHERE p.room_id = $1 AND p.status != 'deleted'
		ORDER BY p.created_at DESC
		LIMIT 1
	`, schema, schema)

	playback := &models.Playback{}
	var (
		cover, description, videoURL, errorMessage sql.NullString
		liveStartAt, liveEndAt                     *time.Time
	)

	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(
		&playback.ID, &playback.RoomID, &playback.RoomName, &playback.Title, &cover, &description, &videoURL,
		&playback.Duration, &playback.FileSize, &playback.Status, &playback.Visibility, &playback.ViewCount,
		&liveStartAt, &liveEndAt, &errorMessage, &playback.CreatedAt, &playback.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlaybackNotFound
		}
		return nil, fmt.Errorf("failed to get playback by room: %w", err)
	}

	if cover.Valid {
		playback.Cover = cover.String
	}
	if description.Valid {
		playback.Description = description.String
	}
	if videoURL.Valid {
		playback.VideoURL = videoURL.String
	}
	if errorMessage.Valid {
		playback.ErrorMessage = errorMessage.String
	}
	playback.LiveStartAt = liveStartAt
	playback.LiveEndAt = liveEndAt

	return playback, nil
}

// Update updates a playback
// Requirements 18.3: Edit playback title, cover, description
func (r *PlaybackRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdatePlaybackRequest) (*models.Playback, error) {
	schema := database.GetSchemaName(tenantID)

	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Title != nil {
		updates = append(updates, fmt.Sprintf("title = $%d", argIndex))
		args = append(args, *req.Title)
		argIndex++
	}
	if req.Cover != nil {
		updates = append(updates, fmt.Sprintf("cover = $%d", argIndex))
		args = append(args, *req.Cover)
		argIndex++
	}
	if req.Description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *req.Description)
		argIndex++
	}
	if req.Visibility != nil {
		updates = append(updates, fmt.Sprintf("visibility = $%d", argIndex))
		args = append(args, *req.Visibility)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.playbacks SET %s WHERE id = $%d AND status != 'deleted'", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update playback: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrPlaybackNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// UpdateStatus updates playback status
func (r *PlaybackRepository) UpdateStatus(ctx context.Context, tenantID, id string, req *models.UpdatePlaybackStatusRequest) error {
	schema := database.GetSchemaName(tenantID)

	updates := []string{"status = $1", "updated_at = $2"}
	args := []interface{}{req.Status, time.Now()}
	argIndex := 3

	if req.VideoURL != "" {
		updates = append(updates, fmt.Sprintf("video_url = $%d", argIndex))
		args = append(args, req.VideoURL)
		argIndex++
	}
	if req.Duration > 0 {
		updates = append(updates, fmt.Sprintf("duration = $%d", argIndex))
		args = append(args, req.Duration)
		argIndex++
	}
	if req.FileSize > 0 {
		updates = append(updates, fmt.Sprintf("file_size = $%d", argIndex))
		args = append(args, req.FileSize)
		argIndex++
	}
	if req.ErrorMessage != "" {
		updates = append(updates, fmt.Sprintf("error_message = $%d", argIndex))
		args = append(args, req.ErrorMessage)
		argIndex++
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.playbacks SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update playback status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrPlaybackNotFound
	}
	return nil
}

// Delete soft deletes a playback
// Requirements 18.4: Delete playback
func (r *PlaybackRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.playbacks SET status = 'deleted', updated_at = $1 WHERE id = $2 AND status != 'deleted'`, schema)

	result, err := r.db.Pool().Exec(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to delete playback: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrPlaybackNotFound
	}
	return nil
}

// List lists playbacks with pagination and filtering
// Requirements 18.2: View playback list with time, duration, view count
func (r *PlaybackRepository) List(ctx context.Context, tenantID string, filter *models.PlaybackFilter) (*models.PlaybackListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	conditions := []string{"p.status != 'deleted'"}
	args := []interface{}{}
	argIndex := 1

	if filter.RoomID != "" {
		conditions = append(conditions, fmt.Sprintf("p.room_id = $%d", argIndex))
		args = append(args, filter.RoomID)
		argIndex++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("p.status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.Visibility != "" {
		conditions = append(conditions, fmt.Sprintf("p.visibility = $%d", argIndex))
		args = append(args, filter.Visibility)
		argIndex++
	}
	if filter.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("p.created_at >= $%d", argIndex))
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("p.created_at <= $%d", argIndex))
		args = append(args, filter.EndDate)
		argIndex++
	}
	if filter.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("p.title ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.playbacks p %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count playbacks: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT p.id, p.room_id, COALESCE(lr.name, '') as room_name, p.title, p.cover, p.description, p.video_url,
			   p.duration, p.file_size, p.status, p.visibility, p.view_count,
			   p.live_start_at, p.live_end_at, p.error_message, p.created_at, p.updated_at
		FROM %s.playbacks p
		LEFT JOIN %s.live_rooms lr ON p.room_id = lr.id
		%s
		ORDER BY p.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list playbacks: %w", err)
	}
	defer rows.Close()

	playbacks := []*models.Playback{}
	for rows.Next() {
		playback := &models.Playback{}
		var (
			cover, description, videoURL, errorMessage sql.NullString
			liveStartAt, liveEndAt                     *time.Time
		)

		err := rows.Scan(
			&playback.ID, &playback.RoomID, &playback.RoomName, &playback.Title, &cover, &description, &videoURL,
			&playback.Duration, &playback.FileSize, &playback.Status, &playback.Visibility, &playback.ViewCount,
			&liveStartAt, &liveEndAt, &errorMessage, &playback.CreatedAt, &playback.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan playback: %w", err)
		}

		if cover.Valid {
			playback.Cover = cover.String
		}
		if description.Valid {
			playback.Description = description.String
		}
		if videoURL.Valid {
			playback.VideoURL = videoURL.String
		}
		if errorMessage.Valid {
			playback.ErrorMessage = errorMessage.String
		}
		playback.LiveStartAt = liveStartAt
		playback.LiveEndAt = liveEndAt

		playbacks = append(playbacks, playback)
	}

	return &models.PlaybackListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    playbacks,
	}, nil
}

// IncrementViewCount increments view count
func (r *PlaybackRepository) IncrementViewCount(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.playbacks SET view_count = view_count + 1 WHERE id = $1`, schema)

	_, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to increment view count: %w", err)
	}
	return nil
}

// GetStatistics gets playback statistics
func (r *PlaybackRepository) GetStatistics(ctx context.Context, tenantID string) (*models.PlaybackStatistics, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) FILTER (WHERE status != 'deleted') as total_count,
			COUNT(*) FILTER (WHERE status = 'ready') as ready_count,
			COUNT(*) FILTER (WHERE status = 'processing') as processing_count,
			COUNT(*) FILTER (WHERE status = 'failed') as failed_count,
			COALESCE(SUM(view_count) FILTER (WHERE status != 'deleted'), 0) as total_views,
			COALESCE(SUM(duration) FILTER (WHERE status = 'ready'), 0) as total_duration
		FROM %s.playbacks
	`, schema)

	stats := &models.PlaybackStatistics{}
	err := r.db.Pool().QueryRow(ctx, query).Scan(
		&stats.TotalCount, &stats.ReadyCount, &stats.ProcessingCount, &stats.FailedCount,
		&stats.TotalViews, &stats.TotalDuration,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get playback statistics: %w", err)
	}
	return stats, nil
}
