package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"live-commerce-tenant/api/models"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// LiveScreenRepository handles live screen database operations
type LiveScreenRepository struct {
	db *database.PostgresPool
}

// NewLiveScreenRepository creates a new LiveScreenRepository
func NewLiveScreenRepository(db *database.PostgresPool) *LiveScreenRepository {
	return &LiveScreenRepository{db: db}
}

// GetRoomInfo gets live room info for live screen
// Requirements 19.1, 19.2: Get room details for live screen
func (r *LiveScreenRepository) GetRoomInfo(ctx context.Context, tenantID, roomID string) (*models.LiveRoom, error) {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, cover, background, icon, description,
			   type, display_mode, view_mode, password, status,
			   scheduled_at, started_at, ended_at,
			   view_count, like_count, sales_amount, order_count,
			   enable_playback, is_visible,
			   features, marquee, sign_in, sensitive_words,
			   url_scheme, short_link, created_at, updated_at
		FROM %s.live_rooms WHERE id = $1
	`, schema)

	room := &models.LiveRoom{}
	var (
		cover, background, icon, description, password sql.NullString
		scheduledAt, startedAt, endedAt                *time.Time
		featuresJSON, marqueeJSON, signInJSON          []byte
		sensitiveWordsJSON                             []byte
		urlScheme, shortLink                           sql.NullString
	)

	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(
		&room.ID, &room.Name, &cover, &background, &icon, &description,
		&room.Type, &room.DisplayMode, &room.ViewMode, &password, &room.Status,
		&scheduledAt, &startedAt, &endedAt,
		&room.ViewCount, &room.LikeCount, &room.SalesAmount, &room.OrderCount,
		&room.EnablePlayback, &room.IsVisible,
		&featuresJSON, &marqueeJSON, &signInJSON, &sensitiveWordsJSON,
		&urlScheme, &shortLink, &room.CreatedAt, &room.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get room info: %w", err)
	}

	// Set nullable fields
	if cover.Valid {
		room.Cover = cover.String
	}
	if background.Valid {
		room.Background = background.String
	}
	if icon.Valid {
		room.Icon = icon.String
	}
	if description.Valid {
		room.Description = description.String
	}
	if password.Valid {
		room.Password = password.String
	}
	if urlScheme.Valid {
		room.URLScheme = urlScheme.String
	}
	if shortLink.Valid {
		room.ShortLink = shortLink.String
	}

	room.ScheduledAt = scheduledAt
	room.StartedAt = startedAt
	room.EndedAt = endedAt

	// Parse JSON fields
	if len(featuresJSON) > 0 {
		room.Features = &models.LiveRoomFeatures{}
		json.Unmarshal(featuresJSON, room.Features)
	}
	if len(marqueeJSON) > 0 {
		room.Marquee = &models.LiveRoomMarquee{}
		json.Unmarshal(marqueeJSON, room.Marquee)
	}
	if len(signInJSON) > 0 {
		room.SignIn = &models.LiveRoomSignIn{}
		json.Unmarshal(signInJSON, room.SignIn)
	}
	if len(sensitiveWordsJSON) > 0 {
		json.Unmarshal(sensitiveWordsJSON, &room.SensitiveWords)
	}

	return room, nil
}

// GetRealTimeData gets real-time statistics for live screen
// Requirements 19.5: Real-time data panel
// Requirements 2.1, 2.4: Sales data from paid orders only
func (r *LiveScreenRepository) GetRealTimeData(ctx context.Context, tenantID, roomID string) (*models.LiveRealTimeData, error) {
	schema := database.GetSchemaName(tenantID)
	
	// Get room stats
	roomQuery := fmt.Sprintf(`
		SELECT view_count, like_count, sales_amount, order_count,
		       started_at AT TIME ZONE current_setting('TimeZone')
		FROM %s.live_rooms WHERE id = $1
	`, schema)
	
	var viewCount, likeCount, orderCount int
	var salesAmount float64
	var startedAt *time.Time
	
	err := r.db.Pool().QueryRow(ctx, roomQuery, roomID).Scan(
		&viewCount, &likeCount, &salesAmount, &orderCount, &startedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get room stats: %w", err)
	}

	// Requirements 2.4: Calculate sales from paid orders directly for accuracy
	// This ensures we only count paid orders associated with this room
	salesQuery := fmt.Sprintf(`
		SELECT COALESCE(SUM(paid_amount), 0), COUNT(*)
		FROM %s.orders 
		WHERE room_id = $1 AND status IN ('paid', 'shipped', 'completed')
	`, schema)
	var calculatedSalesAmount float64
	var calculatedOrderCount int
	err = r.db.Pool().QueryRow(ctx, salesQuery, roomID).Scan(&calculatedSalesAmount, &calculatedOrderCount)
	if err == nil && calculatedSalesAmount > 0 {
		// Use calculated values if available (more accurate)
		salesAmount = calculatedSalesAmount
		orderCount = calculatedOrderCount
	}

	// Get danmaku count from the WebSocket danmaku table (not room_comments,
	// which stores the live-screen comment list).
	var danmakuCount int
	if conn, connErr := r.db.WithSchema(ctx, schema); connErr == nil {
		conn.QueryRow(ctx, `SELECT COUNT(*) FROM danmakus WHERE room_id = $1`, roomID).Scan(&danmakuCount)
		conn.Release()
	}

	// Calculate duration
	duration := 0
	if startedAt != nil {
		if d := int(time.Since(*startedAt).Seconds()); d > 0 {
			duration = d
		}
	}

	// Get online count from room_users table (if exists)
	onlineCount := 0
	onlineQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_users WHERE room_id = $1 AND is_online = true
	`, schema)
	r.db.Pool().QueryRow(ctx, onlineQuery, roomID).Scan(&onlineCount)

	// Get peak online (stored in room or calculated)
	peakOnline := onlineCount
	if viewCount > peakOnline {
		peakOnline = viewCount / 10 // Estimate
	}

	return &models.LiveRealTimeData{
		OnlineCount:  onlineCount,
		TotalViews:   viewCount,
		SalesAmount:  salesAmount,
		OrderCount:   orderCount,
		DanmakuCount: danmakuCount,
		LikeCount:    likeCount,
		ShareCount:   r.getShareCount(ctx, schema, roomID),
		Duration:     duration,
		PeakOnline:   peakOnline,
	}, nil
}

