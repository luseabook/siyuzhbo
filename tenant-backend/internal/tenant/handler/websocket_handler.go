package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"live-commerce-tenant/internal/tenant/service"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/middleware"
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
	jwtSecretProvider  middleware.JWTSecretProvider
	db                 *pgxpool.Pool
	memberLookup       func(ctx context.Context, tenantID, userID string) (string, string)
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

// SetJWTSecretProvider sets the dynamic JWT secret provider for multi-tenant token verification.
func (h *WebSocketHandler) SetJWTSecretProvider(provider middleware.JWTSecretProvider) {
	h.jwtSecretProvider = provider
}

func buildMemberProfileQuery(schema string) string {
	return fmt.Sprintf(
		`SELECT COALESCE(NULLIF(TRIM(nickname), ''), '用户'), COALESCE(avatar, '') FROM %s.members WHERE id = $1`,
		schema,
	)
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

	// 从 query 参数获取 token 并解析用户信息
	var userID, nickname, avatar string
	token := c.QueryParam("token")
	if token != "" {
		userID, nickname, avatar = h.parseUserFromToken(c.Request().Context(), token, tenantID)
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
func (h *WebSocketHandler) parseUserFromToken(ctx context.Context, tokenString, tenantID string) (userID, nickname, avatar string) {
	var secrets []string
	if h.jwtSecretProvider != nil && tenantID != "" {
		if dynamicSecret := h.jwtSecretProvider.GetUserSecret(ctx, tenantID); dynamicSecret != "" {
			secrets = append(secrets, dynamicSecret)
		}
	}
	if h.jwtSecret != "" {
		if len(secrets) == 0 || secrets[0] != h.jwtSecret {
			secrets = append(secrets, h.jwtSecret)
		}
	}
	if len(secrets) == 0 {
		return "", "", ""
	}

	var token *jwt.Token
	for _, secret := range secrets {
		parsed, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(secret), nil
		})
		if err == nil && parsed != nil && parsed.Valid {
			token = parsed
			break
		}
	}
	if token == nil {
		return "", "", ""
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", ""
	}

	if tokenTenantID, _ := claims["tenant_id"].(string); tokenTenantID != "" && tenantID != "" && database.GetSchemaName(tokenTenantID) != database.GetSchemaName(tenantID) {
		return "", "", ""
	}

	userID, _ = claims["user_id"].(string)
	if userID == "" {
		return "", "", ""
	}

	// 从数据库查询用户昵称和头像
	if h.memberLookup != nil {
		nickname, avatar = h.memberLookup(ctx, tenantID, userID)
	} else if h.db != nil && tenantID != "" {
		schema := database.GetSchemaName(tenantID)
		err := h.db.QueryRow(ctx, buildMemberProfileQuery(schema), userID).Scan(&nickname, &avatar)
		if err != nil {
			// 查询失败，使用默认值
			nickname = "用户"
			avatar = ""
		}
	} else if h.liveScreenService != nil && tenantID != "" {
		nickname, avatar = h.liveScreenService.GetUserInfo(ctx, tenantID, userID)
	}

	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		nickname = "用户"
	}

	return userID, nickname, avatar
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
