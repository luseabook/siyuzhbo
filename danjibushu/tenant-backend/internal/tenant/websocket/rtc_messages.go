// Package websocket provides WebSocket message types and handlers for RTC functionality
// Requirements 9.4: Maintain message ordering for each session
package websocket

// RTC Message Types - Constants for all RTC-related WebSocket messages
// These message types are used for signaling between anchor, guests, and the server
const (
	// ========== Anchor-initiated messages ==========

	// MsgTypeRTCInvite is sent when anchor invites a user to join RTC
	MsgTypeRTCInvite = "rtc_invite"

	// MsgTypeRTCApprove is sent when anchor approves an RTC request
	// Requirements 3.2: Send RTC credentials to the viewer
	MsgTypeRTCApprove = "rtc_approve"

	// MsgTypeRTCReject is sent when anchor rejects an RTC request
	// Requirements 3.3: Notify the viewer with the rejection status
	MsgTypeRTCReject = "rtc_reject"

	// MsgTypeRTCKick is sent when anchor kicks a user from RTC
	// Requirements 4.2: Notify them of the removal
	MsgTypeRTCKick = "rtc_kick"

	// MsgTypeRTCMute is sent when anchor mutes/unmutes a user
	// Requirements 4.1: Disable the guest's audio stream
	MsgTypeRTCMute = "rtc_mute"

	// MsgTypeRTCEnd is sent when anchor ends all RTC connections
	// Requirements 4.3: Disconnect all guests and close the session
	MsgTypeRTCEnd = "rtc_end"

	// ========== Guest-initiated messages ==========

	// MsgTypeRTCApply is sent when a viewer applies for RTC
	// Requirements 3.1: Submit request to anchor
	MsgTypeRTCApply = "rtc_apply"

	// MsgTypeRTCCancel is sent when a viewer cancels their RTC request
	MsgTypeRTCCancel = "rtc_cancel"

	// MsgTypeRTCLeave is sent when a guest leaves RTC
	// Requirements 7.3: Disconnect cleanly and return to viewer mode
	MsgTypeRTCLeave = "rtc_leave"

	// MsgTypeRTCMediaControl is sent when a participant changes their media state
	// Requirements 7.1, 7.2: Toggle video/audio streams
	MsgTypeRTCMediaControl = "rtc_media_control"

	// ========== Server broadcast messages ==========

	// MsgTypeRTCUserJoined is broadcast when a user joins RTC
	// Requirements 8.3: Display video as picture-in-picture overlays
	MsgTypeRTCUserJoined = "rtc_user_joined"

	// MsgTypeRTCUserLeft is broadcast when a user leaves RTC
	// Requirements 8.3: Remove video overlay
	MsgTypeRTCUserLeft = "rtc_user_left"

	// MsgTypeRTCStatusChange is broadcast when RTC status changes
	// Requirements 4.4: Update participant list in real-time
	MsgTypeRTCStatusChange = "rtc_status_change"

	// MsgTypeRTCNewRequest is sent to anchor when a new RTC request arrives
	// Requirements 3.1: Send notification to anchor
	MsgTypeRTCNewRequest = "rtc_new_request"

	// MsgTypeRTCRequestExpired is sent when an RTC request expires
	// Requirements 3.4: Auto-expire requests after 60 seconds
	MsgTypeRTCRequestExpired = "rtc_request_expired"
)

// RTCApplyMessage represents an RTC apply request from a viewer
// Requirements 3.1: Viewer submits RTC request
type RTCApplyMessage struct {
	RoomID string `json:"room_id"`
	UserID string `json:"user_id"`
}

// RTCCancelMessage represents an RTC cancel request from a viewer
type RTCCancelMessage struct {
	RoomID    string `json:"room_id"`
	UserID    string `json:"user_id"`
	RequestID string `json:"request_id,omitempty"`
}

// RTCLeaveMessage represents an RTC leave request from a guest
// Requirements 7.3: Guest leaves RTC
type RTCLeaveMessage struct {
	RoomID    string `json:"room_id"`
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
}

// RTCMediaControlMessage represents a media control request
// Requirements 7.1, 7.2: Toggle video/audio
type RTCMediaControlMessage struct {
	RoomID       string `json:"room_id"`
	UserID       string `json:"user_id"`
	SessionID    string `json:"session_id"`
	VideoEnabled *bool  `json:"video_enabled,omitempty"`
	AudioEnabled *bool  `json:"audio_enabled,omitempty"`
}

// RTCApproveData represents the data sent when approving an RTC request
// Requirements 3.2: Send RTC credentials
type RTCApproveData struct {
	RequestID string `json:"request_id"`
	RoomID    string `json:"room_id"`
	SessionID string `json:"session_id"`
	Token     string `json:"token,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	AppID     string `json:"app_id,omitempty"`
	ExpiresAt int64  `json:"expires_at,omitempty"`
}

// RTCRejectData represents the data sent when rejecting an RTC request
// Requirements 3.3: Notify viewer with rejection status
type RTCRejectData struct {
	RequestID    string `json:"request_id"`
	RoomID       string `json:"room_id"`
	RejectReason string `json:"reject_reason,omitempty"`
}

// RTCKickData represents the data sent when kicking a user
// Requirements 4.2: Notify user of removal
type RTCKickData struct {
	RoomID    string `json:"room_id"`
	SessionID string `json:"session_id"`
	Reason    string `json:"reason"`
}

// RTCEndData represents the data sent when ending RTC
// Requirements 4.3: End all connections
type RTCEndData struct {
	SessionID string `json:"session_id"`
	Reason    string `json:"reason"`
}

// RTCUserJoinedData represents the data broadcast when a user joins RTC
// Requirements 8.3: Display user video
type RTCUserJoinedData struct {
	UserID       string `json:"user_id"`
	Nickname     string `json:"nickname,omitempty"`
	Avatar       string `json:"avatar,omitempty"`
	SessionID    string `json:"session_id"`
	VideoEnabled bool   `json:"video_enabled"`
	AudioEnabled bool   `json:"audio_enabled"`
	JoinedBy     string `json:"joined_by,omitempty"` // "apply", "invite_code"
}

// RTCUserLeftData represents the data broadcast when a user leaves RTC
// Requirements 8.3: Remove video overlay
type RTCUserLeftData struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
	Reason    string `json:"reason"` // "user_left", "kicked", "disconnected"
}

// RTCStatusChangeData represents the data broadcast when RTC status changes
// Requirements 4.4: Update participant list in real-time
type RTCStatusChangeData struct {
	UserID       string `json:"user_id,omitempty"`
	SessionID    string `json:"session_id,omitempty"`
	Enabled      *bool  `json:"enabled,omitempty"`
	Status       string `json:"status,omitempty"`
	SessionType  string `json:"session_type,omitempty"`
	VideoEnabled *bool  `json:"video_enabled,omitempty"`
	AudioEnabled *bool  `json:"audio_enabled,omitempty"`
	ChangedBy    string `json:"changed_by,omitempty"` // "self", "anchor"
}

// RTCNewRequestData represents the data sent to anchor for new RTC request
// Requirements 3.1: Notify anchor of new request
type RTCNewRequestData struct {
	RequestID string `json:"request_id"`
	UserID    string `json:"user_id"`
	Nickname  string `json:"nickname,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	RoomID    string `json:"room_id"`
	ExpiresAt int64  `json:"expires_at"`
}
