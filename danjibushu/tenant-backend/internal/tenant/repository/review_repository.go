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
	ErrReviewNotFound = errors.New("review not found")
)

// ReviewRepository handles product review database operations
type ReviewRepository struct {
	db *database.PostgresPool
}

// NewReviewRepository creates a new ReviewRepository
func NewReviewRepository(db *database.PostgresPool) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// Create creates a new product review
func (r *ReviewRepository) Create(ctx context.Context, tenantID string, review *models.ProductReview) error {
	if review.ID == "" {
		review.ID = uuid.New().String()
	}
	review.CreatedAt = time.Now()
	review.UpdatedAt = time.Now()
	if review.Status == "" {
		review.Status = "approved"
	}

	schema := database.GetSchemaName(tenantID)
	imagesJSON, _ := json.Marshal(review.Images)

	query := fmt.Sprintf(`
		INSERT INTO %s.product_reviews (
			id, product_id, order_id, order_item_id, member_id, 
			member_nickname, member_avatar, rating, content, images,
			spec_text, is_anonymous, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query,
		review.ID, review.ProductID, nullString(review.OrderID), nullString(review.OrderItemID), review.MemberID,
		review.MemberNickname, review.MemberAvatar, review.Rating, review.Content, imagesJSON,
		review.SpecText, review.IsAnonymous, review.Status, review.CreatedAt, review.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create review: %w", err)
	}
	return nil
}

// GetByID gets a review by ID
func (r *ReviewRepository) GetByID(ctx context.Context, tenantID, id string) (*models.ProductReview, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, product_id, order_id, order_item_id, member_id,
			   member_nickname, member_avatar, rating, content, images,
			   spec_text, is_anonymous, reply_content, reply_at, status, created_at, updated_at
		FROM %s.product_reviews WHERE id = $1
	`, schema)

	review := &models.ProductReview{}
	var orderID, orderItemID, memberNickname, memberAvatar, replyContent, specText sql.NullString
	var replyAt sql.NullTime
	var imagesJSON []byte

	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&review.ID, &review.ProductID, &orderID, &orderItemID, &review.MemberID,
		&memberNickname, &memberAvatar, &review.Rating, &review.Content, &imagesJSON,
		&specText, &review.IsAnonymous, &replyContent, &replyAt, &review.Status, &review.CreatedAt, &review.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReviewNotFound
		}
		return nil, fmt.Errorf("failed to get review: %w", err)
	}

	if orderID.Valid {
		review.OrderID = orderID.String
	}
	if orderItemID.Valid {
		review.OrderItemID = orderItemID.String
	}
	if memberNickname.Valid {
		review.MemberNickname = memberNickname.String
	}
	if memberAvatar.Valid {
		review.MemberAvatar = memberAvatar.String
	}
	if specText.Valid {
		review.SpecText = specText.String
	}
	if replyContent.Valid {
		review.ReplyContent = replyContent.String
	}
	if replyAt.Valid {
		review.ReplyAt = &replyAt.Time
	}
	if len(imagesJSON) > 0 {
		json.Unmarshal(imagesJSON, &review.Images)
	}

	return review, nil
}

// ListByProduct lists reviews for a product
func (r *ReviewRepository) ListByProduct(ctx context.Context, tenantID string, filter *models.ProductReviewFilter) (*models.ProductReviewListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{"product_id = $1", "status = 'approved'"}
	args := []interface{}{filter.ProductID}
	argIndex := 2

	if filter.Rating != nil {
		conditions = append(conditions, fmt.Sprintf("rating = $%d", argIndex))
		args = append(args, *filter.Rating)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.product_reviews %s`, schema, whereClause)
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count reviews: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, product_id, order_id, order_item_id, member_id,
			   member_nickname, member_avatar, rating, content, images,
			   spec_text, is_anonymous, reply_content, reply_at, status, created_at, updated_at
		FROM %s.product_reviews
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list reviews: %w", err)
	}
	defer rows.Close()

	reviews := []*models.ProductReview{}
	for rows.Next() {
		review := &models.ProductReview{}
		var orderID, orderItemID, memberNickname, memberAvatar, replyContent, specText sql.NullString
		var replyAt sql.NullTime
		var imagesJSON []byte

		err := rows.Scan(
			&review.ID, &review.ProductID, &orderID, &orderItemID, &review.MemberID,
			&memberNickname, &memberAvatar, &review.Rating, &review.Content, &imagesJSON,
			&specText, &review.IsAnonymous, &replyContent, &replyAt, &review.Status, &review.CreatedAt, &review.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan review: %w", err)
		}

		if orderID.Valid {
			review.OrderID = orderID.String
		}
		if orderItemID.Valid {
			review.OrderItemID = orderItemID.String
		}
		if memberNickname.Valid && !review.IsAnonymous {
			review.MemberNickname = memberNickname.String
		} else if review.IsAnonymous {
			review.MemberNickname = "匿名用户"
		}
		if memberAvatar.Valid && !review.IsAnonymous {
			review.MemberAvatar = memberAvatar.String
		}
		if specText.Valid {
			review.SpecText = specText.String
		}
		if replyContent.Valid {
			review.ReplyContent = replyContent.String
		}
		if replyAt.Valid {
			review.ReplyAt = &replyAt.Time
		}
		if len(imagesJSON) > 0 {
			json.Unmarshal(imagesJSON, &review.Images)
		}

		reviews = append(reviews, review)
	}

	return &models.ProductReviewListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    reviews,
	}, nil
}