// GetProductSalesStats gets product sales statistics
// Requirements 19.6: Product sales ranking
func (r *LiveScreenRepository) GetProductSalesStats(ctx context.Context, tenantID, roomID string) ([]*models.ProductSalesStats, error) {
	schema := database.GetSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT rp.product_id, p.name, p.main_image, rp.sales_count,
			   COALESCE(SUM(oi.total_amount), 0) as sales_amount
		FROM %s.room_products rp
		LEFT JOIN %s.products p ON rp.product_id = p.id
		LEFT JOIN %s.order_items oi ON oi.product_id = rp.product_id
		LEFT JOIN %s.orders o ON oi.order_id = o.id AND o.room_id = $1
		WHERE rp.room_id = $1
		GROUP BY rp.product_id, p.name, p.main_image, rp.sales_count
		ORDER BY rp.sales_count DESC
		LIMIT 20
	`, schema, schema, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product sales stats: %w", err)
	}
	defer rows.Close()

	var stats []*models.ProductSalesStats
	var totalSales float64

	for rows.Next() {
		stat := &models.ProductSalesStats{}
		var mainImage sql.NullString
		err := rows.Scan(&stat.ProductID, &stat.ProductName, &mainImage, &stat.SalesCount, &stat.SalesAmount)
		if err != nil {
			continue
		}
		if mainImage.Valid {
			stat.ProductImage = mainImage.String
		}
		totalSales += stat.SalesAmount
		stats = append(stats, stat)
	}

	// Calculate percentages
	for _, stat := range stats {
		if totalSales > 0 {
			stat.Percentage = (stat.SalesAmount / totalSales) * 100
		}
	}

	return stats, nil
}

// GetRecentUsers gets recent users who joined the room
func (r *LiveScreenRepository) GetRecentUsers(ctx context.Context, tenantID, roomID string, limit int) ([]*models.LiveScreenUser, error) {
	schema := database.GetSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT ru.member_id, COALESCE(m.nickname, '用户'), COALESCE(m.avatar, ''), 
			   ru.joined_at, ru.is_online
		FROM %s.room_users ru
		LEFT JOIN %s.members m ON ru.member_id = m.id
		WHERE ru.room_id = $1
		ORDER BY ru.joined_at DESC
		LIMIT $2
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent users: %w", err)
	}
	defer rows.Close()

	var users []*models.LiveScreenUser
	for rows.Next() {
		user := &models.LiveScreenUser{}
		err := rows.Scan(&user.ID, &user.Nickname, &user.Avatar, &user.JoinedAt, &user.IsOnline)
		if err != nil {
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

// ListUsers lists users in a room with filtering
func (r *LiveScreenRepository) ListUsers(ctx context.Context, tenantID string, filter *models.LiveScreenUserFilter) (*models.LiveScreenUserListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Special handling for muted/banned users - query directly from room_user_statuses
	if filter.Status == "muted" || filter.Status == "banned" {
		return r.listUsersByStatus(ctx, schema, filter)
	}

	// Build WHERE clause
	conditions := []string{"ru.room_id = $1"}
	args := []interface{}{filter.RoomID}
	argIndex := 2

	if filter.Status != "" {
		switch filter.Status {
		case "online":
			conditions = append(conditions, "ru.is_online = true")
		case "offline":
			conditions = append(conditions, "ru.is_online = false")
		}
	}

	if filter.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("(m.nickname ILIKE $%d OR m.id ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+filter.Keyword+"%")
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_users ru
		LEFT JOIN %s.members m ON ru.member_id = m.id
		%s
	`, schema, schema, whereClause)
	
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	
	query := fmt.Sprintf(`
		SELECT ru.member_id, COALESCE(m.nickname, '用户'), COALESCE(m.avatar, ''),
			   ru.joined_at, ru.is_online
		FROM %s.room_users ru
		LEFT JOIN %s.members m ON ru.member_id = m.id
		%s
		ORDER BY ru.joined_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*models.LiveScreenUser
	for rows.Next() {
		user := &models.LiveScreenUser{}
		err := rows.Scan(&user.ID, &user.Nickname, &user.Avatar, &user.JoinedAt, &user.IsOnline)
		if err != nil {
			continue
		}
		users = append(users, user)
	}

	return &models.LiveScreenUserListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    users,
	}, nil
}

// listUsersByStatus lists users by status (muted/banned) from room_user_statuses table
func (r *LiveScreenRepository) listUsersByStatus(ctx context.Context, schema string, filter *models.LiveScreenUserFilter) (*models.LiveScreenUserListResponse, error) {
	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_user_statuses rus
		WHERE rus.room_id = $1 AND rus.status = $2
	`, schema)
	
	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, filter.RoomID, filter.Status).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.PerPage
	
	query := fmt.Sprintf(`
		SELECT rus.member_id, 
			   COALESCE(rus.nickname, COALESCE(m.nickname, '用户')), 
			   COALESCE(rus.avatar, COALESCE(m.avatar, '')),
			   rus.created_at, false
		FROM %s.room_user_statuses rus
		LEFT JOIN %s.members m ON rus.member_id = m.id
		WHERE rus.room_id = $1 AND rus.status = $2
		ORDER BY rus.created_at DESC
		LIMIT $3 OFFSET $4
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, filter.RoomID, filter.Status, filter.PerPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*models.LiveScreenUser
	for rows.Next() {
		user := &models.LiveScreenUser{}
		err := rows.Scan(&user.ID, &user.Nickname, &user.Avatar, &user.JoinedAt, &user.IsOnline)
		if err != nil {
			continue
		}
		users = append(users, user)
	}

	return &models.LiveScreenUserListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    users,
	}, nil
}

// SaveMessage saves a message sent from live screen
func (r *LiveScreenRepository) SaveMessage(ctx context.Context, tenantID, roomID string, req *models.SendMessageRequest) (*models.SendMessageResponse, error) {
	schema := database.GetSchemaName(tenantID)

	id := uuid.New().String()
	now := time.Now()

	// Determine member_id, nickname, and is_official based on request
	memberID := "system"
	nickname := "官方"
	isOfficial := true
	avatar := ""

	if req.IsRobot && req.RobotID != "" {
		// Robot message
		memberID = "robot_" + req.RobotID
		nickname = req.Nickname
		avatar = req.Avatar
		isOfficial = false
		
		// Check if robot is muted
		var muteStatus string
		muteQuery := fmt.Sprintf(`SELECT status FROM %s.room_user_statuses WHERE room_id = $1 AND member_id = $2`, schema)
		err := r.db.Pool().QueryRow(ctx, muteQuery, roomID, memberID).Scan(&muteStatus)
		if err == nil && muteStatus == "muted" {
			return nil, fmt.Errorf("robot is muted")
		}
	} else if req.Nickname != "" {
		// Operator message with custom nickname
		memberID = "operator"
		nickname = req.Nickname
		if req.Avatar != "" {
			avatar = req.Avatar
		}
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.room_comments (id, room_id, member_id, nickname, avatar, content, is_official, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, id, roomID, memberID, nickname, avatar, req.Content, isOfficial, now)
	if err != nil {
		return nil, fmt.Errorf("failed to save message: %w", err)
	}

	return &models.SendMessageResponse{
		ID:          id,
		Content:     req.Content,
		MessageType: req.MessageType,
		SentAt:      now,
	}, nil
}

// GetRegionDistribution gets viewer region distribution
// Requirements 19.7: Viewer region distribution
func (r *LiveScreenRepository) GetRegionDistribution(ctx context.Context, tenantID, roomID string) ([]*models.RegionDistribution, error) {
	schema := database.GetSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT COALESCE(ru.province, '未知') as province, COUNT(*) as count
		FROM %s.room_users ru
		WHERE ru.room_id = $1
		GROUP BY ru.province
		ORDER BY count DESC
		LIMIT 20
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		// Return empty if table doesn't have province column
		return []*models.RegionDistribution{}, nil
	}
	defer rows.Close()

	var stats []*models.RegionDistribution
	var total int

	for rows.Next() {
		stat := &models.RegionDistribution{}
		err := rows.Scan(&stat.Province, &stat.Count)
		if err != nil {
			continue
		}
		total += stat.Count
		stats = append(stats, stat)
	}

	// Calculate percentages
	for _, stat := range stats {
		if total > 0 {
			stat.Percentage = float64(stat.Count) / float64(total) * 100
		}
	}

	return stats, nil
}

// GetDeviceDistribution gets viewer device distribution
// Requirements 19.8: Viewer device distribution
func (r *LiveScreenRepository) GetDeviceDistribution(ctx context.Context, tenantID, roomID string) ([]*models.DeviceDistribution, error) {
	schema := database.GetSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		SELECT COALESCE(ru.device_type, 'unknown') as device_type, COUNT(*) as count
		FROM %s.room_users ru
		WHERE ru.room_id = $1
		GROUP BY ru.device_type
		ORDER BY count DESC
	`, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		// Return default distribution if table doesn't have device_type column
		return []*models.DeviceDistribution{
			{DeviceType: "mini_program", Count: 0, Percentage: 0},
			{DeviceType: "ios", Count: 0, Percentage: 0},
			{DeviceType: "android", Count: 0, Percentage: 0},
			{DeviceType: "web", Count: 0, Percentage: 0},
		}, nil
	}
	defer rows.Close()

	var stats []*models.DeviceDistribution
	var total int

	for rows.Next() {
		stat := &models.DeviceDistribution{}
		err := rows.Scan(&stat.DeviceType, &stat.Count)
		if err != nil {
			continue
		}
		total += stat.Count
		stats = append(stats, stat)
	}

	// Calculate percentages
	for _, stat := range stats {
		if total > 0 {
			stat.Percentage = float64(stat.Count) / float64(total) * 100
		}
	}

	return stats, nil
}

