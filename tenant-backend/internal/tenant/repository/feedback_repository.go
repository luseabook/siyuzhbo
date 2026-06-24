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
)

var (
	ErrFeedbackNotFound = errors.New("feedback not found")
)

// FeedbackRepository handles feedback database operations
type FeedbackRepository struct {
	db *database.PostgresPool
}

// NewFeedbackRepository creates a new FeedbackRepository
func NewFeedbackRepository(db *database.PostgresPool) *FeedbackRepository {
	return &FeedbackRepository{db: db}
}

// CreateFeedback creates a new feedback record
// Requirements 29.2, 29.3: Create feedback with user info, type, content, images
func (r *FeedbackRepository) CreateFeedback(ctx context.Context, tenantID string, feedback *models.Feedback) error {
	if feedback.ID == "" {
		feedback.ID = uuid.New().String()
	}
	feedback.CreatedAt = time.Now()
	feedback.UpdatedAt = time.Now()
	if feedback.Status == "" {
		feedback.Status = models.FeedbackStatusPending
	}

	schema := database.GetSchemaName(tenantID)

	// Convert images to JSON
	imagesJSON, err := json.Marshal(feedback.Images)
	if err != nil {
		return fmt.Errorf("failed to marshal images: %w", err)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.feedbacks (
			id, member_id, nickname, avatar, phone, type, content, images, contact,
			status, reply_content, replied_by, replied_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, schema)

	_, err = r.db.Pool().Exec(ctx, query,
		feedback.ID, feedback.MemberID, nullString(feedback.Nickname), nullString(feedback.Avatar),
		nullString(feedback.Phone), feedback.Type, feedback.Content, imagesJSON, nullString(feedback.Contact),
		feedback.Status, nullString(feedback.ReplyContent), nullString(feedback.RepliedBy),
		feedback.RepliedAt, feedback.CreatedAt, feedback.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create feedback: %w", err)
	}
	return nil
}

// GetFeedbackByID gets a feedback by ID
// Requirements 29.5: View feedback detail
func (r *FeedbackRepository) GetFeedbackByID(ctx context.Context, tenantID, id string) (*models.Feedback, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, member_id, nickname, avatar, phone, type, content, images, contact,
			   status, reply_content, replied_by, replied_at, created_at, updated_at
		FROM %s.feedbacks WHERE id = $1
	`, schema)

	feedback := &models.Feedback{}
	var nickname, avatar, phone, contact, replyContent, repliedBy sql.NullString
	var repliedAt *time.Time
	var imagesJSON []byte

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&feedback.ID, &feedback.MemberID, &nickname, &avatar, &phone,
		&feedback.Type, &feedback.Content, &imagesJSON, &contact,
		&feedback.Status, &replyContent, &repliedBy, &repliedAt,
		&feedback.CreatedAt, &feedback.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrFeedbackNotFound
		}
		return nil, fmt.Errorf("failed to get feedback: %w", err)
	}

	// Parse nullable fields
	if nickname.Valid {
		feedback.Nickname = nickname.String
	}
	if avatar.Valid {
		feedback.Avatar = avatar.String
	}
	if phone.Valid {
		feedback.Phone = phone.String
	}
	if contact.Valid {
		feedback.Contact = contact.String
	}
	if replyContent.Valid {
		feedback.ReplyContent = replyContent.String
	}
	if repliedBy.Valid {
		feedback.RepliedBy = repliedBy.String
	}
	feedback.RepliedAt = repliedAt

	// Parse images JSON
	if len(imagesJSON) > 0 {
		if err := json.Unmarshal(imagesJSON, &feedback.Images); err != nil {
			feedback.Images = []string{}
		}
	}

	return feedback, nil
}

// ListFeedbacks lists feedbacks with pagination and filtering
// Requirements 29.4: View feedback list with status
func (r *FeedbackRepository) ListFeedbacks(ctx context.Context, tenantID string, filter *models.FeedbackFilter) (*models.FeedbackListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	conditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.MemberID != "" {
		conditions = append(conditions, fmt.Sprintf("member_id = $%d", argIndex))
		args = append(args, filter.MemberID)
		argIndex++
	}
	if filter.Type != "" {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, filter.Type)
		argIndex++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, filter.Status)
		argIndex++
	}
	if filter.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("content ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.feedbacks %s", schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count feedbacks: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, member_id, nickname, avatar, phone, type, content, images, contact,
			   status, reply_content, replied_by, replied_at, created_at, updated_at
		FROM %s.feedbacks %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list feedbacks: %w", err)
	}
	defer rows.Close()

	feedbacks := []*models.Feedback{}
	for rows.Next() {
		feedback := &models.Feedback{}
		var nickname, avatar, phone, contact, replyContent, repliedBy sql.NullString
		var repliedAt *time.Time
		var imagesJSON []byte

		err := rows.Scan(
			&feedback.ID, &feedback.MemberID, &nickname, &avatar, &phone,
			&feedback.Type, &feedback.Content, &imagesJSON, &contact,
			&feedback.Status, &replyContent, &repliedBy, &repliedAt,
			&feedback.CreatedAt, &feedback.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan feedback: %w", err)
		}

		// Parse nullable fields
		if nickname.Valid {
			feedback.Nickname = nickname.String
		}
		if avatar.Valid {
			feedback.Avatar = avatar.String
		}
		if phone.Valid {
			feedback.Phone = phone.String
		}
		if contact.Valid {
			feedback.Contact = contact.String
		}
		if replyContent.Valid {
			feedback.ReplyContent = replyContent.String
		}
		if repliedBy.Valid {
			feedback.RepliedBy = repliedBy.String
		}
		feedback.RepliedAt = repliedAt

		// Parse images JSON
		if len(imagesJSON) > 0 {
			if err := json.Unmarshal(imagesJSON, &feedback.Images); err != nil {
				feedback.Images = []string{}
			}
		}

		feedbacks = append(feedbacks, feedback)
	}

	return &models.FeedbackListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    feedbacks,
	}, nil
}

// UpdateFeedbackStatus updates feedback status
func (r *FeedbackRepository) UpdateFeedbackStatus(ctx context.Context, tenantID, id string, status models.FeedbackStatus) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.feedbacks SET status = $1, updated_at = $2 WHERE id = $3
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update feedback status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrFeedbackNotFound
	}
	return nil
}

// ReplyFeedback adds a reply to feedback
// Requirements 29.6: Admin reply to feedback
func (r *FeedbackRepository) ReplyFeedback(ctx context.Context, tenantID, id, replyContent, repliedBy string) error {
	schema := database.GetSchemaName(tenantID)
	now := time.Now()
	query := fmt.Sprintf(`
		UPDATE %s.feedbacks 
		SET reply_content = $1, replied_by = $2, replied_at = $3, status = $4, updated_at = $5 
		WHERE id = $6
	`, schema)

	result, err := r.db.Pool().Exec(ctx, query, replyContent, repliedBy, now, models.FeedbackStatusReplied, now, id)
	if err != nil {
		return fmt.Errorf("failed to reply feedback: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrFeedbackNotFound
	}
	return nil
}

// DeleteFeedback deletes a feedback
func (r *FeedbackRepository) DeleteFeedback(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.feedbacks WHERE id = $1`, schema)

	result, err := r.db.Pool().Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete feedback: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrFeedbackNotFound
	}
	return nil
}

