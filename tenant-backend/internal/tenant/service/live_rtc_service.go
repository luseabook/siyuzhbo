package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	internalModels "live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/websocket"
)

// RTC Service Errors
var (
	ErrRTCRoomNotLive        = errors.New("直播间未开播，无法开启连麦")
	ErrRTCAlreadyEnabled     = errors.New("连麦功能已开启")
	ErrRTCNotEnabled         = errors.New("连麦功能未开启")
	ErrRTCInvalidSessionType = errors.New("无效的连麦模式")
	ErrRTCMaxParticipants    = errors.New("连麦人数已达上限")
	ErrRTCInvalidInviteCode  = errors.New("邀请码无效")
	ErrRTCInviteCodeExpired  = errors.New("邀请码已过期")
	ErrRTCUserNotInSession   = errors.New("用户不在连麦中")
	ErrRTCAlreadyInRTC       = errors.New("用户已在连麦中")
	ErrRTCNotAvailable       = errors.New("连麦功能暂不可用，请联系管理员")
)

// RTCProvider interface for RTC token generation (e.g., Aliyun RTC, SRS)
// This allows for different RTC implementations
type RTCProvider interface {
	GenerateToken(channelID, userID string, role string, expireSeconds int) (string, error)
	GetAppID() string
}

// LiveRTCService handles live RTC (连麦) operations
// Requirements 1.1: RTC session management
type LiveRTCService struct {
	db              *database.PostgresPool
	sessionRepo     *repository.RTCSessionRepository
	participantRepo *repository.RTCParticipantRepository
	requestRepo     *repository.RTCRequestRepository
	roomRepo        *repository.LiveRoomRepository
	wsHub           *websocket.Hub
	rtcProvider     RTCProvider
	log             *logger.Logger
}

// NewLiveRTCService creates a new LiveRTCService
func NewLiveRTCService(
	db *database.PostgresPool,
	wsHub *websocket.Hub,
	rtcProvider RTCProvider,
	log *logger.Logger,
) *LiveRTCService {
	return &LiveRTCService{
		db:              db,
		sessionRepo:     repository.NewRTCSessionRepository(db),
		participantRepo: repository.NewRTCParticipantRepository(db),
		requestRepo:     repository.NewRTCRequestRepository(db),
		roomRepo:        repository.NewLiveRoomRepository(db),
		wsHub:           wsHub,
		rtcProvider:     rtcProvider,
		log:             log,
	}
}

// EnableRTC enables RTC for a live room
// Requirements 1.1, 1.3, 1.4, 1.5: Enable RTC with session type and max participants
// Property 1: RTC enable creates session
// Property 3: Non-live room cannot enable RTC
func (s *LiveRTCService) EnableRTC(ctx context.Context, tenantID, roomID, anchorUserID string, req *internalModels.EnableRTCRequest) (*internalModels.RTCSession, error) {
	// Validate room status - must be live or pushing
	// Requirements 1.5: IF the live room is not in live status THEN prevent enabling RTC
	room, err := s.roomRepo.GetByID(ctx, tenantID, roomID)
	if err != nil {
		return nil, err
	}

	if room.Status != models.LiveRoomStatusLive && room.Status != models.LiveRoomStatusPushing {
		return nil, ErrRTCRoomNotLive
	}

	// Check if RTC is already enabled for this room
	existingSession, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil && !errors.Is(err, repository.ErrRTCSessionNotFound) {
		// Check if it's a "table does not exist" error
		if strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "不存在") {
			s.log.Error("RTC tables not found, migration may be needed", "error", err, "tenant_id", tenantID)
			return nil, ErrRTCNotAvailable
		}
		return nil, err
	}
	if existingSession != nil {
		return nil, ErrRTCAlreadyEnabled
	}

	// Validate session type
	if req.SessionType != internalModels.RTCSessionTypeOneToOne && req.SessionType != internalModels.RTCSessionTypeMulti {
		return nil, ErrRTCInvalidSessionType
	}

	// Set default max participants based on session type
	maxParticipants := req.MaxParticipants
	if req.SessionType == internalModels.RTCSessionTypeOneToOne {
		maxParticipants = 2 // 1v1 mode: anchor + 1 guest
	} else if maxParticipants < 2 || maxParticipants > 6 {
		maxParticipants = 2 // Default to 2 if invalid
	}

	// Create RTC session
	// Requirements 1.1: WHEN an anchor enables RTC THEN create a new RTC session
	session := &internalModels.RTCSession{
		TenantID:        tenantID,
		RoomID:          roomID,
		SessionType:     req.SessionType,
		MaxParticipants: maxParticipants,
		Status:          internalModels.RTCSessionStatusWaiting,
		AnchorUserID:    anchorUserID,
	}

	if err := s.sessionRepo.Create(ctx, tenantID, session); err != nil {
		return nil, err
	}

	// Add anchor as participant
	now := time.Now()
	anchorParticipant := &internalModels.RTCParticipant{
		SessionID:    session.ID,
		UserID:       anchorUserID,
		Role:         internalModels.RTCParticipantRoleAnchor,
		Status:       internalModels.RTCParticipantStatusConnected,
		VideoEnabled: true,
		AudioEnabled: true,
		JoinedAt:     &now,
	}

	if err := s.participantRepo.Create(ctx, tenantID, anchorParticipant); err != nil {
		// Rollback session creation
		_ = s.sessionRepo.Delete(ctx, tenantID, session.ID)
		return nil, err
	}

	// Broadcast RTC enabled status to room
	if s.wsHub != nil {
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_status_change", map[string]interface{}{
			"enabled":      true,
			"session_type": session.SessionType,
			"status":       session.Status,
		})
	}

	s.log.Info("RTC enabled for room",
		"tenant_id", tenantID,
		"room_id", roomID,
		"session_id", session.ID,
		"session_type", session.SessionType,
		"max_participants", maxParticipants,
	)

	return session, nil
}

