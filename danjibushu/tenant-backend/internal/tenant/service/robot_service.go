package service

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// RobotService handles robot management operations
type RobotService struct {
	db   *database.PostgresPool
	repo *repository.RobotRepository
	log  *logger.Logger
	
	// Active robot goroutines management
	activeRobots map[string]chan struct{} // roomRobotID -> stop channel
	robotMutex   sync.RWMutex
}

// NewRobotService creates a new RobotService
func NewRobotService(db *database.PostgresPool, log *logger.Logger) *RobotService {
	return &RobotService{
		db:           db,
		repo:         repository.NewRobotRepository(db),
		log:          log,
		activeRobots: make(map[string]chan struct{}),
	}
}

// ============== Robot CRUD Operations ==============

// Create creates a new robot
// Requirements 22.1: Create robot with nickname and avatar
func (s *RobotService) Create(ctx context.Context, tenantID string, req *models.CreateRobotRequest) (*models.Robot, error) {
	robot := &models.Robot{
		Nickname: req.Nickname,
		Avatar:   req.Avatar,
		Gender:   req.Gender,
		Content:  req.Content,
	}

	if err := s.repo.Create(ctx, tenantID, robot); err != nil {
		return nil, err
	}

	s.log.Info("Robot created", "tenant_id", tenantID, "robot_id", robot.ID, "nickname", robot.Nickname)
	return s.repo.GetByID(ctx, tenantID, robot.ID)
}

