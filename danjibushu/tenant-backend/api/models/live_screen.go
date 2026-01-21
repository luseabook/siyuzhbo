package models

import "time"

// LiveScreenInfo represents the live screen (control center) data
// Requirements 19.1, 19.2, 19.5: Live screen display with real-time data
type LiveScreenInfo struct {
	Room         *LiveRoom           `json:"room"`
	Anchor       *AnchorInfo         `json:"anchor,omitempty"`
	StreamStatus *StreamStatus       `json:"stream_status,omitempty"`
	RealTimeData *LiveRealTimeData   `json:"real_time_data"`
	Products     []*RoomProduct      `json:"products,omitempty"`
	RecentUsers  []*LiveScreenUser   `json:"recent_users,omitempty"`
	SystemTime   time.Time           `json:"system_time"`
}

// AnchorInfo represents anchor information for live screen
type AnchorInfo struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	IsOnline bool   `json:"is_online"`
}

// LiveRealTimeData represents real-time statistics for live screen
// Requirements 19.5: Real-time data panel
type LiveRealTimeData struct {
	OnlineCount   int     `json:"online_count"`    // Current online viewers
	TotalViews    int     `json:"total_views"`     // Total view count
	SalesAmount   float64 `json:"sales_amount"`    // Total sales amount
	OrderCount    int     `json:"order_count"`     // Total order count
	DanmakuCount  int     `json:"danmaku_count"`   // Total danmaku/comment count
	LikeCount     int     `json:"like_count"`      // Total like count
	ShareCount    int     `json:"share_count"`     // Total share count
	Duration      int     `json:"duration"`        // Live duration in seconds
	PeakOnline    int     `json:"peak_online"`     // Peak online viewers
}

// LiveScreenUser represents a user in the live screen
type LiveScreenUser struct {
	ID        string    `json:"id"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	JoinedAt  time.Time `json:"joined_at"`
	IsOnline  bool      `json:"is_online"`
}

// ProductSalesStats represents product sales statistics
// Requirements 19.6: Product sales ranking
type ProductSalesStats struct {
	ProductID    string  `json:"product_id"`
	ProductName  string  `json:"product_name"`
	ProductImage string  `json:"product_image"`
	SalesCount   int     `json:"sales_count"`
	SalesAmount  float64 `json:"sales_amount"`
	Percentage   float64 `json:"percentage"` // Percentage of total sales
}

// RegionDistribution represents viewer region distribution
// Requirements 19.7: Viewer region distribution
type RegionDistribution struct {
	Province string `json:"province"`
	City     string `json:"city,omitempty"`
	Count    int    `json:"count"`
	Percentage float64 `json:"percentage"`
}

// DeviceDistribution represents viewer device distribution
// Requirements 19.8: Viewer device distribution
type DeviceDistribution struct {
	DeviceType string  `json:"device_type"` // ios, android, web, mini_program
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// InteractionStats represents interaction statistics
// Requirements 19.9: Interaction data
type InteractionStats struct {
	LikeCount    int `json:"like_count"`
	CommentCount int `json:"comment_count"`
	ShareCount   int `json:"share_count"`
	GiftCount    int `json:"gift_count"`
}

// StreamHealthInfo represents stream health information
// Requirements 19.10: Stream status display
type StreamHealthInfo struct {
	IsStreaming bool    `json:"is_streaming"`
	Bitrate     int     `json:"bitrate"`      // kbps
	FrameRate   float64 `json:"frame_rate"`   // fps
	Resolution  string  `json:"resolution"`
	Latency     int     `json:"latency"`      // ms
	PacketLoss  float64 `json:"packet_loss"`  // percentage
	Bandwidth   float64 `json:"bandwidth"`    // Mbps
	Quality     string  `json:"quality"`      // good, fair, poor
}

// AnchorStatus represents anchor status
// Requirements 19.11: Anchor status display
type AnchorStatus struct {
	AnchorID     string     `json:"anchor_id"`
	Nickname     string     `json:"nickname"`
	Avatar       string     `json:"avatar"`
	IsOnline     bool       `json:"is_online"`
	LiveDuration int        `json:"live_duration"` // seconds
	StartTime    *time.Time `json:"start_time,omitempty"`
}

// LiveScreenStatistics represents comprehensive statistics for live screen
// Requirements 19.6-19.11: Various statistics displays
type LiveScreenStatistics struct {
	ProductSales    []*ProductSalesStats    `json:"product_sales"`
	RegionStats     []*RegionDistribution   `json:"region_stats"`
	DeviceStats     []*DeviceDistribution   `json:"device_stats"`
	InteractionData *InteractionStats       `json:"interaction_data"`
	StreamHealth    *StreamHealthInfo       `json:"stream_health"`
	AnchorStatus    *AnchorStatus           `json:"anchor_status"`
}

// LiveScreenUserFilter represents filter for live screen users
type LiveScreenUserFilter struct {
	RoomID   string     `json:"room_id"`
	Status   string     `json:"status"` // online, offline, muted, banned
	Keyword  string     `json:"keyword"`
	Page     int        `json:"page"`
	PerPage  int        `json:"per_page"`
}

// LiveScreenUserListResponse represents paginated user list for live screen
type LiveScreenUserListResponse struct {
	Total   int64              `json:"total"`
	Page    int                `json:"page"`
	PerPage int                `json:"per_page"`
	Data    []*LiveScreenUser  `json:"data"`
}

// SendMessageRequest represents request to send message from live screen
// Requirements 21.2, 21.3: Send danmaku and announcement
type SendMessageRequest struct {
	Content     string `json:"content" validate:"required"`
	MessageType string `json:"message_type"` // danmaku, announcement
	// Robot fields (optional, for robot messages)
	RobotID   string `json:"robot_id,omitempty"`
	Nickname  string `json:"nickname,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	IsRobot   bool   `json:"is_robot,omitempty"`
}