// DisableRTC disables RTC for a live room
// Requirements 1.2: WHEN an anchor disables RTC THEN end all active connections
// Property 2: RTC disable ends all connections
func (s *LiveRTCService) DisableRTC(ctx context.Context, tenantID, roomID string) error {
	// Get active session
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return ErrRTCNotEnabled
		}
		return err
	}

	// Disconnect all participants
	// Requirements 1.2: end all active connections
	if err := s.participantRepo.DisconnectAllBySessionID(ctx, tenantID, session.ID); err != nil {
		return err
	}

	// Cancel all pending requests
	if err := s.requestRepo.CancelAllPendingRequestsByRoom(ctx, tenantID, roomID); err != nil {
		s.log.Warn("Failed to cancel pending requests", "error", err)
	}

	// Update session status to ended
	if err := s.sessionRepo.UpdateStatus(ctx, tenantID, session.ID, internalModels.RTCSessionStatusEnded); err != nil {
		return err
	}

	// Broadcast RTC disabled status to room
	if s.wsHub != nil {
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_status_change", map[string]interface{}{
			"enabled": false,
			"status":  "ended",
		})

		// Notify all participants that RTC has ended
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_end", map[string]interface{}{
			"session_id": session.ID,
			"reason":     "anchor_disabled",
		})
	}

	s.log.Info("RTC disabled for room",
		"tenant_id", tenantID,
		"room_id", roomID,
		"session_id", session.ID,
	)

	return nil
}

// GetRTCStatus gets the current RTC status for a room
func (s *LiveRTCService) GetRTCStatus(ctx context.Context, tenantID, roomID string) (*internalModels.RTCStatusResponse, error) {
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return &internalModels.RTCStatusResponse{
				Enabled: false,
			}, nil
		}
		// Check if it's a "table does not exist" error
		if strings.Contains(err.Error(), "does not exist") {
			return nil, ErrRTCNotAvailable
		}
		return nil, err
	}

	// Get participants
	participants, err := s.participantRepo.GetActiveParticipantsBySessionID(ctx, tenantID, session.ID)
	if err != nil {
		return nil, err
	}

	// Count pending requests
	pendingCount, err := s.requestRepo.CountPendingRequestsByRoomID(ctx, tenantID, roomID)
	if err != nil {
		s.log.Warn("Failed to count pending requests", "error", err)
		pendingCount = 0
	}

	response := &internalModels.RTCStatusResponse{
		Enabled:      true,
		SessionID:    session.ID,
		SessionType:  session.SessionType,
		Status:       session.Status,
		Participants: participants,
		PendingCount: pendingCount,
	}

	// Include invite code if valid
	if session.InviteCode != "" && session.InviteCodeExpiresAt != nil && session.InviteCodeExpiresAt.After(time.Now()) {
		response.InviteCode = session.InviteCode
		response.ExpiresAt = session.InviteCodeExpiresAt
	}

	return response, nil
}

// GetActiveSession gets the active RTC session for a room
func (s *LiveRTCService) GetActiveSession(ctx context.Context, tenantID, roomID string) (*internalModels.RTCSession, error) {
	return s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
}

