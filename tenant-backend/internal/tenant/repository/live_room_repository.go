package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrLiveRoomNotFound      = errors.New("live room not found")
	ErrLiveRoomAlreadyExists = errors.New("live room with this name already exists")
)

// LiveRoomRepository handles live room database operations
type LiveRoomRepository struct {
	db *database.PostgresPool
}

// NewLiveRoomRepository creates a new LiveRoomRepository
func NewLiveRoomRepository(db *database.PostgresPool) *LiveRoomRepository {
	return &LiveRoomRepository{db: db}
}

// Create creates a new live room
// Requirements 11.1: Create live room with name, cover, background, start time
func (r *LiveRoomRepository) Create(ctx context.Context, tenantID string, room *models.LiveRoom) error {
	if room.ID == "" {
		room.ID = uuid.New().String()
	}
	room.CreatedAt = time.Now()
	room.UpdatedAt = time.Now()
	if room.Status == "" {
		room.Status = models.LiveRoomStatusPending
	}
	if room.Type == "" {
		room.Type = models.LiveRoomTypeVideo
	}
	if room.DisplayMode == "" {
		room.DisplayMode = models.LiveRoomDisplayVertical
	}
	if room.ViewMode == "" {
		room.ViewMode = models.LiveRoomViewFree
	}

	schema := database.GetSchemaName(tenantID)

	// Convert complex types to JSON
	featuresJSON, _ := json.Marshal(room.Features)
	marqueeJSON, _ := json.Marshal(room.Marquee)
	signInJSON, _ := json.Marshal(room.SignIn)
	sensitiveWordsJSON, _ := json.Marshal(room.SensitiveWords)

	query := fmt.Sprintf(`
		INSERT INTO %s.live_rooms (
			id, name, cover, background, icon, description,
			type, display_mode, view_mode, password, status,
			scheduled_at, enable_playback, is_visible, anchor_id,
			features, marquee, sign_in, sensitive_words,
			url_scheme, short_link, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11,
			$12, $13, $14, $15,
			$16, $17, $18, $19,
			$20, $21, $22, $23
		)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		room.ID, room.Name, room.Cover, room.Background, room.Icon, room.Description,
		room.Type, room.DisplayMode, room.ViewMode, room.Password, room.Status,
		room.ScheduledAt, room.EnablePlayback, room.IsVisible, nullableString(room.AnchorID),
		featuresJSON, marqueeJSON, signInJSON, sensitiveWordsJSON,
		room.URLScheme, room.ShortLink, room.CreatedAt, room.UpdatedAt,
	)
	if err != nil {
		if isLiveRoomUniqueViolation(err) {
			return ErrLiveRoomAlreadyExists
		}
		return fmt.Errorf("failed to create live room: %w", err)
	}
	return nil
}

// isLiveRoomUniqueViolation checks if the error is a unique constraint violation
func isLiveRoomUniqueViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == "23505"
	}
	return false
}

// GetByID gets a live room by ID
func (r *LiveRoomRepository) GetByID(ctx context.Context, tenantID, id string) (*models.LiveRoom, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT lr.id, lr.name, lr.cover, lr.background, lr.icon, lr.description,
			   lr.type, lr.display_mode, lr.view_mode, lr.password, lr.status,
			   lr.scheduled_at, lr.started_at, lr.ended_at,
			   lr.view_count, lr.like_count, lr.sales_amount, lr.order_count,
			   lr.enable_playback, lr.is_visible, COALESCE(lr.use_rts, false) as use_rts,
			   lr.anchor_id, COALESCE(a.name, ''), COALESCE(a.avatar, ''),
			   lr.features, lr.marquee, lr.sign_in, lr.sensitive_words,
			   lr.url_scheme, lr.short_link, lr.created_at, lr.updated_at
		FROM %s.live_rooms lr
		LEFT JOIN %s.anchors a ON a.id = lr.anchor_id
		WHERE lr.id = $1
	`, schema, schema)

	room := &models.LiveRoom{}
	var (
		cover, background, icon, description, password sql.NullString
		scheduledAt, startedAt, endedAt                *time.Time
		featuresJSON, marqueeJSON, signInJSON          []byte
		sensitiveWordsJSON                             []byte
		urlScheme, shortLink                           sql.NullString
		anchorID, anchorName, anchorAvatar             sql.NullString
	)

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&room.ID, &room.Name, &cover, &background, &icon, &description,
		&room.Type, &room.DisplayMode, &room.ViewMode, &password, &room.Status,
		&scheduledAt, &startedAt, &endedAt,
		&room.ViewCount, &room.LikeCount, &room.SalesAmount, &room.OrderCount,
		&room.EnablePlayback, &room.IsVisible, &room.UseRts,
		&anchorID, &anchorName, &anchorAvatar,
		&featuresJSON, &marqueeJSON, &signInJSON, &sensitiveWordsJSON,
		&urlScheme, &shortLink, &room.CreatedAt, &room.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLiveRoomNotFound
		}
		return nil, fmt.Errorf("failed to get live room: %w", err)
	}

	// Set nullable fields
	if cover.Valid {
		room.Cover = cover.String
	}
	if background.Valid {
		room.Background = background.String
	}
	if icon.Valid {
		room.Icon = icon.String
	}
	if description.Valid {
		room.Description = description.String
	}
	if password.Valid {
		room.Password = password.String
	}
	if urlScheme.Valid {
		room.URLScheme = urlScheme.String
	}
	if shortLink.Valid {
		room.ShortLink = shortLink.String
	}
	if anchorID.Valid {
		room.AnchorID = anchorID.String
	}
	if anchorName.Valid {
		room.AnchorName = anchorName.String
	}
	if anchorAvatar.Valid {
		room.AnchorAvatar = anchorAvatar.String
	}

	room.ScheduledAt = scheduledAt
	room.StartedAt = startedAt
	room.EndedAt = endedAt

	// Parse JSON fields
	if len(featuresJSON) > 0 {
		room.Features = &models.LiveRoomFeatures{}
		json.Unmarshal(featuresJSON, room.Features)
	}
	if len(marqueeJSON) > 0 {
		room.Marquee = &models.LiveRoomMarquee{}
		json.Unmarshal(marqueeJSON, room.Marquee)
	}
	if len(signInJSON) > 0 {
		room.SignIn = &models.LiveRoomSignIn{}
		json.Unmarshal(signInJSON, room.SignIn)
	}
	if len(sensitiveWordsJSON) > 0 {
		json.Unmarshal(sensitiveWordsJSON, &room.SensitiveWords)
	}

	return room, nil
}