// GetInteractionStats gets interaction statistics
// Requirements 19.9: Interaction data
func (r *LiveScreenRepository) GetInteractionStats(ctx context.Context, tenantID, roomID string) (*models.InteractionStats, error) {
	schema := database.GetSchemaName(tenantID)
	
	// Get like count from room
	var likeCount int
	likeQuery := fmt.Sprintf(`SELECT like_count FROM %s.live_rooms WHERE id = $1`, schema)
	r.db.Pool().QueryRow(ctx, likeQuery, roomID).Scan(&likeCount)

	// Get comment count
	var commentCount int
	commentQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.room_comments WHERE room_id = $1`, schema)
	r.db.Pool().QueryRow(ctx, commentQuery, roomID).Scan(&commentCount)

	return &models.InteractionStats{
		LikeCount:    likeCount,
		CommentCount: commentCount,
		ShareCount:   r.getShareCount(ctx, schema, roomID),
		GiftCount:    r.getGiftCount(ctx, schema, roomID),
	}, nil
}

// EnsureRoomUsersTable ensures the room_users table exists
func (r *LiveScreenRepository) EnsureRoomUsersTable(ctx context.Context, tenantID string) error {
	schema := database.GetSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.room_users (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			is_online BOOLEAN DEFAULT true,
			province VARCHAR(50),
			city VARCHAR(50),
			device_type VARCHAR(20),
			joined_at TIMESTAMP DEFAULT NOW(),
			left_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			UNIQUE(room_id, member_id)
		)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query)
	return err
}

// GetAnchorInfo gets anchor information for a live room
// Requirements 19.11: Anchor status display
func (r *LiveScreenRepository) GetAnchorInfo(ctx context.Context, tenantID, roomID string) (*models.AnchorInfo, error) {
	schema := database.GetSchemaName(tenantID)
	
	// Try to get anchor from room_anchors table if exists, otherwise return placeholder
	query := fmt.Sprintf(`
		SELECT ra.anchor_id, COALESCE(m.nickname, '主播'), COALESCE(m.avatar, ''), ra.is_online
		FROM %s.room_anchors ra
		LEFT JOIN %s.members m ON ra.anchor_id = m.id
		WHERE ra.room_id = $1
		LIMIT 1
	`, schema, schema)

	anchor := &models.AnchorInfo{}
	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(
		&anchor.ID, &anchor.Nickname, &anchor.Avatar, &anchor.IsOnline,
	)
	if err != nil {
		// Return default anchor info if table doesn't exist or no anchor found
		return &models.AnchorInfo{
			ID:       "",
			Nickname: "主播",
			Avatar:   "",
			IsOnline: false,
		}, nil
	}

	return anchor, nil
}

// GetStreamStatus gets stream status for a live room
// Requirements 19.10: Stream status display
func (r *LiveScreenRepository) GetStreamStatus(ctx context.Context, tenantID, roomID string) (*models.StreamStatus, error) {
	schema := database.GetSchemaName(tenantID)
	
	// Get room status to determine if streaming
	query := fmt.Sprintf(`
		SELECT status, started_at AT TIME ZONE current_setting('TimeZone') FROM %s.live_rooms WHERE id = $1
	`, schema)

	var status string
	var startedAt *time.Time
	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(&status, &startedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get room status: %w", err)
	}

	isStreaming := status == "live" || status == "pushing"
	duration := 0
	if startedAt != nil && isStreaming {
		if d := int(time.Since(*startedAt).Seconds()); d > 0 {
			duration = d
		}
	}

	streamStatus := &models.StreamStatus{
		RoomID:      roomID,
		IsStreaming: isStreaming,
		StartTime:   startedAt,
		Duration:    duration,
		LastCheck:   time.Now(),
	}

	// Try to get stream metrics if available
	metricsQuery := fmt.Sprintf(`
		SELECT bitrate, frame_rate, resolution, latency, packet_loss, bandwidth
		FROM %s.stream_metrics WHERE room_id = $1
		ORDER BY created_at DESC LIMIT 1
	`, schema)

	metrics := &models.StreamMetrics{}
	err = r.db.Pool().QueryRow(ctx, metricsQuery, roomID).Scan(
		&metrics.Bitrate, &metrics.FrameRate, &metrics.Resolution,
		&metrics.Latency, &metrics.PacketLoss, &metrics.Bandwidth,
	)
	if err == nil {
		streamStatus.Metrics = metrics
	}

	return streamStatus, nil
}


// ListScreenProducts lists products for live screen with sales data
// Requirements 20.1: View product list with sales data
func (r *LiveScreenRepository) ListScreenProducts(ctx context.Context, tenantID, roomID string, filter *models.RoomProductFilter) (*models.ScreenProductListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{"rp.room_id = $1"}
	args := []interface{}{roomID}
	argIndex := 2

	if filter.ProductName != "" {
		conditions = append(conditions, fmt.Sprintf("p.name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.ProductName+"%")
		argIndex++
	}

	if filter.IsOnline != nil {
		conditions = append(conditions, fmt.Sprintf("rp.is_online = $%d", argIndex))
		args = append(args, *filter.IsOnline)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_products rp
		LEFT JOIN %s.products p ON rp.product_id = p.id
		%s
	`, schema, schema, whereClause)

	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count products: %w", err)
	}

	// Pagination
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)

	// Query with sales data
	query := fmt.Sprintf(`
		SELECT rp.id, rp.product_id, p.name, p.main_image, p.price, 
			   COALESCE(rp.live_price, p.price) as live_price,
			   COALESCE(p.stock, 0) as stock, rp.sales_count,
			   COALESCE(SUM(oi.total_amount), 0) as sales_amount,
			   rp.sort, rp.is_online, rp.is_sold_out, rp.is_explaining,
			   rp.created_at
		FROM %s.room_products rp
		LEFT JOIN %s.products p ON rp.product_id = p.id
		LEFT JOIN %s.order_items oi ON oi.product_id = rp.product_id
		LEFT JOIN %s.orders o ON oi.order_id = o.id AND o.room_id = $1 AND o.status != 'cancelled'
		%s
		GROUP BY rp.id, rp.product_id, p.name, p.main_image, p.price, p.stock, 
				 rp.live_price, rp.sales_count, rp.sort, rp.is_online, 
				 rp.is_sold_out, rp.is_explaining, rp.created_at
		ORDER BY rp.sort ASC, rp.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	var products []*models.ScreenProductItem
	for rows.Next() {
		item := &models.ScreenProductItem{}
		var mainImage sql.NullString
		var createdAt time.Time

		err := rows.Scan(
			&item.ID, &item.ProductID, &item.ProductName, &mainImage, &item.Price,
			&item.LivePrice, &item.Stock, &item.SalesCount, &item.SalesAmount,
			&item.SortOrder, &item.IsOnline, &item.IsSoldOut, &item.IsExplaining,
			&createdAt,
		)
		if err != nil {
			continue
		}

		if mainImage.Valid {
			item.ProductImage = mainImage.String
		}
		item.CreatedAt = createdAt.Format(time.RFC3339)
		products = append(products, item)
	}

	return &models.ScreenProductListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    products,
	}, nil
}

// UpdateScreenProductPrice updates product live price
// Requirements 20.5: Quick edit product price
func (r *LiveScreenRepository) UpdateScreenProductPrice(ctx context.Context, tenantID, roomID, productID string, livePrice float64) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		UPDATE %s.room_products SET live_price = $1, updated_at = $2
		WHERE room_id = $3 AND product_id = $4
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, livePrice, time.Now(), roomID, productID)
	return err
}

// UpdateScreenProductStock updates product stock
// Requirements 20.6: Quick edit product stock
func (r *LiveScreenRepository) UpdateScreenProductStock(ctx context.Context, tenantID, roomID, productID string, stock int) error {
	schema := database.GetSchemaName(tenantID)

	// Update stock in products table
	query := fmt.Sprintf(`
		UPDATE %s.products SET stock = $1, updated_at = $2
		WHERE id = $3
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, stock, time.Now(), productID)
	return err
}