// InviteCodeExpirationDuration is the duration for which an invite code is valid
// Requirements 2.2: Set an expiration time of 10 minutes
const InviteCodeExpirationDuration = 10 * time.Minute

// InviteCodeLength is the length of the generated invite code
// Requirements 2.1: Generate a unique 6-character alphanumeric code
const InviteCodeLength = 6

// InviteCodeCharset is the character set used for generating invite codes
const InviteCodeCharset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// GenerateInviteCode generates a new invite code for an RTC session
// Requirements 2.1, 2.2, 2.4: Generate unique 6-character code with 10 minute expiration
// Property 4: Invite code format and uniqueness
// Property 5: Invite code expiration
// Property 7: New code invalidates old
func (s *LiveRTCService) GenerateInviteCode(ctx context.Context, tenantID, roomID string) (*internalModels.InviteCodeResponse, error) {
	// Get active session
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return nil, ErrRTCNotEnabled
		}
		return nil, err
	}

	// Generate new invite code
	// Requirements 2.1: Generate a unique 6-character alphanumeric code
	code, err := generateRandomCode(InviteCodeLength)
	if err != nil {
		return nil, err
	}

	// Set expiration time
	// Requirements 2.2: Set an expiration time of 10 minutes
	expiresAt := time.Now().Add(InviteCodeExpirationDuration)

	// Update session with new invite code
	// Requirements 2.4: Invalidate any previously active code (by overwriting)
	if err := s.sessionRepo.UpdateInviteCode(ctx, tenantID, session.ID, code, expiresAt); err != nil {
		return nil, err
	}

	s.log.Info("Generated invite code for RTC session",
		"tenant_id", tenantID,
		"room_id", roomID,
		"session_id", session.ID,
		"expires_at", expiresAt,
	)

	return &internalModels.InviteCodeResponse{
		InviteCode: code,
		ExpiresAt:  expiresAt,
	}, nil
}

// ValidateInviteCode validates an invite code and returns the associated session
// Requirements 2.3: Validate invite code and check expiration
// Property 6: Expired code rejection
func (s *LiveRTCService) ValidateInviteCode(ctx context.Context, tenantID, code string) (*internalModels.RTCSession, error) {
	// Get session by invite code
	session, err := s.sessionRepo.GetByInviteCode(ctx, tenantID, code)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return nil, ErrRTCInvalidInviteCode
		}
		return nil, err
	}

	// Check if code is expired
	// Requirements 2.3: WHEN an invite code expires THEN invalidate the code
	if session.InviteCodeExpiresAt == nil || session.InviteCodeExpiresAt.Before(time.Now()) {
		return nil, ErrRTCInviteCodeExpired
	}

	// Check if session is still active
	if session.Status == internalModels.RTCSessionStatusEnded {
		return nil, ErrRTCNotEnabled
	}

	return session, nil
}

// generateRandomCode generates a random alphanumeric code of the specified length
func generateRandomCode(length int) (string, error) {
	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(InviteCodeCharset)))

	for i := 0; i < length; i++ {
		idx, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		result[i] = InviteCodeCharset[idx.Int64()]
	}

	return string(result), nil
}

// RequestExpirationDuration is the duration for which an RTC request is valid
// Requirements 3.4: Auto-expire requests after 60 seconds
const RequestExpirationDuration = 60 * time.Second

