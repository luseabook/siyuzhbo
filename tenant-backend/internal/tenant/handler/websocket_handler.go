package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/websocket"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// WebSocketHandler handles WebSocket connections for live screen
// Requirements 19.12: WebSocket real-time data push with <3s delay
type WebSocketHandler struct {
	hub                *websocket.Hub
	liveScreenService  *service.LiveScreenService
	dataPusher         *service.LiveScreenDataPusher
	roomProductService *service.RoomProductService
	jwtSecret          string
	db                 *pgxpool.Pool
}

// NewWebSocketHandler creates a new WebSocketHandler
func NewWebSocketHandler(
	hub *websocket.Hub,
	liveScreenService *service.LiveScreenService,
	dataPusher *service.LiveScreenDataPusher,
	jwtSecret string,
	db *pgxpool.Pool,
) *WebSocketHandler {
	return &WebSocketHandler{
		hub:               hub,
		liveScreenService: liveScreenService,
		dataPusher:        dataPusher,
		jwtSecret:         jwtSecret,
		db:                db,
	}
}

// SetRoomProductService sets the room product service for explaining product sync
// Requirements 5.8: Sync explaining product to new users
func (h *WebSocketHandler) SetRoomProductService(svc *service.RoomProductService) {
	h.roomProductService = svc
}

// HandleDanmaku handles WebSocket connections for live room (danmaku + screen data)
// GET /ws/danmaku/:roomId
// Requirements 19.12: Real-time data push via WebSocket
func (h *WebSocketHandler) HandleDanmaku(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.Param("roomId")
	if roomID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "room ID is required")
	}

	// 获取 tenant schema
	tenantSchema := "tenant_" + tenantID

	// 从 query 参数获取 token 并解析用户信息
	var userID, nickname, avatar string
	token := c.QueryParam("token")
	if token != "" {
		userID, nickname, avatar = h.parseUserFromToken(token, tenantSchema)
	}

	if userID != "" {
		if canConnect, reason := h.hub.CanUserConnect(tenantID, userID); !canConnect {
			if reason == "" {
				reason = "user is banned"
			}
			return echo.NewHTTPError(http.StatusForbidden, reason)
		}
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := websocket.Upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to upgrade connection")
	}

	// 创建客户端
	client := websocket.NewClientWithUser(h.hub, websocket.NewGorillaConn(conn), tenantID, roomID, userID, nickname, avatar)

	// Register client with hub
	h.hub.Register(client)

	// Start data pushing for this room if not already started (from HandleLiveScreen)
	h.dataPusher.StartPushing(tenantID, roomID)

	// Requirements 5.8: 新用户连接后推送当前讲解商品信息
	go h.sendExplainingProductToClient(client, tenantID, roomID)

	// Start read and write pumps
	go client.WritePump()
	go client.ReadPump()

	return nil
}

// sendExplainingProductToClient sends the currently explaining product to a newly connected client
// Requirements 5.8: Sync explaining product to new users
func (h *WebSocketHandler) sendExplainingProductToClient(client *websocket.Client, tenantID, roomID string) {
	if h.roomProductService == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	product, err := h.roomProductService.GetExplainingProduct(ctx, tenantID, roomID)
	if err != nil || product == nil {
		return // No explaining product, nothing to send
	}

	// Build the explaining product message
	msg := map[string]interface{}{
		"type":    "product_explain",
		"room_id": roomID,
		"data": map[string]interface{}{
			"product_id":    product.ProductID,
			"product_name":  product.ProductName,
			"product_image": product.ProductImage,
			"price":         product.Price,
			"live_price":    product.LivePrice,
			"stock":         product.Stock,
			"is_sold_out":   product.IsSoldOut,
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	// Send directly to this client
	select {
	case client.Send <- data:
	default:
		// Client buffer full, skip
	}
}

// parseUserFromToken 从 JWT token 解析用户信息，并从数据库查询昵称和头像
func (h *WebSocketHandler) parseUserFromToken(tokenString, tenantSchema string) (userID, nickname, avatar string) {
	if h.jwtSecret == "" {
		return
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(h.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return
	}

	if id, ok := claims["user_id"].(string); ok {
		userID = id
	}

	// 从数据库查询用户昵称和头像
	if userID != "" && h.db != nil && tenantSchema != "" {
		query := `SELECT nickname, avatar FROM ` + tenantSchema + `.members WHERE id = $1`
		err := h.db.QueryRow(context.Background(), query, userID).Scan(&nickname, &avatar)
		if err != nil {
			// 查询失败，使用默认值
			nickname = "用户"
		}
	}

	return
}

// GetConnectionStats returns WebSocket connection statistics
// GET /api/v1/operator/ws/stats
func (h *WebSocketHandler) GetConnectionStats(c echo.Context) error {
	tenantID := getTenantID(c)
	if tenantID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "tenant context not found")
	}

	roomID := c.QueryParam("room_id")

	stats := map[string]interface{}{
		"total_connections": h.hub.GetTotalClientCount(),
	}

	if roomID != "" {
		stats["room_connections"] = h.hub.GetRoomClientCount(tenantID, roomID)
	}

	return c.JSON(http.StatusOK, stats)
}
