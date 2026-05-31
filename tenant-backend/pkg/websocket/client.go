package websocket

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

// GorillaConn wraps gorilla/websocket.Conn to implement WebSocketConn interface
type GorillaConn struct {
	*websocket.Conn
}

// NewGorillaConn creates a new GorillaConn wrapper
func NewGorillaConn(conn *websocket.Conn) *GorillaConn {
	return &GorillaConn{Conn: conn}
}

// NewClient creates a new WebSocket client
func NewClient(hub *Hub, conn WebSocketConn, tenantID, roomID string) *Client {
	return &Client{
		ID:       uuid.New().String(),
		TenantID: tenantID,
		RoomID:   roomID,
		UserID:   "",
		Nickname: "",
		Avatar:   "",
		Conn:     conn,
		Send:     make(chan []byte, 256),
		Hub:      hub,
	}
}

// NewClientWithUser creates a new WebSocket client with user info
func NewClientWithUser(hub *Hub, conn WebSocketConn, tenantID, roomID, userID, nickname, avatar string) *Client {
	return &Client{
		ID:       uuid.New().String(),
		TenantID: tenantID,
		RoomID:   roomID,
		UserID:   userID,
		Nickname: nickname,
		Avatar:   avatar,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		Hub:      hub,
	}
}

// ReadPump pumps messages from the WebSocket connection to the hub
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister(c)
		c.Conn.Close()
	}()

	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.Hub.log.Warn("WebSocket read error", "error", err)
			}
			break
		}

		c.handleIncomingMessage(message)
	}
}

func (c *Client) handleIncomingMessage(message []byte) {
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		return
	}

	msgType, _ := msg["type"].(string)

	switch msgType {
	case "ping":
		c.sendServerMessage("pong", nil)
	case "subscribe", "unsubscribe":
		return
	case "danmaku":
		c.handleDanmakuMessage(msg)
	case "like":
		c.broadcastClientMessage(msgType, msg)
	default:
		c.Hub.log.Warn("Ignoring unsupported client WebSocket message type",
			"type", msgType,
			"tenant_id", c.TenantID,
			"room_id", c.RoomID,
			"user_id", c.UserID,
		)
	}
}

func (c *Client) handleDanmakuMessage(msg map[string]interface{}) {
	content := strings.TrimSpace(extractMessageString(msg, "content"))
	if content == "" {
		return
	}

	if c.UserID == "" {
		c.sendServerMessage("error", map[string]interface{}{
			"code":    "auth_required",
			"message": "login required to send danmaku",
		})
		return
	}

	if ok, reason := c.Hub.CanUserConnect(c.TenantID, c.UserID); !ok {
		c.sendServerMessage("user_banned", map[string]interface{}{
			"banned": true,
			"reason": reason,
		})
		return
	}

	if ok, reason, remaining := c.Hub.CanUserSendMessage(c.TenantID, c.UserID); !ok {
		c.sendServerMessage("user_muted", map[string]interface{}{
			"muted":             true,
			"reason":            reason,
			"remaining_seconds": remaining,
		})
		return
	}

	if c.Hub.danmakuHandler != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := c.Hub.danmakuHandler.HandleDanmaku(ctx, c.TenantID, c.RoomID, content, c.UserID, c.Nickname, c.Avatar); err != nil {
			c.Hub.log.Warn("Failed to handle client danmaku",
				"error", err,
				"tenant_id", c.TenantID,
				"room_id", c.RoomID,
				"user_id", c.UserID,
			)
			c.sendServerMessage("error", map[string]interface{}{
				"code":    "danmaku_failed",
				"message": "failed to send danmaku",
			})
		}
		return
	}

	c.broadcastClientMessage("danmaku", msg)
}

func (c *Client) broadcastClientMessage(msgType string, msg map[string]interface{}) {
	dataContent := map[string]interface{}{
		"id":         uuid.New().String(),
		"created_at": time.Now().Format(time.RFC3339),
	}

	if c.UserID != "" {
		dataContent["user_id"] = c.UserID
	}
	if c.Nickname != "" {
		dataContent["nickname"] = c.Nickname
	}
	if c.Avatar != "" {
		dataContent["avatar"] = c.Avatar
	}

	for k, v := range msg {
		if k != "type" && k != "room_id" && k != "timestamp" {
			dataContent[k] = v
		}
	}

	broadcastMsg := map[string]interface{}{
		"type":      msgType,
		"room_id":   c.RoomID,
		"data":      dataContent,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	data, err := json.Marshal(broadcastMsg)
	if err != nil {
		return
	}

	c.Hub.BroadcastRaw(c.TenantID, c.RoomID, data)
}

func (c *Client) sendServerMessage(msgType string, payload interface{}) {
	msg := map[string]interface{}{
		"type":      msgType,
		"room_id":   c.RoomID,
		"data":      payload,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	select {
	case c.Send <- data:
	default:
	}
}

func extractMessageString(msg map[string]interface{}, key string) string {
	if value, ok := msg[key].(string); ok {
		return value
	}
	if data, ok := msg["data"].(map[string]interface{}); ok {
		if value, ok := data[key].(string); ok {
			return value
		}
	}
	return ""
}

// WritePump pumps messages from the hub to the WebSocket connection
// This runs in a separate goroutine for each client
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			err := c.Conn.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				c.Hub.log.Warn("WebSocket write error", "error", err, "client_id", c.ID)
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
