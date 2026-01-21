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
	ErrCommentNotFound    = errors.New("comment not found")
	ErrUserStatusNotFound = errors.New("user status not found")
	ErrSensitiveWordNotFound = errors.New("sensitive word not found")
)

// CommentRepository handles comment database operations
type CommentRepository struct {
	db *database.PostgresPool
}

// NewCommentRepository creates a new CommentRepository
func NewCommentRepository(db *database.PostgresPool) *CommentRepository {
	return &CommentRepository{db: db}
}

// CreateComment creates a new comment
// Requirements 12.1: Create comment in live room
func (r *CommentRepository) CreateComment(ctx context.Context, tenantID string, comment *models.RoomComment) error {
	if comment.ID == "" {
		comment.ID = uuid.New().String()
	}
	comment.CreatedAt = time.Now()
	comment.UpdatedAt = time.Now()
	if comment.Status == "" {
		comment.Status = models.CommentStatusNormal
	}

	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.room_comments (
			id, room_id, member_id, nickname, avatar, content, status,
			is_pinned, is_official, parent_id, reply_to, reply_to_name,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		comment.ID, comment.RoomID, comment.MemberID, comment.Nickname, comment.Avatar,
		comment.Content, comment.Status, comment.IsPinned, comment.IsOfficial,
		nullStringComment(comment.ParentID), nullStringComment(comment.ReplyTo), nullStringComment(comment.ReplyToName),
		comment.CreatedAt, comment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create comment: %w", err)
	}
	return nil
}

// GetCommentByID gets a comment by ID
func (r *CommentRepository) GetCommentByID(ctx context.Context, tenantID, id string) (*models.RoomComment, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, room_id, member_id, nickname, avatar, content, status,
			   is_pinned, is_official, parent_id, reply_to, reply_to_name,
			   created_at, updated_at
		FROM %s.room_comments WHERE id = $1
	`, schema)

	comment := &models.RoomComment{}
	var nickname, avatar, parentID, replyTo, replyToName sql.NullString

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&comment.ID, &comment.RoomID, &comment.MemberID, &nickname, &avatar,
		&comment.Content, &comment.Status, &comment.IsPinned, &comment.IsOfficial,
		&parentID, &replyTo, &replyToName, &comment.CreatedAt, &comment.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCommentNotFound
		}
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}

	if nickname.Valid {
		comment.Nickname = nickname.String
	}
	if avatar.Valid {
		comment.Avatar = avatar.String
	}
	if parentID.Valid {
		comment.ParentID = parentID.String
	}
	if replyTo.Valid {
		comment.ReplyTo = replyTo.String
	}
	if replyToName.Valid {
		comment.ReplyToName = replyToName.String
	}

	return comment, nil
}

// ListComments lists comments with pagination and filtering
// Requirements 12.1: Display all comments, support filtering by user ID and type
func (r *CommentRepository) ListComments(ctx context.Context, tenantID string, filter *models.CommentFilter) (*models.CommentListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.RoomID != "" {
		conditions = append(conditions, fmt.Sprintf("room_id = $%d", argIndex))
		args = append(args, filter.RoomID)
		argIndex++
	}
	if filter.MemberID != "" {
		conditions = append(conditions, fmt.Sprintf("member_id = $%d", argIndex))
		args = append(args, filter.MemberID)
		argIndex++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	} else {
		// By default, exclude deleted comments
		conditions = append(conditions, fmt.Sprintf("status != $%d", argIndex))
		args = append(args, models.CommentStatusDeleted)
		argIndex++
	}
	if filter.IsOfficial != nil {
		conditions = append(conditions, fmt.Sprintf("is_official = $%d", argIndex))
		args = append(args, *filter.IsOfficial)
		argIndex++
	}
	if filter.IsPinned != nil {
		conditions = append(conditions, fmt.Sprintf("is_pinned = $%d", argIndex))
		args = append(args, *filter.IsPinned)
		argIndex++
	}
	if filter.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("content ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.room_comments %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count comments: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, room_id, member_id, nickname, avatar, content, status,
			   is_pinned, is_official, parent_id, reply_to, reply_to_name,
			   created_at, updated_at
		FROM %s.room_comments %s
		ORDER BY is_pinned DESC, created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}
	defer rows.Close()

	comments := []*models.RoomComment{}
	for rows.Next() {
		comment := &models.RoomComment{}
		var nickname, avatar, parentID, replyTo, replyToName sql.NullString

		err := rows.Scan(
			&comment.ID, &comment.RoomID, &comment.MemberID, &nickname, &avatar,
			&comment.Content, &comment.Status, &comment.IsPinned, &comment.IsOfficial,
			&parentID, &replyTo, &replyToName, &comment.CreatedAt, &comment.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}

		if nickname.Valid {
			comment.Nickname = nickname.String
		}
		if avatar.Valid {
			comment.Avatar = avatar.String
		}
		if parentID.Valid {
			comment.ParentID = parentID.String
		}
		if replyTo.Valid {
			comment.ReplyTo = replyTo.String
		}
		if replyToName.Valid {
			comment.ReplyToName = replyToName.String
		}

		comments = append(comments, comment)
	}

	return &models.CommentListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    comments,
	}, nil
}

// DeleteComment soft deletes a comment
// Requirements 12.2: Delete comment from live room
func (r *CommentRepository) DeleteComment(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.room_comments SET status = $1, updated_at = $2 WHERE id = $3
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, models.CommentStatusDeleted, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrCommentNotFound
	}
	return nil
}

// PinComment pins or unpins a comment
// Requirements 12.3: Pin comment to top right corner
func (r *CommentRepository) PinComment(ctx context.Context, tenantID, id string, isPinned bool) error {
	schema := database.GetSchemaName(tenantID)
	
	status := models.CommentStatusNormal
	if isPinned {
		status = models.CommentStatusPinned
	}
	
	query := fmt.Sprintf(`
		UPDATE %s.room_comments SET is_pinned = $1, status = $2, updated_at = $3 WHERE id = $4
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, isPinned, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to pin comment: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrCommentNotFound
	}
	return nil
}