// Update updates a live room
// Requirements 11.2: Update live room configuration
func (r *LiveRoomRepository) Update(ctx context.Context, tenantID, id string, req *models.UpdateRoomRequest) (*models.LiveRoom, error) {
	schema := database.GetSchemaName(tenantID)

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *req.Name)
		argIndex++
	}
	if req.Cover != nil {
		updates = append(updates, fmt.Sprintf("cover = $%d", argIndex))
		args = append(args, *req.Cover)
		argIndex++
	}
	if req.Background != nil {
		updates = append(updates, fmt.Sprintf("background = $%d", argIndex))
		args = append(args, *req.Background)
		argIndex++
	}
	if req.Icon != nil {
		updates = append(updates, fmt.Sprintf("icon = $%d", argIndex))
		args = append(args, *req.Icon)
		argIndex++
	}
	if req.Description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *req.Description)
		argIndex++
	}
	if req.Type != nil {
		updates = append(updates, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, *req.Type)
		argIndex++
	}
	if req.DisplayMode != nil {
		updates = append(updates, fmt.Sprintf("display_mode = $%d", argIndex))
		args = append(args, *req.DisplayMode)
		argIndex++
	}
	if req.ViewMode != nil {
		updates = append(updates, fmt.Sprintf("view_mode = $%d", argIndex))
		args = append(args, *req.ViewMode)
		argIndex++
	}
	if req.Password != nil {
		updates = append(updates, fmt.Sprintf("password = $%d", argIndex))
		args = append(args, *req.Password)
		argIndex++
	}
	if req.ScheduledAt != nil {
		updates = append(updates, fmt.Sprintf("scheduled_at = $%d", argIndex))
		args = append(args, req.ScheduledAt)
		argIndex++
	}
	if req.EnablePlayback != nil {
		updates = append(updates, fmt.Sprintf("enable_playback = $%d", argIndex))
		args = append(args, *req.EnablePlayback)
		argIndex++
	}
	if req.IsVisible != nil {
		updates = append(updates, fmt.Sprintf("is_visible = $%d", argIndex))
		args = append(args, *req.IsVisible)
		argIndex++
	}
	if req.AnchorID != nil {
		updates = append(updates, fmt.Sprintf("anchor_id = $%d", argIndex))
		args = append(args, nullableString(*req.AnchorID))
		argIndex++
	}
	if req.UseRts != nil {
		updates = append(updates, fmt.Sprintf("use_rts = $%d", argIndex))
		args = append(args, *req.UseRts)
		argIndex++
	}
	if req.Features != nil {
		featuresJSON, _ := json.Marshal(req.Features)
		updates = append(updates, fmt.Sprintf("features = $%d", argIndex))
		args = append(args, featuresJSON)
		argIndex++
	}
	if req.Marquee != nil {
		marqueeJSON, _ := json.Marshal(req.Marquee)
		updates = append(updates, fmt.Sprintf("marquee = $%d", argIndex))
		args = append(args, marqueeJSON)
		argIndex++
	}
	if req.SignIn != nil {
		signInJSON, _ := json.Marshal(req.SignIn)
		updates = append(updates, fmt.Sprintf("sign_in = $%d", argIndex))
		args = append(args, signInJSON)
		argIndex++
	}
	if req.SensitiveWords != nil {
		sensitiveWordsJSON, _ := json.Marshal(req.SensitiveWords)
		updates = append(updates, fmt.Sprintf("sensitive_words = $%d", argIndex))
		args = append(args, sensitiveWordsJSON)
		argIndex++
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.live_rooms SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update live room: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrLiveRoomNotFound
	}

	return r.GetByID(ctx, tenantID, id)
}

