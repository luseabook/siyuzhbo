package models

import "time"

// ProductReview represents a product review
type ProductReview struct {
	ID             string    `json:"id"`
	ProductID      string    `json:"product_id"`
	OrderID        string    `json:"order_id,omitempty"`
	OrderItemID    string    `json:"order_item_id,omitempty"`
	MemberID       string    `json:"member_id"`
	MemberNickname string    `json:"user_nickname,omitempty"`
	MemberAvatar   string    `json:"user_avatar,omitempty"`
	Rating         int       `json:"rating"`
	Content        string    `json:"content"`
	Images         []string  `json:"images,omitempty"`
	SpecText       string    `json:"spec_text,omitempty"`
	IsAnonymous    bool      `json:"is_anonymous"`
	ReplyContent   string    `json:"reply_content,omitempty"`
	ReplyAt        *time.Time `json:"reply_at,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ProductReviewFilter represents filter options for listing reviews
type ProductReviewFilter struct {
	ProductID string `json:"product_id"`
	MemberID  string `json:"member_id"`
	Rating    *int   `json:"rating"`
	Status    string `json:"status"`
	Page      int    `json:"page"`
	PerPage   int    `json:"per_page"`
}

// ProductReviewListResponse represents paginated review list response
type ProductReviewListResponse struct {
	Total   int64            `json:"total"`
	Page    int              `json:"page"`
	PerPage int              `json:"per_page"`
	Data    []*ProductReview `json:"data"`
}

// CreateProductReviewRequest represents request to create a review
type CreateProductReviewRequest struct {
	ProductID   string   `json:"product_id" validate:"required"`
	OrderID     string   `json:"order_id"`
	OrderItemID string   `json:"order_item_id"`
	Rating      int      `json:"rating" validate:"required,min=1,max=5"`
	Content     string   `json:"content"`
	Images      []string `json:"images"`
	SpecText    string   `json:"spec_text"`
	IsAnonymous bool     `json:"is_anonymous"`
}
