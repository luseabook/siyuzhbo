package models

import "time"

// PushURLRequest represents request to generate push URL
type PushURLRequest struct {
	TenantID string `json:"tenant_id" validate:"required"`
	RoomID   string `json:"room_id" validate:"required"`
	Token    string `json:"token" validate:"required"`
}

// PushURLResponse represents push URL response
type PushURLResponse struct {
	PushURL    string    `json:"push_url"`
	ExpireTime time.Time `json:"expire_time"`
}

// PushURLLog represents push URL generation log
type PushURLLog struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	RoomID          string     `json:"room_id"`
	PushURL         string     `json:"push_url"`
	StreamName      string     `json:"stream_name"`
	ExpireTime      time.Time  `json:"expire_time"`
	UsedAt          *time.Time `json:"used_at,omitempty"`
	Status          string     `json:"status"`                     // generated, used, expired, invalidated
	TrafficConsumed float64    `json:"traffic_consumed,omitempty"` // GB
	CreatedAt       time.Time  `json:"created_at"`
}

// LiveRoomStatus represents the status of a live room
type LiveRoomStatus string

const (
	LiveRoomStatusPending LiveRoomStatus = "pending" // Not started
	LiveRoomStatusLive    LiveRoomStatus = "live"    // Currently live
	LiveRoomStatusPushing LiveRoomStatus = "pushing" // Pushing stream
	LiveRoomStatusEnded   LiveRoomStatus = "ended"   // Ended
)

// LiveRoomType represents the type of a live room
type LiveRoomType string

const (
	LiveRoomTypeVideo    LiveRoomType = "video"    // Video live
	LiveRoomTypePlayback LiveRoomType = "playback" // Playback/recorded
)

// LiveRoomDisplayMode represents the display mode of a live room
type LiveRoomDisplayMode string

const (
	LiveRoomDisplayHorizontal LiveRoomDisplayMode = "horizontal" // Landscape
	LiveRoomDisplayVertical   LiveRoomDisplayMode = "vertical"   // Portrait
)

// LiveRoomViewMode represents the view mode of a live room
type LiveRoomViewMode string

const (
	LiveRoomViewFree      LiveRoomViewMode = "free"      // Free to watch
	LiveRoomViewPassword  LiveRoomViewMode = "password"  // Password protected
	LiveRoomViewWhitelist LiveRoomViewMode = "whitelist" // Whitelist only
)

