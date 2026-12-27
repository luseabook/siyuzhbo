package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// LiveRoomService handles live room management operations
type LiveRoomService struct {
	db           *database.PostgresPool
	repo         *repository.LiveRoomRepository
	log          *logger.Logger
	pusher       *LiveScreenDataPusher
	adminBaseURL string
}

// NewLiveRoomService creates a new LiveRoomService
func NewLiveRoomService(db *database.PostgresPool, log *logger.Logger) *LiveRoomService {
	return &LiveRoomService{
		db:           db,
		repo:         repository.NewLiveRoomRepository(db),
		log:          log,
		adminBaseURL: "http://localhost:8080", // 默认值
	}
}

// NewLiveRoomServiceWithConfig creates a new LiveRoomService with admin config
func NewLiveRoomServiceWithConfig(db *database.PostgresPool, log *logger.Logger, adminBaseURL string) *LiveRoomService {
	if adminBaseURL == "" {
		adminBaseURL = "http://localhost:8080"
	}
	return &LiveRoomService{
		db:           db,
		repo:         repository.NewLiveRoomRepository(db),
		log:          log,
		adminBaseURL: adminBaseURL,
	}
}

// SetPusher sets the WebSocket pusher for real-time notifications
func (s *LiveRoomService) SetPusher(pusher *LiveScreenDataPusher) {
	s.pusher = pusher
}

// Create creates a new live room
// Requirements 11.1: Create live room with name, cover, background, start time (auto-approved)
func (s *LiveRoomService) Create(ctx context.Context, tenantID string, req *models.CreateRoomRequest) (*models.LiveRoom, error) {
	// Set default features if not provided
	features := req.Features
	if features == nil {
		features = s.getDefaultFeatures()
	}

	room := &models.LiveRoom{
		Name:           req.Name,
		Cover:          req.Cover,
		Background:     req.Background,
		Icon:           req.Icon,
		Description:    req.Description,
		Type:           req.Type,
		DisplayMode:    req.DisplayMode,
		ViewMode:       req.ViewMode,
		Password:       req.Password,
		Status:         models.LiveRoomStatusPending,
		ScheduledAt:    req.ScheduledAt,
		EnablePlayback: req.EnablePlayback,
		IsVisible:      true,
		AnchorID:       req.AnchorID,
		Features:       features,
		Marquee:        req.Marquee,
		SignIn:         req.SignIn,
		SensitiveWords: req.SensitiveWords,
	}

	if err := s.repo.Create(ctx, tenantID, room); err != nil {
		return nil, err
	}

	s.log.Info("Live room created", "tenant_id", tenantID, "room_id", room.ID, "name", room.Name)

	return s.repo.GetByID(ctx, tenantID, room.ID)
}

// getDefaultFeatures returns default feature settings
func (s *LiveRoomService) getDefaultFeatures() *models.LiveRoomFeatures {
	return &models.LiveRoomFeatures{
		EnableRedPacketRecord: true,
		EnableEmoji:           true,
		EnableEnterMessage:    true,
		EnableOrderMessage:    true,
		EnableShare:           true,
		EnableLike:            true,
		EnableInviteCard:      false,
		EnableMiniShare:       true,
		EnablePrizeRecord:     true,
		EnableWithdraw:        true,
		EnableMemberCenter:    true,
		EnableMyOrders:        true,
		EnableCouponEntry:     true,
		ShowOrderAvatar:       true,
		ShowOrderNickname:     true,
		ShowOrderQuantity:     true,
		EnableAntiIdle:        false,
		EnableMarquee:         false,
		EnableSignIn:          false,
		EnableCoupon:          true,
		EnableVideo:           true,
		EnableCoHost:          false,
	}
}