// SendMessageResponse represents response after sending message
type SendMessageResponse struct {
	ID          string    `json:"id"`
	Content     string    `json:"content"`
	MessageType string    `json:"message_type"`
	SentAt      time.Time `json:"sent_at"`
}

// RobotControlRequest represents request to control robot from live screen
// Requirements 21.4: Robot control
type RobotControlRequest struct {
	RobotID string `json:"robot_id" validate:"required"`
	Action  string `json:"action" validate:"required"` // send, start_auto, stop_auto
	Content string `json:"content,omitempty"`          // For manual send
}

// RobotControlResponse represents response after robot control
type RobotControlResponse struct {
	RobotID   string `json:"robot_id"`
	Action    string `json:"action"`
	Success   bool   `json:"success"`
	Message   string `json:"message,omitempty"`
	MessageID string `json:"message_id,omitempty"` // 发送消息时返回消息ID
	SentAt    string `json:"sent_at,omitempty"`    // 发送消息时返回发送时间
}


// ScreenProductListResponse represents paginated product list for live screen
// Requirements 20.1: Product list with sales data
type ScreenProductListResponse struct {
	Total   int64                `json:"total"`
	Page    int                  `json:"page"`
	PerPage int                  `json:"per_page"`
	Data    []*ScreenProductItem `json:"data"`
}

// ScreenProductItem represents a product item in live screen
type ScreenProductItem struct {
	ID           string  `json:"id"`
	ProductID    string  `json:"product_id"`
	ProductName  string  `json:"product_name"`
	ProductImage string  `json:"product_image"`
	Price        float64 `json:"price"`
	LivePrice    float64 `json:"live_price,omitempty"`
	Stock        int     `json:"stock"`
	SalesCount   int     `json:"sales_count"`
	SalesAmount  float64 `json:"sales_amount"`
	SortOrder    int     `json:"sort_order"`
	IsOnline     bool    `json:"is_online"`
	IsSoldOut    bool    `json:"is_sold_out"`
	IsExplaining bool    `json:"is_explaining"`
	CreatedAt    string  `json:"created_at"`
}