// GetPinnedComment gets the pinned comment for a room
func (r *CommentRepository) GetPinnedComment(ctx context.Context, tenantID, roomID string) (*models.RoomComment, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, room_id, member_id, nickname, avatar, content, status,
			   is_pinned, is_official, parent_id, reply_to, reply_to_name,
			   created_at, updated_at
		FROM %s.room_comments WHERE room_id = $1 AND is_pinned = true
		ORDER BY updated_at DESC LIMIT 1
	`, schema)

	comment := &models.RoomComment{}
	var nickname, avatar, parentID, replyTo, replyToName sql.NullString

	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(
		&comment.ID, &comment.RoomID, &comment.MemberID, &nickname, &avatar,
		&comment.Content, &comment.Status, &comment.IsPinned, &comment.IsOfficial,
		&parentID, &replyTo, &replyToName, &comment.CreatedAt, &comment.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // No pinned comment
		}
		return nil, fmt.Errorf("failed to get pinned comment: %w", err)
	}

	if nickname.Valid {
		comment.Nickname = nickname.String
	}
	if avatar.Valid {
		comment.Avatar = avatar.String
	}
	if parentID.Valid {
		comment.ParentID = parentID.String
	}
	if replyTo.Valid {
		comment.ReplyTo = replyTo.String
	}
	if replyToName.Valid {
		comment.ReplyToName = replyToName.String
	}

	return comment, nil
}

// ========== User Status Operations ==========

// CreateOrUpdateUserStatus creates or updates a user's status in a room
// Requirements 12.4, 12.5: Mute and ban users
func (r *CommentRepository) CreateOrUpdateUserStatus(ctx context.Context, tenantID string, status *models.RoomUserStatus) error {
	schema := database.GetSchemaName(tenantID)
	
	// Check if status already exists
	existingQuery := fmt.Sprintf(`
		SELECT id FROM %s.room_user_statuses WHERE room_id = $1 AND member_id = $2
	`, schema)
	
	var existingID string
	err := r.db.Pool().QueryRow(ctx, existingQuery, status.RoomID, status.MemberID).Scan(&existingID)
	
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("failed to check existing status: %w", err)
	}

	if existingID != "" {
		// Update existing
		updateQuery := fmt.Sprintf(`
			UPDATE %s.room_user_statuses 
			SET status = $1, reason = $2, expire_at = $3, updated_at = $4
			WHERE id = $5
		`, schema)
		_, err = r.db.Pool().Exec(ctx, updateQuery, status.Status, status.Reason, status.ExpireAt, time.Now(), existingID)
		if err != nil {
			return fmt.Errorf("failed to update user status: %w", err)
		}
		status.ID = existingID
	} else {
		// Create new
		if status.ID == "" {
			status.ID = uuid.New().String()
		}
		status.CreatedAt = time.Now()
		status.UpdatedAt = time.Now()

		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.room_user_statuses (
				id, room_id, member_id, nickname, avatar, status, reason, expire_at, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`, schema)
		_, err = r.db.Pool().Exec(ctx, insertQuery,
			status.ID, status.RoomID, status.MemberID, status.Nickname, status.Avatar,
			status.Status, status.Reason, status.ExpireAt, status.CreatedAt, status.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("failed to create user status: %w", err)
		}
	}
	return nil
}