// GetByID gets a live room by ID
func (s *LiveRoomService) GetByID(ctx context.Context, tenantID, id string) (*models.LiveRoom, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Update updates a live room
// Requirements 11.2: Update live room configuration
func (s *LiveRoomService) Update(ctx context.Context, tenantID, id string, req *models.UpdateRoomRequest) (*models.LiveRoom, error) {
	room, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Live room updated", "tenant_id", tenantID, "room_id", id)
	return room, nil
}

// Delete deletes a live room
func (s *LiveRoomService) Delete(ctx context.Context, tenantID, id string) error {
	// Get room first to log the name
	room, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Live room deleted", "tenant_id", tenantID, "room_id", id, "name", room.Name)
	return nil
}

// List lists live rooms with pagination and filtering
func (s *LiveRoomService) List(ctx context.Context, tenantID string, filter *models.RoomFilter) (*models.RoomListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// Copy copies a live room with new name
// Requirements 11.2: Copy existing room configuration
func (s *LiveRoomService) Copy(ctx context.Context, tenantID, sourceID string, req *models.CopyRoomRequest) (*models.LiveRoom, error) {
	// Get source room
	source, err := s.repo.GetByID(ctx, tenantID, sourceID)
	if err != nil {
		return nil, err
	}

	// Create new room with copied configuration
	newRoom := &models.LiveRoom{
		Name:           req.Name,
		Cover:          source.Cover,
		Background:     source.Background,
		Icon:           source.Icon,
		Description:    source.Description,
		Type:           source.Type,
		DisplayMode:    source.DisplayMode,
		ViewMode:       source.ViewMode,
		Password:       source.Password,
		Status:         models.LiveRoomStatusPending,
		ScheduledAt:    req.ScheduledAt,
		EnablePlayback: source.EnablePlayback,
		IsVisible:      true,
		AnchorID:       source.AnchorID,
		Features:       source.Features,
		Marquee:        source.Marquee,
		SignIn:         source.SignIn,
		SensitiveWords: source.SensitiveWords,
	}

	if err := s.repo.Create(ctx, tenantID, newRoom); err != nil {
		return nil, err
	}

	s.log.Info("Live room copied", "tenant_id", tenantID, "source_id", sourceID, "new_id", newRoom.ID, "name", newRoom.Name)

	return s.repo.GetByID(ctx, tenantID, newRoom.ID)
}

// StartLive starts a live room
func (s *LiveRoomService) StartLive(ctx context.Context, tenantID, id string) error {
	room, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if room.Status == models.LiveRoomStatusEnded {
		return fmt.Errorf("cannot start an ended live room")
	}

	if err := s.repo.UpdateStatus(ctx, tenantID, id, models.LiveRoomStatusLive); err != nil {
		return err
	}

	s.log.Info("Live room started", "tenant_id", tenantID, "room_id", id)
	return nil
}

// EndLive ends a live room
// Requirements 18.1: Auto-generate playback after live ends (if enabled)
func (s *LiveRoomService) EndLive(ctx context.Context, tenantID, id string) error {
	room, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if room.Status == models.LiveRoomStatusEnded {
		return fmt.Errorf("live room already ended")
	}

	// Call admin-backend to forbid the stream
	if room.Status == models.LiveRoomStatusLive || room.Status == models.LiveRoomStatusPushing {
		if err := s.forbidStream(tenantID, id); err != nil {
			s.log.Warn("Failed to forbid stream via admin API", "error", err, "room_id", id)
			// Continue to update status even if forbid fails
		}
	}

	if err := s.repo.UpdateStatus(ctx, tenantID, id, models.LiveRoomStatusEnded); err != nil {
		return err
	}

	s.log.Info("Live room ended", "tenant_id", tenantID, "room_id", id)

	// Note: Playback generation is triggered separately via the playback service
	// This allows for async processing and better error handling
	// The operator can call POST /rooms/:id/playback/generate to trigger playback generation

	return nil
}

// forbidStream calls admin-backend to stop the live stream
func (s *LiveRoomService) forbidStream(tenantID, roomID string) error {
	reqBody := map[string]string{
		"tenant_id": tenantID,
		"room_id":   roomID,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	url := s.adminBaseURL + "/api/v1/live/forbid"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to call admin API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("admin API returned status %d", resp.StatusCode)
	}

	s.log.Info("Stream forbidden via admin API", "tenant_id", tenantID, "room_id", roomID)
	return nil
}

// UpdateFeatures updates live room features
// Requirements 11.6, 11.7, 11.8: Feature switches configuration
func (s *LiveRoomService) UpdateFeatures(ctx context.Context, tenantID, id string, features *models.LiveRoomFeatures) error {
	if err := s.repo.UpdateFeatures(ctx, tenantID, id, features); err != nil {
		return err
	}
	s.log.Info("Live room features updated", "tenant_id", tenantID, "room_id", id)
	return nil
}

// UpdateMarquee updates live room marquee settings
// Requirements 11.9: Marquee configuration
func (s *LiveRoomService) UpdateMarquee(ctx context.Context, tenantID, id string, marquee *models.LiveRoomMarquee) error {
	if err := s.repo.UpdateMarquee(ctx, tenantID, id, marquee); err != nil {
		return err
	}
	s.log.Info("Live room marquee updated", "tenant_id", tenantID, "room_id", id)
	return nil
}

// UpdateSignIn updates live room sign-in settings
// Requirements 11.10: Sign-in configuration
func (s *LiveRoomService) UpdateSignIn(ctx context.Context, tenantID, id string, signIn *models.LiveRoomSignIn) error {
	if err := s.repo.UpdateSignIn(ctx, tenantID, id, signIn); err != nil {
		return err
	}
	s.log.Info("Live room sign-in updated", "tenant_id", tenantID, "room_id", id)
	return nil
}

// UpdateSensitiveWords updates live room sensitive words
// Requirements 11.13: Sensitive words configuration
func (s *LiveRoomService) UpdateSensitiveWords(ctx context.Context, tenantID, id string, words []string) error {
	if err := s.repo.UpdateSensitiveWords(ctx, tenantID, id, words); err != nil {
		return err
	}
	s.log.Info("Live room sensitive words updated", "tenant_id", tenantID, "room_id", id)
	return nil
}

// GenerateURLScheme generates a mini program URL scheme for the room
// Requirements 33.1, 33.2: Mini program URL scheme generation
// Note: In production, this should call WeChat API to generate actual URL scheme
func (s *LiveRoomService) GenerateURLScheme(ctx context.Context, tenantID, id, shopName string) (*models.RoomURLScheme, error) {
	// Verify room exists
	room, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	// Generate a short code (in production, this would come from WeChat API)
	shortCode := generateShortCode()

	// Generate scheme URL (in production, this would be the actual WeChat URL scheme)
	scheme := fmt.Sprintf("weixin://dl/business/?t=%s", shortCode)

	// Generate short link format
	shortLink := fmt.Sprintf("#小程序://%s/%s", shopName, shortCode)

	// Update room with URL scheme
	if err := s.repo.UpdateURLScheme(ctx, tenantID, id, scheme, shortLink); err != nil {
		return nil, err
	}

	s.log.Info("URL scheme generated", "tenant_id", tenantID, "room_id", id, "short_link", shortLink)

	return &models.RoomURLScheme{
		RoomID:    room.ID,
		Scheme:    scheme,
		ShortLink: shortLink,
		ShortCode: shortCode,
		CreatedAt: room.CreatedAt,
	}, nil
}

// generateShortCode generates a random short code
func generateShortCode() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// GetURLScheme gets the URL scheme for a room
func (s *LiveRoomService) GetURLScheme(ctx context.Context, tenantID, id string) (*models.RoomURLScheme, error) {
	room, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	if room.URLScheme == "" {
		return nil, fmt.Errorf("URL scheme not generated for this room")
	}

	// Extract short code from scheme
	shortCode := ""
	if len(room.URLScheme) > 25 {
		shortCode = room.URLScheme[25:] // Extract after "weixin://dl/business/?t="
	}

	return &models.RoomURLScheme{
		RoomID:    room.ID,
		Scheme:    room.URLScheme,
		ShortLink: room.ShortLink,
		ShortCode: shortCode,
		CreatedAt: room.CreatedAt,
	}, nil
}

// SetVisibility sets room visibility
func (s *LiveRoomService) SetVisibility(ctx context.Context, tenantID, id string, visible bool) error {
	req := &models.UpdateRoomRequest{
		IsVisible: &visible,
	}
	_, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return err
	}
	s.log.Info("Live room visibility updated", "tenant_id", tenantID, "room_id", id, "visible", visible)
	return nil
}

// SetRts sets room RTS mode
func (s *LiveRoomService) SetRts(ctx context.Context, tenantID, id string, useRts bool) error {
	req := &models.UpdateRoomRequest{
		UseRts: &useRts,
	}
	_, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return err
	}
	s.log.Info("Live room RTS setting updated", "tenant_id", tenantID, "room_id", id, "use_rts", useRts)
	return nil
}

