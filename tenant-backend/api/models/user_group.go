package models

import "time"

// UserGroup represents a user group for differentiated operations
// Requirements 49.1, 49.8: User group management
type UserGroup struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Type        string     `json:"type"` // static or dynamic
	Conditions  []GroupCondition `json:"conditions,omitempty"`
	MemberCount int64      `json:"member_count"`
	IsEnabled   bool       `json:"is_enabled"`
	LastSyncAt  *time.Time `json:"last_sync_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// GroupConditionType represents the type of condition for dynamic groups
type GroupConditionType string

const (
	GroupConditionTag          GroupConditionType = "tag"           // User has specific tag
	GroupConditionTotalSpent   GroupConditionType = "total_spent"   // Total spent amount
	GroupConditionRegisterDays GroupConditionType = "register_days" // Days since registration
	GroupConditionMemberLevel  GroupConditionType = "member_level"  // Member level
	GroupConditionProvince     GroupConditionType = "province"      // User province/region
	GroupConditionOrderCount   GroupConditionType = "order_count"   // Number of orders
)

// GroupConditionOperator represents the comparison operator for group conditions
type GroupConditionOperator string

const (
	GroupOperatorGT       GroupConditionOperator = "gt"       // Greater than
	GroupOperatorGTE      GroupConditionOperator = "gte"      // Greater than or equal
	GroupOperatorLT       GroupConditionOperator = "lt"       // Less than
	GroupOperatorLTE      GroupConditionOperator = "lte"      // Less than or equal
	GroupOperatorEQ       GroupConditionOperator = "eq"       // Equal
	GroupOperatorNEQ      GroupConditionOperator = "neq"      // Not equal
	GroupOperatorIn       GroupConditionOperator = "in"       // In list
	GroupOperatorNotIn    GroupConditionOperator = "not_in"   // Not in list
	GroupOperatorContains GroupConditionOperator = "contains" // Contains (for tags)
)

// GroupCondition represents a single condition in a dynamic group
// Requirements 49.2: Support conditions like tags, spending, registration time, level, region
type GroupCondition struct {
	Type     GroupConditionType     `json:"type"`
	Operator GroupConditionOperator `json:"operator"`
	Value    interface{}            `json:"value"` // Can be string, number, or array
}

// CreateUserGroupRequest represents request to create a user group
// Requirements 49.1: Create group with name and description
type CreateUserGroupRequest struct {
	Name        string           `json:"name" validate:"required,max=100"`
	Description string           `json:"description" validate:"max=500"`
	Type        string           `json:"type" validate:"required,oneof=static dynamic"`
	Conditions  []GroupCondition `json:"conditions"`
	IsEnabled   bool             `json:"is_enabled"`
}

// UpdateUserGroupRequest represents request to update a user group
type UpdateUserGroupRequest struct {
	Name        *string           `json:"name" validate:"omitempty,max=100"`
	Description *string           `json:"description" validate:"omitempty,max=500"`
	Conditions  *[]GroupCondition `json:"conditions"`
	IsEnabled   *bool             `json:"is_enabled"`
}


// UserGroupFilter represents filter options for listing user groups
type UserGroupFilter struct {
	Keyword   string `json:"keyword"`
	Type      string `json:"type"` // static, dynamic, or empty for all
	IsEnabled *bool  `json:"is_enabled"`
	Page      int    `json:"page"`
	PerPage   int    `json:"per_page"`
}

// UserGroupListResponse represents paginated user group list
type UserGroupListResponse struct {
	Total   int64        `json:"total"`
	Page    int          `json:"page"`
	PerPage int          `json:"per_page"`
	Data    []*UserGroup `json:"data"`
}

// GroupMember represents the association between a member and a group
// Requirements 49.3, 49.4, 49.5: Group member management
type GroupMember struct {
	ID        string    `json:"id"`
	GroupID   string    `json:"group_id"`
	MemberID  string    `json:"member_id"`
	Nickname  string    `json:"nickname,omitempty"`
	Avatar    string    `json:"avatar,omitempty"`
	Phone     string    `json:"phone,omitempty"`
	AddedType string    `json:"added_type"` // manual or auto
	CreatedAt time.Time `json:"created_at"`
}

// AddGroupMemberRequest represents request to add a member to a group
// Requirements 49.3: Manually add user to group
type AddGroupMemberRequest struct {
	GroupID  string `json:"group_id" validate:"required"`
	MemberID string `json:"member_id" validate:"required"`
}

// BatchAddGroupMembersRequest represents request to batch add members to a group
// Requirements 49.4: Batch add users to group
type BatchAddGroupMembersRequest struct {
	GroupID   string   `json:"group_id" validate:"required"`
	MemberIDs []string `json:"member_ids" validate:"required,min=1"`
}

// RemoveGroupMemberRequest represents request to remove a member from a group
// Requirements 49.5: Remove user from group
type RemoveGroupMemberRequest struct {
	GroupID  string `json:"group_id" validate:"required"`
	MemberID string `json:"member_id" validate:"required"`
}

// GroupMembersFilter represents filter for listing group members
// Requirements 49.7: View group users
type GroupMembersFilter struct {
	GroupID string `json:"group_id" validate:"required"`
	Keyword string `json:"keyword"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

