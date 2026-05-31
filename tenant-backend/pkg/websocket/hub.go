package websocket

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"live-commerce-tenant/pkg/logger"
)

// OnlineUser represents a user currently online in a room
type OnlineUser struct {
	UserID   string    `json:"user_id"`
	Nickname string    `json:"nickname"`
	Avatar   string    `json:"avatar"`
	JoinedAt time.Time `json:"joined_at"`
}

// UserConnectionCallback is called when user connects/disconnects
type UserConnectionCallback func(tenantID, roomID, userID, nickname, avatar string, isConnect bool)

// UserStatusChecker checks if user can connect or send messages
type UserStatusChecker interface {
	// CanUserConnect checks if user is banned (returns false if banned)
	CanUserConnect(ctx context.Context, tenantID, memberID string) (bool, string)
	// CanUserSendMessage checks if user is muted (returns false if muted, with remaining seconds)
	CanUserSendMessage(ctx context.Context, tenantID, memberID string) (bool, string, int64)
}

// DanmakuHandler persists and pushes danmaku messages received from clients.
type DanmakuHandler interface {
	HandleDanmaku(ctx context.Context, tenantID, roomID, content, userID, nickname, avatar string) error
}

// DanmakuHandlerFunc adapts a function to DanmakuHandler.
type DanmakuHandlerFunc func(ctx context.Context, tenantID, roomID, content, userID, nickname, avatar string) error

func (f DanmakuHandlerFunc) HandleDanmaku(ctx context.Context, tenantID, roomID, content, userID, nickname, avatar string) error {
	return f(ctx, tenantID, roomID, content, userID, nickname, avatar)
}