// IncrementViewCount increments view count
func (s *LiveRoomService) IncrementViewCount(ctx context.Context, tenantID, id string) error {
	return s.repo.IncrementViewCount(ctx, tenantID, id)
}

// IncrementLikeCount increments like count
func (s *LiveRoomService) IncrementLikeCount(ctx context.Context, tenantID, id string) error {
	return s.repo.IncrementLikeCount(ctx, tenantID, id)
}

// UpdateSalesStats updates sales statistics
func (s *LiveRoomService) UpdateSalesStats(ctx context.Context, tenantID, id string, amount float64, orderCount int) error {
	return s.repo.UpdateSalesStats(ctx, tenantID, id, amount, orderCount)
}

// DecrementOnlineCount decrements online count when user leaves
func (s *LiveRoomService) DecrementOnlineCount(ctx context.Context, tenantID, id string) error {
	return s.repo.DecrementOnlineCount(ctx, tenantID, id)
}

// RecordUserLeave records user leave event for analytics
func (s *LiveRoomService) RecordUserLeave(ctx context.Context, tenantID, roomID, userID string) {
	s.log.Info("User left room", "tenant_id", tenantID, "room_id", roomID, "user_id", userID)
	// In production, this could write to analytics table or send to message queue
}

// CanUserSendDanmaku checks if user can send danmaku (not muted or banned)
func (s *LiveRoomService) CanUserSendDanmaku(ctx context.Context, tenantID, roomID, userID string) (bool, string) {
	status, err := s.repo.GetUserStatus(ctx, tenantID, roomID, userID)
	if err != nil {
		// If no status record, user is normal
		return true, ""
	}

	if status.Status == "banned" {
		return false, "您已被禁止进入该直播间"
	}
	if status.Status == "muted" {
		// Check if mute has expired
		if status.ExpireAt != nil && status.ExpireAt.Before(time.Now()) {
			return true, ""
		}
		return false, "您已被禁言"
	}

	return true, ""
}

