package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/websocket"
)

// GlobalUserStatusService handles global mute and ban operations
// Requirements 8.1, 9.1: Global mute and ban management
type GlobalUserStatusService struct {
	repo   *repository.GlobalUserStatusRepository
	hub    *websocket.Hub
	log    *logger.Logger
}

// NewGlobalUserStatusService creates a new GlobalUserStatusService
func NewGlobalUserStatusService(
	repo *repository.GlobalUserStatusRepository,
	hub *websocket.Hub,
	log *logger.Logger,
) *GlobalUserStatusService {
	return &GlobalUserStatusService{
		repo: repo,
		hub:  hub,
		log:  log,
	}
}

// CanUserConnect implements websocket.UserStatusChecker
// Requirements 9.3: Check if user is banned before connecting
func (s *GlobalUserStatusService) CanUserConnect(ctx context.Context, tenantID, memberID string) (bool, string) {
	banned, err := s.repo.IsUserGloballyBanned(ctx, tenantID, memberID)
	if err != nil {
		s.log.Error("Failed to check ban status", "error", err, "tenant_id", tenantID, "member_id", memberID)
		return true, "" // Fail open - allow connection if check fails
	}
	if banned {
		return false, "多次尝试连接失败"
	}
	return true, ""
}

// CanUserSendMessage implements websocket.UserStatusChecker
// Requirements 8.4: Check if user is muted before sending message
func (s *GlobalUserStatusService) CanUserSendMessage(ctx context.Context, tenantID, memberID string) (bool, string, int64) {
	muted, record, err := s.repo.IsUserGloballyMuted(ctx, tenantID, memberID)
	if err != nil {
		s.log.Error("Failed to check mute status", "error", err, "tenant_id", tenantID, "member_id", memberID)
		return true, "", 0 // Fail open - allow message if check fails
	}
	if muted && record != nil {
		remaining := record.GetRemainingSeconds()
		msg := "您已被禁言"
		if remaining > 0 {
			msg = fmt.Sprintf("您已被禁言，剩余%d秒", remaining)
		} else if remaining == -1 {
			msg = "您已被永久禁言"
		}
		return false, msg, remaining
	}
	return true, "", 0
}

// GlobalMuteUser globally mutes a user
// Requirements 8.1, 8.2: Global mute with duration options
func (s *GlobalUserStatusService) GlobalMuteUser(ctx context.Context, tenantID string, req *models.GlobalMuteUserRequest, operatorID, nickname, avatar string) (*models.UserMuteRecord, error) {
	record, err := s.repo.CreateGlobalMuteRecord(ctx, tenantID, req, operatorID, nickname, avatar)
	if err != nil {
		return nil, err
	}

	// Notify user via WebSocket
	// Requirements 8.3: Notify user of mute status
	s.hub.SendToUser(tenantID, req.MemberID, "user_muted", map[string]interface{}{
		"muted":           true,
		"duration_type":   record.DurationType,
		"remaining_seconds": record.GetRemainingSeconds(),
		"reason":          record.Reason,
	})

	s.log.Info("User globally muted",
		"tenant_id", tenantID,
		"member_id", req.MemberID,
		"duration_type", record.DurationType,
		"operator_id", operatorID,
	)

	return record, nil
}

// GlobalUnmuteUser removes global mute from a user
// Requirements 8.8: Unmute user
func (s *GlobalUserStatusService) GlobalUnmuteUser(ctx context.Context, tenantID, memberID string) error {
	err := s.repo.DeleteGlobalMuteRecord(ctx, tenantID, memberID)
	if err != nil {
		return err
	}

	// Notify user via WebSocket
	s.hub.SendToUser(tenantID, memberID, "user_unmuted", map[string]interface{}{
		"muted": false,
	})

	s.log.Info("User globally unmuted",
		"tenant_id", tenantID,
		"member_id", memberID,
	)

	return nil
}

