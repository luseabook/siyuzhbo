package models

import "time"

// Tenant represents a tenant in the system
type Tenant struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	ContactName  string    `json:"contact_name"`
	ContactPhone string    `json:"contact_phone"`
	Email        string    `json:"email"`
	Logo         string    `json:"logo"`
	Status       string    `json:"status"` // pending, active, disabled
	SecretKey    string    `json:"-"`      // Hidden from JSON
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TenantConfig represents tenant configuration
type TenantConfig struct {
	TenantID       string    `json:"tenant_id"`
	TrafficQuota   float64   `json:"traffic_quota"`   // GB
	UsedTraffic    float64   `json:"used_traffic"`    // GB
	PrepaidBalance float64   `json:"prepaid_balance"` // CNY
	MaxRooms       int       `json:"max_rooms"`
	MaxProducts    int       `json:"max_products"`
	MaxMembers     int       `json:"max_members"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// TenantServiceConfig represents service configuration returned to tenant system
type TenantServiceConfig struct {
	TenantID         string  `json:"tenant_id"`
	TenantName       string  `json:"tenant_name"`
	TrafficQuota     float64 `json:"traffic_quota"`      // GB
	RemainingTraffic float64 `json:"remaining_traffic"`  // GB
	PrepaidBalance   float64 `json:"prepaid_balance"`    // CNY
	MaxRooms         int     `json:"max_rooms"`
	MaxProducts      int     `json:"max_products"`
	MaxMembers       int     `json:"max_members"`
	PushEnabled      bool    `json:"push_enabled"`       // Whether push is enabled
	HeartbeatInterval int    `json:"heartbeat_interval"` // Heartbeat interval in seconds (default 300)
}

// CreateTenantRequest represents request to create a tenant
type CreateTenantRequest struct {
	Name         string `json:"name" validate:"required"`
	ContactName  string `json:"contact_name" validate:"required"`
	ContactPhone string `json:"contact_phone" validate:"required"`
	Email        string `json:"email" validate:"required,email"`
}

// UpdateTenantRequest represents request to update a tenant
type UpdateTenantRequest struct {
	Name         string `json:"name"`
	ContactName  string `json:"contact_name"`
	ContactPhone string `json:"contact_phone"`
	Email        string `json:"email"`
	Logo         string `json:"logo"`
}

// TenantListResponse represents paginated tenant list
type TenantListResponse struct {
	Total   int64     `json:"total"`
	Page    int       `json:"page"`
	PerPage int       `json:"per_page"`
	Data    []*Tenant `json:"data"`
}

// VerifyTenantRequest represents tenant verification request (Requirements 6.1)
type VerifyTenantRequest struct {
	TenantID  string `json:"tenant_id" validate:"required"`
	SecretKey string `json:"secret_key" validate:"required"`
}

// VerifyTenantResponse represents tenant verification response (Requirements 6.1)
type VerifyTenantResponse struct {
	Valid     bool                 `json:"valid"`
	Message   string               `json:"message,omitempty"`
	Token     string               `json:"token,omitempty"`
	ExpiresAt time.Time            `json:"expires_at,omitempty"`
	Config    *TenantServiceConfig `json:"config,omitempty"`
}

// HeartbeatRequest represents heartbeat request from tenant system (Requirements 6.2)
type HeartbeatRequest struct {
	TenantID string `json:"tenant_id" validate:"required"`
	Token    string `json:"token" validate:"required"`
	Status   string `json:"status"` // running, degraded
}

// HeartbeatResponse represents heartbeat response (Requirements 6.2, 6.5)
type HeartbeatResponse struct {
	Valid         bool                 `json:"valid"`
	Message       string               `json:"message,omitempty"`
	ConfigUpdates *TenantServiceConfig `json:"config_updates,omitempty"`
}

// TenantTokenInfo represents stored token information for a tenant
type TenantTokenInfo struct {
	TenantID  string    `json:"tenant_id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// TenantFilter represents filter options for listing tenants
type TenantFilter struct {
	Status  string `json:"status"`
	Name    string `json:"name"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

// TenantWithConfig represents a tenant with its configuration
type TenantWithConfig struct {
	Tenant
	Config *TenantConfig `json:"config,omitempty"`
}

// ========== 任务 4.3: 租户资源配额管理 ==========

// TenantQuota represents tenant resource quota settings
type TenantQuota struct {
	TenantID          string  `json:"tenant_id"`
	TrafficQuota      float64 `json:"traffic_quota"`       // GB - 流量配额
	MaxRooms          int     `json:"max_rooms"`           // 最大直播间数
	MaxProducts       int     `json:"max_products"`        // 最大商品数
	MaxMembers        int     `json:"max_members"`         // 最大会员数
	MaxConcurrentLive int     `json:"max_concurrent_live"` // 最大同时直播数
	MaxStorage        float64 `json:"max_storage"`         // GB - 最大存储空间
	MaxBandwidth      float64 `json:"max_bandwidth"`       // Mbps - 最大带宽
}

// UpdateQuotaRequest represents request to update tenant quota
type UpdateQuotaRequest struct {
	TrafficQuota      *float64 `json:"traffic_quota,omitempty"`
	MaxRooms          *int     `json:"max_rooms,omitempty"`
	MaxProducts       *int     `json:"max_products,omitempty"`
	MaxMembers        *int     `json:"max_members,omitempty"`
	MaxConcurrentLive *int     `json:"max_concurrent_live,omitempty"`
	MaxStorage        *float64 `json:"max_storage,omitempty"`
	MaxBandwidth      *float64 `json:"max_bandwidth,omitempty"`
}

// QuotaUsage represents current usage against quota
type QuotaUsage struct {
	TenantID          string  `json:"tenant_id"`
	TrafficUsed       float64 `json:"traffic_used"`        // GB
	TrafficQuota      float64 `json:"traffic_quota"`       // GB
	TrafficPercent    float64 `json:"traffic_percent"`     // 使用百分比
	RoomsUsed         int     `json:"rooms_used"`
	RoomsQuota        int     `json:"rooms_quota"`
	RoomsPercent      float64 `json:"rooms_percent"`
	ProductsUsed      int     `json:"products_used"`
	ProductsQuota     int     `json:"products_quota"`
	ProductsPercent   float64 `json:"products_percent"`
	MembersUsed       int     `json:"members_used"`
	MembersQuota      int     `json:"members_quota"`
	MembersPercent    float64 `json:"members_percent"`
	ConcurrentLive    int     `json:"concurrent_live"`
	ConcurrentQuota   int     `json:"concurrent_quota"`
	ConcurrentPercent float64 `json:"concurrent_percent"`
	StorageUsed       float64 `json:"storage_used"`        // GB
	StorageQuota      float64 `json:"storage_quota"`       // GB
	StoragePercent    float64 `json:"storage_percent"`
}

// ========== 任务 4.4: 租户监控数据查询 ==========

// TenantMonitorData represents tenant monitoring data
type TenantMonitorData struct {
	TenantID       string              `json:"tenant_id"`
	TenantName     string              `json:"tenant_name"`
	Status         string              `json:"status"`
	QuotaUsage     *QuotaUsage         `json:"quota_usage"`
	Statistics     *TenantStatistics   `json:"statistics"`
	RecentActivity *TenantActivity     `json:"recent_activity"`
}

// TenantStatistics represents tenant business statistics
type TenantStatistics struct {
	TotalOrders       int64   `json:"total_orders"`
	TotalSales        float64 `json:"total_sales"`         // CNY
	TodayOrders       int64   `json:"today_orders"`
	TodaySales        float64 `json:"today_sales"`         // CNY
	TotalLiveRooms    int     `json:"total_live_rooms"`
	ActiveLiveRooms   int     `json:"active_live_rooms"`
	TotalProducts     int     `json:"total_products"`
	OnlineProducts    int     `json:"online_products"`
	TotalMembers      int     `json:"total_members"`
	ActiveMembers     int     `json:"active_members"`      // 30天内活跃
	TotalPlaybacks    int     `json:"total_playbacks"`
}

// TenantActivity represents recent tenant activity
type TenantActivity struct {
	LastLoginAt       *string `json:"last_login_at,omitempty"`
	LastOrderAt       *string `json:"last_order_at,omitempty"`
	LastLiveAt        *string `json:"last_live_at,omitempty"`
	HeartbeatStatus   string  `json:"heartbeat_status"`    // online, offline, degraded
	LastHeartbeatAt   *string `json:"last_heartbeat_at,omitempty"`
}

// TenantOverview represents overview of all tenants for admin dashboard
type TenantOverview struct {
	TotalTenants    int64   `json:"total_tenants"`
	ActiveTenants   int64   `json:"active_tenants"`
	PendingTenants  int64   `json:"pending_tenants"`
	DisabledTenants int64   `json:"disabled_tenants"`
	TotalTraffic    float64 `json:"total_traffic"`        // GB - 总流量池
	UsedTraffic     float64 `json:"used_traffic"`         // GB - 已使用流量
	TotalRevenue    float64 `json:"total_revenue"`        // CNY - 总收入
	TodayRevenue    float64 `json:"today_revenue"`        // CNY - 今日收入
}

// TenantMonitorFilter represents filter for tenant monitoring list
type TenantMonitorFilter struct {
	Status      string `json:"status"`
	SortBy      string `json:"sort_by"`       // traffic, orders, members
	SortOrder   string `json:"sort_order"`    // asc, desc
	AlertOnly   bool   `json:"alert_only"`    // 只显示有告警的租户
	Page        int    `json:"page"`
	PerPage     int    `json:"per_page"`
}

// TenantMonitorListResponse represents paginated tenant monitor list
type TenantMonitorListResponse struct {
	Total   int64                `json:"total"`
	Page    int                  `json:"page"`
	PerPage int                  `json:"per_page"`
	Data    []*TenantMonitorData `json:"data"`
}
