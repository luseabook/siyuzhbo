package websocket

import (
	"encoding/json"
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
		
		// 解析消息
		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}
		
		msgType, _ := msg["type"].(string)
		
		// 处理 ping
		if msgType == "ping" {
			pong, _ := json.Marshal(map[string]interface{}{"type": "pong", "timestamp": time.Now().Format(time.RFC3339)})
			select {
			case c.Send <- pong:
			default:
			}
			continue
		}
		
		// 处理 subscribe（订阅消息，不需要广播）
		if msgType == "subscribe" {
			continue
		}
		
		// 构建消息数据（data 字段内容）
		dataContent := map[string]interface{}{
			"id":         uuid.New().String(),
			"created_at": time.Now().Format(time.RFC3339),
		}
		
		// 添加用户信息
		if c.UserID != "" {
			dataContent["user_id"] = c.UserID
		}
		if c.Nickname != "" {
			dataContent["nickname"] = c.Nickname
		}
		if c.Avatar != "" {
			dataContent["avatar"] = c.Avatar
		}
		
		// 复制原始消息中的其他字段到 data
		for k, v := range msg {
			if k != "type" && k != "room_id" && k != "timestamp" {
				dataContent[k] = v
			}
		}
		
		// 构建标准消息格式：{type, room_id, data, timestamp}
		broadcastMsg := map[string]interface{}{
			"type":      msgType,
			"room_id":   c.RoomID,
			"data":      dataContent,
			"timestamp": time.Now().Format(time.RFC3339),
		}
		
		data, _ := json.Marshal(broadcastMsg)
		
		// 统一广播到 roomID 频道（小程序和中控台共用）
		c.Hub.BroadcastRaw(c.TenantID, c.RoomID, data)
	}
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
