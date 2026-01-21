package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"live-commerce-tenant/pkg/logger"
)

// RedisHub extends Hub with Redis Pub/Sub for multi-instance support
// 支持多实例部署的 WebSocket Hub
type RedisHub struct {
	*Hub
	redis      redis.UniversalClient
	instanceID string // 当前实例ID，用于避免重复处理自己发的消息
	ctx        context.Context
	cancel     context.CancelFunc
}

// RedisMessage 跨实例广播的消息格式
type RedisMessage struct {
	InstanceID string      `json:"instance_id"`
	TenantID   string      `json:"tenant_id"`
	RoomID     string      `json:"room_id"`
	UserID     string      `json:"user_id,omitempty"` // 如果指定则发给特定用户
	MsgType    string      `json:"msg_type"`
	Data       interface{} `json:"data"`
	Timestamp  time.Time   `json:"timestamp"`
}

// NewRedisHub creates a new RedisHub with Redis Pub/Sub support
func NewRedisHub(log *logger.Logger, redisClient redis.UniversalClient, instanceID string) *RedisHub {
	ctx, cancel := context.WithCancel(context.Background())
	
	rh := &RedisHub{
		Hub:        NewHub(log),
		redis:      redisClient,
		instanceID: instanceID,
		ctx:        ctx,
		cancel:     cancel,
	}
	
	return rh
}

// Run starts both the local hub and Redis subscriber
func (rh *RedisHub) Run() {
	// 启动本地 Hub
	go rh.Hub.Run()
	
	// 启动 Redis 订阅
	go rh.subscribeRedis()
	
	rh.Hub.log.Info("RedisHub started", "instance_id", rh.instanceID)
}

// Stop gracefully stops the RedisHub
func (rh *RedisHub) Stop() {
	rh.cancel()
}

// subscribeRedis subscribes to Redis channels for cross-instance messages
func (rh *RedisHub) subscribeRedis() {
	pubsub := rh.redis.Subscribe(rh.ctx, "ws:broadcast", "ws:user")
	defer pubsub.Close()
	
	ch := pubsub.Channel()
	
	for {
		select {
		case <-rh.ctx.Done():
			return
		case msg := <-ch:
			rh.handleRedisMessage(msg)
		}
	}
}

// handleRedisMessage processes messages from Redis
func (rh *RedisHub) handleRedisMessage(msg *redis.Message) {
	var redisMsg RedisMessage
	if err := json.Unmarshal([]byte(msg.Payload), &redisMsg); err != nil {
		rh.Hub.log.Error("Failed to unmarshal Redis message", "error", err)
		return
	}
	
	// 忽略自己发的消息（已经在本地处理过了）
	if redisMsg.InstanceID == rh.instanceID {
		return
	}
	
	// 根据消息类型分发
	if redisMsg.UserID != "" {
		// 发给特定用户
		rh.Hub.SendToUser(redisMsg.TenantID, redisMsg.UserID, redisMsg.MsgType, redisMsg.Data)
	} else {
		// 广播到房间
		rh.Hub.BroadcastToRoom(redisMsg.TenantID, redisMsg.RoomID, redisMsg.MsgType, redisMsg.Data)
	}
}

// BroadcastToRoom sends a message to all clients in a room across all instances
func (rh *RedisHub) BroadcastToRoom(tenantID, roomID string, msgType string, data interface{}) {
	// 先发到本地
	rh.Hub.BroadcastToRoom(tenantID, roomID, msgType, data)
	
	// 再通过 Redis 广播到其他实例
	redisMsg := RedisMessage{
		InstanceID: rh.instanceID,
		TenantID:   tenantID,
		RoomID:     roomID,
		MsgType:    msgType,
		Data:       data,
		Timestamp:  time.Now(),
	}
	
	msgData, err := json.Marshal(redisMsg)
	if err != nil {
		rh.Hub.log.Error("Failed to marshal Redis message", "error", err)
		return
	}
	
	if err := rh.redis.Publish(rh.ctx, "ws:broadcast", msgData).Err(); err != nil {
		rh.Hub.log.Error("Failed to publish to Redis", "error", err)
	}
}

// SendToUser sends a message to a specific user across all instances
func (rh *RedisHub) SendToUser(tenantID, userID string, msgType string, data interface{}) {
	// 先发到本地
	rh.Hub.SendToUser(tenantID, userID, msgType, data)
	
	// 再通过 Redis 广播到其他实例
	redisMsg := RedisMessage{
		InstanceID: rh.instanceID,
		TenantID:   tenantID,
		UserID:     userID,
		MsgType:    msgType,
		Data:       data,
		Timestamp:  time.Now(),
	}
	
	msgData, err := json.Marshal(redisMsg)
	if err != nil {
		rh.Hub.log.Error("Failed to marshal Redis message", "error", err)
		return
	}
	
	if err := rh.redis.Publish(rh.ctx, "ws:user", msgData).Err(); err != nil {
		rh.Hub.log.Error("Failed to publish to Redis", "error", err)
	}
}

// GetTotalClientCountAllInstances returns total clients across all instances
func (rh *RedisHub) GetTotalClientCountAllInstances(tenantID, roomID string) (int, error) {
	key := fmt.Sprintf("ws:room:%s:%s:count", tenantID, roomID)
	
	// 更新当前实例的计数
	localCount := rh.Hub.GetRoomClientCount(tenantID, roomID)
	instanceKey := fmt.Sprintf("%s:%s", key, rh.instanceID)
	
	pipe := rh.redis.Pipeline()
	pipe.Set(rh.ctx, instanceKey, localCount, 30*time.Second)
	
	// 获取所有实例的计数
	pattern := fmt.Sprintf("%s:*", key)
	keys, err := rh.redis.Keys(rh.ctx, pattern).Result()
	if err != nil {
		return localCount, err
	}
	
	_, err = pipe.Exec(rh.ctx)
	if err != nil {
		rh.Hub.log.Warn("Failed to update instance count in Redis", "error", err)
	}
	
	if len(keys) == 0 {
		return localCount, nil
	}
	
	vals, err := rh.redis.MGet(rh.ctx, keys...).Result()
	if err != nil {
		return localCount, err
	}
	
	total := 0
	for _, v := range vals {
		if v != nil {
			if count, ok := v.(string); ok {
				var c int
				fmt.Sscanf(count, "%d", &c)
				total += c
			}
		}
	}
	
	return total, nil
}

// HubInterface defines the interface for WebSocket hub operations
// 用于依赖注入，方便切换单实例/多实例模式
type HubInterface interface {
	Run()
	Register(client *Client)
	Unregister(client *Client)
	BroadcastToRoom(tenantID, roomID string, msgType string, data interface{})
	SendToUser(tenantID, userID string, msgType string, data interface{})
	GetRoomClientCount(tenantID, roomID string) int
	GetTotalClientCount() int
}

// Ensure both Hub and RedisHub implement HubInterface
var _ HubInterface = (*Hub)(nil)
var _ HubInterface = (*RedisHub)(nil)
