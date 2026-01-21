package models

import "time"

// RedPacket represents a red packet
type RedPacket struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Type         string     `json:"type"`          // random, fixed
	CashoutType  string     `json:"cashout_type"`  // balance, wechat
	TotalAmount  float64    `json:"total_amount"`
	RemainAmount float64    `json:"remain_amount"`
	TotalNum     int        `json:"total_num"`
	RemainNum    int        `json:"remain_num"`
	Countdown    int        `json:"countdown"`     // 倒计时秒数，默认10秒
	Status       string     `json:"status"`        // pending, sent, finished, expired
	RoomID       string     `json:"room_id,omitempty"`
	ScheduledAt  *time.Time `json:"scheduled_at,omitempty"`
	SentAt       *time.Time `json:"sent_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// CreateRedPacketRequest represents a request to create a red packet
type CreateRedPacketRequest struct {
	Name        string  `json:"name" validate:"required"`
	Type        string  `json:"type"`         // random, fixed (default: random)
	CashoutType string  `json:"cashout_type"` // balance, wechat (default: balance)
	TotalAmount float64 `json:"total_amount" validate:"required,gt=0"`
	TotalNum    int     `json:"total_num" validate:"required,gt=0"`
	Countdown   int     `json:"countdown"`    // 倒计时秒数，默认10秒
}

// ListRedPacketRequest represents a request to list red packets
type ListRedPacketRequest struct {
	Status  string `query:"status"`
	RoomID  string `query:"room_id"`
	Page    int    `query:"page"`
	PerPage int    `query:"per_page"`
}

// RedPacketListResponse represents a list response
type RedPacketListResponse struct {
	Total int          `json:"total"`
	Data  []*RedPacket `json:"data"`
}

// RedPacketClaim represents a red packet claim record
type RedPacketClaim struct {
	ID          string    `json:"id"`
	RedPacketID string    `json:"red_packet_id"`
	MemberID    string    `json:"member_id"`
	MemberName  string    `json:"member_name,omitempty"`
	Amount      float64   `json:"amount"`
	CashoutType string    `json:"cashout_type"`
	ClaimedAt   time.Time `json:"claimed_at"`
}

// RedPacketClaimResult represents the result of claiming a red packet
type RedPacketClaimResult struct {
	ClaimID     string  `json:"claim_id"`
	Amount      float64 `json:"amount"`
	CashoutType string  `json:"cashout_type"` // actual cashout type used
	Status      string  `json:"status"`       // success, failed
	Message     string  `json:"message,omitempty"`
}

// SendRedPacketRequest represents a request to send a red packet
type SendRedPacketRequest struct {
	PacketID string `json:"packet_id" validate:"required"`
}

// ScheduleRedPacketRequest represents a request to schedule a red packet
type ScheduleRedPacketRequest struct {
	PacketID    string    `json:"packet_id" validate:"required"`
	ScheduledAt time.Time `json:"scheduled_at" validate:"required"`
}

// ClaimRedPacketRequest represents a request to claim a red packet
type ClaimRedPacketRequest struct {
	PacketID string `json:"packet_id" validate:"required"`
	OpenID   string `json:"open_id,omitempty"` // WeChat openid for wechat cashout
}

// RedPacketStatistics represents red packet statistics
type RedPacketStatistics struct {
	TotalCount       int     `json:"total_count"`        // 红包总数
	PendingCount     int     `json:"pending_count"`      // 待发放数量
	SentCount        int     `json:"sent_count"`         // 已发放数量
	FinishedCount    int     `json:"finished_count"`     // 已领完数量
	TotalAmount      float64 `json:"total_amount"`       // 红包总金额
	ClaimedAmount    float64 `json:"claimed_amount"`     // 已领取金额
	TotalClaimCount  int     `json:"total_claim_count"`  // 总领取次数
	TodayCount       int     `json:"today_count"`        // 今日发放数量
	TodayAmount      float64 `json:"today_amount"`       // 今日发放金额
	TodayClaimCount  int     `json:"today_claim_count"`  // 今日领取次数
}

// UserRedPacketBalance represents user's red packet balance
type UserRedPacketBalance struct {
	Balance       float64 `json:"balance"`        // 当前余额
	TotalReceived float64 `json:"total_received"` // 累计领取金额
	TotalCount    int     `json:"total_count"`    // 累计领取次数
}

// UserRedPacketRecord represents a user's red packet claim record
type UserRedPacketRecord struct {
	ID            string    `json:"id"`
	RedPacketID   string    `json:"red_packet_id"`
	RedPacketName string    `json:"red_packet_name"`
	RedPacketType string    `json:"red_packet_type"` // random, fixed
	Amount        float64   `json:"amount"`
	CashoutType   string    `json:"cashout_type"` // balance, wechat
	ClaimedAt     time.Time `json:"claimed_at"`
}

// UserRedPacketRecordsResponse represents user's red packet records response
type UserRedPacketRecordsResponse struct {
	Total   int                    `json:"total"`
	Page    int                    `json:"page"`
	PerPage int                    `json:"per_page"`
	Data    []*UserRedPacketRecord `json:"data"`
}