// ApplyRTC creates an RTC request from a viewer
// Requirements 3.1: WHEN a viewer submits an RTC request THEN add to pending list and notify anchor
// Property 8: Request added to pending list
func (s *LiveRTCService) ApplyRTC(ctx context.Context, tenantID, roomID, userID string) (*internalModels.RTCApplyResponse, error) {
	// Check if RTC is enabled for this room
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return nil, ErrRTCNotEnabled
		}
		return nil, err
	}

	// Check if user is already in RTC
	existingParticipant, err := s.participantRepo.GetBySessionAndUser(ctx, tenantID, session.ID, userID)
	if err != nil && !errors.Is(err, repository.ErrRTCParticipantNotFound) {
		return nil, err
	}
	if existingParticipant != nil && existingParticipant.Status == internalModels.RTCParticipantStatusConnected {
		return nil, ErrRTCAlreadyInRTC
	}

	// Check if user already has a pending request
	existingRequest, err := s.requestRepo.GetPendingRequestByUserAndRoom(ctx, tenantID, roomID, userID)
	if err != nil && !errors.Is(err, repository.ErrRTCRequestNotFound) {
		return nil, err
	}
	if existingRequest != nil {
		// Return existing request info
		return &internalModels.RTCApplyResponse{
			RequestID: existingRequest.ID,
			Status:    string(existingRequest.Status),
			ExpiresAt: existingRequest.ExpiresAt,
		}, nil
	}

	// Check capacity before creating request
	activeCount, err := s.participantRepo.CountActiveParticipants(ctx, tenantID, session.ID)
	if err != nil {
		return nil, err
	}
	if activeCount >= session.MaxParticipants {
		return nil, ErrRTCMaxParticipants
	}

	// Create new request
	// Requirements 3.1: Add request to pending list
	expiresAt := time.Now().Add(RequestExpirationDuration)
	request := &internalModels.RTCRequest{
		TenantID:    tenantID,
		RoomID:      roomID,
		UserID:      userID,
		RequestType: internalModels.RTCRequestTypeApply,
		Status:      internalModels.RTCRequestStatusPending,
		ExpiresAt:   &expiresAt,
	}

	if err := s.requestRepo.Create(ctx, tenantID, request); err != nil {
		return nil, err
	}

	// Notify anchor via WebSocket
	// Requirements 3.1: Send notification to anchor
	if s.wsHub != nil {
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_new_request", map[string]interface{}{
			"request_id": request.ID,
			"user_id":    userID,
			"room_id":    roomID,
			"expires_at": expiresAt.Unix(),
		})
	}

	s.log.Info("RTC apply request created",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", userID,
		"request_id", request.ID,
	)

	return &internalModels.RTCApplyResponse{
		RequestID: request.ID,
		Status:    string(request.Status),
		ExpiresAt: &expiresAt,
	}, nil
}


// ErrRTCRequestNotFound is returned when an RTC request is not found
var ErrRTCRequestNotFound = errors.New("连麦申请不存在")

// ErrRTCRequestExpired is returned when an RTC request has expired
var ErrRTCRequestExpired = errors.New("连麦申请已过期")

// ErrRTCRequestAlreadyProcessed is returned when an RTC request has already been processed
var ErrRTCRequestAlreadyProcessed = errors.New("连麦申请已处理")

