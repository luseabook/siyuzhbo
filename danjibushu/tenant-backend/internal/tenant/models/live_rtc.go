package models

import "time"

// RTCSessionType represents the type of RTC session
type RTCSessionType string

const (
	RTCSessionTypeOneToOne RTCSessionType = "one_to_one"
	RTCSessionTypeMulti    RTCSessionType = "multi"
)

// RTCSessionStatus represents the status of an RTC session
type RTCSessionStatus string

const (
	RTCSessionStatusWaiting RTCSessionStatus = "waiting"
	RTCSessionStatusActive  RTCSessionStatus = "active"
	RTCSessionStatusEnded   RTCSessionStatus = "ended"
)

// RTCParticipantRole represents the role of a participant in RTC
type RTCParticipantRole string

const (
	RTCParticipantRoleAnchor RTCParticipantRole = "anchor"
	RTCParticipantRoleGuest  RTCParticipantRole = "guest"
)

// RTCParticipantStatus represents the status of a participant
type RTCParticipantStatus string

const (
	RTCParticipantStatusInvited      RTCParticipantStatus = "invited"
	RTCParticipantStatusRequesting   RTCParticipantStatus = "requesting"
	RTCParticipantStatusConnected    RTCParticipantStatus = "connected"
	RTCParticipantStatusDisconnected RTCParticipantStatus = "disconnected"
)

// RTCRequestType represents the type of RTC request
type RTCRequestType string

const (
	RTCRequestTypeApply  RTCRequestType = "apply"
	RTCRequestTypeInvite RTCRequestType = "invite"
)

// RTCRequestStatus represents the status of an RTC request
type RTCRequestStatus string

const (
	RTCRequestStatusPending   RTCRequestStatus = "pending"
	RTCRequestStatusApproved  RTCRequestStatus = "approved"
	RTCRequestStatusRejected  RTCRequestStatus = "rejected"
	RTCRequestStatusCancelled RTCRequestStatus = "cancelled"
	RTCRequestStatusExpired   RTCRequestStatus = "expired"
)

