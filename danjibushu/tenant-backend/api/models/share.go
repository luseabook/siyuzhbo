package models

import "time"

// ShareType represents the type of share
type ShareType string

const (
	ShareTypeProduct ShareType = "product" // 商品分享
	ShareTypeLive    ShareType = "live"    // 直播间分享
	ShareTypePage    ShareType = "page"    // 页面分享
)

// ShareChannel represents the channel of share
type ShareChannel string

const (
	ShareChannelFriend   ShareChannel = "friend"   // 好友
	ShareChannelTimeline ShareChannel = "timeline" // 朋友圈
	ShareChannelQRCode   ShareChannel = "qrcode"   // 二维码
)

// ShareRecord represents a share record
// Requirements 23.3, 23.4: Share tracking for distribution
type ShareRecord struct {
	ID               string       `json:"id"`
	PromoterID       string       `json:"promoter_id"`
	ShareType        ShareType    `json:"share_type"`
	TargetID         string       `json:"target_id"`
	ShareChannel     ShareChannel `json:"share_channel"`
	ClickCount       int          `json:"click_count"`
	OrderCount       int          `json:"order_count"`
	OrderAmount      float64      `json:"order_amount"`
	CommissionAmount float64      `json:"commission_amount"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
}

// RecordShareRequest represents request to record a share
// Requirements 23.3: Record share behavior
type RecordShareRequest struct {
	ShareType    ShareType    `json:"share_type" validate:"required,oneof=product live page"`
	TargetID     string       `json:"target_id" validate:"required"`
	ShareChannel ShareChannel `json:"share_channel" validate:"required,oneof=friend timeline qrcode"`
}

// ShareStatsResponse represents share statistics response
// Requirements 23.4: Share statistics for promoter
type ShareStatsResponse struct {
	TotalShares     int     `json:"total_shares"`
	TotalClicks     int     `json:"total_clicks"`
	TotalOrders     int     `json:"total_orders"`
	TotalAmount     float64 `json:"total_amount"`
	TotalCommission float64 `json:"total_commission"`
}

// ShareRecordFilter represents filter options for listing share records
type ShareRecordFilter struct {
	PromoterID   string       `json:"promoter_id"`
	ShareType    ShareType    `json:"share_type"`
	TargetID     string       `json:"target_id"`
	ShareChannel ShareChannel `json:"share_channel"`
	StartDate    *time.Time   `json:"start_date"`
	EndDate      *time.Time   `json:"end_date"`
	Page         int          `json:"page"`
	PerPage      int          `json:"per_page"`
}

// ShareRecordListResponse represents paginated share record list
type ShareRecordListResponse struct {
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
	Data    []*ShareRecord `json:"data"`
}

// IncrementShareClickRequest represents request to increment click count
type IncrementShareClickRequest struct {
	ShareType ShareType `json:"share_type" validate:"required"`
	TargetID  string    `json:"target_id" validate:"required"`
}
