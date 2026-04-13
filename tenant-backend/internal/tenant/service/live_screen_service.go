package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/jackc/pgx/v5"
)

// LiveScreenService handles live screen (control center) operations
// Requirements 19.1-19.12: Live screen functionality
type LiveScreenService struct {
	db              *database.PostgresPool
	repo            *repository.LiveScreenRepository
	liveRoomRepo    *repository.LiveRoomRepository
	roomProductRepo *repository.RoomProductRepository
	robotRepo       *repository.RobotRepository
	log             *logger.Logger
}

// NewLiveScreenService creates a new LiveScreenService
func NewLiveScreenService(db *database.PostgresPool, log *logger.Logger) *LiveScreenService {
	return &LiveScreenService{
		db:              db,
		repo:            repository.NewLiveScreenRepository(db),
		liveRoomRepo:    repository.NewLiveRoomRepository(db),
		roomProductRepo: repository.NewRoomProductRepository(db),
		robotRepo:       repository.NewRobotRepository(db),
		log:             log,
	}
}

// GetScreenInfo gets comprehensive live screen information
// Requirements 19.1, 19.2, 19.5: Live screen display with real-time data
func (s *LiveScreenService) GetScreenInfo(ctx context.Context, tenantID, roomID string) (*models.LiveScreenInfo, error) {
	// Get room info
	room, err := s.repo.GetRoomInfo(ctx, tenantID, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get room info: %w", err)
	}

	// Get real-time data
	realTimeData, err := s.repo.GetRealTimeData(ctx, tenantID, roomID)
	if err != nil {
		s.log.Warn("Failed to get real-time data", "error", err)
		realTimeData = &models.LiveRealTimeData{}
	}

	// Get room products
	productFilter := &models.RoomProductFilter{
		Page:    1,
		PerPage: 50,
	}
	productsResult, err := s.roomProductRepo.ListByRoom(ctx, tenantID, roomID, productFilter)
	var products []*models.RoomProduct
	if err == nil && productsResult != nil {
		products = productsResult.Data
	}

	// Get recent users
	recentUsers, err := s.repo.GetRecentUsers(ctx, tenantID, roomID, 20)
	if err != nil {
		s.log.Warn("Failed to get recent users", "error", err)
		recentUsers = []*models.LiveScreenUser{}
	}

	// Get anchor info (Requirements 19.11)
	anchorInfo, err := s.repo.GetAnchorInfo(ctx, tenantID, roomID)
	if err != nil {
		s.log.Warn("Failed to get anchor info", "error", err)
		anchorInfo = nil
	}

	// Get stream status (Requirements 19.10)
	streamStatus, err := s.repo.GetStreamStatus(ctx, tenantID, roomID)
	if err != nil {
		s.log.Warn("Failed to get stream status", "error", err)
		streamStatus = nil
	}

	return &models.LiveScreenInfo{
		Room:         room,
		Anchor:       anchorInfo,
		StreamStatus: streamStatus,
		RealTimeData: realTimeData,
		Products:     products,
		RecentUsers:  recentUsers,
		SystemTime:   time.Now(),
	}, nil
}

// GetRealTimeData gets real-time statistics
// Requirements 19.5: Real-time data panel
func (s *LiveScreenService) GetRealTimeData(ctx context.Context, tenantID, roomID string) (*models.LiveRealTimeData, error) {
	return s.repo.GetRealTimeData(ctx, tenantID, roomID)
}