// Delete deletes a live room
func (r *LiveRoomRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.live_rooms WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete live room: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrLiveRoomNotFound
	}
	return nil
}

// List lists live rooms with pagination and filtering
func (r *LiveRoomRepository) List(ctx context.Context, tenantID string, filter *models.RoomFilter) (*models.RoomListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("lr.name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("lr.status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.Type != "" {
		conditions = append(conditions, fmt.Sprintf("lr.type = $%d", argIndex))
		args = append(args, filter.Type)
		argIndex++
	}
	if filter.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("lr.created_at >= $%d", argIndex))
		args = append(args, filter.StartDate)
		argIndex++
	}
	if filter.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("lr.created_at <= $%d", argIndex))
		args = append(args, filter.EndDate)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.live_rooms lr %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count live rooms: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT lr.id, lr.name, lr.cover, lr.background, lr.icon, lr.description,
			   lr.type, lr.display_mode, lr.view_mode, lr.password, lr.status,
			   lr.scheduled_at, lr.started_at, lr.ended_at,
			   lr.view_count, lr.like_count, lr.sales_amount, lr.order_count,
			   lr.enable_playback, lr.is_visible, COALESCE(lr.use_rts, false) as use_rts,
			   lr.anchor_id, COALESCE(a.name, ''), COALESCE(a.avatar, ''),
			   lr.features, lr.marquee, lr.sign_in, lr.sensitive_words,
			   lr.url_scheme, lr.short_link, lr.created_at, lr.updated_at
		FROM %s.live_rooms lr
		LEFT JOIN %s.anchors a ON a.id = lr.anchor_id
		%s
		ORDER BY lr.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list live rooms: %w", err)
	}
	defer rows.Close()

	rooms := []*models.LiveRoom{}
	for rows.Next() {
		room := &models.LiveRoom{}
		var (
			cover, background, icon, description, password sql.NullString
			scheduledAt, startedAt, endedAt                *time.Time
			featuresJSON, marqueeJSON, signInJSON          []byte
			sensitiveWordsJSON                             []byte
			urlScheme, shortLink                           sql.NullString
			anchorID, anchorName, anchorAvatar             sql.NullString
		)

		err := rows.Scan(
			&room.ID, &room.Name, &cover, &background, &icon, &description,
			&room.Type, &room.DisplayMode, &room.ViewMode, &password, &room.Status,
			&scheduledAt, &startedAt, &endedAt,
			&room.ViewCount, &room.LikeCount, &room.SalesAmount, &room.OrderCount,
			&room.EnablePlayback, &room.IsVisible, &room.UseRts,
			&anchorID, &anchorName, &anchorAvatar,
			&featuresJSON, &marqueeJSON, &signInJSON, &sensitiveWordsJSON,
			&urlScheme, &shortLink, &room.CreatedAt, &room.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan live room: %w", err)
		}

		// Set nullable fields
		if cover.Valid {
			room.Cover = cover.String
		}
		if background.Valid {
			room.Background = background.String
		}
		if icon.Valid {
			room.Icon = icon.String
		}
		if description.Valid {
			room.Description = description.String
		}
		if password.Valid {
			room.Password = password.String
		}
		if urlScheme.Valid {
			room.URLScheme = urlScheme.String
		}
		if shortLink.Valid {
			room.ShortLink = shortLink.String
		}
		if anchorID.Valid {
			room.AnchorID = anchorID.String
		}
		if anchorName.Valid {
			room.AnchorName = anchorName.String
		}
		if anchorAvatar.Valid {
			room.AnchorAvatar = anchorAvatar.String
		}

		room.ScheduledAt = scheduledAt
		room.StartedAt = startedAt
		room.EndedAt = endedAt

		// Parse JSON fields
		if len(featuresJSON) > 0 {
			room.Features = &models.LiveRoomFeatures{}
			json.Unmarshal(featuresJSON, room.Features)
		}
		if len(marqueeJSON) > 0 {
			room.Marquee = &models.LiveRoomMarquee{}
			json.Unmarshal(marqueeJSON, room.Marquee)
		}
		if len(signInJSON) > 0 {
			room.SignIn = &models.LiveRoomSignIn{}
			json.Unmarshal(signInJSON, room.SignIn)
		}
		if len(sensitiveWordsJSON) > 0 {
			json.Unmarshal(sensitiveWordsJSON, &room.SensitiveWords)
		}

		rooms = append(rooms, room)
	}

	return &models.RoomListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    rooms,
	}, nil
}

