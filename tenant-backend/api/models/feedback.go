package models

import "time"

// FeedbackType represents the type of feedback
type FeedbackType string

const (
	FeedbackTypeSuggestion FeedbackType = "suggestion" // 建议
	FeedbackTypeBug        FeedbackType = "bug"        // Bug反馈
	FeedbackTypeComplaint  FeedbackType = "complaint"  // 投诉
	FeedbackTypeOther      FeedbackType = "other"      // 其他
)

// FeedbackStatus represents the status of feedback
type FeedbackStatus string

const (
	FeedbackStatusPending    FeedbackStatus = "pending"    // 待处理
	FeedbackStatusProcessing FeedbackStatus = "processing" // 处理中
	FeedbackStatusReplied    FeedbackStatus = "replied"    // 已回复
	FeedbackStatusClosed     FeedbackStatus = "closed"     // 已关闭
)

// Feedback represents a user feedback record
// Requirements 29.2, 29.3, 29.4, 29.5, 29.6: Feedback submission and management
type Feedback struct {
	ID           string         `json:"id"`
	MemberID     string         `json:"member_id"`
	Nickname     string         `json:"nickname,omitempty"`
	Avatar       string         `json:"avatar,omitempty"`
	Phone        string         `json:"phone,omitempty"`
	Type         FeedbackType   `json:"type"`
	Content      string         `json:"content"`
	Images       []string       `json:"images,omitempty"`
	Contact      string         `json:"contact,omitempty"`
	Status       FeedbackStatus `json:"status"`
	ReplyContent string         `json:"reply_content,omitempty"`
	RepliedBy    string         `json:"replied_by,omitempty"`
	RepliedAt    *time.Time     `json:"replied_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// CreateFeedbackRequest represents request to create feedback
// Requirements 29.2: Submit feedback with type, content, images
type CreateFeedbackRequest struct {
	Type    FeedbackType `json:"type" validate:"required,oneof=suggestion bug complaint other"`
	Content string       `json:"content" validate:"required,max=1000"`
	Images  []string     `json:"images" validate:"max=9"`
	Contact string       `json:"contact" validate:"max=50"`
}

// ReplyFeedbackRequest represents request to reply to feedback
// Requirements 29.6: Admin reply to feedback
type ReplyFeedbackRequest struct {
	ReplyContent string `json:"reply_content" validate:"required,max=1000"`
}

// UpdateFeedbackStatusRequest represents request to update feedback status
type UpdateFeedbackStatusRequest struct {
	Status FeedbackStatus `json:"status" validate:"required,oneof=pending processing replied closed"`
}

// FeedbackFilter represents filter options for listing feedbacks
type FeedbackFilter struct {
	MemberID string         `json:"member_id"`
	Type     FeedbackType   `json:"type"`
	Status   FeedbackStatus `json:"status"`
	Keyword  string         `json:"keyword"`
	Page     int            `json:"page"`
	PerPage  int            `json:"per_page"`
}

// FeedbackListResponse represents paginated feedback list
type FeedbackListResponse struct {
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
	Data    []*Feedback `json:"data"`
}

type FeedbackStatistics struct {
	TotalFeedbacks      int64 `json:"total_feedbacks"`
	PendingFeedbacks    int64 `json:"pending_feedbacks"`
	ProcessingFeedbacks int64 `json:"processing_feedbacks"`
	RepliedFeedbacks    int64 `json:"replied_feedbacks"`
	ClosedFeedbacks     int64 `json:"closed_feedbacks"`
	TodayFeedbacks      int64 `json:"today_feedbacks"`
	SuggestionCount     int64 `json:"suggestion_count"`
	BugCount            int64 `json:"bug_count"`
	ComplaintCount      int64 `json:"complaint_count"`
	OtherCount          int64 `json:"other_count"`
}