// RTCSession represents a live RTC session
// Requirements 1.1, 2.1: RTC session management
type RTCSession struct {
	ID                  string           `json:"id" gorm:"primaryKey;type:varchar(36)"`
	TenantID            string           `json:"tenant_id" gorm:"type:varchar(36);not null;index"`
	RoomID              string           `json:"room_id" gorm:"type:varchar(36);not null"`
	SessionType         RTCSessionType   `json:"session_type" gorm:"type:varchar(20);default:'one_to_one'"`
	MaxParticipants     int              `json:"max_participants" gorm:"default:2"`
	Status              RTCSessionStatus `json:"status" gorm:"type:varchar(20);default:'waiting'"`
	AnchorUserID        string           `json:"anchor_user_id" gorm:"type:varchar(36);not null"`
	AnchorStreamID      string           `json:"anchor_stream_id,omitempty" gorm:"type:varchar(100)"`
	InviteCode          string           `json:"invite_code,omitempty" gorm:"type:varchar(20);index"`
	InviteCodeExpiresAt *time.Time       `json:"invite_code_expires_at,omitempty"`
	StartedAt           *time.Time       `json:"started_at,omitempty"`
	EndedAt             *time.Time       `json:"ended_at,omitempty"`
	CreatedAt           time.Time        `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           time.Time        `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for RTCSession
func (RTCSession) TableName() string {
	return "live_rtc_sessions"
}

// RTCParticipant represents a participant in an RTC session
// Requirements 3.1, 4.1, 4.2: Participant management
type RTCParticipant struct {
	ID           string               `json:"id" gorm:"primaryKey;type:varchar(36)"`
	SessionID    string               `json:"session_id" gorm:"type:varchar(36);not null;index"`
	UserID       string               `json:"user_id" gorm:"type:varchar(36);not null;index"`
	Role         RTCParticipantRole   `json:"role" gorm:"type:varchar(20);not null"`
	StreamID     string               `json:"stream_id,omitempty" gorm:"type:varchar(100)"`
	Status       RTCParticipantStatus `json:"status" gorm:"type:varchar(20);default:'invited'"`
	VideoEnabled bool                 `json:"video_enabled" gorm:"default:true"`
	AudioEnabled bool                 `json:"audio_enabled" gorm:"default:true"`
	JoinedAt     *time.Time           `json:"joined_at,omitempty"`
	LeftAt       *time.Time           `json:"left_at,omitempty"`
	CreatedAt    time.Time            `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time            `json:"updated_at" gorm:"autoUpdateTime"`

	// Virtual fields for display (not stored in DB)
	Nickname string `json:"nickname,omitempty" gorm:"-"`
	Avatar   string `json:"avatar,omitempty" gorm:"-"`
}

// TableName returns the table name for RTCParticipant
func (RTCParticipant) TableName() string {
	return "live_rtc_participants"
}

// RTCRequest represents an RTC connection request
// Requirements 3.1, 3.2, 3.3: Request management
type RTCRequest struct {
	ID           string           `json:"id" gorm:"primaryKey;type:varchar(36)"`
	TenantID     string           `json:"tenant_id" gorm:"type:varchar(36);not null;index"`
	RoomID       string           `json:"room_id" gorm:"type:varchar(36);not null"`
	UserID       string           `json:"user_id" gorm:"type:varchar(36);not null;index"`
	RequestType  RTCRequestType   `json:"request_type" gorm:"type:varchar(20);not null"`
	InviteCode   string           `json:"invite_code,omitempty" gorm:"type:varchar(20)"`
	Status       RTCRequestStatus `json:"status" gorm:"type:varchar(20);default:'pending'"`
	ProcessedBy  string           `json:"processed_by,omitempty" gorm:"type:varchar(36)"`
	ProcessedAt  *time.Time       `json:"processed_at,omitempty"`
	RejectReason string           `json:"reject_reason,omitempty" gorm:"type:varchar(200)"`
	ExpiresAt    *time.Time       `json:"expires_at,omitempty" gorm:"index"`
	CreatedAt    time.Time        `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time        `json:"updated_at" gorm:"autoUpdateTime"`

	// Virtual fields for display (not stored in DB)
	Nickname string `json:"nickname,omitempty" gorm:"-"`
	Avatar   string `json:"avatar,omitempty" gorm:"-"`
}

// TableName returns the table name for RTCRequest
func (RTCRequest) TableName() string {
	return "live_rtc_requests"
}


// ========== Request/Response Models ==========

// EnableRTCRequest represents request to enable RTC for a room
// Requirements 1.1, 1.3, 1.4: Enable RTC with session type and max participants
type EnableRTCRequest struct {
	SessionType     RTCSessionType `json:"session_type" binding:"required,oneof=one_to_one multi"`
	MaxParticipants int            `json:"max_participants" binding:"omitempty,min=2,max=6"`
}

// InviteCodeResponse represents the response for invite code generation
// Requirements 2.1, 2.2: Invite code with expiration
type InviteCodeResponse struct {
	InviteCode string    `json:"invite_code"`
	ExpiresAt  time.Time `json:"expires_at"`
	QRCodeURL  string    `json:"qr_code_url,omitempty"`
}

// RTCStatusResponse represents the current RTC status of a room
// Requirements 1.1, 3.1, 4.4: RTC status with participants and pending requests
type RTCStatusResponse struct {
	Enabled      bool              `json:"enabled"`
	SessionID    string            `json:"session_id,omitempty"`
	SessionType  RTCSessionType    `json:"session_type,omitempty"`
	Status       RTCSessionStatus  `json:"status,omitempty"`
	Participants []*RTCParticipant `json:"participants,omitempty"`
	PendingCount int               `json:"pending_count"`
	InviteCode   string            `json:"invite_code,omitempty"`
	ExpiresAt    *time.Time        `json:"expires_at,omitempty"`
}

// RTCTokenResponse represents the RTC token for joining a session
// Requirements 3.2, 6.1: RTC credentials for connection
type RTCTokenResponse struct {
	Token     string `json:"token"`
	ChannelID string `json:"channel_id"`
	UserID    string `json:"user_id"`
	AppID     string `json:"app_id"`
	ExpiresAt int64  `json:"expires_at"`
}

// ProcessRequestRequest represents request to process an RTC request
// Requirements 3.2, 3.3: Approve or reject RTC request
type ProcessRequestRequest struct {
	Action       string `json:"action" binding:"required,oneof=approve reject"`
	RejectReason string `json:"reject_reason,omitempty"`
}

// MediaControlRequest represents request to update media state
// Requirements 7.1, 7.2: Toggle video/audio
type MediaControlRequest struct {
	VideoEnabled *bool `json:"video_enabled,omitempty"`
	AudioEnabled *bool `json:"audio_enabled,omitempty"`
}

// KickUserRequest represents request to kick a user from RTC
// Requirements 4.2: Kick user from session
type KickUserRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// MuteUserRequest represents request to mute/unmute a user
// Requirements 4.1: Mute user audio
type MuteUserRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Mute   bool   `json:"mute"`
}

// JoinByCodeRequest represents request to join RTC using invite code
// Requirements 6.1: Join by invite code
type JoinByCodeRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
}

// RTCRequestListResponse represents a list of RTC requests
// Requirements 3.1: List pending requests
type RTCRequestListResponse struct {
	Total int           `json:"total"`
	Data  []*RTCRequest `json:"data"`
}

// ApplyRTCRequest represents request to apply for RTC
// Requirements 5.1: Apply for RTC connection
type ApplyRTCRequest struct {
	// Optional message to anchor
	Message string `json:"message,omitempty"`
}

// RTCApplyResponse represents response after applying for RTC
// Requirements 5.1, 5.3: Apply response with request ID
type RTCApplyResponse struct {
	RequestID string     `json:"request_id"`
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}