// GetStatistics gets comprehensive statistics for live screen
// Requirements 19.6-19.11: Various statistics displays
func (s *LiveScreenService) GetStatistics(ctx context.Context, tenantID, roomID string) (*models.LiveScreenStatistics, error) {
	// Get product sales stats
	productSales, err := s.repo.GetProductSalesStats(ctx, tenantID, roomID)
	if err != nil {
		s.log.Warn("Failed to get product sales stats", "error", err)
		productSales = []*models.ProductSalesStats{}
	}

	// Get region distribution
	regionStats, err := s.repo.GetRegionDistribution(ctx, tenantID, roomID)
	if err != nil {
		s.log.Warn("Failed to get region distribution", "error", err)
		regionStats = []*models.RegionDistribution{}
	}

	// Get device distribution
	deviceStats, err := s.repo.GetDeviceDistribution(ctx, tenantID, roomID)
	if err != nil {
		s.log.Warn("Failed to get device distribution", "error", err)
		deviceStats = []*models.DeviceDistribution{}
	}

	// Get interaction stats
	interactionData, err := s.repo.GetInteractionStats(ctx, tenantID, roomID)
	if err != nil {
		s.log.Warn("Failed to get interaction stats", "error", err)
		interactionData = &models.InteractionStats{}
	}

	// Get stream health (placeholder - would integrate with actual stream monitoring)
	streamHealth := &models.StreamHealthInfo{
		IsStreaming: false,
		Quality:     "unknown",
	}

	// Get anchor status (placeholder)
	anchorStatus := &models.AnchorStatus{
		IsOnline: false,
	}

	return &models.LiveScreenStatistics{
		ProductSales:    productSales,
		RegionStats:     regionStats,
		DeviceStats:     deviceStats,
		InteractionData: interactionData,
		StreamHealth:    streamHealth,
		AnchorStatus:    anchorStatus,
	}, nil
}

// ListUsers lists users in a room
func (s *LiveScreenService) ListUsers(ctx context.Context, tenantID string, filter *models.LiveScreenUserFilter) (*models.LiveScreenUserListResponse, error) {
	return s.repo.ListUsers(ctx, tenantID, filter)
}