// GetScreenProductDetail gets product detail with sales data
// Requirements 20.7: View product detail with sales data
func (r *LiveScreenRepository) GetScreenProductDetail(ctx context.Context, tenantID, roomID, productID string) (*models.ScreenProductDetail, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT rp.id, rp.product_id, p.name, p.main_image, p.images, p.price,
			   COALESCE(rp.live_price, p.price) as live_price,
			   COALESCE(p.stock, 0) as stock, rp.sales_count,
			   COALESCE(SUM(oi.total_amount), 0) as sales_amount,
			   rp.sort, rp.is_online, rp.is_sold_out, rp.is_explaining,
			   p.description
		FROM %s.room_products rp
		LEFT JOIN %s.products p ON rp.product_id = p.id
		LEFT JOIN %s.order_items oi ON oi.product_id = rp.product_id
		LEFT JOIN %s.orders o ON oi.order_id = o.id AND o.room_id = $1 AND o.status != 'cancelled'
		WHERE rp.room_id = $1 AND rp.product_id = $2
		GROUP BY rp.id, rp.product_id, p.name, p.main_image, p.images, p.price, p.stock,
				 rp.live_price, rp.sales_count, rp.sort, rp.is_online,
				 rp.is_sold_out, rp.is_explaining, p.description
	`, schema, schema, schema, schema)

	detail := &models.ScreenProductDetail{}
	var mainImage, description sql.NullString
	var imagesJSON []byte

	err := r.db.Pool().QueryRow(ctx, query, roomID, productID).Scan(
		&detail.ID, &detail.ProductID, &detail.ProductName, &mainImage, &imagesJSON,
		&detail.Price, &detail.LivePrice, &detail.Stock, &detail.SalesCount,
		&detail.SalesAmount, &detail.SortOrder, &detail.IsOnline, &detail.IsSoldOut,
		&detail.IsExplaining, &description,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get product detail: %w", err)
	}

	if mainImage.Valid {
		detail.ProductImage = mainImage.String
	}
	if description.Valid {
		detail.Description = description.String
	}
	if len(imagesJSON) > 0 {
		json.Unmarshal(imagesJSON, &detail.Images)
	}

	// Get SKUs
	skuQuery := fmt.Sprintf(`
		SELECT id, spec_value, price, stock
		FROM %s.product_skus
		WHERE product_id = $1
		ORDER BY id
	`, schema)

	skuRows, err := r.db.Pool().Query(ctx, skuQuery, productID)
	if err == nil {
		defer skuRows.Close()
		for skuRows.Next() {
			sku := models.SKUInfo{}
			var specValue sql.NullString
			if err := skuRows.Scan(&sku.ID, &specValue, &sku.Price, &sku.Stock); err == nil {
				if specValue.Valid {
					sku.SpecValue = specValue.String
				}
				detail.SKUs = append(detail.SKUs, sku)
			}
		}
	}

	return detail, nil
}


// ListDanmaku lists danmaku/comments for live screen
// Requirements 21.1: View danmaku in real-time
func (r *LiveScreenRepository) ListDanmaku(ctx context.Context, tenantID string, filter *models.DanmakuFilter) (*models.DanmakuListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	// Build WHERE clause
	conditions := []string{"c.room_id = $1"}
	args := []interface{}{filter.RoomID}
	argIndex := 2

	if filter.MemberID != "" {
		conditions = append(conditions, fmt.Sprintf("c.member_id = $%d", argIndex))
		args = append(args, filter.MemberID)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.room_comments c %s
	`, schema, whereClause)

	var total int64
	err := r.db.Pool().QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count danmaku: %w", err)
	}

	// Pagination
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)

	// Query danmaku
	query := fmt.Sprintf(`
		SELECT c.id, c.room_id, c.member_id, COALESCE(NULLIF(NULLIF(TRIM(c.nickname), ''), '用户'), NULLIF(TRIM(m.nickname), ''), '用户') as nickname,
			   COALESCE(NULLIF(c.avatar, ''), m.avatar, '') as avatar, c.content, c.is_official, 
			   COALESCE(c.is_pinned, false) as is_pinned, c.created_at
		FROM %s.room_comments c
		LEFT JOIN %s.members m ON c.member_id = m.id
		%s
		ORDER BY c.created_at DESC
		LIMIT $%d OFFSET $%d
	`, schema, schema, whereClause, argIndex, argIndex+1)

	rows, err := r.db.Pool().Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list danmaku: %w", err)
	}
	defer rows.Close()

	var items []*models.DanmakuItem
	for rows.Next() {
		item := &models.DanmakuItem{}
		err := rows.Scan(
			&item.ID, &item.RoomID, &item.MemberID, &item.Nickname,
			&item.Avatar, &item.Content, &item.IsOfficial, &item.IsPinned,
			&item.CreatedAt,
		)
		if err != nil {
			continue
		}
		items = append(items, item)
	}

	return &models.DanmakuListResponse{
		Total:   total,
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Data:    items,
	}, nil
}