// SendDanmaku sends a danmaku with sensitive word filtering
func (s *LiveRoomService) SendDanmaku(ctx context.Context, tenantID, roomID string, req *models.SendDanmakuRequest, userID, nickname, avatar string) (*models.Danmaku, error) {
	// Get room to check sensitive words
	room, err := s.repo.GetByID(ctx, tenantID, roomID)
	if err != nil {
		return nil, err
	}

	// Filter sensitive words
	content := req.Content
	if len(room.SensitiveWords) > 0 {
		content = filterSensitiveWords(content, room.SensitiveWords)
	}

	// Set defaults
	color := req.Color
	if color == "" {
		color = "#FFFFFF"
	}
	danmakuType := req.Type
	if danmakuType == "" {
		danmakuType = "scroll"
	}

	danmaku := &models.Danmaku{
		ID:        generateID(),
		RoomID:    roomID,
		UserID:    userID,
		Nickname:  nickname,
		Avatar:    avatar,
		Content:   content,
		Color:     color,
		Type:      danmakuType,
		CreatedAt: time.Now(),
	}

	// Save danmaku
	if err := s.repo.SaveDanmaku(ctx, tenantID, danmaku); err != nil {
		return nil, err
	}

	// Push danmaku to WebSocket clients
	if s.pusher != nil {
		s.pusher.PushDanmaku(tenantID, roomID, danmaku)
	}

	s.log.Info("Danmaku sent", "tenant_id", tenantID, "room_id", roomID, "user_id", userID)
	return danmaku, nil
}

// filterSensitiveWords replaces sensitive words with asterisks
func filterSensitiveWords(content string, words []string) string {
	result := content
	for _, word := range words {
		if word == "" {
			continue
		}
		replacement := ""
		for range word {
			replacement += "*"
		}
		result = strings.ReplaceAll(result, word, replacement)
	}
	return result
}

// generateID generates a unique ID
func generateID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// CheckWhitelist checks if a user is in the room's whitelist
func (s *LiveRoomService) CheckWhitelist(ctx context.Context, tenantID, roomID, userID string) (bool, error) {
	return s.repo.CheckWhitelist(ctx, tenantID, roomID, userID)
}

// GetUserInfo gets user's nickname and avatar from members table
func (s *LiveRoomService) GetUserInfo(ctx context.Context, tenantID, userID string) (nickname, avatar string) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT COALESCE(nickname, ''), COALESCE(avatar, '')
		FROM %s.members WHERE id = $1
	`, schema)

	err := s.db.Pool().QueryRow(ctx, query, userID).Scan(&nickname, &avatar)
	if err != nil {
		// Return default values if user not found
		return "用户", ""
	}

	// If nickname is empty, return default
	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		nickname = "用户"
	}

	return nickname, avatar
}