// SendMessage sends a message from live screen
// Requirements 21.2, 21.3: Send danmaku and announcement
func (s *LiveScreenService) SendMessage(ctx context.Context, tenantID, roomID string, req *models.SendMessageRequest) (*models.SendMessageResponse, error) {
	// Validate room exists
	_, err := s.repo.GetRoomInfo(ctx, tenantID, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Save message
	response, err := s.repo.SaveMessage(ctx, tenantID, roomID, req)
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	s.log.Info("Message sent from live screen", "tenant_id", tenantID, "room_id", roomID, "type", req.MessageType)

	return response, nil
}

// ControlRobot controls a robot from live screen
// Requirements 21.4: Robot control
func (s *LiveScreenService) ControlRobot(ctx context.Context, tenantID, roomID string, req *models.RobotControlRequest) (*models.RobotControlResponse, error) {
	// Validate room exists
	_, err := s.repo.GetRoomInfo(ctx, tenantID, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Get robot
	robot, err := s.robotRepo.GetByID(ctx, tenantID, req.RobotID)
	if err != nil {
		return &models.RobotControlResponse{
			RobotID: req.RobotID,
			Action:  req.Action,
			Success: false,
			Message: "robot not found",
		}, nil
	}

	switch req.Action {
	case "send":
		// Send a message as the robot
		content := req.Content
		if content == "" && len(robot.Content) > 0 {
			// Use random content from robot's content library
			content = robot.Content[0]
		}
		if content == "" {
			return &models.RobotControlResponse{
				RobotID: req.RobotID,
				Action:  req.Action,
				Success: false,
				Message: "no content to send",
			}, nil
		}

		// Save robot message as comment with robot info
		msgResp, err := s.repo.SaveMessage(ctx, tenantID, roomID, &models.SendMessageRequest{
			Content:     content,
			MessageType: "danmaku",
			RobotID:     req.RobotID,
			Nickname:    robot.Nickname,
			Avatar:      robot.Avatar,
			IsRobot:     true,
		})
		if err != nil {
			return &models.RobotControlResponse{
				RobotID: req.RobotID,
				Action:  req.Action,
				Success: false,
				Message: err.Error(),
			}, nil
		}

		s.log.Info("Robot message sent", "tenant_id", tenantID, "room_id", roomID, "robot_id", req.RobotID)

		return &models.RobotControlResponse{
			RobotID:   req.RobotID,
			Action:    req.Action,
			Success:   true,
			Message:   "message sent",
			MessageID: msgResp.ID,
			SentAt:    msgResp.SentAt.Format("2006-01-02T15:04:05Z07:00"),
		}, nil

	case "start_auto":
		// Start auto-send - update is_active status in database
		err = s.robotRepo.SetRoomRobotActive(ctx, tenantID, roomID, req.RobotID, true)
		if err != nil {
			return &models.RobotControlResponse{
				RobotID: req.RobotID,
				Action:  req.Action,
				Success: false,
				Message: err.Error(),
			}, nil
		}
		s.log.Info("Robot auto-send started", "tenant_id", tenantID, "room_id", roomID, "robot_id", req.RobotID)

	case "stop_auto":
		// Stop auto-send - update is_active status in database
		err = s.robotRepo.SetRoomRobotActive(ctx, tenantID, roomID, req.RobotID, false)
		if err != nil {
			return &models.RobotControlResponse{
				RobotID: req.RobotID,
				Action:  req.Action,
				Success: false,
				Message: err.Error(),
			}, nil
		}
		s.log.Info("Robot auto-send stopped", "tenant_id", tenantID, "room_id", roomID, "robot_id", req.RobotID)

	default:
		return &models.RobotControlResponse{
			RobotID: req.RobotID,
			Action:  req.Action,
			Success: false,
			Message: "unknown action",
		}, nil
	}

	return &models.RobotControlResponse{
		RobotID: req.RobotID,
		Action:  req.Action,
		Success: true,
		Message: "action completed",
	}, nil
}

// GetProductSalesStats gets product sales statistics
// Requirements 19.6: Product sales ranking
func (s *LiveScreenService) GetProductSalesStats(ctx context.Context, tenantID, roomID string) ([]*models.ProductSalesStats, error) {
	return s.repo.GetProductSalesStats(ctx, tenantID, roomID)
}

// GetRegionDistribution gets viewer region distribution
// Requirements 19.7: Viewer region distribution
func (s *LiveScreenService) GetRegionDistribution(ctx context.Context, tenantID, roomID string) ([]*models.RegionDistribution, error) {
	return s.repo.GetRegionDistribution(ctx, tenantID, roomID)
}

// GetDeviceDistribution gets viewer device distribution
// Requirements 19.8: Viewer device distribution
func (s *LiveScreenService) GetDeviceDistribution(ctx context.Context, tenantID, roomID string) ([]*models.DeviceDistribution, error) {
	return s.repo.GetDeviceDistribution(ctx, tenantID, roomID)
}

// GetInteractionStats gets interaction statistics
// Requirements 19.9: Interaction data
func (s *LiveScreenService) GetInteractionStats(ctx context.Context, tenantID, roomID string) (*models.InteractionStats, error) {
	return s.repo.GetInteractionStats(ctx, tenantID, roomID)
}

// ListScreenProducts lists products for live screen with sales data
// Requirements 20.1: View product list with sales data
func (s *LiveScreenService) ListScreenProducts(ctx context.Context, tenantID, roomID string, filter *models.RoomProductFilter) (*models.ScreenProductListResponse, error) {
	return s.repo.ListScreenProducts(ctx, tenantID, roomID, filter)
}

// AddScreenProduct adds a product to live room from screen
// Requirements 20.2: Add product from product library
func (s *LiveScreenService) AddScreenProduct(ctx context.Context, tenantID, roomID string, req *models.AddRoomProductRequest) (*models.RoomProduct, error) {
	rp := &models.RoomProduct{
		RoomID:      roomID,
		ProductID:   req.ProductID,
		ProductType: models.RoomProductTypeInternal,
		Sort:        req.Sort,
		IsOnline:    true,
	}
	err := s.roomProductRepo.Create(ctx, tenantID, rp)
	if err != nil {
		return nil, err
	}
	return rp, nil
}

// RemoveScreenProduct removes a product from live room via screen
// Requirements 20.3: Remove product from live room
func (s *LiveScreenService) RemoveScreenProduct(ctx context.Context, tenantID, roomID, productID string) error {
	return s.roomProductRepo.DeleteByRoomAndIdentifier(ctx, tenantID, roomID, productID)
}

// UpdateScreenProductSort updates product sort order via drag and drop
// Requirements 20.4: Adjust product order via drag and drop
func (s *LiveScreenService) UpdateScreenProductSort(ctx context.Context, tenantID, roomID string, req *models.UpdateRoomProductSortRequest) error {
	schema := database.GetSchemaName(tenantID)
	return s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.roomProductRepo.BatchUpdateSortWithTx(ctx, tx, schema, req.Updates)
	})
}