// UpdateStatus updates live room status
func (r *LiveRoomRepository) UpdateStatus(ctx context.Context, tenantID, id string, status models.LiveRoomStatus) error {
	schema := database.GetSchemaName(tenantID)

	updates := []string{"status = $1", "updated_at = $2"}
	args := []interface{}{status, time.Now()}
	argIndex := 3

	// Set started_at when going live
	if status == models.LiveRoomStatusLive || status == models.LiveRoomStatusPushing {
		updates = append(updates, fmt.Sprintf("started_at = COALESCE(started_at, $%d)", argIndex))
		args = append(args, time.Now())
		argIndex++
	}

	// Set ended_at when ending
	if status == models.LiveRoomStatusEnded {
		updates = append(updates, fmt.Sprintf("ended_at = $%d", argIndex))
		args = append(args, time.Now())
		argIndex++
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s.live_rooms SET %s WHERE id = $%d", schema, strings.Join(updates, ", "), argIndex)

	result, err := r.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update live room status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrLiveRoomNotFound
	}
	return nil
}

// UpdateFeatures updates live room features
// Requirements 11.6, 11.7, 11.8: Feature switches configuration
func (r *LiveRoomRepository) UpdateFeatures(ctx context.Context, tenantID, id string, features *models.LiveRoomFeatures) error {
	schema := database.GetSchemaName(tenantID)
	featuresJSON, _ := json.Marshal(features)

	query := fmt.Sprintf(`UPDATE %s.live_rooms SET features = $1, updated_at = $2 WHERE id = $3`, schema)

	result, err := r.db.Pool().Exec(ctx, query, featuresJSON, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update features: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrLiveRoomNotFound
	}
	return nil
}

// UpdateMarquee updates live room marquee settings
// Requirements 11.9: Marquee configuration
func (r *LiveRoomRepository) UpdateMarquee(ctx context.Context, tenantID, id string, marquee *models.LiveRoomMarquee) error {
	schema := database.GetSchemaName(tenantID)
	marqueeJSON, _ := json.Marshal(marquee)

	query := fmt.Sprintf(`UPDATE %s.live_rooms SET marquee = $1, updated_at = $2 WHERE id = $3`, schema)

	result, err := r.db.Pool().Exec(ctx, query, marqueeJSON, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update marquee: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrLiveRoomNotFound
	}
	return nil
}

// UpdateSignIn updates live room sign-in settings
// Requirements 11.10: Sign-in configuration
func (r *LiveRoomRepository) UpdateSignIn(ctx context.Context, tenantID, id string, signIn *models.LiveRoomSignIn) error {
	schema := database.GetSchemaName(tenantID)
	signInJSON, _ := json.Marshal(signIn)

	query := fmt.Sprintf(`UPDATE %s.live_rooms SET sign_in = $1, updated_at = $2 WHERE id = $3`, schema)

	result, err := r.db.Pool().Exec(ctx, query, signInJSON, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update sign-in: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrLiveRoomNotFound
	}
	return nil
}

// UpdateSensitiveWords updates live room sensitive words
// Requirements 11.13: Sensitive words configuration
func (r *LiveRoomRepository) UpdateSensitiveWords(ctx context.Context, tenantID, id string, words []string) error {
	schema := database.GetSchemaName(tenantID)
	wordsJSON, _ := json.Marshal(words)

	query := fmt.Sprintf(`UPDATE %s.live_rooms SET sensitive_words = $1, updated_at = $2 WHERE id = $3`, schema)

	result, err := r.db.Pool().Exec(ctx, query, wordsJSON, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update sensitive words: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrLiveRoomNotFound
	}
	return nil
}