// SaveAnnouncement saves an announcement to the database
// Requirements 21.3: Publish announcement
func (r *LiveScreenRepository) SaveAnnouncement(ctx context.Context, tenantID, roomID string, req *models.SendAnnouncementRequest) (*models.SendAnnouncementResponse, error) {
	schema := database.GetSchemaName(tenantID)

	id := uuid.New().String()
	now := time.Now()

	// Save as a special comment with is_official = true
	query := fmt.Sprintf(`
		INSERT INTO %s.room_comments (id, room_id, member_id, nickname, content, is_official, created_at)
		VALUES ($1, $2, 'system', '系统公告', $3, true, $4)
	`, schema)

	_, err := r.db.Pool().Exec(ctx, query, id, roomID, req.Content, now)
	if err != nil {
		return nil, fmt.Errorf("failed to save announcement: %w", err)
	}

	// Also save to announcements table if exists
	announcementQuery := fmt.Sprintf(`
		INSERT INTO %s.room_announcements (id, room_id, content, duration, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT DO NOTHING
	`, schema)
	r.db.Pool().Exec(ctx, announcementQuery, id, roomID, req.Content, req.Duration, now)

	return &models.SendAnnouncementResponse{
		ID:       id,
		Content:  req.Content,
		Duration: req.Duration,
		SentAt:   now,
	}, nil
}