// UpdateScreenProductPrice updates product live price
// Requirements 20.5: Quick edit product price
func (s *LiveScreenService) UpdateScreenProductPrice(ctx context.Context, tenantID, roomID, productID string, req *models.UpdateScreenProductPriceRequest) error {
	return s.repo.UpdateScreenProductPrice(ctx, tenantID, roomID, productID, req.LivePrice)
}

// UpdateScreenProductStock updates product stock
// Requirements 20.6: Quick edit product stock
func (s *LiveScreenService) UpdateScreenProductStock(ctx context.Context, tenantID, roomID, productID string, req *models.UpdateScreenProductStockRequest) error {
	return s.repo.UpdateScreenProductStock(ctx, tenantID, roomID, productID, req.Stock)
}

// GetScreenProductDetail gets product detail with sales data
// Requirements 20.7: View product detail with sales data
func (s *LiveScreenService) GetScreenProductDetail(ctx context.Context, tenantID, roomID, productID string) (*models.ScreenProductDetail, error) {
	return s.repo.GetScreenProductDetail(ctx, tenantID, roomID, productID)
}

// SetScreenProductExplaining sets a product as explaining from screen
// Returns the product info for WebSocket broadcasting
func (s *LiveScreenService) SetScreenProductExplaining(ctx context.Context, tenantID, roomID, productID string) (*models.RoomProduct, error) {
	// Get the room product first
	rp, err := s.roomProductRepo.GetByRoomAndIdentifier(ctx, tenantID, roomID, productID)
	if err != nil {
		return nil, err
	}
	schema := database.GetSchemaName(tenantID)
	err = s.db.Transaction(ctx, func(tx pgx.Tx) error {
		return s.roomProductRepo.UpdateExplainingStatusWithTx(ctx, tx, schema, roomID, rp.ID, true)
	})
	if err != nil {
		return nil, err
	}
	// Return the product info for broadcasting
	return rp, nil
}

// ListDanmaku lists danmaku/comments for live screen
// Requirements 21.1: View danmaku in real-time
func (s *LiveScreenService) ListDanmaku(ctx context.Context, tenantID string, filter *models.DanmakuFilter) (*models.DanmakuListResponse, error) {
	return s.repo.ListDanmaku(ctx, tenantID, filter)
}

// SendAnnouncement sends an announcement to the live room
// Requirements 21.3: Publish announcement
func (s *LiveScreenService) SendAnnouncement(ctx context.Context, tenantID, roomID string, req *models.SendAnnouncementRequest) (*models.SendAnnouncementResponse, error) {
	return s.repo.SaveAnnouncement(ctx, tenantID, roomID, req)
}

// ListScreenRobots lists robots for live screen
// Requirements 21.4: Robot list and control
func (s *LiveScreenService) ListScreenRobots(ctx context.Context, tenantID, roomID string) (*models.ScreenRobotListResponse, error) {
	return s.repo.ListScreenRobots(ctx, tenantID, roomID)
}