// LiveRoom represents a live room
// Requirements 11.1, 11.2: Create and manage live rooms
type LiveRoom struct {
	ID             string              `json:"id"`
	Name           string              `json:"name"`
	Cover          string              `json:"cover,omitempty"`
	Background     string              `json:"background,omitempty"`
	Icon           string              `json:"icon,omitempty"`
	Description    string              `json:"description,omitempty"`
	Type           LiveRoomType        `json:"type"`
	DisplayMode    LiveRoomDisplayMode `json:"display_mode"`
	ViewMode       LiveRoomViewMode    `json:"view_mode"`
	Password       string              `json:"-"` // Hidden from JSON
	Status         LiveRoomStatus      `json:"status"`
	ScheduledAt    *time.Time          `json:"scheduled_at,omitempty"`
	StartedAt      *time.Time          `json:"started_at,omitempty"`
	EndedAt        *time.Time          `json:"ended_at,omitempty"`
	ViewCount      int                 `json:"view_count"`
	LikeCount      int                 `json:"like_count"`
	SalesAmount    float64             `json:"sales_amount"`
	OrderCount     int                 `json:"order_count"`
	EnablePlayback bool                `json:"enable_playback"`
	IsVisible      bool                `json:"is_visible"`
	UseRts         bool                `json:"use_rts"` // 是否使用 RTS 超低延迟播放，默认 false 使用 FLV
	AnchorID       string              `json:"anchor_id,omitempty"`
	AnchorName     string              `json:"anchor_name,omitempty"`
	AnchorAvatar   string              `json:"anchor_avatar,omitempty"`
	// Feature switches (Requirements 11.6, 11.7, 11.8)
	Features *LiveRoomFeatures `json:"features,omitempty"`
	// Marquee settings (Requirements 11.9)
	Marquee *LiveRoomMarquee `json:"marquee,omitempty"`
	// Sign-in settings (Requirements 11.10)
	SignIn *LiveRoomSignIn `json:"sign_in,omitempty"`
	// Sensitive words (Requirements 11.13)
	SensitiveWords []string `json:"sensitive_words,omitempty"`
	// URL Scheme short link (Requirements 33.1, 33.2)
	URLScheme string `json:"url_scheme,omitempty"`
	ShortLink string `json:"short_link,omitempty"`
	// Current external product card pushed by live control
	ExternalProduct *LiveRoomExternalProduct `json:"external_product,omitempty"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
}

// LiveRoomExternalProduct represents the currently pushed external product card.
type LiveRoomExternalProduct struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	Image string `json:"image,omitempty"`
	Price string `json:"price,omitempty"`
}

// LiveRoomFeatures represents feature switches for a live room
// Requirements 11.6, 11.7, 11.8: Feature switches configuration
type LiveRoomFeatures struct {
	// View page features (11.6)
	EnableRedPacketRecord bool `json:"enable_red_packet_record"` // Red packet record
	EnableEmoji           bool `json:"enable_emoji"`             // Emoji sending
	EnableEnterMessage    bool `json:"enable_enter_message"`     // Enter message
	EnableOrderMessage    bool `json:"enable_order_message"`     // Order message
	EnableShare           bool `json:"enable_share"`             // Share
	EnableLike            bool `json:"enable_like"`              // Like
	EnableInviteCard      bool `json:"enable_invite_card"`       // Invite card
	EnableMiniShare       bool `json:"enable_mini_share"`        // Mini program share
	EnablePrizeRecord     bool `json:"enable_prize_record"`      // Prize record
	EnableWithdraw        bool `json:"enable_withdraw"`          // Withdraw
	EnableMemberCenter    bool `json:"enable_member_center"`     // Member center
	EnableMyOrders        bool `json:"enable_my_orders"`         // My orders
	EnableCouponEntry     bool `json:"enable_coupon_entry"`      // Coupon entry
	// Order message style (11.7)
	ShowOrderAvatar   bool `json:"show_order_avatar"`   // Show customer avatar
	ShowOrderNickname bool `json:"show_order_nickname"` // Show customer nickname
	ShowOrderQuantity bool `json:"show_order_quantity"` // Show order quantity
	// Live features (11.8)
	EnableAntiIdle bool `json:"enable_anti_idle"` // Anti-idle
	EnableMarquee  bool `json:"enable_marquee"`   // Marquee
	EnableSignIn   bool `json:"enable_sign_in"`   // Sign-in
	EnableCoupon   bool `json:"enable_coupon"`    // Coupon
	EnableVideo    bool `json:"enable_video"`     // Video playback
	EnableCoHost   bool `json:"enable_co_host"`   // Co-host
}

// LiveRoomMarquee represents marquee settings for a live room
// Requirements 11.9: Marquee configuration
type LiveRoomMarquee struct {
	Content  string `json:"content"`  // Marquee text content
	Speed    int    `json:"speed"`    // Scroll speed (1-10)
	Position string `json:"position"` // Position: top, middle, bottom
	Color    string `json:"color"`    // Text color
}

// LiveRoomSignIn represents sign-in settings for a live room
// Requirements 11.10: Sign-in configuration
type LiveRoomSignIn struct {
	StartTime   string  `json:"start_time,omitempty"`   // Sign-in start time (HH:mm:ss format)
	EndTime     string  `json:"end_time,omitempty"`     // Sign-in end time (HH:mm:ss format)
	RewardType  string  `json:"reward_type,omitempty"`  // Reward type: points, coupon, cash
	RewardValue float64 `json:"reward_value,omitempty"` // Reward value
}

// CreateRoomRequest represents request to create a live room
// Requirements 11.1: Create live room with name, cover, background, start time
type CreateRoomRequest struct {
	Name           string              `json:"name" validate:"required"`
	Cover          string              `json:"cover"`
	Background     string              `json:"background"`
	Icon           string              `json:"icon"`
	Description    string              `json:"description"`
	Type           LiveRoomType        `json:"type" validate:"required,oneof=video playback"`
	DisplayMode    LiveRoomDisplayMode `json:"display_mode" validate:"required,oneof=horizontal vertical"`
	ViewMode       LiveRoomViewMode    `json:"view_mode" validate:"required,oneof=free password whitelist"`
	Password       string              `json:"password"`
	ScheduledAt    *time.Time          `json:"scheduled_at"`
	EnablePlayback bool                `json:"enable_playback"`
	AnchorID       string              `json:"anchor_id"`
	Features       *LiveRoomFeatures   `json:"features"`
	Marquee        *LiveRoomMarquee    `json:"marquee"`
	SignIn         *LiveRoomSignIn     `json:"sign_in"`
	SensitiveWords []string            `json:"sensitive_words"`
}

// UpdateRoomRequest represents request to update a live room
// Requirements 11.2: Update live room configuration
type UpdateRoomRequest struct {
	Name           *string              `json:"name"`
	Cover          *string              `json:"cover"`
	Background     *string              `json:"background"`
	Icon           *string              `json:"icon"`
	Description    *string              `json:"description"`
	Type           *LiveRoomType        `json:"type"`
	DisplayMode    *LiveRoomDisplayMode `json:"display_mode"`
	ViewMode       *LiveRoomViewMode    `json:"view_mode"`
	Password       *string              `json:"password"`
	ScheduledAt    *time.Time           `json:"scheduled_at"`
	EnablePlayback *bool                `json:"enable_playback"`
	IsVisible      *bool                `json:"is_visible"`
	UseRts         *bool                `json:"use_rts"`
	AnchorID       *string              `json:"anchor_id"`
	Features       *LiveRoomFeatures    `json:"features"`
	Marquee        *LiveRoomMarquee     `json:"marquee"`
	SignIn         *LiveRoomSignIn      `json:"sign_in"`
	SensitiveWords []string             `json:"sensitive_words"`
}

// RoomFilter represents filter options for listing rooms
type RoomFilter struct {
	Name      string         `json:"name"`
	Status    LiveRoomStatus `json:"status"`
	Type      LiveRoomType   `json:"type"`
	StartDate *time.Time     `json:"start_date"`
	EndDate   *time.Time     `json:"end_date"`
	Page      int            `json:"page"`
	PerPage   int            `json:"per_page"`
}

// RoomListResponse represents paginated room list
type RoomListResponse struct {
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
	Data    []*LiveRoom `json:"data"`
}

const (
	RoomProductTypeInternal = "internal"
	RoomProductTypeExternal = "external"
)

// RoomProduct represents a product in a live room
type RoomProduct struct {
	ID            string    `json:"id"`
	RoomID        string    `json:"room_id"`
	ProductID     string    `json:"product_id,omitempty"`
	ProductType   string    `json:"product_type"`
	ProductName   string    `json:"product_name,omitempty"`
	ProductImage  string    `json:"product_image,omitempty"`
	ProductPrice  float64   `json:"product_price,omitempty"`
	Price         float64   `json:"price,omitempty"`
	LivePrice     float64   `json:"live_price,omitempty"`
	ExternalURL   string    `json:"external_url,omitempty"`
	ExternalTitle string    `json:"external_title,omitempty"`
	ExternalImage string    `json:"external_image,omitempty"`
	ExternalPrice string    `json:"external_price,omitempty"`
	Sort          int       `json:"sort"`
	IsOnline      bool      `json:"is_online"`
	IsExplaining  bool      `json:"is_explaining"`
	InCart        bool      `json:"in_cart"`
	SalesCount    int       `json:"sales_count"`
	Stock         int       `json:"stock"`       // 库存数量
	IsSoldOut     bool      `json:"is_sold_out"` // 是否售罄
	CreatedAt     time.Time `json:"created_at"`
}

// LiveScreenData represents data for live control screen
type LiveScreenData struct {
	Room         *LiveRoom      `json:"room"`
	OnlineCount  int            `json:"online_count"`
	TotalViews   int            `json:"total_views"`
	SalesAmount  float64        `json:"sales_amount"`
	OrderCount   int            `json:"order_count"`
	DanmakuCount int            `json:"danmaku_count"`
	LikeCount    int            `json:"like_count"`
	Products     []*RoomProduct `json:"products"`
	RecentUsers  []string       `json:"recent_users"`
}

// CopyRoomRequest represents request to copy a live room
// Requirements 11.2: Copy existing room configuration
type CopyRoomRequest struct {
	Name        string     `json:"name" validate:"required"`
	ScheduledAt *time.Time `json:"scheduled_at"`
}

// RoomURLScheme represents URL scheme for a live room
// Requirements 33.1, 33.2: Mini program URL scheme
type RoomURLScheme struct {
	RoomID     string     `json:"room_id"`
	Scheme     string     `json:"scheme"`      // weixin://dl/business/?t=xxx
	ShortLink  string     `json:"short_link"`  // #小程序://店铺名/短码
	ShortCode  string     `json:"short_code"`  // Short code part
	ExpireTime *time.Time `json:"expire_time"` // Expiration time, null for permanent
	CreatedAt  time.Time  `json:"created_at"`
}

// UpdateFeaturesRequest represents request to update room features
// Requirements 11.6, 11.7, 11.8: Feature switches configuration
type UpdateFeaturesRequest struct {
	Features *LiveRoomFeatures `json:"features" validate:"required"`
}

// UpdateMarqueeRequest represents request to update room marquee
// Requirements 11.9: Marquee configuration
type UpdateMarqueeRequest struct {
	Marquee *LiveRoomMarquee `json:"marquee" validate:"required"`
}

// UpdateSignInRequest represents request to update room sign-in
// Requirements 11.10: Sign-in configuration
type UpdateSignInRequest struct {
	SignIn *LiveRoomSignIn `json:"sign_in" validate:"required"`
}

// UpdateSensitiveWordsRequest represents request to update sensitive words
// Requirements 11.13: Sensitive words configuration
type UpdateSensitiveWordsRequest struct {
	SensitiveWords []string `json:"sensitive_words" validate:"required"`
}

// PushURLInfo represents push URL information for tenant system
// Requirements 17.1, 17.2: Push URL request and display
type PushURLInfo struct {
	RoomID     string    `json:"room_id"`
	PushURL    string    `json:"push_url"`
	PlayURL    string    `json:"play_url"`
	RtsURL     string    `json:"rts_url,omitempty"` // RTS 超低延时播放地址
	StreamName string    `json:"stream_name"`
	ExpireTime time.Time `json:"expire_time"`
	ExpireIn   int       `json:"expire_in"` // Seconds until expiry
	CreatedAt  time.Time `json:"created_at"`
}

// PushURLExpiryStatus represents push URL expiry status
// Requirements 17.3: Push URL expiry warning
type PushURLExpiryStatus struct {
	RoomID         string    `json:"room_id"`
	HasURL         bool      `json:"has_url"`
	ExpireTime     time.Time `json:"expire_time,omitempty"`
	TimeRemaining  int       `json:"time_remaining"` // Seconds
	IsExpired      bool      `json:"is_expired"`
	IsExpiringSoon bool      `json:"is_expiring_soon"` // Within 5 minutes
}

// StreamStatus represents the current stream status
// Requirements 17.4: Stream status monitoring
type StreamStatus struct {
	RoomID      string         `json:"room_id"`
	IsStreaming bool           `json:"is_streaming"`
	StreamName  string         `json:"stream_name,omitempty"`
	StartTime   *time.Time     `json:"start_time,omitempty"`
	Duration    int            `json:"duration,omitempty"` // Seconds
	Metrics     *StreamMetrics `json:"metrics,omitempty"`
	Error       string         `json:"error,omitempty"`
	LastCheck   time.Time      `json:"last_check"`
}

// StreamMetrics represents stream health metrics
type StreamMetrics struct {
	Bitrate    int     `json:"bitrate"`     // kbps
	FrameRate  float64 `json:"frame_rate"`  // fps
	Resolution string  `json:"resolution"`  // e.g., "1920x1080"
	AudioRate  int     `json:"audio_rate"`  // kbps
	Latency    int     `json:"latency"`     // ms
	PacketLoss float64 `json:"packet_loss"` // percentage
	Bandwidth  float64 `json:"bandwidth"`   // Mbps
}

// StreamAlert represents a stream alert
// Requirements 17.4: Stream anomaly alerts
type StreamAlert struct {
	RoomID    string    `json:"room_id"`
	AlertType string    `json:"alert_type"` // stream_stopped, low_bitrate, high_latency, etc.
	Message   string    `json:"message"`
	Severity  string    `json:"severity"` // warning, error, critical
	CreatedAt time.Time `json:"created_at"`
}

// RefreshPushURLRequest represents request to refresh push URL
type RefreshPushURLRequest struct {
	RoomID string `json:"room_id" validate:"required"`
}

// StreamMonitoringRequest represents request to start/stop stream monitoring
type StreamMonitoringRequest struct {
	RoomID string `json:"room_id" validate:"required"`
	Action string `json:"action" validate:"required,oneof=start stop"` // start or stop
}

// RoomProductFilter represents filter options for listing room products
// Requirements 14.9: Support filtering by product name
type RoomProductFilter struct {
	ProductName            string `json:"product_name"`
	IsOnline               *bool  `json:"is_online"`
	InCart                 *bool  `json:"in_cart"`
	IncludeExternalVisible bool   `json:"include_external_visible"`
	Page                   int    `json:"page"`
	PerPage                int    `json:"per_page"`
}

// RoomProductListResponse represents paginated room product list
type RoomProductListResponse struct {
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
	Data    []*RoomProduct `json:"data"`
}

// AddRoomProductRequest represents request to add a product to a room
// Requirements 14.1: Add product to live room
type AddRoomProductRequest struct {
	ProductID     string `json:"product_id,omitempty"`
	ProductType   string `json:"product_type,omitempty"`
	ExternalURL   string `json:"external_url,omitempty"`
	ExternalTitle string `json:"external_title,omitempty"`
	ExternalImage string `json:"external_image,omitempty"`
	ExternalPrice string `json:"external_price,omitempty"`
	Sort          int    `json:"sort"`
}

// BatchAddRoomProductsRequest represents request to add multiple products to a room
type BatchAddRoomProductsRequest struct {
	ProductIDs []string `json:"product_ids" validate:"required"`
}

// RoomProductSortUpdate represents a sort update for a room product
// Requirements 14.3: Update product display order
type RoomProductSortUpdate struct {
	ID   string `json:"id" validate:"required"`
	Sort int    `json:"sort" validate:"required"`
}

// UpdateRoomProductSortRequest represents request to update product sort order
// Requirements 14.3: Batch update product display order
type UpdateRoomProductSortRequest struct {
	Updates []RoomProductSortUpdate `json:"updates" validate:"required"`
}

// UpdateRoomProductStatusRequest represents request to update product status
// Requirements 14.4, 14.5, 14.6, 14.7, 14.8: Product status management
type UpdateRoomProductStatusRequest struct {
	IsOnline     *bool `json:"is_online"`     // Show/hide product (14.7, 14.8)
	IsExplaining *bool `json:"is_explaining"` // Recommend on screen (14.4, 14.5)
}

// SendDanmakuRequest represents request to send a danmaku (bullet comment)
type SendDanmakuRequest struct {
	Content string `json:"content" validate:"required"`
	Color   string `json:"color,omitempty"` // Text color, default white
	Type    string `json:"type,omitempty"`  // scroll, top, bottom
}

// Danmaku represents a danmaku (bullet comment) in a live room
type Danmaku struct {
	ID        string    `json:"id"`
	RoomID    string    `json:"room_id"`
	UserID    string    `json:"user_id"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar,omitempty"`
	Content   string    `json:"content"`
	Color     string    `json:"color,omitempty"`
	Type      string    `json:"type,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
