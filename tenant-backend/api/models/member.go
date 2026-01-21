package models

import "time"

// MemberLevel represents the level of a member
type MemberLevel string

const (
	MemberLevelNormal   MemberLevel = "normal"   // Normal member
	MemberLevelSilver   MemberLevel = "silver"   // Silver member
	MemberLevelGold     MemberLevel = "gold"     // Gold member
	MemberLevelPlatinum MemberLevel = "platinum" // Platinum member
	MemberLevelDiamond  MemberLevel = "diamond"  // Diamond member
)

// Member represents a member in the tenant system
// Requirements 25.1, 25.2, 25.3: Member management with details
type Member struct {
	ID              string      `json:"id"`
	OpenID          string      `json:"openid,omitempty"`
	UnionID         string      `json:"unionid,omitempty"`
	Nickname        string      `json:"nickname"`
	Avatar          string      `json:"avatar,omitempty"`
	Phone           string      `json:"phone,omitempty"`
	RealName        string      `json:"real_name,omitempty"`
	Gender          int         `json:"gender,omitempty"`          // 0: unknown, 1: male, 2: female
	Birthday        *time.Time  `json:"birthday,omitempty"`
	Level           MemberLevel `json:"level"`
	TotalSpent      float64     `json:"total_spent"`
	OrderCount      int         `json:"order_count"`
	PointsBalance   int         `json:"points_balance"`            // Current points balance
	PromoterID      string      `json:"promoter_id,omitempty"`
	PromoterName    string      `json:"promoter_name,omitempty"`
	FirstRoomID     string      `json:"first_room_id,omitempty"`     // First live room entered
	FirstRoomTime   *time.Time  `json:"first_room_time,omitempty"`  // First live room entry time
	LastLoginAt     *time.Time  `json:"last_login_at,omitempty"`
	Status          string      `json:"status"`                     // active, removed
	Remark          string      `json:"remark,omitempty"`
	DefaultAddress  *Address    `json:"default_address,omitempty"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

// Address represents a member's delivery address
type Address struct {
	ID          string    `json:"id"`
	MemberID    string    `json:"member_id"`
	Name        string    `json:"name"`
	Phone       string    `json:"phone"`
	Province    string    `json:"province"`
	City        string    `json:"city"`
	District    string    `json:"district"`
	Address     string    `json:"address"`
	IsDefault   bool      `json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateMemberRequest represents request to create a member
// Requirements 25.4: Manual member creation
type CreateMemberRequest struct {
	Nickname   string     `json:"nickname" validate:"required"`
	Phone      string     `json:"phone"`
	RealName   string     `json:"real_name"`
	Gender     int        `json:"gender"`
	Birthday   *time.Time `json:"birthday"`
	PromoterID string     `json:"promoter_id"`
	Remark     string     `json:"remark"`
}

// UpdateMemberRequest represents request to update a member
// Requirements 25.6: Update member information
type UpdateMemberRequest struct {
	Nickname   *string    `json:"nickname"`
	Phone      *string    `json:"phone"`
	RealName   *string    `json:"real_name"`
	Gender     *int       `json:"gender"`
	Birthday   *time.Time `json:"birthday"`
	PromoterID *string    `json:"promoter_id"`
	Remark     *string    `json:"remark"`
}

// AdjustLevelRequest represents request to manually adjust member level
type AdjustLevelRequest struct {
	Level  MemberLevel `json:"level" validate:"required"`
	Remark string      `json:"remark"`
}

// AdjustPointsRequest represents request to adjust member points
type AdjustPointsRequest struct {
	Action string `json:"action" validate:"required,oneof=add deduct"` // add or deduct
	Amount int    `json:"amount" validate:"required,gt=0"`
	Remark string `json:"remark"`
}

// MemberFilter represents filter options for listing members
// Requirements 25.1, 25.2, 3.1, 3.2: Member list with filtering and search
type MemberFilter struct {
	MemberID   string      `json:"member_id"`   // 会员ID精确搜索
	Keyword    string      `json:"keyword"`     // Search by nickname, member ID, phone
	Level      MemberLevel `json:"level"`
	PromoterID string      `json:"promoter_id"`
	Status     string      `json:"status"`
	StartDate  *time.Time  `json:"start_date"`
	EndDate    *time.Time  `json:"end_date"`
	Page       int         `json:"page"`
	PerPage    int         `json:"per_page"`
}

// MemberListResponse represents paginated member list
type MemberListResponse struct {
	Total   int64     `json:"total"`
	Page    int       `json:"page"`
	PerPage int       `json:"per_page"`
	Data    []*Member `json:"data"`
}

// MemberImportRequest represents request to import members from Excel
// Requirements 25.5: Excel batch import
type MemberImportRequest struct {
	Members []*MemberImportItem `json:"members" validate:"required"`
}

// MemberImportItem represents a single member in import request
type MemberImportItem struct {
	Nickname   string      `json:"nickname" validate:"required"`
	Phone      string      `json:"phone"`
	Level      MemberLevel `json:"level"`
	RealName   string      `json:"real_name"`
	Gender     int         `json:"gender"`
	PromoterID string      `json:"promoter_id"`
	Remark     string      `json:"remark"`
}

// MemberImportResponse represents import result
type MemberImportResponse struct {
	Total     int      `json:"total"`
	Success   int      `json:"success"`
	Failed    int      `json:"failed"`
	Errors    []string `json:"errors,omitempty"`
}

// MemberLevelConfig represents level configuration
// Requirements 25.8: Member level calculation
type MemberLevelConfig struct {
	Level         MemberLevel `json:"level"`
	MinSpent      float64     `json:"min_spent"`       // Minimum total spent to reach this level
	MinOrderCount int         `json:"min_order_count"` // Minimum order count to reach this level
}

// DefaultMemberLevelConfigs returns default level configurations
func DefaultMemberLevelConfigs() []MemberLevelConfig {
	return []MemberLevelConfig{
		{Level: MemberLevelNormal, MinSpent: 0, MinOrderCount: 0},
		{Level: MemberLevelSilver, MinSpent: 500, MinOrderCount: 3},
		{Level: MemberLevelGold, MinSpent: 2000, MinOrderCount: 10},
		{Level: MemberLevelPlatinum, MinSpent: 5000, MinOrderCount: 25},
		{Level: MemberLevelDiamond, MinSpent: 10000, MinOrderCount: 50},
	}
}

// CalculateMemberLevel calculates member level based on total spent and order count
// Requirements 25.8: Automatic level calculation
func CalculateMemberLevel(totalSpent float64, orderCount int) MemberLevel {
	configs := DefaultMemberLevelConfigs()
	level := MemberLevelNormal
	
	// Find the highest level the member qualifies for
	for _, config := range configs {
		if totalSpent >= config.MinSpent && orderCount >= config.MinOrderCount {
			level = config.Level
		}
	}
	
	return level
}

// MemberStatistics represents member statistics
type MemberStatistics struct {
	TotalMembers   int64   `json:"total_members"`
	NewToday       int64   `json:"new_today"`
	NewThisWeek    int64   `json:"new_this_week"`
	NewThisMonth   int64   `json:"new_this_month"`
	ActiveMembers  int64   `json:"active_members"`  // Members with orders in last 30 days
	TotalSpent     float64 `json:"total_spent"`
	AverageSpent   float64 `json:"average_spent"`
}


// MemberExportFilter represents filter for exporting members
// Requirements 4.1, 4.2: Member export functionality
type MemberExportFilter struct {
	MemberIDs []string    `json:"member_ids"`
	Level     MemberLevel `json:"level"`
	StartDate *time.Time  `json:"start_date"`
	EndDate   *time.Time  `json:"end_date"`
}

// MemberExportItem represents a member item for export
// Requirements 4.2: Export fields
type MemberExportItem struct {
	MemberID     string  `json:"member_id"`
	Nickname     string  `json:"nickname"`
	Phone        string  `json:"phone"`
	Level        string  `json:"level"`
	Balance      float64 `json:"balance"`
	Points       int     `json:"points"`
	RegisterTime string  `json:"register_time"`
	PromoterName string  `json:"promoter_name"`
}

// MemberImportUpdateItem represents a member update item for import
// Requirements 4.3, 4.5: Member import for level update
type MemberImportUpdateItem struct {
	MemberID string      `json:"member_id" validate:"required"`
	Level    MemberLevel `json:"level"`
	Remark   string      `json:"remark"`
}

// MemberImportPreviewRequest represents request for import preview
// Requirements 4.3, 4.4: Import preview
type MemberImportPreviewRequest struct {
	Members []MemberImportUpdateItem `json:"members" validate:"required"`
}

// MemberImportPreviewItem represents a preview item
type MemberImportPreviewItem struct {
	MemberID     string `json:"member_id"`
	Nickname     string `json:"nickname"`
	CurrentLevel string `json:"current_level"`
	NewLevel     string `json:"new_level"`
	Status       string `json:"status"` // valid, invalid, not_found
	Error        string `json:"error,omitempty"`
}

// MemberImportPreviewResponse represents import preview response
type MemberImportPreviewResponse struct {
	Total   int                       `json:"total"`
	Valid   int                       `json:"valid"`
	Invalid int                       `json:"invalid"`
	Items   []MemberImportPreviewItem `json:"items"`
}

// MemberImportConfirmRequest represents request to confirm import
// Requirements 4.5: Confirm import
type MemberImportConfirmRequest struct {
	Members []MemberImportUpdateItem `json:"members" validate:"required"`
}

// MemberImportConfirmResponse represents import confirm response
type MemberImportConfirmResponse struct {
	Total   int      `json:"total"`
	Success int      `json:"success"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors,omitempty"`
}