// GroupMembersResponse represents paginated group members list
type GroupMembersResponse struct {
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
	Data    []*GroupMember `json:"data"`
}

// SendGroupMessageRequest represents request to send message to group
// Requirements 49.9: Send message to all users in group
type SendGroupMessageRequest struct {
	GroupID string `json:"group_id" validate:"required"`
	Title   string `json:"title" validate:"required,max=100"`
	Content string `json:"content" validate:"required,max=1000"`
	Type    string `json:"type" validate:"required,oneof=site sms subscribe"`
}

// GroupActivityRequest represents request to create group-exclusive activity
// Requirements 49.10: Set up group-exclusive activities
type GroupActivityRequest struct {
	GroupID     string    `json:"group_id" validate:"required"`
	ActivityID  string    `json:"activity_id" validate:"required"`
	StartTime   time.Time `json:"start_time" validate:"required"`
	EndTime     time.Time `json:"end_time" validate:"required"`
	Description string    `json:"description" validate:"max=500"`
}

// GroupActivity represents a group-exclusive activity
type GroupActivity struct {
	ID          string    `json:"id"`
	GroupID     string    `json:"group_id"`
	GroupName   string    `json:"group_name,omitempty"`
	ActivityID  string    `json:"activity_id"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Description string    `json:"description,omitempty"`
	Status      string    `json:"status"` // pending, active, ended
	CreatedAt   time.Time `json:"created_at"`
}

// UserGroupStatistics represents statistics for user groups
type UserGroupStatistics struct {
	TotalGroups       int64              `json:"total_groups"`
	StaticGroups      int64              `json:"static_groups"`
	DynamicGroups     int64              `json:"dynamic_groups"`
	TotalGroupedUsers int64              `json:"total_grouped_users"`
	GroupDistribution []GroupDistribution `json:"group_distribution"`
}

// GroupDistribution represents the distribution of users across groups
type GroupDistribution struct {
	GroupID     string `json:"group_id"`
	GroupName   string `json:"group_name"`
	GroupType   string `json:"group_type"`
	MemberCount int64  `json:"member_count"`
}

// SiteMessage represents a site message (站内信)
type SiteMessage struct {
	ID        string                 `json:"id"`
	MemberID  string                 `json:"member_id"`
	Title     string                 `json:"title"`
	Content   string                 `json:"content"`
	Type      string                 `json:"type"` // system, group_message, promotion, etc.
	IsRead    bool                   `json:"is_read"`
	ExtraData map[string]interface{} `json:"extra_data,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	ReadAt    *time.Time             `json:"read_at,omitempty"`
}
