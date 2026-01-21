package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// PlaybackService handles playback management operations
type PlaybackService struct {
	db           *database.PostgresPool
	repo         *repository.PlaybackRepository
	liveRoomRepo *repository.LiveRoomRepository
	log          *logger.Logger
}

// NewPlaybackService creates a new PlaybackService
func NewPlaybackService(db *database.PostgresPool, log *logger.Logger) *PlaybackService {
	return &PlaybackService{
		db:           db,
		repo:         repository.NewPlaybackRepository(db),
		liveRoomRepo: repository.NewLiveRoomRepository(db),
		log:          log,
	}
}

// Create creates a new playback record
// Requirements 18.1: Auto-generate playback after live ends
func (s *PlaybackService) Create(ctx context.Context, tenantID string, req *models.CreatePlaybackRequest) (*models.Playback, error) {
	// Verify room exists
	room, err := s.liveRoomRepo.GetByID(ctx, tenantID, req.RoomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get live room: %w", err)
	}

	// Set default title from room name if not provided
	title := req.Title
	if title == "" {
		title = room.Name + " - 回放"
	}

	// Set default cover from room cover if not provided
	cover := req.Cover
	if cover == "" {
		cover = room.Cover
	}

	playback := &models.Playback{
		RoomID:      req.RoomID,
		Title:       title,
		Cover:       cover,
		Description: req.Description,
		VideoURL:    req.VideoURL,
		Duration:    req.Duration,
		FileSize:    req.FileSize,
		Status:      models.PlaybackStatusProcessing,
		Visibility:  models.PlaybackVisibilityPublic,
		ViewCount:   0,
		LiveStartAt: req.LiveStartAt,
		LiveEndAt:   req.LiveEndAt,
	}

	// If video URL is provided, set status to ready
	if req.VideoURL != "" {
		playback.Status = models.PlaybackStatusReady
	}

	if err := s.repo.Create(ctx, tenantID, playback); err != nil {
		return nil, err
	}

	s.log.Info("Playback created", "tenant_id", tenantID, "playback_id", playback.ID, "room_id", req.RoomID)

	return s.repo.GetByID(ctx, tenantID, playback.ID)
}

// GeneratePlaybackForRoom generates a playback record when live ends
// Requirements 18.1: Auto-generate playback after live ends
func (s *PlaybackService) GeneratePlaybackForRoom(ctx context.Context, tenantID, roomID string) (*models.Playback, error) {
	// Get room info
	room, err := s.liveRoomRepo.GetByID(ctx, tenantID, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get live room: %w", err)
	}

	// Check if playback is enabled for this room
	if !room.EnablePlayback {
		return nil, fmt.Errorf("playback is not enabled for this room")
	}

	// Check if room has ended
	if room.Status != models.LiveRoomStatusEnded {
		return nil, fmt.Errorf("live room has not ended yet")
	}

	// Create playback record
	playback := &models.Playback{
		RoomID:      roomID,
		Title:       room.Name + " - 回放",
		Cover:       room.Cover,
		Description: room.Description,
		Status:      models.PlaybackStatusProcessing,
		Visibility:  models.PlaybackVisibilityPublic,
		ViewCount:   0,
		LiveStartAt: room.StartedAt,
		LiveEndAt:   room.EndedAt,
	}

	if err := s.repo.Create(ctx, tenantID, playback); err != nil {
		return nil, err
	}

	s.log.Info("Playback generation started", "tenant_id", tenantID, "playback_id", playback.ID, "room_id", roomID)

	// In production, this would trigger an async job to process the recording
	// For now, we just create the record in processing status

	return s.repo.GetByID(ctx, tenantID, playback.ID)
}

// GetByID gets a playback by ID
func (s *PlaybackService) GetByID(ctx context.Context, tenantID, id string) (*models.Playback, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// GetByRoomID gets playback by room ID
func (s *PlaybackService) GetByRoomID(ctx context.Context, tenantID, roomID string) (*models.Playback, error) {
	return s.repo.GetByRoomID(ctx, tenantID, roomID)
}

// Update updates a playback
// Requirements 18.3: Edit playback title, cover, description
func (s *PlaybackService) Update(ctx context.Context, tenantID, id string, req *models.UpdatePlaybackRequest) (*models.Playback, error) {
	playback, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Playback updated", "tenant_id", tenantID, "playback_id", id)
	return playback, nil
}

// UpdateStatus updates playback status (used by recording processor)
func (s *PlaybackService) UpdateStatus(ctx context.Context, tenantID, id string, req *models.UpdatePlaybackStatusRequest) error {
	if err := s.repo.UpdateStatus(ctx, tenantID, id, req); err != nil {
		return err
	}

	s.log.Info("Playback status updated", "tenant_id", tenantID, "playback_id", id, "status", req.Status)
	return nil
}

// Delete deletes a playback
// Requirements 18.4: Delete playback
func (s *PlaybackService) Delete(ctx context.Context, tenantID, id string) error {
	// Get playback first to log info
	playback, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Playback deleted", "tenant_id", tenantID, "playback_id", id, "title", playback.Title)
	return nil
}

// List lists playbacks with pagination and filtering
// Requirements 18.2: View playback list with time, duration, view count
func (s *PlaybackService) List(ctx context.Context, tenantID string, filter *models.PlaybackFilter) (*models.PlaybackListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// SetVisibility sets playback visibility
// Requirements 18.5: Set playback visibility (public, hidden, whitelist)
func (s *PlaybackService) SetVisibility(ctx context.Context, tenantID, id string, visibility models.PlaybackVisibility) error {
	req := &models.UpdatePlaybackRequest{
		Visibility: &visibility,
	}
	_, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return err
	}

	s.log.Info("Playback visibility updated", "tenant_id", tenantID, "playback_id", id, "visibility", visibility)
	return nil
}

// IncrementViewCount increments view count
func (s *PlaybackService) IncrementViewCount(ctx context.Context, tenantID, id string) error {
	return s.repo.IncrementViewCount(ctx, tenantID, id)
}

// GetStatistics gets playback statistics
func (s *PlaybackService) GetStatistics(ctx context.Context, tenantID string) (*models.PlaybackStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}

// UserGetPlayback gets playback for user viewing (checks visibility)
func (s *PlaybackService) UserGetPlayback(ctx context.Context, tenantID, id string) (*models.Playback, error) {
	playback, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	// Check visibility
	if playback.Visibility == models.PlaybackVisibilityHidden {
		return nil, fmt.Errorf("playback is not available")
	}

	// Check status
	if playback.Status != models.PlaybackStatusReady {
		return nil, fmt.Errorf("playback is not ready")
	}

	// Increment view count
	s.repo.IncrementViewCount(ctx, tenantID, id)

	return playback, nil
}

// UserListPlaybacks lists playbacks for user viewing (only public and ready)
func (s *PlaybackService) UserListPlaybacks(ctx context.Context, tenantID string, filter *models.PlaybackFilter) (*models.PlaybackListResponse, error) {
	// Force visibility to public and status to ready for user listing
	filter.Visibility = models.PlaybackVisibilityPublic
	filter.Status = models.PlaybackStatusReady

	return s.repo.List(ctx, tenantID, filter)
}
