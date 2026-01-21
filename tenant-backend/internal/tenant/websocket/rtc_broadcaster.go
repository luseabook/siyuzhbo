// Package websocket provides WebSocket broadcasting for RTC functionality
// Requirements 3.1, 4.4, 8.3: Broadcast RTC events to room participants
package websocket

import (
	"time"

	"live-commerce-tenant/pkg/logger"
	pkgws "live-commerce-tenant/pkg/websocket"
)

// RTCBroadcaster handles broadcasting RTC messages to WebSocket clients
// Requirements 3.1, 4.4, 8.3: Real-time notification of RTC events
type RTCBroadcaster struct {
	hub *pkgws.Hub
	log *logger.Logger
}

// NewRTCBroadcaster creates a new RTCBroadcaster
func NewRTCBroadcaster(hub *pkgws.Hub, log *logger.Logger) *RTCBroadcaster {
	return &RTCBroadcaster{
		hub: hub,
		log: log,
	}
}

// BroadcastUserJoined broadcasts when a user joins RTC
// Requirements 8.3: Display video as picture-in-picture overlays
func (b *RTCBroadcaster) BroadcastUserJoined(tenantID, roomID string, data *RTCUserJoinedData) {
	if b.hub == nil {
		return
	}

	b.hub.BroadcastToRoom(tenantID, roomID, MsgTypeRTCUserJoined, data)

	b.log.Debug("Broadcast RTC user joined",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", data.UserID,
		"session_id", data.SessionID,
	)
}

// BroadcastUserLeft broadcasts when a user leaves RTC
// Requirements 8.3: Remove video overlay within 2 seconds
func (b *RTCBroadcaster) BroadcastUserLeft(tenantID, roomID string, data *RTCUserLeftData) {
	if b.hub == nil {
		return
	}

	b.hub.BroadcastToRoom(tenantID, roomID, MsgTypeRTCUserLeft, data)

	b.log.Debug("Broadcast RTC user left",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", data.UserID,
		"session_id", data.SessionID,
		"reason", data.Reason,
	)
}

// BroadcastStatusChange broadcasts RTC status changes
// Requirements 4.4: Update participant list in real-time
func (b *RTCBroadcaster) BroadcastStatusChange(tenantID, roomID string, data *RTCStatusChangeData) {
	if b.hub == nil {
		return
	}

	b.hub.BroadcastToRoom(tenantID, roomID, MsgTypeRTCStatusChange, data)

	b.log.Debug("Broadcast RTC status change",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", data.UserID,
		"session_id", data.SessionID,
	)
}

// SendNewRequest sends a new RTC request notification to the anchor
// Requirements 3.1: Send notification to anchor
func (b *RTCBroadcaster) SendNewRequest(tenantID, roomID string, data *RTCNewRequestData) {
	if b.hub == nil {
		return
	}

	// Broadcast to room so anchor receives it
	b.hub.BroadcastToRoom(tenantID, roomID, MsgTypeRTCNewRequest, data)

	b.log.Debug("Sent RTC new request notification",
		"tenant_id", tenantID,
		"room_id", roomID,
		"request_id", data.RequestID,
		"user_id", data.UserID,
	)
}

// SendApprove sends an RTC approval notification to a specific user
// Requirements 3.2: Send RTC credentials to the viewer
func (b *RTCBroadcaster) SendApprove(tenantID, userID string, data *RTCApproveData) {
	if b.hub == nil {
		return
	}

	b.hub.SendToUser(tenantID, userID, MsgTypeRTCApprove, data)

	b.log.Debug("Sent RTC approve notification",
		"tenant_id", tenantID,
		"user_id", userID,
		"request_id", data.RequestID,
		"session_id", data.SessionID,
	)
}

// SendReject sends an RTC rejection notification to a specific user
// Requirements 3.3: Notify the viewer with the rejection status
func (b *RTCBroadcaster) SendReject(tenantID, userID string, data *RTCRejectData) {
	if b.hub == nil {
		return
	}

	b.hub.SendToUser(tenantID, userID, MsgTypeRTCReject, data)

	b.log.Debug("Sent RTC reject notification",
		"tenant_id", tenantID,
		"user_id", userID,
		"request_id", data.RequestID,
		"reason", data.RejectReason,
	)
}

