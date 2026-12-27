package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// GlobalUserStatusChecker checks global mute/ban status
type GlobalUserStatusChecker interface {
	IsUserGloballyMuted(ctx context.Context, tenantID, memberID string) (bool, *models.UserMuteRecord, error)
	IsUserGloballyBanned(ctx context.Context, tenantID, memberID string) (bool, error)
}

// CommentService handles comment management operations
type CommentService struct {
	db                  *database.PostgresPool
	repo                *repository.CommentRepository
	log                 *logger.Logger
	globalStatusChecker GlobalUserStatusChecker
}

// NewCommentService creates a new CommentService
func NewCommentService(db *database.PostgresPool, log *logger.Logger) *CommentService {
	return &CommentService{
		db:   db,
		repo: repository.NewCommentRepository(db),
		log:  log,
	}
}

// SetGlobalStatusChecker sets the global user status checker
// Requirements 8.4: Check global mute status before sending message
func (s *CommentService) SetGlobalStatusChecker(checker GlobalUserStatusChecker) {
	s.globalStatusChecker = checker
}

// GetUserInfo retrieves member nickname and avatar from the tenant members table.
func (s *CommentService) GetUserInfo(ctx context.Context, tenantID, memberID string) (string, string) {
	if s.db == nil || tenantID == "" || memberID == "" || memberID == "anonymous" {
		return "用户", ""
	}
	schema := database.GetSchemaName(tenantID)
	var nickname, avatar string
	query := fmt.Sprintf(
		`SELECT COALESCE(NULLIF(TRIM(nickname), ''), '用户'), COALESCE(avatar, '') FROM %s.members WHERE id = $1`,
		schema,
	)
	if err := s.db.Pool().QueryRow(ctx, query, memberID).Scan(&nickname, &avatar); err != nil {
		return "用户", ""
	}
	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		nickname = "用户"
	}
	return nickname, avatar
}

// ========== Comment Operations ==========

// CreateComment creates a new comment
func (s *CommentService) CreateComment(ctx context.Context, tenantID string, req *models.CreateCommentRequest, memberID, nickname, avatar string) (*models.RoomComment, error) {
	comment := &models.RoomComment{
		RoomID:   req.RoomID,
		MemberID: memberID,
		Nickname: nickname,
		Avatar:   avatar,
		Content:  req.Content,
		Status:   models.CommentStatusNormal,
		ParentID: req.ParentID,
		ReplyTo:  req.ReplyTo,
	}

	// Get reply-to user name if replying
	if req.ReplyTo != "" {
		replyComment, err := s.repo.GetCommentByID(ctx, tenantID, req.ReplyTo)
		if err == nil && replyComment != nil {
			comment.ReplyToName = replyComment.Nickname
		}
	}

	if err := s.repo.CreateComment(ctx, tenantID, comment); err != nil {
		return nil, err
	}

	s.log.Info("Comment created", "tenant_id", tenantID, "room_id", req.RoomID, "comment_id", comment.ID)
	return s.repo.GetCommentByID(ctx, tenantID, comment.ID)
}

// CreateCommentWithFilter creates a comment with sensitive word filtering
// Requirements 12.7: Auto-filter comments containing sensitive words
func (s *CommentService) CreateCommentWithFilter(ctx context.Context, tenantID string, req *models.CreateCommentRequest, memberID, nickname, avatar string) (*models.RoomComment, *models.SensitiveWordCheckResult, error) {
	// Check for sensitive words
	checkResult, err := s.CheckSensitiveWords(ctx, tenantID, req.RoomID, req.Content)
	if err != nil {
		return nil, nil, err
	}

	comment := &models.RoomComment{
		RoomID:   req.RoomID,
		MemberID: memberID,
		Nickname: nickname,
		Avatar:   avatar,
		Content:  req.Content,
		Status:   models.CommentStatusNormal,
		ParentID: req.ParentID,
		ReplyTo:  req.ReplyTo,
	}

	// If sensitive words found, mark as hidden
	if checkResult.HasSensitiveWord {
		comment.Status = models.CommentStatusHidden
		comment.Content = checkResult.FilteredContent // Store filtered content
	}

	// Get reply-to user name if replying
	if req.ReplyTo != "" {
		replyComment, err := s.repo.GetCommentByID(ctx, tenantID, req.ReplyTo)
		if err == nil && replyComment != nil {
			comment.ReplyToName = replyComment.Nickname
		}
	}

	if err := s.repo.CreateComment(ctx, tenantID, comment); err != nil {
		return nil, nil, err
	}

	s.log.Info("Comment created with filter", "tenant_id", tenantID, "room_id", req.RoomID, "comment_id", comment.ID, "has_sensitive", checkResult.HasSensitiveWord)
	
	createdComment, err := s.repo.GetCommentByID(ctx, tenantID, comment.ID)
	return createdComment, checkResult, err
}