// AddScreenRobot adds a robot to the live room from screen
// Requirements 21.4: Add robot to room
func (s *LiveScreenService) AddScreenRobot(ctx context.Context, tenantID, roomID string, req *models.AddScreenRobotRequest) (*models.ScreenRobotItem, error) {
	return s.repo.AddScreenRobot(ctx, tenantID, roomID, req)
}

// RemoveScreenRobot removes a robot from the live room
// Requirements 21.4: Remove robot from room
func (s *LiveScreenService) RemoveScreenRobot(ctx context.Context, tenantID, roomID, robotID string) error {
	return s.repo.RemoveScreenRobot(ctx, tenantID, roomID, robotID)
}

// UpdateScreenRobot updates a robot configuration in the live room
// Requirements 21.4: Update robot configuration
func (s *LiveScreenService) UpdateScreenRobot(ctx context.Context, tenantID, roomID, robotID string, req *models.UpdateScreenRobotRequest) (*models.ScreenRobotItem, error) {
	return s.repo.UpdateScreenRobot(ctx, tenantID, roomID, robotID, req)
}

// GetStreamStatus gets stream status for live screen
// Requirements 19.10: Stream status display (delay, bandwidth, frame rate)
func (s *LiveScreenService) GetStreamStatus(ctx context.Context, tenantID, roomID string) (*models.StreamStatus, error) {
	return s.repo.GetStreamStatus(ctx, tenantID, roomID)
}

// GetAnchorStatus gets anchor status for live screen
// Requirements 19.11: Anchor status display (online status, live duration)
func (s *LiveScreenService) GetAnchorStatus(ctx context.Context, tenantID, roomID string) (*models.AnchorStatus, error) {
	return s.repo.GetAnchorStatus(ctx, tenantID, roomID)
}

// DeleteDanmaku deletes a danmaku message
func (s *LiveScreenService) DeleteDanmaku(ctx context.Context, tenantID, roomID, danmakuID string) error {
	return s.repo.DeleteDanmaku(ctx, tenantID, roomID, danmakuID)
}

// MuteUser mutes a user in the live room
func (s *LiveScreenService) MuteUser(ctx context.Context, tenantID, roomID, memberID string) error {
	return s.repo.MuteUser(ctx, tenantID, roomID, memberID)
}

// UnmuteUser unmutes a user in the live room
func (s *LiveScreenService) UnmuteUser(ctx context.Context, tenantID, roomID, memberID string) error {
	return s.repo.UnmuteUser(ctx, tenantID, roomID, memberID)
}

// GetRobotInfo gets robot information by ID
func (s *LiveScreenService) GetRobotInfo(ctx context.Context, tenantID, robotID string) (*models.Robot, error) {
	return s.robotRepo.GetByID(ctx, tenantID, robotID)
}

// GetUserInfo gets user nickname and avatar by member ID
// Returns default values if user not found
func (s *LiveScreenService) GetUserInfo(ctx context.Context, tenantID, memberID string) (string, string) {
	schema := database.GetSchemaName(tenantID)

	var nickname, avatar string
	query := fmt.Sprintf(`SELECT COALESCE(nickname, '用户'), COALESCE(avatar, '') FROM %s.members WHERE id = $1`, schema)
	err := s.db.Pool().QueryRow(ctx, query, memberID).Scan(&nickname, &avatar)
	if err != nil {
		return "用户", ""
	}
	return nickname, avatar
}

// GetOnlineCount gets real-time online count for a room
// Requirements 1.1, 6.3: Get online count from WebSocket Hub or database
func (s *LiveScreenService) GetOnlineCount(ctx context.Context, tenantID, roomID string) (int, error) {
	// First try to get from room_users table
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s.room_users WHERE room_id = $1 AND is_online = true`, schema)

	var count int
	err := s.db.Pool().QueryRow(ctx, query, roomID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