// ListScreenRobots lists robots for live screen
// Requirements 21.4: Robot list and control
func (r *LiveScreenRepository) ListScreenRobots(ctx context.Context, tenantID, roomID string) (*models.ScreenRobotListResponse, error) {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`
		SELECT rr.id, rr.robot_id, r.nickname, r.avatar, r.content,
			   rr.content as room_content, rr.auto_send, rr.send_interval, COALESCE(rr.is_active, false) as is_active
		FROM %s.room_robots rr
		LEFT JOIN %s.robots r ON rr.robot_id = r.id
		WHERE rr.room_id = $1
		ORDER BY rr.created_at DESC
	`, schema, schema)

	rows, err := r.db.Pool().Query(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to list robots: %w", err)
	}
	defer rows.Close()

	var items []*models.ScreenRobotItem
	for rows.Next() {
		item := &models.ScreenRobotItem{}
		var nickname, avatar sql.NullString
		var robotContent, roomContent []byte

		err := rows.Scan(
			&item.ID, &item.RobotID, &nickname, &avatar, &robotContent,
			&roomContent, &item.AutoSend, &item.Interval, &item.IsActive,
		)
		if err != nil {
			continue
		}

		if nickname.Valid {
			item.Nickname = nickname.String
		}
		if avatar.Valid {
			item.Avatar = avatar.String
		}

		// Use room-specific content if available, otherwise use robot's default content
		if len(roomContent) > 0 {
			json.Unmarshal(roomContent, &item.Content)
		} else if len(robotContent) > 0 {
			json.Unmarshal(robotContent, &item.Content)
		}
		item.ContentCount = len(item.Content)

		items = append(items, item)
	}

	return &models.ScreenRobotListResponse{
		Total: len(items),
		Data:  items,
	}, nil
}

// AddScreenRobot adds a robot to the live room from screen
// Requirements 21.4: Add robot to room
func (r *LiveScreenRepository) AddScreenRobot(ctx context.Context, tenantID, roomID string, req *models.AddScreenRobotRequest) (*models.ScreenRobotItem, error) {
	schema := database.GetSchemaName(tenantID)

	// Check if robot exists
	robotQuery := fmt.Sprintf(`SELECT id, nickname, avatar, content FROM %s.robots WHERE id = $1`, schema)
	var robotID, nickname string
	var avatar sql.NullString
	var robotContent []byte
	err := r.db.Pool().QueryRow(ctx, robotQuery, req.RobotID).Scan(&robotID, &nickname, &avatar, &robotContent)
	if err != nil {
		return nil, fmt.Errorf("robot not found: %w", err)
	}

	// Check if already added
	checkQuery := fmt.Sprintf(`SELECT id FROM %s.room_robots WHERE room_id = $1 AND robot_id = $2`, schema)
	var existingID string
	err = r.db.Pool().QueryRow(ctx, checkQuery, roomID, req.RobotID).Scan(&existingID)
	if err == nil {
		return nil, fmt.Errorf("robot already added to this room")
	}

	// Add robot to room
	id := uuid.New().String()
	now := time.Now()

	var contentJSON []byte
	if len(req.Content) > 0 {
		contentJSON, _ = json.Marshal(req.Content)
	}

	interval := req.Interval
	if interval <= 0 {
		interval = 30 // Default 30 seconds
	}

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.room_robots (id, room_id, robot_id, content, auto_send, send_interval, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, schema)

	_, err = r.db.Pool().Exec(ctx, insertQuery, id, roomID, req.RobotID, contentJSON, req.AutoSend, interval, now)
	if err != nil {
		return nil, fmt.Errorf("failed to add robot: %w", err)
	}

	item := &models.ScreenRobotItem{
		ID:       id,
		RobotID:  req.RobotID,
		Nickname: nickname,
		AutoSend: req.AutoSend,
		Interval: interval,
		IsActive: req.AutoSend,
	}
	if avatar.Valid {
		item.Avatar = avatar.String
	}
	if len(req.Content) > 0 {
		item.Content = req.Content
	} else if len(robotContent) > 0 {
		json.Unmarshal(robotContent, &item.Content)
	}
	item.ContentCount = len(item.Content)

	return item, nil
}

