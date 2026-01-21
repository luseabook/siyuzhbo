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

// MuteDurationType represents the duration type for global mute
type MuteDurationType string

const (
	MuteDuration10Min     MuteDurationType = "10min"
	MuteDuration30Min     MuteDurationType = "30min"
	MuteDuration1Hour     MuteDurationType = "1hour"
	MuteDuration24Hour    MuteDurationType = "24hour"
	MuteDurationPermanent MuteDurationType = "permanent"
)

// GetMuteDurationMinutes returns the duration in minutes for a given duration type
func (d MuteDurationType) GetMuteDurationMinutes() int {
	switch d {
	case MuteDuration10Min:
		return 10
	case MuteDuration30Min:
		return 30
	case MuteDuration1Hour:
		return 60
	case MuteDuration24Hour:
		return 1440
	case MuteDurationPermanent:
		return 0 // 0 means permanent
	default:
		return 0
	}
}

// UserMuteRecord represents a global mute record for a user
// Requirements 8.1, 8.2: Global mute with duration options
type UserMuteRecord struct {
	ID           string           `json:"id"`
	TenantID     string           `json:"tenant_id"`
	MemberID     string           `json:"member_id"`
	Nickname     string           `json:"nickname,omitempty"`
	Avatar       string           `json:"avatar,omitempty"`
	DurationType MuteDurationType `json:"duration_type"`
	MutedAt      time.Time        `json:"muted_at"`
	ExpiresAt    *time.Time       `json:"expires_at,omitempty"` // NULL for permanent mute
	Reason       string           `json:"reason,omitempty"`
	OperatorID   string           `json:"operator_id,omitempty"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

// IsExpired checks if the mute record has expired
func (r *UserMuteRecord) IsExpired() bool {
	if r.ExpiresAt == nil {
		return false // Permanent mute never expires
	}
	return time.Now().After(*r.ExpiresAt)
}

// GetRemainingSeconds returns the remaining seconds until mute expires
func (r *UserMuteRecord) GetRemainingSeconds() int64 {
	if r.ExpiresAt == nil {
		return -1 // -1 indicates permanent mute
	}
	remaining := time.Until(*r.ExpiresAt).Seconds()
	if remaining < 0 {
		return 0
	}
	return int64(remaining)
}

// UserBanRecord represents a global ban record for a user
// Requirements 9.1: Global ban
type UserBanRecord struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	MemberID   string    `json:"member_id"`
	Nickname   string    `json:"nickname,omitempty"`
	Avatar     string    `json:"avatar,omitempty"`
	BannedAt   time.Time `json:"banned_at"`
	Reason     string    `json:"reason,omitempty"`
	OperatorID string    `json:"operator_id,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// GlobalMuteUserRequest represents request to globally mute a user
// Requirements 8.1, 8.2: Global mute with duration options
type GlobalMuteUserRequest struct {
	MemberID     string           `json:"member_id" validate:"required"`
	DurationType MuteDurationType `json:"duration_type" validate:"required,oneof=10min 30min 1hour 24hour permanent"`
	Reason       string           `json:"reason,omitempty"`
}

// GlobalBanUserRequest represents request to globally ban a user
// Requirements 9.1: Global ban
type GlobalBanUserRequest struct {
	MemberID string `json:"member_id" validate:"required"`
	Reason   string `json:"reason,omitempty"`
}

// GlobalMuteListFilter represents filter options for listing global mute records
type GlobalMuteListFilter struct {
	TenantID string `json:"tenant_id"`
	MemberID string `json:"member_id"`
	Page     int    `json:"page"`
	PerPage  int    `json:"per_page"`
}

// GlobalMuteListResponse represents paginated global mute list
type GlobalMuteListResponse struct {
	Total   int64             `json:"total"`
	Page    int               `json:"page"`
	PerPage int               `json:"per_page"`
	Data    []*UserMuteRecord `json:"data"`
}

// GlobalBanListFilter represents filter options for listing global ban records
type GlobalBanListFilter struct {
	TenantID string `json:"tenant_id"`
	MemberID string `json:"member_id"`
	Page     int    `json:"page"`
	PerPage  int    `json:"per_page"`
}

// GlobalBanListResponse represents paginated global ban list
type GlobalBanListResponse struct {
	Total   int64            `json:"total"`
	Page    int              `json:"page"`
	PerPage int              `json:"per_page"`
	Data    []*UserBanRecord `json:"data"`
}