// ProcessRequest processes an RTC request (approve or reject)
// Requirements 3.2, 3.3: Process approve/reject operations
// Property 9: Approval generates credentials
// Property 10: Rejection updates status
func (s *LiveRTCService) ProcessRequest(ctx context.Context, tenantID, roomID, requestID, anchorUserID, action, rejectReason string) (*internalModels.RTCTokenResponse, error) {
	// Get the request
	request, err := s.requestRepo.GetByID(ctx, tenantID, requestID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCRequestNotFound) {
			return nil, ErrRTCRequestNotFound
		}
		return nil, err
	}

	// Verify request belongs to this room
	if request.RoomID != roomID {
		return nil, ErrRTCRequestNotFound
	}

	// Check if request is still pending
	if request.Status != internalModels.RTCRequestStatusPending {
		return nil, ErrRTCRequestAlreadyProcessed
	}

	// Check if request has expired
	if request.ExpiresAt != nil && request.ExpiresAt.Before(time.Now()) {
		// Update status to expired
		_ = s.requestRepo.UpdateStatus(ctx, tenantID, requestID, internalModels.RTCRequestStatusExpired, anchorUserID, "")
		return nil, ErrRTCRequestExpired
	}

	// Get active session
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return nil, ErrRTCNotEnabled
		}
		return nil, err
	}

	if action == "reject" {
		// Requirements 3.3: Update status to rejected and notify user
		if err := s.requestRepo.UpdateStatus(ctx, tenantID, requestID, internalModels.RTCRequestStatusRejected, anchorUserID, rejectReason); err != nil {
			return nil, err
		}

		// Notify user via WebSocket
		if s.wsHub != nil {
			s.wsHub.SendToUser(tenantID, request.UserID, "rtc_reject", map[string]interface{}{
				"request_id":    requestID,
				"room_id":       roomID,
				"reject_reason": rejectReason,
			})
		}

		s.log.Info("RTC request rejected",
			"tenant_id", tenantID,
			"room_id", roomID,
			"request_id", requestID,
			"user_id", request.UserID,
			"reason", rejectReason,
		)

		return nil, nil
	}

	// Handle approve action
	// Requirements 3.2: Generate RTC credentials and establish connection

	// Check capacity before approving
	// Requirements 3.5: Prevent new approvals if at capacity
	activeCount, err := s.participantRepo.CountActiveParticipants(ctx, tenantID, session.ID)
	if err != nil {
		return nil, err
	}
	if activeCount >= session.MaxParticipants {
		return nil, ErrRTCMaxParticipants
	}

	// Update request status to approved
	if err := s.requestRepo.UpdateStatus(ctx, tenantID, requestID, internalModels.RTCRequestStatusApproved, anchorUserID, ""); err != nil {
		return nil, err
	}

	// Add user as participant
	now := time.Now()
	participant := &internalModels.RTCParticipant{
		SessionID:    session.ID,
		UserID:       request.UserID,
		Role:         internalModels.RTCParticipantRoleGuest,
		Status:       internalModels.RTCParticipantStatusConnected,
		VideoEnabled: true,
		AudioEnabled: true,
		JoinedAt:     &now,
	}

	if err := s.participantRepo.Create(ctx, tenantID, participant); err != nil {
		return nil, err
	}

	// Update session status to active if this is the first guest
	if session.Status == internalModels.RTCSessionStatusWaiting {
		if err := s.sessionRepo.UpdateStatus(ctx, tenantID, session.ID, internalModels.RTCSessionStatusActive); err != nil {
			s.log.Warn("Failed to update session status", "error", err)
		}
	}

	// Generate RTC token
	var tokenResponse *internalModels.RTCTokenResponse
	if s.rtcProvider != nil {
		token, err := s.rtcProvider.GenerateToken(session.ID, request.UserID, "guest", 3600)
		if err != nil {
			s.log.Warn("Failed to generate RTC token", "error", err)
		} else {
			tokenResponse = &internalModels.RTCTokenResponse{
				Token:     token,
				ChannelID: session.ID,
				UserID:    request.UserID,
				AppID:     s.rtcProvider.GetAppID(),
				ExpiresAt: time.Now().Add(time.Hour).Unix(),
			}
		}
	}

	// Notify user via WebSocket
	if s.wsHub != nil {
		approveData := map[string]interface{}{
			"request_id": requestID,
			"room_id":    roomID,
			"session_id": session.ID,
		}
		if tokenResponse != nil {
			approveData["token"] = tokenResponse.Token
			approveData["channel_id"] = tokenResponse.ChannelID
			approveData["app_id"] = tokenResponse.AppID
			approveData["expires_at"] = tokenResponse.ExpiresAt
		}
		s.wsHub.SendToUser(tenantID, request.UserID, "rtc_approve", approveData)

		// Broadcast user joined to room
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_user_joined", map[string]interface{}{
			"user_id":       request.UserID,
			"session_id":    session.ID,
			"video_enabled": true,
			"audio_enabled": true,
		})
	}

	s.log.Info("RTC request approved",
		"tenant_id", tenantID,
		"room_id", roomID,
		"request_id", requestID,
		"user_id", request.UserID,
		"session_id", session.ID,
	)

	return tokenResponse, nil
}

// GetPendingRequests gets all pending RTC requests for a room
// Requirements 3.1: Get pending requests for anchor to review
func (s *LiveRTCService) GetPendingRequests(ctx context.Context, tenantID, roomID string) ([]*internalModels.RTCRequest, error) {
	// First expire old requests
	_, err := s.requestRepo.ExpireOldRequests(ctx, tenantID, roomID)
	if err != nil {
		s.log.Warn("Failed to expire old requests", "error", err)
	}

	return s.requestRepo.GetPendingRequestsByRoomID(ctx, tenantID, roomID)
}

// CancelApply cancels a pending RTC request
func (s *LiveRTCService) CancelApply(ctx context.Context, tenantID, roomID, userID string) error {
	return s.requestRepo.CancelPendingRequestsByUser(ctx, tenantID, roomID, userID)
}

// CheckCapacity checks if the session has capacity for more participants
// Requirements 3.5: Check capacity limit
// Property 11: Capacity limit enforcement
func (s *LiveRTCService) CheckCapacity(ctx context.Context, tenantID, sessionID string, maxParticipants int) (bool, int, error) {
	activeCount, err := s.participantRepo.CountActiveParticipants(ctx, tenantID, sessionID)
	if err != nil {
		return false, 0, err
	}
	hasCapacity := activeCount < maxParticipants
	return hasCapacity, activeCount, nil
}

