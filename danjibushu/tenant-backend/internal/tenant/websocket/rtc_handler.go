// Package websocket provides WebSocket message handlers for RTC functionality
// Requirements 3.1, 7.1, 7.2, 7.3: Handle RTC messages from clients
package websocket

import (
	"context"
	"encoding/json"

	"live-commerce-tenant/pkg/logger"
)

// RTCServiceInterface defines the interface for RTC service operations
// This allows the handler to call service methods without circular dependencies
type RTCServiceInterface interface {
	ApplyRTC(ctx context.Context, tenantID, roomID, userID string) (interface{}, error)
	CancelApply(ctx context.Context, tenantID, roomID, userID string) error
	LeaveRTC(ctx context.Context, tenantID, roomID, userID string) error
	UpdateMedia(ctx context.Context, tenantID, roomID, userID string, videoEnabled, audioEnabled *bool) error
}

// RTCMessageHandler handles incoming RTC WebSocket messages
// Requirements 3.1, 7.1, 7.2, 7.3: Process RTC control messages
type RTCMessageHandler struct {
	rtcService RTCServiceInterface
	log        *logger.Logger
}

// NewRTCMessageHandler creates a new RTCMessageHandler
func NewRTCMessageHandler(rtcService RTCServiceInterface, log *logger.Logger) *RTCMessageHandler {
	return &RTCMessageHandler{
		rtcService: rtcService,
		log:        log,
	}
}

// IncomingMessage represents a generic incoming WebSocket message
type IncomingMessage struct {
	Type   string          `json:"type"`
	RoomID string          `json:"room_id"`
	Data   json.RawMessage `json:"data"`
}

// HandleMessage processes an incoming RTC message
// Requirements 9.4: Maintain message ordering for each session
func (h *RTCMessageHandler) HandleMessage(ctx context.Context, tenantID, userID string, msgType string, data json.RawMessage) error {
	switch msgType {
	case MsgTypeRTCApply:
		return h.handleApply(ctx, tenantID, userID, data)
	case MsgTypeRTCCancel:
		return h.handleCancel(ctx, tenantID, userID, data)
	case MsgTypeRTCLeave:
		return h.handleLeave(ctx, tenantID, userID, data)
	case MsgTypeRTCMediaControl:
		return h.handleMediaControl(ctx, tenantID, userID, data)
	default:
		h.log.Debug("Unknown RTC message type", "type", msgType)
		return nil
	}
}

// handleApply processes an RTC apply message
// Requirements 3.1: WHEN a viewer submits an RTC request THEN add to pending list
func (h *RTCMessageHandler) handleApply(ctx context.Context, tenantID, userID string, data json.RawMessage) error {
	var msg RTCApplyMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		h.log.Warn("Failed to unmarshal RTC apply message", "error", err)
		return err
	}

	// Use userID from context if not provided in message
	if msg.UserID == "" {
		msg.UserID = userID
	}

	h.log.Info("Processing RTC apply message",
		"tenant_id", tenantID,
		"room_id", msg.RoomID,
		"user_id", msg.UserID,
	)

	_, err := h.rtcService.ApplyRTC(ctx, tenantID, msg.RoomID, msg.UserID)
	if err != nil {
		h.log.Warn("Failed to process RTC apply", "error", err)
		return err
	}

	return nil
}

// handleCancel processes an RTC cancel message
func (h *RTCMessageHandler) handleCancel(ctx context.Context, tenantID, userID string, data json.RawMessage) error {
	var msg RTCCancelMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		h.log.Warn("Failed to unmarshal RTC cancel message", "error", err)
		return err
	}

	// Use userID from context if not provided in message
	if msg.UserID == "" {
		msg.UserID = userID
	}

	h.log.Info("Processing RTC cancel message",
		"tenant_id", tenantID,
		"room_id", msg.RoomID,
		"user_id", msg.UserID,
	)

	err := h.rtcService.CancelApply(ctx, tenantID, msg.RoomID, msg.UserID)
	if err != nil {
		h.log.Warn("Failed to process RTC cancel", "error", err)
		return err
	}

	return nil
}

// handleLeave processes an RTC leave message
// Requirements 7.3: WHEN a guest leaves RTC THEN disconnect cleanly
func (h *RTCMessageHandler) handleLeave(ctx context.Context, tenantID, userID string, data json.RawMessage) error {
	var msg RTCLeaveMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		h.log.Warn("Failed to unmarshal RTC leave message", "error", err)
		return err
	}

	// Use userID from context if not provided in message
	if msg.UserID == "" {
		msg.UserID = userID
	}

	h.log.Info("Processing RTC leave message",
		"tenant_id", tenantID,
		"room_id", msg.RoomID,
		"user_id", msg.UserID,
	)

	err := h.rtcService.LeaveRTC(ctx, tenantID, msg.RoomID, msg.UserID)
	if err != nil {
		h.log.Warn("Failed to process RTC leave", "error", err)
		return err
	}

	return nil
}

// handleMediaControl processes an RTC media control message
// Requirements 7.1, 7.2: Toggle video/audio streams
func (h *RTCMessageHandler) handleMediaControl(ctx context.Context, tenantID, userID string, data json.RawMessage) error {
	var msg RTCMediaControlMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		h.log.Warn("Failed to unmarshal RTC media control message", "error", err)
		return err
	}

	// Use userID from context if not provided in message
	if msg.UserID == "" {
		msg.UserID = userID
	}

	h.log.Info("Processing RTC media control message",
		"tenant_id", tenantID,
		"room_id", msg.RoomID,
		"user_id", msg.UserID,
		"video_enabled", msg.VideoEnabled,
		"audio_enabled", msg.AudioEnabled,
	)

	err := h.rtcService.UpdateMedia(ctx, tenantID, msg.RoomID, msg.UserID, msg.VideoEnabled, msg.AudioEnabled)
	if err != nil {
		h.log.Warn("Failed to process RTC media control", "error", err)
		return err
	}

	return nil
}

// IsRTCMessage checks if a message type is an RTC-related message
func IsRTCMessage(msgType string) bool {
	switch msgType {
	case MsgTypeRTCApply,
		MsgTypeRTCCancel,
		MsgTypeRTCLeave,
		MsgTypeRTCMediaControl,
		MsgTypeRTCInvite,
		MsgTypeRTCApprove,
		MsgTypeRTCReject,
		MsgTypeRTCKick,
		MsgTypeRTCMute,
		MsgTypeRTCEnd:
		return true
	default:
		return false
	}
}