// Message represents a WebSocket message
type Message struct {
	Type      string      `json:"type"` // Message type: realtime_data, statistics, danmaku, etc.
	RoomID    string      `json:"room_id"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

// Client represents a WebSocket client connection
type Client struct {
	ID       string
	TenantID string
	RoomID   string
	UserID   string // 用户ID
	Nickname string // 用户昵称
	Avatar   string // 用户头像
	Conn     WebSocketConn
	Send     chan []byte
	Hub      *Hub
}

// WebSocketConn interface for WebSocket connection (allows mocking)
type WebSocketConn interface {
	WriteMessage(messageType int, data []byte) error
	ReadMessage() (messageType int, p []byte, err error)
	Close() error
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
	SetPongHandler(h func(appData string) error)
}

// Hub maintains the set of active clients and broadcasts messages
// Requirements 19.12: WebSocket real-time data push with <3s delay
type Hub struct {
	// Registered clients by room
	rooms map[string]map[*Client]bool

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Broadcast messages to a room
	broadcast chan *Message

	// Mutex for thread-safe operations
	mu sync.RWMutex

	// Logger
	log *logger.Logger

	// Callback for user connection events (for database sync)
	onUserConnection UserConnectionCallback

	// User status checker for ban/mute checks
	statusChecker UserStatusChecker

	// Danmaku handler for persistence, filtering, and canonical broadcast
	danmakuHandler DanmakuHandler
}

// NewHub creates a new Hub instance
func NewHub(log *logger.Logger) *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *Message, 256),
		log:        log,
	}
}

// SetUserConnectionCallback sets the callback for user connection events
// This is used to sync user connection status to database
func (h *Hub) SetUserConnectionCallback(callback UserConnectionCallback) {
	h.onUserConnection = callback
}

// SetUserStatusChecker sets the checker for user ban/mute status
func (h *Hub) SetUserStatusChecker(checker UserStatusChecker) {
	h.statusChecker = checker
}

// SetDanmakuHandler sets the handler used for client-sent danmaku.
func (h *Hub) SetDanmakuHandler(handler DanmakuHandler) {
	h.danmakuHandler = handler
}

// CanUserConnect checks if a user can connect (not banned)
// Requirements 9.3: Banned users cannot enter any live room
func (h *Hub) CanUserConnect(tenantID, userID string) (bool, string) {
	if h.statusChecker == nil {
		return true, ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return h.statusChecker.CanUserConnect(ctx, tenantID, userID)
}

// CanUserSendMessage checks if a user can send messages (not muted)
// Requirements 8.4: Muted users cannot send danmaku
func (h *Hub) CanUserSendMessage(tenantID, userID string) (bool, string, int64) {
	if h.statusChecker == nil {
		return true, "", 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return h.statusChecker.CanUserSendMessage(ctx, tenantID, userID)
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastToRoom(message)
		}
	}
}

// registerClient adds a client to a room
func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	roomKey := h.getRoomKey(client.TenantID, client.RoomID)
	if h.rooms[roomKey] == nil {
		h.rooms[roomKey] = make(map[*Client]bool)
	}
	h.rooms[roomKey][client] = true

	h.log.Info("Client registered",
		"client_id", client.ID,
		"tenant_id", client.TenantID,
		"room_id", client.RoomID,
		"user_id", client.UserID,
		"room_clients", len(h.rooms[roomKey]),
	)

	// Notify callback for database sync (async to not block)
	if h.onUserConnection != nil && client.UserID != "" {
		go h.onUserConnection(client.TenantID, client.RoomID, client.UserID, client.Nickname, client.Avatar, true)
	}
}

// unregisterClient removes a client from a room
func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	roomKey := h.getRoomKey(client.TenantID, client.RoomID)
	if clients, ok := h.rooms[roomKey]; ok {
		if _, exists := clients[client]; exists {
			delete(clients, client)
			close(client.Send)

			// Clean up empty rooms
			if len(clients) == 0 {
				delete(h.rooms, roomKey)
			}

			h.log.Info("Client unregistered",
				"client_id", client.ID,
				"tenant_id", client.TenantID,
				"room_id", client.RoomID,
				"user_id", client.UserID,
			)

			// Notify callback for database sync (async to not block)
			if h.onUserConnection != nil && client.UserID != "" {
				go h.onUserConnection(client.TenantID, client.RoomID, client.UserID, client.Nickname, client.Avatar, false)
			}
		}
	}
}

// broadcastToRoom sends a message to all clients in a room
func (h *Hub) broadcastToRoom(message *Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Find room key from message
	var roomKey string
	for key := range h.rooms {
		// Check if this room matches the message's room
		if h.matchesRoom(key, message.RoomID) {
			roomKey = key
			break
		}
	}

	if roomKey == "" {
		return
	}

	clients := h.rooms[roomKey]
	if clients == nil {
		return
	}

	data, err := json.Marshal(message)
	if err != nil {
		h.log.Error("Failed to marshal message", "error", err)
		return
	}

	for client := range clients {
		select {
		case client.Send <- data:
		default:
			// Client's send buffer is full, close connection
			close(client.Send)
			delete(clients, client)
		}
	}
}

// getRoomKey generates a unique key for a tenant's room
func (h *Hub) getRoomKey(tenantID, roomID string) string {
	return tenantID + ":" + roomID
}

// matchesRoom checks if a room key matches a room ID
func (h *Hub) matchesRoom(roomKey, roomID string) bool {
	// Room key format: tenantID:roomID
	// We need to check if the roomID part matches
	for i := len(roomKey) - 1; i >= 0; i-- {
		if roomKey[i] == ':' {
			return roomKey[i+1:] == roomID
		}
	}
	return false
}

// Register adds a client to the hub
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister removes a client from the hub
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// Broadcast sends a message to all clients in a room
func (h *Hub) Broadcast(message *Message) {
	h.broadcast <- message
}

// BroadcastToRoom sends a message to all clients in a specific tenant's room
func (h *Hub) BroadcastToRoom(tenantID, roomID string, msgType string, data interface{}) {
	message := &Message{
		Type:      msgType,
		RoomID:    roomID,
		Data:      data,
		Timestamp: time.Now(),
	}

	h.mu.RLock()
	roomKey := h.getRoomKey(tenantID, roomID)
	clients := h.rooms[roomKey]
	h.mu.RUnlock()

	if clients == nil {
		return
	}

	msgData, err := json.Marshal(message)
	if err != nil {
		h.log.Error("Failed to marshal message", "error", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range clients {
		select {
		case client.Send <- msgData:
		default:
			// Skip if buffer is full
		}
	}
}

// GetRoomClientCount returns the number of clients in a room
func (h *Hub) GetRoomClientCount(tenantID, roomID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	roomKey := h.getRoomKey(tenantID, roomID)
	if clients, ok := h.rooms[roomKey]; ok {
		return len(clients)
	}
	return 0
}

// GetTotalClientCount returns the total number of connected clients
func (h *Hub) GetTotalClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	total := 0
	for _, clients := range h.rooms {
		total += len(clients)
	}
	return total
}

// BroadcastRaw sends raw bytes to all clients in a specific tenant's room
func (h *Hub) BroadcastRaw(tenantID, roomID string, data []byte) {
	h.mu.RLock()
	roomKey := h.getRoomKey(tenantID, roomID)
	clients := h.rooms[roomKey]
	h.mu.RUnlock()

	if clients == nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range clients {
		select {
		case client.Send <- data:
		default:
		}
	}
}

// SendToUser sends a message to a specific user across all rooms
// This is used for RTC notifications that need to reach a specific user
func (h *Hub) SendToUser(tenantID, userID string, msgType string, data interface{}) {
	message := &Message{
		Type:      msgType,
		Data:      data,
		Timestamp: time.Now(),
	}

	msgData, err := json.Marshal(message)
	if err != nil {
		h.log.Error("Failed to marshal message", "error", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	prefix := tenantID + ":"

	// Search all rooms for the user
	for roomKey, clients := range h.rooms {
		// Check if this room belongs to the tenant
		if len(roomKey) > len(prefix) && roomKey[:len(prefix)] == prefix {
			for client := range clients {
				if client.UserID == userID {
					select {
					case client.Send <- msgData:
					default:
						// Skip if buffer is full
					}
				}
			}
		}
	}
}

// GetRoomOnlineUsers returns the list of online users in a room
// Requirements 1.3: Display online user list with nickname and avatar
func (h *Hub) GetRoomOnlineUsers(tenantID, roomID string) []*OnlineUser {
	h.mu.RLock()
	defer h.mu.RUnlock()

	roomKey := h.getRoomKey(tenantID, roomID)
	clients, ok := h.rooms[roomKey]
	if !ok {
		return []*OnlineUser{}
	}

	users := make([]*OnlineUser, 0, len(clients))
	seen := make(map[string]bool) // Deduplicate by UserID

	for client := range clients {
		if client.UserID != "" && !seen[client.UserID] {
			seen[client.UserID] = true
			users = append(users, &OnlineUser{
				UserID:   client.UserID,
				Nickname: client.Nickname,
				Avatar:   client.Avatar,
				JoinedAt: time.Now(), // We don't track join time in Client, use current time
			})
		}
	}

	return users
}

// DisconnectUser forcefully disconnects a user from a room
// Requirements 9.2: Immediately disconnect banned users
func (h *Hub) DisconnectUser(tenantID, roomID, userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	roomKey := h.getRoomKey(tenantID, roomID)
	clients, ok := h.rooms[roomKey]
	if !ok {
		return
	}

	for client := range clients {
		if client.UserID == userID {
			// Close the client's send channel to trigger disconnect
			delete(clients, client)
			close(client.Send)

			h.log.Info("User forcefully disconnected",
				"tenant_id", tenantID,
				"room_id", roomID,
				"user_id", userID,
			)
		}
	}

	// Clean up empty rooms
	if len(clients) == 0 {
		delete(h.rooms, roomKey)
	}
}

// DisconnectUserFromAllRooms forcefully disconnects a user from all rooms in a tenant
// Requirements 9.2: Immediately kick banned users from all rooms
func (h *Hub) DisconnectUserFromAllRooms(tenantID, userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	prefix := tenantID + ":"
	for roomKey, clients := range h.rooms {
		// Check if this room belongs to the tenant
		if len(roomKey) > len(prefix) && roomKey[:len(prefix)] == prefix {
			for client := range clients {
				if client.UserID == userID {
					delete(clients, client)
					close(client.Send)

					h.log.Info("User forcefully disconnected from room",
						"tenant_id", tenantID,
						"room_id", client.RoomID,
						"user_id", userID,
					)
				}
			}

			// Clean up empty rooms
			if len(clients) == 0 {
				delete(h.rooms, roomKey)
			}
		}
	}
}