// KickUser kicks a user from an RTC session
// Requirements 4.2: WHEN an anchor kicks a guest THEN disconnect the guest and notify them
// Property 13: Kick removes participant
func (s *LiveRTCService) KickUser(ctx context.Context, tenantID, roomID, userID string) error {
	// Get active session
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return ErrRTCNotEnabled
		}
		return err
	}

	// Get participant by session and user
	participant, err := s.participantRepo.GetBySessionAndUser(ctx, tenantID, session.ID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCParticipantNotFound) {
			return ErrRTCUserNotInSession
		}
		return err
	}

	// Cannot kick anchor
	if participant.Role == internalModels.RTCParticipantRoleAnchor {
		return errors.New("无法踢出主播")
	}

	// Check if already disconnected
	if participant.Status == internalModels.RTCParticipantStatusDisconnected {
		return ErrRTCUserNotInSession
	}

	// Update participant status to disconnected
	// Requirements 4.2: Disconnect the guest
	if err := s.participantRepo.UpdateStatus(ctx, tenantID, participant.ID, internalModels.RTCParticipantStatusDisconnected); err != nil {
		return err
	}

	// Notify kicked user via WebSocket
	// Requirements 4.2: Notify them of the removal
	if s.wsHub != nil {
		s.wsHub.SendToUser(tenantID, userID, "rtc_kick", map[string]interface{}{
			"room_id":    roomID,
			"session_id": session.ID,
			"reason":     "kicked_by_anchor",
		})

		// Broadcast user left to room
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_user_left", map[string]interface{}{
			"user_id":    userID,
			"session_id": session.ID,
			"reason":     "kicked",
		})
	}

	s.log.Info("User kicked from RTC session",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", userID,
		"session_id", session.ID,
	)

	return nil
}

// MuteUser mutes or unmutes a user in an RTC session
// Requirements 4.1: WHEN an anchor mutes a guest THEN disable the guest's audio stream
// Property 12: Mute updates audio status
func (s *LiveRTCService) MuteUser(ctx context.Context, tenantID, roomID, userID string, mute bool) error {
	// Get active session
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return ErrRTCNotEnabled
		}
		return err
	}

	// Get participant by session and user
	participant, err := s.participantRepo.GetBySessionAndUser(ctx, tenantID, session.ID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCParticipantNotFound) {
			return ErrRTCUserNotInSession
		}
		return err
	}

	// Check if participant is connected
	if participant.Status != internalModels.RTCParticipantStatusConnected {
		return ErrRTCUserNotInSession
	}

	// Update audio status
	// Requirements 4.1: Disable the guest's audio stream
	audioEnabled := !mute
	if err := s.participantRepo.UpdateMediaStatus(ctx, tenantID, participant.ID, participant.VideoEnabled, audioEnabled); err != nil {
		return err
	}

	// Broadcast status change via WebSocket
	if s.wsHub != nil {
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_status_change", map[string]interface{}{
			"user_id":       userID,
			"session_id":    session.ID,
			"audio_enabled": audioEnabled,
			"video_enabled": participant.VideoEnabled,
			"muted_by":      "anchor",
		})
	}

	s.log.Info("User mute status changed in RTC session",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", userID,
		"session_id", session.ID,
		"muted", mute,
	)

	return nil
}

// EndRTC ends all RTC connections in a session
// Requirements 4.3: WHEN an anchor ends all RTC THEN disconnect all guests and close the session
// Property 14: End RTC disconnects all
func (s *LiveRTCService) EndRTC(ctx context.Context, tenantID, roomID string) error {
	// Get active session
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return ErrRTCNotEnabled
		}
		return err
	}

	// Disconnect all participants
	// Requirements 4.3: Disconnect all guests
	if err := s.participantRepo.DisconnectAllBySessionID(ctx, tenantID, session.ID); err != nil {
		return err
	}

	// Cancel all pending requests
	if err := s.requestRepo.CancelAllPendingRequestsByRoom(ctx, tenantID, roomID); err != nil {
		s.log.Warn("Failed to cancel pending requests", "error", err)
	}

	// Update session status to ended
	// Requirements 4.3: Close the session
	if err := s.sessionRepo.UpdateStatus(ctx, tenantID, session.ID, internalModels.RTCSessionStatusEnded); err != nil {
		return err
	}

	// Broadcast RTC ended to room
	if s.wsHub != nil {
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_end", map[string]interface{}{
			"session_id": session.ID,
			"reason":     "anchor_ended",
		})

		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_status_change", map[string]interface{}{
			"enabled": false,
			"status":  "ended",
		})
	}

	s.log.Info("RTC session ended",
		"tenant_id", tenantID,
		"room_id", roomID,
		"session_id", session.ID,
	)

	return nil
}