// RemoveScreenRobot removes a robot from the live room
// Requirements 21.4: Remove robot from room
func (r *LiveScreenRepository) RemoveScreenRobot(ctx context.Context, tenantID, roomID, robotID string) error {
	schema := database.GetSchemaName(tenantID)

	query := fmt.Sprintf(`DELETE FROM %s.room_robots WHERE room_id = $1 AND robot_id = $2`, schema)
	_, err := r.db.Pool().Exec(ctx, query, roomID, robotID)
	return err
}

// UpdateScreenRobot updates a robot configuration in the live room
// Requirements 21.4: Update robot configuration
func (r *LiveScreenRepository) UpdateScreenRobot(ctx context.Context, tenantID, roomID, robotID string, req *models.UpdateScreenRobotRequest) (*models.ScreenRobotItem, error) {
	schema := database.GetSchemaName(tenantID)

	// Build update query
	updates := []string{"updated_at = NOW()"}
	args := []interface{}{}
	argIndex := 1

	if req.Content != nil {
		contentJSON, _ := json.Marshal(req.Content)
		updates = append(updates, fmt.Sprintf("content = $%d", argIndex))
		args = append(args, contentJSON)
		argIndex++
	}
	if req.AutoSend != nil {
		updates = append(updates, fmt.Sprintf("auto_send = $%d", argIndex))
		args = append(args, *req.AutoSend)
		argIndex++
	}
	if req.Interval != nil {
		updates = append(updates, fmt.Sprintf("send_interval = $%d", argIndex))
		args = append(args, *req.Interval)
		argIndex++
	}

	// robotID is actually the room_robots.id (not robot_id)
	args = append(args, robotID)
	query := fmt.Sprintf(`
		UPDATE %s.room_robots 
		SET %s 
		WHERE id = $%d
		RETURNING id
	`, schema, strings.Join(updates, ", "), argIndex)

	var id string
	err := r.db.Pool().QueryRow(ctx, query, args...).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("failed to update screen robot: %w", err)
	}

	// Return updated robot info
	selectQuery := fmt.Sprintf(`
		SELECT rr.id, rr.robot_id, r.nickname, r.avatar, 
		       COALESCE(rr.content, r.content) as content,
		       rr.auto_send, COALESCE(rr.send_interval, 30) as interval, COALESCE(rr.is_active, false) as is_active
		FROM %s.room_robots rr
		JOIN %s.robots r ON rr.robot_id = r.id
		WHERE rr.id = $1
	`, schema, schema)

	item := &models.ScreenRobotItem{}
	var contentJSON []byte
	err = r.db.Pool().QueryRow(ctx, selectQuery, id).Scan(
		&item.ID, &item.RobotID, &item.Nickname, &item.Avatar,
		&contentJSON, &item.AutoSend, &item.Interval, &item.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated robot: %w", err)
	}

	if len(contentJSON) > 0 {
		json.Unmarshal(contentJSON, &item.Content)
	}
	item.ContentCount = len(item.Content)

	return item, nil
}


// GetAnchorStatus gets anchor status for live screen
// Requirements 19.11: Anchor status display (online status, live duration)
func (r *LiveScreenRepository) GetAnchorStatus(ctx context.Context, tenantID, roomID string) (*models.AnchorStatus, error) {
	schema := database.GetSchemaName(tenantID)

	// Get room info for live duration
	roomQuery := fmt.Sprintf(`
		SELECT status, started_at AT TIME ZONE current_setting('TimeZone') FROM %s.live_rooms WHERE id = $1
	`, schema)

	var status string
	var startedAt *time.Time
	err := r.db.Pool().QueryRow(ctx, roomQuery, roomID).Scan(&status, &startedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get room status: %w", err)
	}

	// Try to get anchor info
	anchorQuery := fmt.Sprintf(`
		SELECT ra.anchor_id, COALESCE(m.nickname, '主播'), COALESCE(m.avatar, ''), ra.is_online
		FROM %s.room_anchors ra
		LEFT JOIN %s.members m ON ra.anchor_id = m.id
		WHERE ra.room_id = $1
		LIMIT 1
	`, schema, schema)

	anchorStatus := &models.AnchorStatus{
		IsOnline: status == "live" || status == "pushing",
	}

	var anchorID, nickname, avatar string
	var isOnline bool
	err = r.db.Pool().QueryRow(ctx, anchorQuery, roomID).Scan(&anchorID, &nickname, &avatar, &isOnline)
	if err == nil {
		anchorStatus.AnchorID = anchorID
		anchorStatus.Nickname = nickname
		anchorStatus.Avatar = avatar
		anchorStatus.IsOnline = isOnline
	} else {
		anchorStatus.Nickname = "主播"
	}

	// Calculate live duration
	if startedAt != nil && anchorStatus.IsOnline {
		if d := int(time.Since(*startedAt).Seconds()); d > 0 {
			anchorStatus.LiveDuration = d
		}
		anchorStatus.StartTime = startedAt
	}

	return anchorStatus, nil
}