// GetCommentByID gets a comment by ID
func (s *CommentService) GetCommentByID(ctx context.Context, tenantID, id string) (*models.RoomComment, error) {
	return s.repo.GetCommentByID(ctx, tenantID, id)
}

// ListComments lists comments with pagination and filtering
// Requirements 12.1: Display all comments, support filtering by user ID and type
func (s *CommentService) ListComments(ctx context.Context, tenantID string, filter *models.CommentFilter) (*models.CommentListResponse, error) {
	return s.repo.ListComments(ctx, tenantID, filter)
}

// DeleteComment deletes a comment
// Requirements 12.2: Delete comment from live room
func (s *CommentService) DeleteComment(ctx context.Context, tenantID, id string) error {
	if err := s.repo.DeleteComment(ctx, tenantID, id); err != nil {
		return err
	}
	s.log.Info("Comment deleted", "tenant_id", tenantID, "comment_id", id)
	return nil
}

// PinComment pins or unpins a comment
// Requirements 12.3: Pin comment to top right corner
func (s *CommentService) PinComment(ctx context.Context, tenantID, id string, isPinned bool) error {
	if err := s.repo.PinComment(ctx, tenantID, id, isPinned); err != nil {
		return err
	}
	s.log.Info("Comment pin status updated", "tenant_id", tenantID, "comment_id", id, "is_pinned", isPinned)
	return nil
}

// GetPinnedComment gets the pinned comment for a room
func (s *CommentService) GetPinnedComment(ctx context.Context, tenantID, roomID string) (*models.RoomComment, error) {
	return s.repo.GetPinnedComment(ctx, tenantID, roomID)
}

// ReplyToComment creates an official reply to a comment
// Requirements 12.6: Reply to comments as official
func (s *CommentService) ReplyToComment(ctx context.Context, tenantID, commentID, content, operatorName string) (*models.RoomComment, error) {
	// Get original comment
	original, err := s.repo.GetCommentByID(ctx, tenantID, commentID)
	if err != nil {
		return nil, err
	}

	reply := &models.RoomComment{
		RoomID:      original.RoomID,
		MemberID:    "operator", // Special ID for operator
		Nickname:    operatorName,
		Content:     content,
		Status:      models.CommentStatusNormal,
		IsOfficial:  true,
		ParentID:    original.ID,
		ReplyTo:     original.ID,
		ReplyToName: original.Nickname,
	}

	if err := s.repo.CreateComment(ctx, tenantID, reply); err != nil {
		return nil, err
	}

	s.log.Info("Official reply created", "tenant_id", tenantID, "comment_id", commentID, "reply_id", reply.ID)
	return s.repo.GetCommentByID(ctx, tenantID, reply.ID)
}

// ========== User Status Operations ==========

// MuteUser mutes a user in a room
// Requirements 12.4: Mute user in live room
func (s *CommentService) MuteUser(ctx context.Context, tenantID, roomID string, req *models.MuteUserRequest) error {
	status := &models.RoomUserStatus{
		RoomID:   roomID,
		MemberID: req.MemberID,
		Status:   models.UserStatusMuted,
		Reason:   req.Reason,
	}

	// Set expiration if duration is specified
	if req.Duration > 0 {
		expireAt := time.Now().Add(time.Duration(req.Duration) * time.Minute)
		status.ExpireAt = &expireAt
	}

	if err := s.repo.CreateOrUpdateUserStatus(ctx, tenantID, status); err != nil {
		return err
	}

	s.log.Info("User muted", "tenant_id", tenantID, "room_id", roomID, "member_id", req.MemberID, "duration", req.Duration)
	return nil
}