// ErrRTCSessionFull is returned when the RTC session is at capacity
var ErrRTCSessionFull = errors.New("连麦人数已满")

// JoinByCode allows a viewer to join RTC using an invite code
// Requirements 6.1, 6.2, 6.3: Join by invite code with validation
// Property 15: Valid code allows immediate join
// Property 16: Invalid code rejection
// Property 17: Full session rejects join
func (s *LiveRTCService) JoinByCode(ctx context.Context, tenantID, roomID, userID, code string) (*internalModels.RTCTokenResponse, error) {
	// Validate invite code
	// Requirements 6.2: IF the invite code is invalid or expired THEN display an error message
	session, err := s.ValidateInviteCode(ctx, tenantID, code)
	if err != nil {
		return nil, err
	}

	// Verify the session belongs to the specified room
	if session.RoomID != roomID {
		return nil, ErrRTCInvalidInviteCode
	}

	// Check if user is already in RTC
	existingParticipant, err := s.participantRepo.GetBySessionAndUser(ctx, tenantID, session.ID, userID)
	if err != nil && !errors.Is(err, repository.ErrRTCParticipantNotFound) {
		return nil, err
	}
	if existingParticipant != nil && existingParticipant.Status == internalModels.RTCParticipantStatusConnected {
		return nil, ErrRTCAlreadyInRTC
	}

	// Check capacity
	// Requirements 6.3: IF the session is full THEN reject the code and display a capacity message
	activeCount, err := s.participantRepo.CountActiveParticipants(ctx, tenantID, session.ID)
	if err != nil {
		return nil, err
	}
	if activeCount >= session.MaxParticipants {
		return nil, ErrRTCSessionFull
	}

	// Add user as participant
	// Requirements 6.1: WHEN a viewer enters a valid invite code THEN immediately establish the RTC connection
	now := time.Now()
	participant := &internalModels.RTCParticipant{
		SessionID:    session.ID,
		UserID:       userID,
		Role:         internalModels.RTCParticipantRoleGuest,
		Status:       internalModels.RTCParticipantStatusConnected,
		VideoEnabled: true,
		AudioEnabled: true,
		JoinedAt:     &now,
	}

	if err := s.participantRepo.Create(ctx, tenantID, participant); err != nil {
		return nil, err
	}

	// Update session status to active if this is the first guest
	if session.Status == internalModels.RTCSessionStatusWaiting {
		if err := s.sessionRepo.UpdateStatus(ctx, tenantID, session.ID, internalModels.RTCSessionStatusActive); err != nil {
			s.log.Warn("Failed to update session status", "error", err)
		}
	}

	// Generate RTC token
	var tokenResponse *internalModels.RTCTokenResponse
	if s.rtcProvider != nil {
		token, err := s.rtcProvider.GenerateToken(session.ID, userID, "guest", 3600)
		if err != nil {
			s.log.Warn("Failed to generate RTC token", "error", err)
		} else {
			tokenResponse = &internalModels.RTCTokenResponse{
				Token:     token,
				ChannelID: session.ID,
				UserID:    userID,
				AppID:     s.rtcProvider.GetAppID(),
				ExpiresAt: time.Now().Add(time.Hour).Unix(),
			}
		}
	}

	// Broadcast user joined to room
	if s.wsHub != nil {
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_user_joined", map[string]interface{}{
			"user_id":       userID,
			"session_id":    session.ID,
			"video_enabled": true,
			"audio_enabled": true,
			"joined_by":     "invite_code",
		})
	}

	s.log.Info("User joined RTC by invite code",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", userID,
		"session_id", session.ID,
	)

	return tokenResponse, nil
}