// ListGlobalMutedUsers lists all globally muted users
// Requirements 8.7: Display muted user list
func (s *GlobalUserStatusService) ListGlobalMutedUsers(ctx context.Context, filter *models.GlobalMuteListFilter) (*models.GlobalMuteListResponse, error) {
	return s.repo.ListGlobalMutedUsers(ctx, filter)
}

// GlobalBanUser globally bans a user
// Requirements 9.1, 9.2: Global ban and kick from all rooms
func (s *GlobalUserStatusService) GlobalBanUser(ctx context.Context, tenantID string, req *models.GlobalBanUserRequest, operatorID, nickname, avatar string) (*models.UserBanRecord, error) {
	record, err := s.repo.CreateGlobalBanRecord(ctx, tenantID, req, operatorID, nickname, avatar)
	if err != nil {
		return nil, err
	}

	// Notify user via WebSocket before disconnecting
	s.hub.SendToUser(tenantID, req.MemberID, "user_banned", map[string]interface{}{
		"banned": true,
		"reason": record.Reason,
	})

	// Disconnect user from all rooms
	// Requirements 9.2: Immediately kick banned user
	s.hub.DisconnectUserFromAllRooms(tenantID, req.MemberID)

	s.log.Info("User globally banned",
		"tenant_id", tenantID,
		"member_id", req.MemberID,
		"operator_id", operatorID,
	)

	return record, nil
}

// GlobalUnbanUser removes global ban from a user
// Requirements 9.5: Unban user
func (s *GlobalUserStatusService) GlobalUnbanUser(ctx context.Context, tenantID, memberID string) error {
	err := s.repo.DeleteGlobalBanRecord(ctx, tenantID, memberID)
	if err != nil {
		return err
	}

	s.log.Info("User globally unbanned",
		"tenant_id", tenantID,
		"member_id", memberID,
	)

	return nil
}

// ListGlobalBannedUsers lists all globally banned users
// Requirements 9.4: Display banned user list
func (s *GlobalUserStatusService) ListGlobalBannedUsers(ctx context.Context, filter *models.GlobalBanListFilter) (*models.GlobalBanListResponse, error) {
	return s.repo.ListGlobalBannedUsers(ctx, filter)
}

// IsUserGloballyMuted checks if a user is globally muted
func (s *GlobalUserStatusService) IsUserGloballyMuted(ctx context.Context, tenantID, memberID string) (bool, *models.UserMuteRecord, error) {
	return s.repo.IsUserGloballyMuted(ctx, tenantID, memberID)
}

// IsUserGloballyBanned checks if a user is globally banned
func (s *GlobalUserStatusService) IsUserGloballyBanned(ctx context.Context, tenantID, memberID string) (bool, error) {
	return s.repo.IsUserGloballyBanned(ctx, tenantID, memberID)
}

// OnUserConnect handles user connection event
// Requirements 6.1: Record user connection to database
func (s *GlobalUserStatusService) OnUserConnect(tenantID, roomID, userID, nickname, avatar string) {
	ctx := context.Background()
	err := s.repo.RecordUserConnection(ctx, tenantID, roomID, userID, nickname, avatar)
	if err != nil {
		s.log.Error("Failed to record user connection",
			"error", err,
			"tenant_id", tenantID,
			"room_id", roomID,
			"user_id", userID,
		)
	}
}

// OnUserDisconnect handles user disconnection event
// Requirements 6.2: Update user online status on disconnect
func (s *GlobalUserStatusService) OnUserDisconnect(tenantID, roomID, userID string) {
	ctx := context.Background()
	err := s.repo.RecordUserDisconnection(ctx, tenantID, roomID, userID)
	if err != nil {
		s.log.Error("Failed to record user disconnection",
			"error", err,
			"tenant_id", tenantID,
			"room_id", roomID,
			"user_id", userID,
		)
	}
}

// GetOnlineUserCount gets online user count from database (fallback)
// Requirements 6.4: Fallback to database for online count
func (s *GlobalUserStatusService) GetOnlineUserCount(ctx context.Context, tenantID, roomID string) (int, error) {
	return s.repo.GetOnlineUserCount(ctx, tenantID, roomID)
}