// BanUser bans a user from a room
// Requirements 12.5: Ban user from live room
func (s *CommentService) BanUser(ctx context.Context, tenantID, roomID string, req *models.BanUserRequest) error {
	status := &models.RoomUserStatus{
		RoomID:   roomID,
		MemberID: req.MemberID,
		Status:   models.UserStatusBanned,
		Reason:   req.Reason,
	}

	if err := s.repo.CreateOrUpdateUserStatus(ctx, tenantID, status); err != nil {
		return err
	}

	s.log.Info("User banned", "tenant_id", tenantID, "room_id", roomID, "member_id", req.MemberID)
	return nil
}

// UnmuteUser unmutes a user
func (s *CommentService) UnmuteUser(ctx context.Context, tenantID, roomID, memberID string) error {
	if err := s.repo.RemoveUserStatus(ctx, tenantID, roomID, memberID); err != nil {
		return err
	}
	s.log.Info("User unmuted", "tenant_id", tenantID, "room_id", roomID, "member_id", memberID)
	return nil
}

// UnbanUser unbans a user
func (s *CommentService) UnbanUser(ctx context.Context, tenantID, roomID, memberID string) error {
	if err := s.repo.RemoveUserStatus(ctx, tenantID, roomID, memberID); err != nil {
		return err
	}
	s.log.Info("User unbanned", "tenant_id", tenantID, "room_id", roomID, "member_id", memberID)
	return nil
}

// GetUserStatus gets a user's status in a room
func (s *CommentService) GetUserStatus(ctx context.Context, tenantID, roomID, memberID string) (*models.RoomUserStatus, error) {
	status, err := s.repo.GetUserStatus(ctx, tenantID, roomID, memberID)
	if err != nil {
		return nil, err
	}
	
	// If no status found, return normal status
	if status == nil {
		return &models.RoomUserStatus{
			RoomID:   roomID,
			MemberID: memberID,
			Status:   models.UserStatusNormal,
		}, nil
	}

	// Check if mute has expired
	if status.Status == models.UserStatusMuted && status.ExpireAt != nil {
		if time.Now().After(*status.ExpireAt) {
			// Mute has expired, remove status
			s.repo.RemoveUserStatus(ctx, tenantID, roomID, memberID)
			return &models.RoomUserStatus{
				RoomID:   roomID,
				MemberID: memberID,
				Status:   models.UserStatusNormal,
			}, nil
		}
	}

	return status, nil
}

// ListUserStatuses lists user statuses with pagination
func (s *CommentService) ListUserStatuses(ctx context.Context, tenantID string, filter *models.UserStatusFilter) (*models.UserStatusListResponse, error) {
	return s.repo.ListUserStatuses(ctx, tenantID, filter)
}

// CanUserComment checks if a user can comment in a room
// Requirements 8.4: Check global mute status before sending message
func (s *CommentService) CanUserComment(ctx context.Context, tenantID, roomID, memberID string) (bool, string) {
	// First check global mute status
	// Requirements 8.4: Muted users cannot send danmaku
	if s.globalStatusChecker != nil {
		muted, record, err := s.globalStatusChecker.IsUserGloballyMuted(ctx, tenantID, memberID)
		if err == nil && muted && record != nil {
			remaining := record.GetRemainingSeconds()
			if remaining > 0 {
				return false, formatMuteMessage(remaining)
			} else if remaining == -1 {
				return false, "您已被永久禁言"
			}
			return false, "您已被禁言"
		}
	}

	// Then check room-level status
	status, err := s.GetUserStatus(ctx, tenantID, roomID, memberID)
	if err != nil {
		return false, "failed to check user status"
	}

	switch status.Status {
	case models.UserStatusMuted:
		return false, "you are muted in this room"
	case models.UserStatusBanned:
		return false, "you are banned from this room"
	default:
		return true, ""
	}
}

// formatMuteMessage formats mute remaining time into human-readable message
func formatMuteMessage(seconds int64) string {
	if seconds < 60 {
		return "您已被禁言，剩余不到1分钟"
	}
	minutes := seconds / 60
	if minutes < 60 {
		return "您已被禁言，剩余" + strconv.FormatInt(minutes, 10) + "分钟"
	}
	hours := minutes / 60
	if hours < 24 {
		return "您已被禁言，剩余" + strconv.FormatInt(hours, 10) + "小时"
	}
	days := hours / 24
	return "您已被禁言，剩余" + strconv.FormatInt(days, 10) + "天"
}

