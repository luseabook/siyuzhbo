package models

import "time"

// WatchRewardStatus represents the status of a watch reward configuration
type WatchRewardStatus string

const (
	WatchRewardStatusDraft    WatchRewardStatus = "draft"    // Draft, not active
	WatchRewardStatusActive   WatchRewardStatus = "active"   // Active and running
	WatchRewardStatusPaused   WatchRewardStatus = "paused"   // Paused
	WatchRewardStatusEnded    WatchRewardStatus = "ended"    // Ended
)

// WatchRewardType represents the type of reward
type WatchRewardType string

const (
	WatchRewardTypeCash   WatchRewardType = "cash"   // Cash reward (red packet)
	WatchRewardTypePoints WatchRewardType = "points" // Points reward
	WatchRewardTypeCoupon WatchRewardType = "coupon" // Coupon reward
)

// WatchReward represents a watch reward configuration for a live room
// Requirements 13.1, 13.2: Configure watch rewards with time, amount, and member level differentiation
type WatchReward struct {
	ID              string            `json:"id"`
	RoomID          string            `json:"room_id"`
	Name            string            `json:"name"`
	Type            WatchRewardType   `json:"type"`
	Status          WatchRewardStatus `json:"status"`
	StartTime       time.Time         `json:"start_time"`
	EndTime         time.Time         `json:"end_time"`
	WatchDuration   int               `json:"watch_duration"`    // Required watch duration in seconds
	AutoClaim       bool              `json:"auto_claim"`        // Auto claim reward (13.4)
	AutoClaimDelay  int               `json:"auto_claim_delay"`  // Delay in seconds before auto claim
	TotalBudget     float64           `json:"total_budget"`      // Total budget for rewards
	UsedBudget      float64           `json:"used_budget"`       // Used budget
	MaxParticipants int               `json:"max_participants"`  // Max participants (0 = unlimited)
	Participants    int               `json:"participants"`      // Current participants count
	LevelRewards    []*LevelReward    `json:"level_rewards"`     // Different rewards per member level (13.2)
	CouponID        string            `json:"coupon_id,omitempty"` // Coupon ID for coupon type rewards
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// LevelReward represents reward configuration for a specific member level
// Requirements 13.2: Different reward amounts for different member levels
type LevelReward struct {
	Level  MemberLevel `json:"level"`
	Amount float64     `json:"amount"` // Reward amount
	Count  int         `json:"count"`  // Number of rewards (for coupon type)
}

// WatchRewardRecord represents a user's participation in a watch reward
// Requirements 13.3, 13.5, 13.6: Track participation and claim details
type WatchRewardRecord struct {
	ID            string    `json:"id"`
	RewardID      string    `json:"reward_id"`
	RoomID        string    `json:"room_id"`
	MemberID      string    `json:"member_id"`
	MemberName    string    `json:"member_name,omitempty"`
	MemberAvatar  string    `json:"member_avatar,omitempty"`
	MemberLevel   string    `json:"member_level,omitempty"`
	WatchDuration int       `json:"watch_duration"`  // Actual watch duration in seconds
	Amount        float64   `json:"amount"`          // Reward amount
	Status        string    `json:"status"`          // pending, eligible, claimed, expired
	JoinedAt      time.Time `json:"joined_at"`       // When user started watching
	EligibleAt    *time.Time `json:"eligible_at,omitempty"` // When user became eligible
	ClaimedAt     *time.Time `json:"claimed_at,omitempty"`  // When user claimed reward
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}


// CreateWatchRewardRequest represents request to create a watch reward
// Requirements 13.1: Configure reward start time, end time, and amount
type CreateWatchRewardRequest struct {
	RoomID          string         `json:"room_id" validate:"required"`
	Name            string         `json:"name" validate:"required"`
	Type            WatchRewardType `json:"type" validate:"required,oneof=cash points coupon"`
	CouponID        string         `json:"coupon_id,omitempty"` // Required when type is coupon
	StartTime       time.Time      `json:"start_time" validate:"required"`
	EndTime         time.Time      `json:"end_time" validate:"required"`
	WatchDuration   int            `json:"watch_duration" validate:"required,min=1"` // Seconds
	AutoClaim       bool           `json:"auto_claim"`
	AutoClaimDelay  int            `json:"auto_claim_delay"`
	TotalBudget     float64        `json:"total_budget" validate:"required,min=0"`
	MaxParticipants int            `json:"max_participants"`
	LevelRewards    []*LevelReward `json:"level_rewards" validate:"required,min=1"`
}

// UpdateWatchRewardRequest represents request to update a watch reward
type UpdateWatchRewardRequest struct {
	Name            *string         `json:"name"`
	StartTime       *time.Time      `json:"start_time"`
	EndTime         *time.Time      `json:"end_time"`
	WatchDuration   *int            `json:"watch_duration"`
	AutoClaim       *bool           `json:"auto_claim"`
	AutoClaimDelay  *int            `json:"auto_claim_delay"`
	TotalBudget     *float64        `json:"total_budget"`
	MaxParticipants *int            `json:"max_participants"`
	LevelRewards    []*LevelReward  `json:"level_rewards"`
	Status          *WatchRewardStatus `json:"status"`
}

// WatchRewardFilter represents filter options for listing watch rewards
type WatchRewardFilter struct {
	RoomID    string            `json:"room_id"`
	Status    WatchRewardStatus `json:"status"`
	Type      WatchRewardType   `json:"type"`
	StartDate *time.Time        `json:"start_date"`
	EndDate   *time.Time        `json:"end_date"`
	Page      int               `json:"page"`
	PerPage   int               `json:"per_page"`
}

// WatchRewardListResponse represents paginated watch reward list
type WatchRewardListResponse struct {
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
	Data    []*WatchReward `json:"data"`
}

// WatchRewardRecordFilter represents filter options for listing reward records
// Requirements 13.5, 13.6: Query participation and claim details
type WatchRewardRecordFilter struct {
	RewardID string     `json:"reward_id"`
	RoomID   string     `json:"room_id"`
	MemberID string     `json:"member_id"`
	Status   string     `json:"status"`
	Page     int        `json:"page"`
	PerPage  int        `json:"per_page"`
}

// WatchRewardRecordListResponse represents paginated reward record list
type WatchRewardRecordListResponse struct {
	Total   int64                `json:"total"`
	Page    int                  `json:"page"`
	PerPage int                  `json:"per_page"`
	Data    []*WatchRewardRecord `json:"data"`
}

// WatchRewardStatistics represents statistics for a watch reward
type WatchRewardStatistics struct {
	RewardID        string  `json:"reward_id"`
	TotalBudget     float64 `json:"total_budget"`
	UsedBudget      float64 `json:"used_budget"`
	RemainingBudget float64 `json:"remaining_budget"`
	Participants    int     `json:"participants"`
	EligibleCount   int     `json:"eligible_count"`
	ClaimedCount    int     `json:"claimed_count"`
	TotalClaimed    float64 `json:"total_claimed"`
}

// JoinWatchRewardRequest represents request for user to join a watch reward
type JoinWatchRewardRequest struct {
	RewardID string `json:"reward_id" validate:"required"`
}

// ClaimWatchRewardRequest represents request for user to claim a watch reward
type ClaimWatchRewardRequest struct {
	RewardID string `json:"reward_id" validate:"required"`
}

// UpdateWatchDurationRequest represents request to update user's watch duration
type UpdateWatchDurationRequest struct {
	RewardID      string `json:"reward_id" validate:"required"`
	WatchDuration int    `json:"watch_duration" validate:"required,min=1"` // Seconds
}

// WatchRewardRecordStatus constants
const (
	WatchRewardRecordStatusPending  = "pending"  // User joined but not eligible yet
	WatchRewardRecordStatusEligible = "eligible" // User is eligible to claim
	WatchRewardRecordStatusClaimed  = "claimed"  // User has claimed the reward
	WatchRewardRecordStatusExpired  = "expired"  // Reward expired before claim
)