// UpdateMedia updates a participant's media status (video/audio)
// Requirements 7.1, 7.2: Toggle video/audio streams
// Property 18: Media toggle updates status
func (s *LiveRTCService) UpdateMedia(ctx context.Context, tenantID, roomID, userID string, videoEnabled, audioEnabled *bool) error {
	// Get active session
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return ErrRTCNotEnabled
		}
		return err
	}

	// Get participant by session and user
	participant, err := s.participantRepo.GetBySessionAndUser(ctx, tenantID, session.ID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCParticipantNotFound) {
			return ErrRTCUserNotInSession
		}
		return err
	}

	// Check if participant is connected
	if participant.Status != internalModels.RTCParticipantStatusConnected {
		return ErrRTCUserNotInSession
	}

	// Determine new media status
	newVideoEnabled := participant.VideoEnabled
	newAudioEnabled := participant.AudioEnabled

	if videoEnabled != nil {
		newVideoEnabled = *videoEnabled
	}
	if audioEnabled != nil {
		newAudioEnabled = *audioEnabled
	}

	// Update media status
	// Requirements 7.1, 7.2: Enable or disable video/audio stream
	if err := s.participantRepo.UpdateMediaStatus(ctx, tenantID, participant.ID, newVideoEnabled, newAudioEnabled); err != nil {
		return err
	}

	// Broadcast status change via WebSocket
	// Requirements 7.4: WHEN media state changes THEN notify all participants
	if s.wsHub != nil {
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_status_change", map[string]interface{}{
			"user_id":       userID,
			"session_id":    session.ID,
			"video_enabled": newVideoEnabled,
			"audio_enabled": newAudioEnabled,
			"changed_by":    "self",
		})
	}

	s.log.Info("User media status updated",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", userID,
		"session_id", session.ID,
		"video_enabled", newVideoEnabled,
		"audio_enabled", newAudioEnabled,
	)

	return nil
}

// LeaveRTC allows a participant to leave the RTC session
// Requirements 7.3: WHEN a guest leaves RTC THEN disconnect cleanly and return to viewer mode
// Property 19: Leave removes participant
func (s *LiveRTCService) LeaveRTC(ctx context.Context, tenantID, roomID, userID string) error {
	// Get active session
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return ErrRTCNotEnabled
		}
		return err
	}

	// Get participant by session and user
	participant, err := s.participantRepo.GetBySessionAndUser(ctx, tenantID, session.ID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCParticipantNotFound) {
			return ErrRTCUserNotInSession
		}
		return err
	}

	// Check if already disconnected
	if participant.Status == internalModels.RTCParticipantStatusDisconnected {
		return ErrRTCUserNotInSession
	}

	// Update participant status to disconnected
	// Requirements 7.3: Disconnect cleanly
	if err := s.participantRepo.UpdateStatus(ctx, tenantID, participant.ID, internalModels.RTCParticipantStatusDisconnected); err != nil {
		return err
	}

	// Broadcast user left to room
	if s.wsHub != nil {
		s.wsHub.BroadcastToRoom(tenantID, roomID, "rtc_user_left", map[string]interface{}{
			"user_id":    userID,
			"session_id": session.ID,
			"reason":     "user_left",
		})
	}

	s.log.Info("User left RTC session",
		"tenant_id", tenantID,
		"room_id", roomID,
		"user_id", userID,
		"session_id", session.ID,
	)

	return nil
}

// GenerateRTCToken generates an RTC token for a connected participant
// Requirements 3.2, 6.1: Generate RTC credentials for connection
func (s *LiveRTCService) GenerateRTCToken(ctx context.Context, tenantID, roomID, userID string) (*internalModels.RTCTokenResponse, error) {
	// Get active session
	session, err := s.sessionRepo.GetActiveSessionByRoomID(ctx, tenantID, roomID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCSessionNotFound) {
			return nil, ErrRTCNotEnabled
		}
		return nil, err
	}

	// Verify user is a participant
	participant, err := s.participantRepo.GetBySessionAndUser(ctx, tenantID, session.ID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrRTCParticipantNotFound) {
			return nil, ErrRTCUserNotInSession
		}
		return nil, err
	}

	// Check if participant is connected
	if participant.Status != internalModels.RTCParticipantStatusConnected {
		return nil, ErrRTCUserNotInSession
	}

	// Determine role
	role := "guest"
	if participant.Role == internalModels.RTCParticipantRoleAnchor {
		role = "anchor"
	}

	// Generate RTC token
	if s.rtcProvider == nil {
		// Return a placeholder token if no RTC provider is configured
		return &internalModels.RTCTokenResponse{
			Token:     "placeholder-token",
			ChannelID: session.ID,
			UserID:    userID,
			AppID:     "placeholder-app-id",
			ExpiresAt: time.Now().Add(time.Hour).Unix(),
		}, nil
	}

	token, err := s.rtcProvider.GenerateToken(session.ID, userID, role, 3600)
	if err != nil {
		return nil, err
	}

	return &internalModels.RTCTokenResponse{
		Token:     token,
		ChannelID: session.ID,
		UserID:    userID,
		AppID:     s.rtcProvider.GetAppID(),
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}, nil
}