// ScreenProductDetail represents detailed product info for live screen
// Requirements 20.7: Product detail with sales data
type ScreenProductDetail struct {
	ID           string   `json:"id"`
	ProductID    string   `json:"product_id"`
	ProductName  string   `json:"product_name"`
	ProductImage string   `json:"product_image"`
	Images       []string `json:"images,omitempty"`
	Price        float64  `json:"price"`
	LivePrice    float64  `json:"live_price,omitempty"`
	Stock        int      `json:"stock"`
	SalesCount   int      `json:"sales_count"`
	SalesAmount  float64  `json:"sales_amount"`
	SortOrder    int      `json:"sort_order"`
	IsOnline     bool     `json:"is_online"`
	IsSoldOut    bool     `json:"is_sold_out"`
	IsExplaining bool     `json:"is_explaining"`
	Description  string   `json:"description,omitempty"`
	SKUs         []SKUInfo `json:"skus,omitempty"`
}

// SKUInfo represents SKU information for screen product detail
type SKUInfo struct {
	ID        string  `json:"id"`
	SpecValue string  `json:"spec_value"`
	Price     float64 `json:"price"`
	Stock     int     `json:"stock"`
}

// UpdateScreenProductPriceRequest represents request to update product price
// Requirements 20.5: Quick edit product price
type UpdateScreenProductPriceRequest struct {
	LivePrice float64 `json:"live_price" validate:"required,gte=0"`
}

// UpdateScreenProductStockRequest represents request to update product stock
// Requirements 20.6: Quick edit product stock
type UpdateScreenProductStockRequest struct {
	Stock int `json:"stock" validate:"required,gte=0"`
}


// DanmakuFilter represents filter for danmaku list
type DanmakuFilter struct {
	RoomID   string `json:"room_id"`
	MemberID string `json:"member_id,omitempty"`
	Page     int    `json:"page"`
	PerPage  int    `json:"per_page"`
}

// DanmakuListResponse represents paginated danmaku list
// Requirements 21.1: View danmaku in real-time
type DanmakuListResponse struct {
	Total   int64         `json:"total"`
	Page    int           `json:"page"`
	PerPage int           `json:"per_page"`
	Data    []*DanmakuItem `json:"data"`
}

// DanmakuItem represents a single danmaku/comment item
type DanmakuItem struct {
	ID         string    `json:"id"`
	RoomID     string    `json:"room_id"`
	MemberID   string    `json:"member_id"`
	Nickname   string    `json:"nickname"`
	Avatar     string    `json:"avatar"`
	Content    string    `json:"content"`
	IsOfficial bool      `json:"is_official"`
	IsPinned   bool      `json:"is_pinned"`
	CreatedAt  time.Time `json:"created_at"`
}

// SendAnnouncementRequest represents request to send announcement
// Requirements 21.3: Publish announcement
type SendAnnouncementRequest struct {
	Content  string `json:"content" validate:"required"`
	Duration int    `json:"duration,omitempty"` // Display duration in seconds, 0 means permanent
}

// SendAnnouncementResponse represents response after sending announcement
type SendAnnouncementResponse struct {
	ID        string    `json:"id"`
	Content   string    `json:"content"`
	Duration  int       `json:"duration"`
	SentAt    time.Time `json:"sent_at"`
}


// ScreenRobotListResponse represents robot list for live screen
// Requirements 21.4: Robot list and control
type ScreenRobotListResponse struct {
	Total int                `json:"total"`
	Data  []*ScreenRobotItem `json:"data"`
}

// ScreenRobotItem represents a robot item in live screen
type ScreenRobotItem struct {
	ID           string   `json:"id"`
	RobotID      string   `json:"robot_id"`
	Nickname     string   `json:"nickname"`
	Avatar       string   `json:"avatar"`
	ContentCount int      `json:"content_count"`
	Content      []string `json:"content,omitempty"`
	AutoSend     bool     `json:"auto_send"`
	Interval     int      `json:"interval"`
	IsActive     bool     `json:"is_active"`
}

// AddScreenRobotRequest represents request to add robot to room
type AddScreenRobotRequest struct {
	RobotID  string   `json:"robot_id" validate:"required"`
	Content  []string `json:"content,omitempty"`
	AutoSend bool     `json:"auto_send"`
	Interval int      `json:"interval"`
}

// UpdateScreenRobotRequest represents request to update robot configuration
type UpdateScreenRobotRequest struct {
	Content  []string `json:"content,omitempty"`
	AutoSend *bool    `json:"auto_send,omitempty"`
	Interval *int     `json:"interval,omitempty"`
}
