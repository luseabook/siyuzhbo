package websocket

import (
	"net/http"

	"github.com/gorilla/websocket"
)

// Upgrader is the WebSocket upgrader with CORS support
var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow all origins for development; in production, restrict this
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// MessageTypes for WebSocket communication
const (
	// Data push types
	MsgTypeRealTimeData    = "realtime_data"    // Real-time statistics
	MsgTypeStatistics      = "statistics"       // Comprehensive statistics
	MsgTypeDanmaku         = "danmaku"          // New danmaku/comment
	MsgTypeAnnouncement    = "announcement"     // Announcement message
	MsgTypeProductUpdate   = "product_update"   // Product status change
	MsgTypeUserJoin        = "user_join"        // User joined room
	MsgTypeUserLeave       = "user_leave"       // User left room
	MsgTypeStreamStatus    = "stream_status"    // Stream status change
	MsgTypeOrderCreated    = "order_created"    // New order created
	MsgTypeSalesUpdate     = "sales_update"     // Sales data update
	MsgTypeInteraction     = "interaction"      // Interaction update (likes, shares)
	MsgTypeRobotMessage    = "robot_message"    // Robot sent message
	MsgTypeError           = "error"            // Error message

	// Control types (from client)
	MsgTypeSubscribe   = "subscribe"   // Subscribe to room updates
	MsgTypeUnsubscribe = "unsubscribe" // Unsubscribe from room updates
	MsgTypePing        = "ping"        // Keep-alive ping
)

// SubscribeRequest represents a subscription request from client
type SubscribeRequest struct {
	RoomID string `json:"room_id"`
}

// ErrorMessage represents an error message
type ErrorMessage struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