// CanUserEnterRoom checks if a user can enter a room
// Requirements 9.3: Banned users cannot enter any live room
func (s *CommentService) CanUserEnterRoom(ctx context.Context, tenantID, roomID, memberID string) (bool, string) {
	// First check global ban status
	// Requirements 9.3: Globally banned users cannot enter any live room
	if s.globalStatusChecker != nil {
		banned, err := s.globalStatusChecker.IsUserGloballyBanned(ctx, tenantID, memberID)
		if err == nil && banned {
			return false, "多次尝试连接失败"
		}
	}

	// Then check room-level status
	status, err := s.GetUserStatus(ctx, tenantID, roomID, memberID)
	if err != nil {
		return false, "failed to check user status"
	}

	if status.Status == models.UserStatusBanned {
		return false, "you are banned from this room"
	}

	return true, ""
}

// ========== Sensitive Word Operations ==========

// CreateSensitiveWord creates a new sensitive word
// Requirements 12.7: Sensitive word filtering
func (s *CommentService) CreateSensitiveWord(ctx context.Context, tenantID string, req *models.CreateSensitiveWordRequest) (*models.SensitiveWord, error) {
	word := &models.SensitiveWord{
		Word:     strings.TrimSpace(req.Word),
		IsGlobal: req.IsGlobal,
		RoomID:   req.RoomID,
	}

	if err := s.repo.CreateSensitiveWord(ctx, tenantID, word); err != nil {
		return nil, err
	}

	s.log.Info("Sensitive word created", "tenant_id", tenantID, "word", word.Word, "is_global", word.IsGlobal)
	return word, nil
}

// BatchCreateSensitiveWords creates multiple sensitive words
func (s *CommentService) BatchCreateSensitiveWords(ctx context.Context, tenantID string, req *models.BatchCreateSensitiveWordsRequest) (int, error) {
	count := 0
	for _, w := range req.Words {
		word := &models.SensitiveWord{
			Word:     strings.TrimSpace(w),
			IsGlobal: req.IsGlobal,
			RoomID:   req.RoomID,
		}
		if err := s.repo.CreateSensitiveWord(ctx, tenantID, word); err == nil {
			count++
		}
	}

	s.log.Info("Batch sensitive words created", "tenant_id", tenantID, "count", count)
	return count, nil
}

// ListSensitiveWords lists sensitive words with pagination
func (s *CommentService) ListSensitiveWords(ctx context.Context, tenantID string, filter *models.SensitiveWordFilter) (*models.SensitiveWordListResponse, error) {
	return s.repo.ListSensitiveWords(ctx, tenantID, filter)
}

// DeleteSensitiveWord deletes a sensitive word
func (s *CommentService) DeleteSensitiveWord(ctx context.Context, tenantID, id string) error {
	if err := s.repo.DeleteSensitiveWord(ctx, tenantID, id); err != nil {
		return err
	}
	s.log.Info("Sensitive word deleted", "tenant_id", tenantID, "id", id)
	return nil
}

// CheckSensitiveWords checks content for sensitive words
// Requirements 12.7: Auto-filter comments containing sensitive words
func (s *CommentService) CheckSensitiveWords(ctx context.Context, tenantID, roomID, content string) (*models.SensitiveWordCheckResult, error) {
	words, err := s.repo.GetAllSensitiveWords(ctx, tenantID, roomID)
	if err != nil {
		return nil, err
	}

	result := &models.SensitiveWordCheckResult{
		HasSensitiveWord: false,
		FoundWords:       []string{},
		FilteredContent:  content,
	}

	contentLower := strings.ToLower(content)
	for _, word := range words {
		wordLower := strings.ToLower(word)
		if strings.Contains(contentLower, wordLower) {
			result.HasSensitiveWord = true
			result.FoundWords = append(result.FoundWords, word)
			// Replace sensitive word with asterisks
			result.FilteredContent = strings.ReplaceAll(
				result.FilteredContent,
				word,
				strings.Repeat("*", len(word)),
			)
		}
	}

	return result, nil
}