func (r *FeedbackRepository) GetStatistics(ctx context.Context, tenantID string) (*models.FeedbackStatistics, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT
			COUNT(*) AS total_feedbacks,
			COUNT(*) FILTER (WHERE status = 'pending') AS pending_feedbacks,
			COUNT(*) FILTER (WHERE status = 'processing') AS processing_feedbacks,
			COUNT(*) FILTER (WHERE status = 'replied') AS replied_feedbacks,
			COUNT(*) FILTER (WHERE status = 'closed') AS closed_feedbacks,
			COUNT(*) FILTER (WHERE created_at >= CURRENT_DATE) AS today_feedbacks,
			COUNT(*) FILTER (WHERE type = 'suggestion') AS suggestion_count,
			COUNT(*) FILTER (WHERE type = 'bug') AS bug_count,
			COUNT(*) FILTER (WHERE type = 'complaint') AS complaint_count,
			COUNT(*) FILTER (WHERE type = 'other') AS other_count
		FROM %s.feedbacks
	`, schema)

	stats := &models.FeedbackStatistics{}
	if err := r.db.Pool().QueryRow(ctx, query).Scan(
		&stats.TotalFeedbacks,
		&stats.PendingFeedbacks,
		&stats.ProcessingFeedbacks,
		&stats.RepliedFeedbacks,
		&stats.ClosedFeedbacks,
		&stats.TodayFeedbacks,
		&stats.SuggestionCount,
		&stats.BugCount,
		&stats.ComplaintCount,
		&stats.OtherCount,
	); err != nil {
		return nil, fmt.Errorf("failed to get feedback statistics: %w", err)
	}

	return stats, nil
}
