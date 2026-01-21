package models

import "time"

// Robot represents a robot account for live room atmosphere
// Requirements 22.1, 22.2, 22.3: Robot CRUD management
type Robot struct {
	ID        string    `json:"id"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar,omitempty"`
	Gender    int       `json:"gender"` // 1: male, 2: female
	Content   []string  `json:"content,omitempty"` // Default danmaku content library
	CreatedAt time.Time `json:"created_at"`
}

// RoomRobot represents a robot assigned to a live room
// Requirements 22.4, 22.5, 22.6: Robot assignment and configuration
type RoomRobot struct {
	ID           string    `json:"id"`
	RoomID       string    `json:"room_id"`
	RobotID      string    `json:"robot_id"`
	Nickname     string    `json:"nickname,omitempty"`     // Robot nickname (from robot)
	Avatar       string    `json:"avatar,omitempty"`       // Robot avatar (from robot)
	Content      []string  `json:"content,omitempty"`      // Custom content for this room (overrides default)
	AutoSend     bool      `json:"auto_send"`              // Whether to auto-send danmaku
	SendInterval int       `json:"send_interval"`          // Send interval in seconds
	IsActive     bool      `json:"is_active"`              // Whether robot is currently active
	CreatedAt    time.Time `json:"created_at"`
}

// CreateRobotRequest represents request to create a robot
// Requirements 22.1: Create robot with nickname and avatar
type CreateRobotRequest struct {
	Nickname string   `json:"nickname" validate:"required"`
	Avatar   string   `json:"avatar"`
	Gender   int      `json:"gender" validate:"oneof=1 2"`
	Content  []string `json:"content"`
}

// UpdateRobotRequest represents request to update a robot
// Requirements 22.2: Update robot information
type UpdateRobotRequest struct {
	Nickname *string   `json:"nickname"`
	Avatar   *string   `json:"avatar"`
	Gender   *int      `json:"gender"`
	Content  *[]string `json:"content"`
}

// RobotFilter represents filter options for listing robots
type RobotFilter struct {
	Nickname string `json:"nickname"`
	Page     int    `json:"page"`
	PerPage  int    `json:"per_page"`
}

// RobotListResponse represents paginated robot list
type RobotListResponse struct {
	Total   int64    `json:"total"`
	Page    int      `json:"page"`
	PerPage int      `json:"per_page"`
	Data    []*Robot `json:"data"`
}

// AddRoomRobotRequest represents request to add a robot to a room
// Requirements 22.4: Assign robot to live room
type AddRoomRobotRequest struct {
	RobotID      string   `json:"robot_id" validate:"required"`
	Content      []string `json:"content"`       // Custom content for this room
	AutoSend     bool     `json:"auto_send"`
	SendInterval int      `json:"send_interval"` // Default 30 seconds
}

// UpdateRoomRobotRequest represents request to update room robot configuration
// Requirements 22.5, 22.6: Configure robot danmaku and behavior
type UpdateRoomRobotRequest struct {
	Content      *[]string `json:"content"`
	AutoSend     *bool     `json:"auto_send"`
	SendInterval *int      `json:"send_interval"`
}

// RoomRobotFilter represents filter options for listing room robots
type RoomRobotFilter struct {
	RobotID string `json:"robot_id"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

// RoomRobotListResponse represents paginated room robot list
type RoomRobotListResponse struct {
	Total   int64        `json:"total"`
	Page    int          `json:"page"`
	PerPage int          `json:"per_page"`
	Data    []*RoomRobot `json:"data"`
}

// RobotSendMessageRequest represents request for robot to send a message
type RobotSendMessageRequest struct {
	RoomRobotID string `json:"room_robot_id" validate:"required"`
	Content     string `json:"content"` // If empty, will pick random from content library
}

// RobotAutoSendConfig represents auto-send configuration
// Requirements 22.5: Configure danmaku send frequency
type RobotAutoSendConfig struct {
	RoomRobotID  string `json:"room_robot_id"`
	AutoSend     bool   `json:"auto_send"`
	SendInterval int    `json:"send_interval"` // Seconds between messages
}

// VirtualAudienceConfig represents virtual audience configuration
// Requirements 22.6: Configure virtual audience count and timing
type VirtualAudienceConfig struct {
	RoomID          string `json:"room_id"`
	Enabled         bool   `json:"enabled"`
	InitialCount    int    `json:"initial_count"`    // Initial virtual audience count
	MaxCount        int    `json:"max_count"`        // Maximum virtual audience count
	JoinInterval    int    `json:"join_interval"`    // Seconds between joins
	JoinVariance    int    `json:"join_variance"`    // Random variance in join timing
}