// SendKick sends a kick notification to a specific user
// Requirements 4.2: Notify them of the removal
func (b *RTCBroadcaster) SendKick(tenantID, userID string, data *RTCKickData) {
	if b.hub == nil {
		return
	}

	b.hub.SendToUser(tenantID, userID, MsgTypeRTCKick, data)

	b.log.Debug("Sent RTC kick notification",
		"tenant_id", tenantID,
		"user_id", userID,
		"session_id", data.SessionID,
		"reason", data.Reason,
	)
}

// BroadcastEnd broadcasts when RTC session ends
// Requirements 4.3: Notify all participants
func (b *RTCBroadcaster) BroadcastEnd(tenantID, roomID string, data *RTCEndData) {
	if b.hub == nil {
		return
	}

	b.hub.BroadcastToRoom(tenantID, roomID, MsgTypeRTCEnd, data)

	b.log.Debug("Broadcast RTC end",
		"tenant_id", tenantID,
		"room_id", roomID,
		"session_id", data.SessionID,
		"reason", data.Reason,
	)
}

// BroadcastRequestExpired broadcasts when an RTC request expires
// Requirements 3.4: Auto-expire requests after 60 seconds
func (b *RTCBroadcaster) BroadcastRequestExpired(tenantID, roomID, requestID, userID string) {
	if b.hub == nil {
		return
	}

	data := map[string]interface{}{
		"request_id": requestID,
		"user_id":    userID,
		"expired_at": time.Now().Unix(),
	}

	// Notify the user who made the request
	b.hub.SendToUser(tenantID, userID, MsgTypeRTCRequestExpired, data)

	// Also notify the room (anchor) that the request expired
	b.hub.BroadcastToRoom(tenantID, roomID, MsgTypeRTCRequestExpired, data)

	b.log.Debug("Broadcast RTC request expired",
		"tenant_id", tenantID,
		"room_id", roomID,
		"request_id", requestID,
		"user_id", userID,
	)
}

// BroadcastRTCEnabled broadcasts when RTC is enabled for a room
// Requirements 1.1: Allow viewers to see the apply button
func (b *RTCBroadcaster) BroadcastRTCEnabled(tenantID, roomID, sessionType, status string) {
	if b.hub == nil {
		return
	}

	enabled := true
	data := &RTCStatusChangeData{
		Enabled:     &enabled,
		SessionType: sessionType,
		Status:      status,
	}

	b.hub.BroadcastToRoom(tenantID, roomID, MsgTypeRTCStatusChange, data)

	b.log.Debug("Broadcast RTC enabled",
		"tenant_id", tenantID,
		"room_id", roomID,
		"session_type", sessionType,
	)
}

// BroadcastRTCDisabled broadcasts when RTC is disabled for a room
// Requirements 1.2: Hide the apply button from viewers
func (b *RTCBroadcaster) BroadcastRTCDisabled(tenantID, roomID string) {
	if b.hub == nil {
		return
	}

	enabled := false
	data := &RTCStatusChangeData{
		Enabled: &enabled,
		Status:  "ended",
	}

	b.hub.BroadcastToRoom(tenantID, roomID, MsgTypeRTCStatusChange, data)

	b.log.Debug("Broadcast RTC disabled",
		"tenant_id", tenantID,
		"room_id", roomID,
	)
}

// BroadcastMediaChange broadcasts when a participant's media state changes
// Requirements 7.4: Notify all participants of the change
func (b *RTCBroadcaster) BroadcastMediaChange(tenantID, roomID, userID, sessionID string, videoEnabled, audioEnabled bool, changedBy string) {
	if b.hub == nil {
		return
	}

	video := videoEnabled
	audio := audioEnabled
	data := &RTCStatusChangeData{
		UserID:       userID,
		SessionID:    sessionID,
		VideoEnabled: &video,
		AudioEnabled: &audio,
		ChangedBy:    changedBy,
	}

	b.hub.BroadcastToRoom(tenantID, roomID, MsgTypeRTCStatusChange, data)

	b.log.Debug("Broadcast media change",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", userID,
		"video_enabled", videoEnabled,
		"audio_enabled", audioEnabled,
	)
}