// GetByID gets a robot by ID
func (s *RobotService) GetByID(ctx context.Context, tenantID, id string) (*models.Robot, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

// Update updates a robot
// Requirements 22.2: Update robot information
func (s *RobotService) Update(ctx context.Context, tenantID, id string, req *models.UpdateRobotRequest) (*models.Robot, error) {
	robot, err := s.repo.Update(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Robot updated", "tenant_id", tenantID, "robot_id", id)
	return robot, nil
}

// Delete deletes a robot
// Requirements 22.3: Delete robot
func (s *RobotService) Delete(ctx context.Context, tenantID, id string) error {
	robot, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Robot deleted", "tenant_id", tenantID, "robot_id", id, "nickname", robot.Nickname)
	return nil
}

// List lists robots with pagination
func (s *RobotService) List(ctx context.Context, tenantID string, filter *models.RobotFilter) (*models.RobotListResponse, error) {
	return s.repo.List(ctx, tenantID, filter)
}

// ListAll lists all robots without pagination
func (s *RobotService) ListAll(ctx context.Context, tenantID string) ([]*models.Robot, error) {
	return s.repo.ListAll(ctx, tenantID)
}

// ============== Room Robot Operations ==============

// AddRobotToRoom adds a robot to a room
// Requirements 22.4: Assign robot to live room
func (s *RobotService) AddRobotToRoom(ctx context.Context, tenantID, roomID string, req *models.AddRoomRobotRequest) (*models.RoomRobot, error) {
	// Verify robot exists
	robot, err := s.repo.GetByID(ctx, tenantID, req.RobotID)
	if err != nil {
		return nil, fmt.Errorf("robot not found: %w", err)
	}

	// Use robot's default content if not provided
	content := req.Content
	if len(content) == 0 {
		content = robot.Content
	}

	sendInterval := req.SendInterval
	if sendInterval == 0 {
		sendInterval = 30 // Default 30 seconds
	}

	roomRobot := &models.RoomRobot{
		RoomID:       roomID,
		RobotID:      req.RobotID,
		Content:      content,
		AutoSend:     req.AutoSend,
		SendInterval: sendInterval,
	}

	if err := s.repo.AddRobotToRoom(ctx, tenantID, roomRobot); err != nil {
		return nil, err
	}

	s.log.Info("Robot added to room", "tenant_id", tenantID, "room_id", roomID, "robot_id", req.RobotID)
	return s.repo.GetRoomRobotByID(ctx, tenantID, roomRobot.ID)
}

// GetRoomRobotByID gets a room robot by ID
func (s *RobotService) GetRoomRobotByID(ctx context.Context, tenantID, id string) (*models.RoomRobot, error) {
	return s.repo.GetRoomRobotByID(ctx, tenantID, id)
}

// UpdateRoomRobot updates a room robot configuration
// Requirements 22.5, 22.6: Configure robot danmaku and behavior
func (s *RobotService) UpdateRoomRobot(ctx context.Context, tenantID, id string, req *models.UpdateRoomRobotRequest) (*models.RoomRobot, error) {
	roomRobot, err := s.repo.UpdateRoomRobot(ctx, tenantID, id, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("Room robot updated", "tenant_id", tenantID, "room_robot_id", id)
	return roomRobot, nil
}

// RemoveRobotFromRoom removes a robot from a room
func (s *RobotService) RemoveRobotFromRoom(ctx context.Context, tenantID, roomID, robotID string) error {
	// Stop the robot if it's active
	roomRobot, err := s.repo.GetRoomRobotByRoomAndRobot(ctx, tenantID, roomID, robotID)
	if err == nil {
		s.StopRobot(roomRobot.ID)
	}

	if err := s.repo.RemoveRobotFromRoom(ctx, tenantID, roomID, robotID); err != nil {
		return err
	}

	s.log.Info("Robot removed from room", "tenant_id", tenantID, "room_id", roomID, "robot_id", robotID)
	return nil
}

// RemoveRoomRobotByID removes a room robot by ID
func (s *RobotService) RemoveRoomRobotByID(ctx context.Context, tenantID, id string) error {
	// Stop the robot if it's active
	s.StopRobot(id)

	if err := s.repo.RemoveRoomRobotByID(ctx, tenantID, id); err != nil {
		return err
	}

	s.log.Info("Room robot removed", "tenant_id", tenantID, "room_robot_id", id)
	return nil
}

// ListRoomRobots lists robots in a room
func (s *RobotService) ListRoomRobots(ctx context.Context, tenantID, roomID string, filter *models.RoomRobotFilter) (*models.RoomRobotListResponse, error) {
	return s.repo.ListRoomRobots(ctx, tenantID, roomID, filter)
}

// ListAllRoomRobots lists all robots in a room without pagination
func (s *RobotService) ListAllRoomRobots(ctx context.Context, tenantID, roomID string) ([]*models.RoomRobot, error) {
	return s.repo.ListAllRoomRobots(ctx, tenantID, roomID)
}

// ============== Robot Auto-Send Operations ==============

// StartRoomRobots starts all auto-send robots for a room
// Requirements 22.7: Start robots when live begins
func (s *RobotService) StartRoomRobots(ctx context.Context, tenantID, roomID string, messageSender func(roomID, nickname, content string) error) error {
	robots, err := s.repo.GetAutoSendRobots(ctx, tenantID, roomID)
	if err != nil {
		return err
	}

	for _, robot := range robots {
		s.StartRobot(robot, messageSender)
	}

	s.log.Info("Room robots started", "tenant_id", tenantID, "room_id", roomID, "count", len(robots))
	return nil
}

// StopRoomRobots stops all robots for a room
// Requirements 22.8: Stop robots when live ends
func (s *RobotService) StopRoomRobots(ctx context.Context, tenantID, roomID string) error {
	robots, err := s.repo.ListAllRoomRobots(ctx, tenantID, roomID)
	if err != nil {
		return err
	}

	for _, robot := range robots {
		s.StopRobot(robot.ID)
	}

	s.log.Info("Room robots stopped", "tenant_id", tenantID, "room_id", roomID, "count", len(robots))
	return nil
}

// StartRobot starts a single robot's auto-send
func (s *RobotService) StartRobot(robot *models.RoomRobot, messageSender func(roomID, nickname, content string) error) {
	s.robotMutex.Lock()
	defer s.robotMutex.Unlock()

	// Check if already running
	if _, exists := s.activeRobots[robot.ID]; exists {
		return
	}

	// Create stop channel
	stopChan := make(chan struct{})
	s.activeRobots[robot.ID] = stopChan

	// Start goroutine
	go s.robotSendLoop(robot, stopChan, messageSender)

	s.log.Info("Robot started", "room_robot_id", robot.ID, "nickname", robot.Nickname)
}

// StopRobot stops a single robot's auto-send
func (s *RobotService) StopRobot(roomRobotID string) {
	s.robotMutex.Lock()
	defer s.robotMutex.Unlock()

	if stopChan, exists := s.activeRobots[roomRobotID]; exists {
		close(stopChan)
		delete(s.activeRobots, roomRobotID)
		s.log.Info("Robot stopped", "room_robot_id", roomRobotID)
	}
}

// IsRobotActive checks if a robot is currently active
func (s *RobotService) IsRobotActive(roomRobotID string) bool {
	s.robotMutex.RLock()
	defer s.robotMutex.RUnlock()
	_, exists := s.activeRobots[roomRobotID]
	return exists
}

// robotSendLoop is the main loop for robot auto-send
func (s *RobotService) robotSendLoop(robot *models.RoomRobot, stopChan chan struct{}, messageSender func(roomID, nickname, content string) error) {
	if len(robot.Content) == 0 {
		s.log.Warn("Robot has no content to send", "room_robot_id", robot.ID)
		return
	}

	ticker := time.NewTicker(time.Duration(robot.SendInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stopChan:
			return
		case <-ticker.C:
			// Pick random content
			content := robot.Content[rand.Intn(len(robot.Content))]
			
			// Send message
			if messageSender != nil {
				if err := messageSender(robot.RoomID, robot.Nickname, content); err != nil {
					s.log.Error("Failed to send robot message", "room_robot_id", robot.ID, "error", err)
				}
			}
		}
	}
}

// AddToRoom is an alias for AddRobotToRoom for handler compatibility
func (s *RobotService) AddToRoom(ctx context.Context, tenantID, roomID string, req *models.AddRoomRobotRequest) (*models.RoomRobot, error) {
	return s.AddRobotToRoom(ctx, tenantID, roomID, req)
}

// RemoveFromRoom is an alias for RemoveRobotFromRoom for handler compatibility
func (s *RobotService) RemoveFromRoom(ctx context.Context, tenantID, roomID, robotID string) error {
	return s.RemoveRobotFromRoom(ctx, tenantID, roomID, robotID)
}

// SendMessage sends a message as a robot (for handler compatibility)
func (s *RobotService) SendMessage(ctx context.Context, tenantID, roomID, robotID, content string) (map[string]interface{}, error) {
	roomRobot, err := s.repo.GetRoomRobotByRoomAndRobot(ctx, tenantID, roomID, robotID)
	if err != nil {
		return nil, err
	}

	messageContent := content
	if messageContent == "" {
		// Pick random content from library
		if len(roomRobot.Content) == 0 {
			return nil, fmt.Errorf("robot has no content to send")
		}
		messageContent = roomRobot.Content[rand.Intn(len(roomRobot.Content))]
	}

	s.log.Info("Robot message sent", "room_id", roomID, "robot_id", robotID, "content", messageContent)

	return map[string]interface{}{
		"room_id":   roomID,
		"robot_id":  robotID,
		"nickname":  roomRobot.Nickname,
		"content":   messageContent,
		"sent_at":   time.Now(),
	}, nil
}

// SendRobotMessage sends a single message from a robot
func (s *RobotService) SendRobotMessage(ctx context.Context, tenantID string, req *models.RobotSendMessageRequest, messageSender func(roomID, nickname, content string) error) error {
	roomRobot, err := s.repo.GetRoomRobotByID(ctx, tenantID, req.RoomRobotID)
	if err != nil {
		return err
	}

	content := req.Content
	if content == "" {
		// Pick random content from library
		if len(roomRobot.Content) == 0 {
			return fmt.Errorf("robot has no content to send")
		}
		content = roomRobot.Content[rand.Intn(len(roomRobot.Content))]
	}

	if messageSender != nil {
		if err := messageSender(roomRobot.RoomID, roomRobot.Nickname, content); err != nil {
			return fmt.Errorf("failed to send message: %w", err)
		}
	}

	s.log.Info("Robot message sent", "room_robot_id", req.RoomRobotID, "content", content)
	return nil
}

// UpdateRobotContent updates the content library for a room robot
// Requirements 22.5: Configure danmaku content library
func (s *RobotService) UpdateRobotContent(ctx context.Context, tenantID, roomRobotID string, content []string) (*models.RoomRobot, error) {
	req := &models.UpdateRoomRobotRequest{
		Content: &content,
	}
	return s.repo.UpdateRoomRobot(ctx, tenantID, roomRobotID, req)
}

// SetAutoSend enables or disables auto-send for a room robot
func (s *RobotService) SetAutoSend(ctx context.Context, tenantID, roomRobotID string, autoSend bool, interval int) (*models.RoomRobot, error) {
	req := &models.UpdateRoomRobotRequest{
		AutoSend: &autoSend,
	}
	if interval > 0 {
		req.SendInterval = &interval
	}
	return s.repo.UpdateRoomRobot(ctx, tenantID, roomRobotID, req)
}