// GetUserStatus gets a user's status in a room
func (r *CommentRepository) GetUserStatus(ctx context.Context, tenantID, roomID, memberID string) (*models.RoomUserStatus, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, room_id, member_id, nickname, avatar, status, reason, expire_at, created_at, updated_at
		FROM %s.room_user_statuses WHERE room_id = $1 AND member_id = $2
	`, schema)

	status := &models.RoomUserStatus{}
	var nickname, avatar, reason sql.NullString
	var expireAt *time.Time

	err := r.db.Pool().QueryRow(ctx, query, roomID, memberID).Scan(
		&status.ID, &status.RoomID, &status.MemberID, &nickname, &avatar,
		&status.Status, &reason, &expireAt, &status.CreatedAt, &status.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // No status means normal user
		}
		return nil, fmt.Errorf("failed to get user status: %w", err)
	}

	if nickname.Valid {
		status.Nickname = nickname.String
	}
	if avatar.Valid {
		status.Avatar = avatar.String
	}
	if reason.Valid {
		status.Reason = reason.String
	}
	status.ExpireAt = expireAt

	return status, nil
}

// ListUserStatuses lists user statuses with pagination
func (r *CommentRepository) ListUserStatuses(ctx context.Context, tenantID string, filter *models.UserStatusFilter) (*models.UserStatusListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.RoomID != "" {
		conditions = append(conditions, fmt.Sprintf("room_id = $%d", argIndex))
		args = append(args, filter.RoomID)
		argIndex++
	}
	if filter.MemberID != "" {
		conditions = append(conditions, fmt.Sprintf("member_id = $%d", argIndex))
		args = append(args, filter.MemberID)
		argIndex++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.room_user_statuses %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count user statuses: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, room_id, member_id, nickname, avatar, status, reason, expire_at, created_at, updated_at
		FROM %s.room_user_statuses %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list user statuses: %w", err)
	}
	defer rows.Close()

	statuses := []*models.RoomUserStatus{}
	for rows.Next() {
		status := &models.RoomUserStatus{}
		var nickname, avatar, reason sql.NullString
		var expireAt *time.Time

		err := rows.Scan(
			&status.ID, &status.RoomID, &status.MemberID, &nickname, &avatar,
			&status.Status, &reason, &expireAt, &status.CreatedAt, &status.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user status: %w", err)
		}

		if nickname.Valid {
			status.Nickname = nickname.String
		}
		if avatar.Valid {
			status.Avatar = avatar.String
		}
		if reason.Valid {
			status.Reason = reason.String
		}
		status.ExpireAt = expireAt

		statuses = append(statuses, status)
	}

	return &models.UserStatusListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    statuses,
	}, nil
}

// RemoveUserStatus removes a user's status (unmute/unban)
func (r *CommentRepository) RemoveUserStatus(ctx context.Context, tenantID, roomID, memberID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		DELETE FROM %s.room_user_statuses WHERE room_id = $1 AND member_id = $2
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, roomID, memberID)
	if err != nil {
		return fmt.Errorf("failed to remove user status: %w", err)
	}
	return nil
}

// ========== Sensitive Word Operations ==========

// CreateSensitiveWord creates a new sensitive word
// Requirements 12.7: Sensitive word filtering
func (r *CommentRepository) CreateSensitiveWord(ctx context.Context, tenantID string, word *models.SensitiveWord) error {
	if word.ID == "" {
		word.ID = uuid.New().String()
	}
	word.CreatedAt = time.Now()

	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.sensitive_words (id, word, is_global, room_id, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (word, COALESCE(room_id, '')) DO NOTHING
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, word.ID, word.Word, word.IsGlobal, nullStringComment(word.RoomID), word.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create sensitive word: %w", err)
	}
	return nil
}

// ListSensitiveWords lists sensitive words with pagination
func (r *CommentRepository) ListSensitiveWords(ctx context.Context, tenantID string, filter *models.SensitiveWordFilter) (*models.SensitiveWordListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.RoomID != "" {
		conditions = append(conditions, fmt.Sprintf("(room_id = $%d OR is_global = true)", argIndex))
		args = append(args, filter.RoomID)
		argIndex++
	}
	if filter.IsGlobal != nil {
		conditions = append(conditions, fmt.Sprintf("is_global = $%d", argIndex))
		args = append(args, *filter.IsGlobal)
		argIndex++
	}
	if filter.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("word ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.sensitive_words %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count sensitive words: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, word, is_global, room_id, created_at
		FROM %s.sensitive_words %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list sensitive words: %w", err)
	}
	defer rows.Close()

	words := []*models.SensitiveWord{}
	for rows.Next() {
		word := &models.SensitiveWord{}
		var roomID sql.NullString

		err := rows.Scan(&word.ID, &word.Word, &word.IsGlobal, &roomID, &word.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan sensitive word: %w", err)
		}

		if roomID.Valid {
			word.RoomID = roomID.String
		}

		words = append(words, word)
	}

	return &models.SensitiveWordListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    words,
	}, nil
}

// GetAllSensitiveWords gets all sensitive words for a room (including global)
func (r *CommentRepository) GetAllSensitiveWords(ctx context.Context, tenantID, roomID string) ([]string, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT word FROM %s.sensitive_words 
		WHERE is_global = true OR room_id = $1
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get sensitive words: %w", err)
	}
	defer rows.Close()

	words := []string{}
	for rows.Next() {
		var word string
		if err := rows.Scan(&word); err != nil {
			return nil, fmt.Errorf("failed to scan word: %w", err)
		}
		words = append(words, word)
	}

	return words, nil
}

// DeleteSensitiveWord deletes a sensitive word
func (r *CommentRepository) DeleteSensitiveWord(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.sensitive_words WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete sensitive word: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrSensitiveWordNotFound
	}
	return nil
}

// nullStringComment converts empty string to NULL for database operations
func nullStringComment(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
