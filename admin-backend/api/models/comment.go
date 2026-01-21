package models

import "time"

// CommentStatus represents the status of a comment
type CommentStatus string

const (
	CommentStatusNormal  CommentStatus = "normal"  // Normal visible comment
	CommentStatusPinned  CommentStatus = "pinned"  // Pinned comment
	CommentStatusDeleted CommentStatus = "deleted" // Deleted comment
	CommentStatusHidden  CommentStatus = "hidden"  // Hidden by sensitive word filter
)

// UserStatus represents the status of a user in a room
type UserStatus string

const (
	UserStatusNormal UserStatus = "normal" // Normal user
	UserStatusMuted  UserStatus = "muted"  // Muted user (cannot send comments)
	UserStatusBanned UserStatus = "banned" // Banned user (cannot enter room)
)

// RoomComment represents a comment in a live room
// Requirements 12.1: Display all comments in live room
type RoomComment struct {
	ID          string        `json:"id"`
	RoomID      string        `json:"room_id"`
	MemberID    string        `json:"member_id"`
	Nickname    string        `json:"nickname,omitempty"`
	Avatar      string        `json:"avatar,omitempty"`
	Content     string        `json:"content"`
	Status      CommentStatus `json:"status"`
	IsPinned    bool          `json:"is_pinned"`
	IsOfficial  bool          `json:"is_official"` // Official reply from operator
	ParentID    string        `json:"parent_id,omitempty"` // For replies
	ReplyTo     string        `json:"reply_to,omitempty"`  // Reply to comment ID
	ReplyToName string        `json:"reply_to_name,omitempty"` // Reply to user name
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// RoomUserStatus represents a user's status in a live room
// Requirements 12.4, 12.5: Mute and ban users
type RoomUserStatus struct {
	ID        string     `json:"id"`
	RoomID    string     `json:"room_id"`
	MemberID  string     `json:"member_id"`
	Nickname  string     `json:"nickname,omitempty"`
	Avatar    string     `json:"avatar,omitempty"`
	Status    UserStatus `json:"status"`
	Reason    string     `json:"reason,omitempty"`
	ExpireAt  *time.Time `json:"expire_at,omitempty"` // For temporary mute
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// SensitiveWord represents a sensitive word for filtering
// Requirements 12.7: Sensitive word filtering
type SensitiveWord struct {
	ID        string    `json:"id"`
	Word      string    `json:"word"`
	IsGlobal  bool      `json:"is_global"` // Global or room-specific
	RoomID    string    `json:"room_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// CommentFilter represents filter options for listing comments
// Requirements 12.1: Support filtering by user ID and user type
type CommentFilter struct {
	RoomID     string `json:"room_id"`
	MemberID   string `json:"member_id"`
	Status     string `json:"status"`
	IsOfficial *bool  `json:"is_official"`
	IsPinned   *bool  `json:"is_pinned"`
	Keyword    string `json:"keyword"`
	Page       int    `json:"page"`
	PerPage    int    `json:"per_page"`
}

// CommentListResponse represents paginated comment list
type CommentListResponse struct {
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
	Data    []*RoomComment `json:"data"`
}

// CreateCommentRequest represents request to create a comment
type CreateCommentRequest struct {
	RoomID   string `json:"room_id" validate:"required"`
	Content  string `json:"content" validate:"required"`
	ParentID string `json:"parent_id,omitempty"`
	ReplyTo  string `json:"reply_to,omitempty"`
}

// ReplyCommentRequest represents request to reply to a comment
// Requirements 12.6: Reply to comments as official
type ReplyCommentRequest struct {
	Content string `json:"content" validate:"required"`
}

// PinCommentRequest represents request to pin a comment
// Requirements 12.3: Pin comment to top right corner
type PinCommentRequest struct {
	IsPinned bool `json:"is_pinned"`
}

// MuteUserRequest represents request to mute a user
// Requirements 12.4: Mute user in live room
type MuteUserRequest struct {
	MemberID string `json:"member_id" validate:"required"`
	Duration int    `json:"duration,omitempty"` // Duration in minutes, 0 for permanent
	Reason   string `json:"reason,omitempty"`
}

// BanUserRequest represents request to ban a user
// Requirements 12.5: Ban user from live room
type BanUserRequest struct {
	MemberID string `json:"member_id" validate:"required"`
	Reason   string `json:"reason,omitempty"`
}

// UserStatusFilter represents filter options for listing user statuses
type UserStatusFilter struct {
	RoomID   string     `json:"room_id"`
	MemberID string     `json:"member_id"`
	Status   UserStatus `json:"status"`
	Page     int        `json:"page"`
	PerPage  int        `json:"per_page"`
}

// UserStatusListResponse represents paginated user status list
type UserStatusListResponse struct {
	Total   int64             `json:"total"`
	Page    int               `json:"page"`
	PerPage int               `json:"per_page"`
	Data    []*RoomUserStatus `json:"data"`
}

// SensitiveWordFilter represents filter options for listing sensitive words
type SensitiveWordFilter struct {
	RoomID   string `json:"room_id"`
	IsGlobal *bool  `json:"is_global"`
	Keyword  string `json:"keyword"`
	Page     int    `json:"page"`
	PerPage  int    `json:"per_page"`
}

// SensitiveWordListResponse represents paginated sensitive word list
type SensitiveWordListResponse struct {
	Total   int64            `json:"total"`
	Page    int              `json:"page"`
	PerPage int              `json:"per_page"`
	Data    []*SensitiveWord `json:"data"`
}

// CreateSensitiveWordRequest represents request to create a sensitive word
type CreateSensitiveWordRequest struct {
	Word     string `json:"word" validate:"required"`
	IsGlobal bool   `json:"is_global"`
	RoomID   string `json:"room_id,omitempty"`
}

// BatchCreateSensitiveWordsRequest represents request to create multiple sensitive words
type BatchCreateSensitiveWordsRequest struct {
	Words    []string `json:"words" validate:"required"`
	IsGlobal bool     `json:"is_global"`
	RoomID   string   `json:"room_id,omitempty"`
}

// SensitiveWordCheckResult represents the result of sensitive word check
type SensitiveWordCheckResult struct {
	HasSensitiveWord bool     `json:"has_sensitive_word"`
	FoundWords       []string `json:"found_words,omitempty"`
	FilteredContent  string   `json:"filtered_content,omitempty"`
}