// getShareCount gets the share count for a room
func (r *LiveScreenRepository) getShareCount(ctx context.Context, schema, roomID string) int {
	var count int
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s.room_shares WHERE room_id = $1`, schema)
	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(&count)
	if err != nil {
		// Table might not exist, return 0
		return 0
	}
	return count
}

// getGiftCount gets the gift count for a room
func (r *LiveScreenRepository) getGiftCount(ctx context.Context, schema, roomID string) int {
	var count int
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s.room_gifts WHERE room_id = $1`, schema)
	err := r.db.Pool().QueryRow(ctx, query, roomID).Scan(&count)
	if err != nil {
		// Table might not exist, return 0
		return 0
	}
	return count
}

// RecordShare records a share event for a room
func (r *LiveScreenRepository) RecordShare(ctx context.Context, tenantID, roomID, memberID, platform string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.room_shares (id, room_id, member_id, platform, created_at)
		VALUES ($1, $2, $3, $4, NOW())
	`, schema)
	
	id := fmt.Sprintf("%d", time.Now().UnixNano())
	_, err := r.db.Pool().Exec(ctx, query, id, roomID, memberID, platform)
	return err
}

// RecordGift records a gift event for a room
func (r *LiveScreenRepository) RecordGift(ctx context.Context, tenantID, roomID, memberID, giftType string, amount float64) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.room_gifts (id, room_id, member_id, gift_type, amount, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`, schema)
	
	id := fmt.Sprintf("%d", time.Now().UnixNano())
	_, err := r.db.Pool().Exec(ctx, query, id, roomID, memberID, giftType, amount)
	return err
}

// DeleteDanmaku deletes a danmaku message
func (r *LiveScreenRepository) DeleteDanmaku(ctx context.Context, tenantID, roomID, danmakuID string) error {
	schema := database.GetSchemaName(tenantID)
	query := fmt.Sprintf(`DELETE FROM %s.room_comments WHERE id = $1 AND room_id = $2`, schema)
	
	result, err := r.db.Pool().Exec(ctx, query, danmakuID, roomID)
	if err != nil {
		return fmt.Errorf("failed to delete danmaku: %w", err)
	}
	
	if result.RowsAffected() == 0 {
		return fmt.Errorf("danmaku not found")
	}
	
	return nil
}

// MuteUser mutes a user in the live room
func (r *LiveScreenRepository) MuteUser(ctx context.Context, tenantID, roomID, memberID string) error {
	schema := database.GetSchemaName(tenantID)
	
	// First delete existing status
	deleteQuery := fmt.Sprintf(`DELETE FROM %s.room_user_statuses WHERE room_id = $1 AND member_id = $2`, schema)
	r.db.Pool().Exec(ctx, deleteQuery, roomID, memberID)
	
	// Try to get user nickname and avatar from room_comments or members table
	var nickname, avatar string
	
	// First try room_comments (most recent message)
	commentQuery := fmt.Sprintf(`
		SELECT COALESCE(NULLIF(TRIM(nickname), ''), ''), COALESCE(avatar, '') FROM %s.room_comments 
		WHERE room_id = $1 AND member_id = $2 
		ORDER BY created_at DESC LIMIT 1
	`, schema)
	r.db.Pool().QueryRow(ctx, commentQuery, roomID, memberID).Scan(&nickname, &avatar)
	
	// If not found, try members table
	if nickname == "" || nickname == "用户" {
		memberQuery := fmt.Sprintf(`SELECT COALESCE(NULLIF(TRIM(nickname), ''), ''), COALESCE(avatar, '') FROM %s.members WHERE id = $1`, schema)
		var dbNickname, dbAvatar string
		if err := r.db.Pool().QueryRow(ctx, memberQuery, memberID).Scan(&dbNickname, &dbAvatar); err == nil {
			if dbNickname != "" {
				nickname = dbNickname
			}
			if avatar == "" {
				avatar = dbAvatar
			}
		}
	}
	
	// Default nickname if still empty
	if nickname == "" {
		nickname = "用户"
	}
	
	// Insert new status with nickname and avatar
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.room_user_statuses (id, room_id, member_id, nickname, avatar, status, created_at)
		VALUES ($1, $2, $3, $4, $5, 'muted', NOW())
	`, schema)
	
	id := uuid.New().String()
	_, err := r.db.Pool().Exec(ctx, insertQuery, id, roomID, memberID, nickname, avatar)
	if err != nil {
		return fmt.Errorf("failed to mute user: %w", err)
	}
	
	return nil
}

// UnmuteUser unmutes a user in the live room
func (r *LiveScreenRepository) UnmuteUser(ctx context.Context, tenantID, roomID, memberID string) error {
	schema := database.GetSchemaName(tenantID)
	
	query := fmt.Sprintf(`
		DELETE FROM %s.room_user_statuses 
		WHERE room_id = $1 AND member_id = $2 AND status = 'muted'
	`, schema)
	
	_, err := r.db.Pool().Exec(ctx, query, roomID, memberID)
	if err != nil {
		return fmt.Errorf("failed to unmute user: %w", err)
	}
	
	return nil
}
