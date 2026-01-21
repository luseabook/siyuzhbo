package models

import "time"

// UserTag represents a user tag for classification and targeted marketing
// Requirements 48.1, 48.2, 48.3: User tag management
type UserTag struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Color       string    `json:"color,omitempty"`
	Description string    `json:"description,omitempty"`
	UserCount   int64     `json:"user_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateUserTagRequest represents request to create a user tag
// Requirements 48.1: Create user tag with name, color, description
type CreateUserTagRequest struct {
	Name        string `json:"name" validate:"required,max=100"`
	Color       string `json:"color" validate:"max=20"`
	Description string `json:"description" validate:"max=500"`
}

// UpdateUserTagRequest represents request to update a user tag
// Requirements 48.2: Update user tag information
type UpdateUserTagRequest struct {
	Name        *string `json:"name" validate:"omitempty,max=100"`
	Color       *string `json:"color" validate:"omitempty,max=20"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UserTagFilter represents filter options for listing user tags
type UserTagFilter struct {
	Keyword string `json:"keyword"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

// UserTagListResponse represents paginated user tag list
type UserTagListResponse struct {
	Total   int64      `json:"total"`
	Page    int        `json:"page"`
	PerPage int        `json:"per_page"`
	Data    []*UserTag `json:"data"`
}

// MemberTag represents the association between a member and a tag
// Requirements 48.4, 48.5, 48.6: User-tag association
type MemberTag struct {
	ID        string    `json:"id"`
	MemberID  string    `json:"member_id"`
	TagID     string    `json:"tag_id"`
	TagName   string    `json:"tag_name,omitempty"`
	TagColor  string    `json:"tag_color,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// AddMemberTagRequest represents request to add tags to a member
// Requirements 48.4: Add multiple tags to a single user
type AddMemberTagRequest struct {
	MemberID string   `json:"member_id" validate:"required"`
	TagIDs   []string `json:"tag_ids" validate:"required,min=1"`
}

// BatchAddMemberTagRequest represents request to batch add tags to members
// Requirements 48.5: Batch add tags to multiple users
type BatchAddMemberTagRequest struct {
	MemberIDs []string `json:"member_ids" validate:"required,min=1"`
	TagIDs    []string `json:"tag_ids" validate:"required,min=1"`
}

// RemoveMemberTagRequest represents request to remove a tag from a member
// Requirements 48.6: Remove tag from user
type RemoveMemberTagRequest struct {
	MemberID string `json:"member_id" validate:"required"`
	TagID    string `json:"tag_id" validate:"required"`
}

// MembersByTagFilter represents filter for listing members by tag
// Requirements 48.7: Filter users by tag
type MembersByTagFilter struct {
	TagID   string `json:"tag_id" validate:"required"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

// AutoTagRuleConditionType represents the type of condition for auto-tagging
type AutoTagRuleConditionType string

const (
	AutoTagConditionTotalSpent   AutoTagRuleConditionType = "total_spent"
	AutoTagConditionOrderCount   AutoTagRuleConditionType = "order_count"
	AutoTagConditionRegisterDays AutoTagRuleConditionType = "register_days"
	AutoTagConditionLastActive   AutoTagRuleConditionType = "last_active_days"
)

// AutoTagRuleOperator represents the comparison operator for auto-tag rules
type AutoTagRuleOperator string

const (
	AutoTagOperatorGT  AutoTagRuleOperator = "gt"  // Greater than
	AutoTagOperatorGTE AutoTagRuleOperator = "gte" // Greater than or equal
	AutoTagOperatorLT  AutoTagRuleOperator = "lt"  // Less than
	AutoTagOperatorLTE AutoTagRuleOperator = "lte" // Less than or equal
	AutoTagOperatorEQ  AutoTagRuleOperator = "eq"  // Equal
)

// AutoTagRuleCondition represents a single condition in an auto-tag rule
type AutoTagRuleCondition struct {
	Type     AutoTagRuleConditionType `json:"type"`
	Operator AutoTagRuleOperator      `json:"operator"`
	Value    float64                  `json:"value"`
}

// AutoTagRule represents an automatic tagging rule
// Requirements 48.8, 48.9: Auto-tag rules based on conditions
type AutoTagRule struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	TagID       string                 `json:"tag_id"`
	TagName     string                 `json:"tag_name,omitempty"`
	TagColor    string                 `json:"tag_color,omitempty"`
	Conditions  []AutoTagRuleCondition `json:"conditions"`
	IsEnabled   bool                   `json:"is_enabled"`
	LastRunAt   *time.Time             `json:"last_run_at,omitempty"`
	AffectedCount int64                `json:"affected_count"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// CreateAutoTagRuleRequest represents request to create an auto-tag rule
// Requirements 48.8: Configure auto-tag rules
type CreateAutoTagRuleRequest struct {
	Name       string                 `json:"name" validate:"required,max=100"`
	TagID      string                 `json:"tag_id" validate:"required"`
	Conditions []AutoTagRuleCondition `json:"conditions" validate:"required,min=1"`
	IsEnabled  bool                   `json:"is_enabled"`
}

// UpdateAutoTagRuleRequest represents request to update an auto-tag rule
type UpdateAutoTagRuleRequest struct {
	Name       *string                 `json:"name" validate:"omitempty,max=100"`
	TagID      *string                 `json:"tag_id"`
	Conditions *[]AutoTagRuleCondition `json:"conditions"`
	IsEnabled  *bool                   `json:"is_enabled"`
}

// AutoTagRuleFilter represents filter options for listing auto-tag rules
type AutoTagRuleFilter struct {
	TagID     string `json:"tag_id"`
	IsEnabled *bool  `json:"is_enabled"`
	Page      int    `json:"page"`
	PerPage   int    `json:"per_page"`
}

// AutoTagRuleListResponse represents paginated auto-tag rule list
type AutoTagRuleListResponse struct {
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
	Data    []*AutoTagRule `json:"data"`
}

// UserTagStatistics represents statistics for user tags
// Requirements 48.10: View tag statistics
type UserTagStatistics struct {
	TotalTags       int64            `json:"total_tags"`
	TotalTaggedUsers int64           `json:"total_tagged_users"`
	TagDistribution []TagDistribution `json:"tag_distribution"`
}

// TagDistribution represents the distribution of users across tags
type TagDistribution struct {
	TagID     string `json:"tag_id"`
	TagName   string `json:"tag_name"`
	TagColor  string `json:"tag_color"`
	UserCount int64  `json:"user_count"`
}