// UpdateURLScheme updates live room URL scheme
// Requirements 33.1, 33.2: Mini program URL scheme
func (r *LiveRoomRepository) UpdateURLScheme(ctx context.Context, tenantID, id, scheme, shortLink string) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`UPDATE %s.live_rooms SET url_scheme = $1, short_link = $2, updated_at = $3 WHERE id = $4`, schema)

	result, err := r.db.Pool().Exec(ctx, query, scheme, shortLink, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update URL scheme: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrLiveRoomNotFound
	}
	return nil
}

// IncrementViewCount increments view count
func (r *LiveRoomRepository) IncrementViewCount(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.live_rooms SET view_count = view_count + 1 WHERE id = $1`, schema)

	_, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to increment view count: %w", err)
	}
	return nil
}

// IncrementLikeCount increments like count
func (r *LiveRoomRepository) IncrementLikeCount(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.live_rooms SET like_count = like_count + 1 WHERE id = $1`, schema)

	_, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to increment like count: %w", err)
	}
	return nil
}

// UpdateSalesStats updates sales statistics
func (r *LiveRoomRepository) UpdateSalesStats(ctx context.Context, tenantID, id string, amount float64, orderCount int) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`UPDATE %s.live_rooms SET sales_amount = sales_amount + $1, order_count = order_count + $2 WHERE id = $3`, schema)

	_, err := r.db.Pool().Exec(ctx, query, amount, orderCount, id)
	if err != nil {
		return fmt.Errorf("failed to update sales stats: %w", err)
	}
	return nil
}

// DecrementOnlineCount decrements online count when user leaves
func (r *LiveRoomRepository) DecrementOnlineCount(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	// Use GREATEST to prevent negative counts
	query := fmt.Sprintf(`UPDATE %s.live_rooms SET view_count = GREATEST(view_count - 1, 0) WHERE id = $1`, schema)

	_, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to decrement online count: %w", err)
	}
	return nil
}

// UserRoomStatus represents a user's status in a room
type UserRoomStatus struct {
	Status   string
	ExpireAt *time.Time
}

// GetUserStatus gets a user's status in a room (muted/banned)
func (r *LiveRoomRepository) GetUserStatus(ctx context.Context, tenantID, roomID, userID string) (*UserRoomStatus, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT status, expire_at FROM %s.room_user_statuses 
		WHERE room_id = $1 AND member_id = $2
	`, schema)

	var status UserRoomStatus
	err := r.db.Pool().QueryRow(ctx, query, roomID, userID).Scan(&status.Status, &status.ExpireAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("user status not found")
		}
		return nil, fmt.Errorf("failed to get user status: %w", err)
	}
	return &status, nil
}

// SaveDanmaku saves a danmaku to the database
func (r *LiveRoomRepository) SaveDanmaku(ctx context.Context, tenantID string, danmaku *models.Danmaku) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.danmakus (id, room_id, user_id, nickname, avatar, content, color, type, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		danmaku.ID, danmaku.RoomID, danmaku.UserID, danmaku.Nickname, danmaku.Avatar,
		danmaku.Content, danmaku.Color, danmaku.Type, danmaku.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save danmaku: %w", err)
	}
	return nil
}

// CheckWhitelist checks if a user is in the room's whitelist
func (r *LiveRoomRepository) CheckWhitelist(ctx context.Context, tenantID, roomID, userID string) (bool, error) {
	schema := database.GetSchemaName(tenantID)

	var count int
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_whitelist 
		WHERE room_id = $1 AND member_id = $2
	`, schema)

	err := r.db.Pool().QueryRow(ctx, query, roomID, userID).Scan(&count)
	if err != nil {
		// Table might not exist, treat as not whitelisted
		return false, nil
	}

	return count > 0, nil
}

// AddToWhitelist adds a user to the room's whitelist
func (r *LiveRoomRepository) AddToWhitelist(ctx context.Context, tenantID, roomID, memberID string) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		INSERT INTO %s.room_whitelist (id, room_id, member_id, created_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (room_id, member_id) DO NOTHING
	`, schema)

	id := fmt.Sprintf("%d", time.Now().UnixNano())
	_, err := r.db.Pool().Exec(ctx, query, id, roomID, memberID)
	return err
}

// RemoveFromWhitelist removes a user from the room's whitelist
func (r *LiveRoomRepository) RemoveFromWhitelist(ctx context.Context, tenantID, roomID, memberID string) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		DELETE FROM %s.room_whitelist WHERE room_id = $1 AND member_id = $2
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, roomID, memberID)
	return err
}
