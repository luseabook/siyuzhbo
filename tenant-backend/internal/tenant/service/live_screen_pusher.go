package service

import (
	"context"
	"sync"
	"time"

	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/websocket"
)

// LiveScreenDataPusher handles periodic data pushing to WebSocket clients
// Requirements 19.12: Real-time data push via WebSocket with <3s delay
type LiveScreenDataPusher struct {
	hub               *websocket.Hub
	liveScreenService *LiveScreenService
	log               *logger.Logger

	// Track active rooms being pushed
	activeRooms map[string]*roomPusher
	mu          sync.RWMutex
}

// roomPusher handles data pushing for a single room
type roomPusher struct {
	tenantID string
	roomID   string
	cancel   context.CancelFunc
	done     chan struct{}
}

// NewLiveScreenDataPusher creates a new LiveScreenDataPusher
func NewLiveScreenDataPusher(
	hub *websocket.Hub,
	liveScreenService *LiveScreenService,
	log *logger.Logger,
) *LiveScreenDataPusher {
	return &LiveScreenDataPusher{
		hub:               hub,
		liveScreenService: liveScreenService,
		log:               log,
		activeRooms:       make(map[string]*roomPusher),
	}
}

// StartPushing starts data pushing for a room
func (p *LiveScreenDataPusher) StartPushing(tenantID, roomID string) {
	key := p.getRoomKey(tenantID, roomID)

	p.mu.Lock()
	defer p.mu.Unlock()

	// Check if already pushing for this room
	if _, exists := p.activeRooms[key]; exists {
		return
	}

	// Create context for this room's pusher
	ctx, cancel := context.WithCancel(context.Background())

	pusher := &roomPusher{
		tenantID: tenantID,
		roomID:   roomID,
		cancel:   cancel,
		done:     make(chan struct{}),
	}

	p.activeRooms[key] = pusher

	// Start pushing in background
	go p.pushLoop(ctx, pusher)

	p.log.Info("Started data pushing for room",
		"tenant_id", tenantID,
		"room_id", roomID,
	)
}

// StopPushing stops data pushing for a room
func (p *LiveScreenDataPusher) StopPushing(tenantID, roomID string) {
	key := p.getRoomKey(tenantID, roomID)

	p.mu.Lock()
	pusher, exists := p.activeRooms[key]
	if !exists {
		p.mu.Unlock()
		return
	}
	delete(p.activeRooms, key)
	p.mu.Unlock()

	// Cancel the pusher
	pusher.cancel()

	// Wait for pusher to finish
	select {
	case <-pusher.done:
	case <-time.After(5 * time.Second):
		p.log.Warn("Timeout waiting for pusher to stop",
			"tenant_id", tenantID,
			"room_id", roomID,
		)
	}

	p.log.Info("Stopped data pushing for room",
		"tenant_id", tenantID,
		"room_id", roomID,
	)
}

// pushLoop is the main loop that pushes data periodically
func (p *LiveScreenDataPusher) pushLoop(ctx context.Context, pusher *roomPusher) {
	defer close(pusher.done)

	// Push data every 2 seconds to ensure <3s delay requirement
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	// Push initial data immediately
	p.pushData(ctx, pusher.tenantID, pusher.roomID)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Check if there are still clients connected
			if p.hub.GetRoomClientCount(pusher.tenantID, pusher.roomID) == 0 {
				// No clients, stop pushing
				p.mu.Lock()
				key := p.getRoomKey(pusher.tenantID, pusher.roomID)
				delete(p.activeRooms, key)
				p.mu.Unlock()
				return
			}

			p.pushData(ctx, pusher.tenantID, pusher.roomID)
		}
	}
}


// pushData fetches and pushes data to all clients in a room
func (p *LiveScreenDataPusher) pushData(ctx context.Context, tenantID, roomID string) {
	// Get real-time data
	realTimeData, err := p.liveScreenService.GetRealTimeData(ctx, tenantID, roomID)
	if err != nil {
		p.log.Warn("Failed to get real-time data for push",
			"error", err,
			"tenant_id", tenantID,
			"room_id", roomID,
		)
		return
	}

	// Push real-time data
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeRealTimeData, realTimeData)
}

// PushStatistics pushes comprehensive statistics to a room
func (p *LiveScreenDataPusher) PushStatistics(ctx context.Context, tenantID, roomID string) {
	stats, err := p.liveScreenService.GetStatistics(ctx, tenantID, roomID)
	if err != nil {
		p.log.Warn("Failed to get statistics for push",
			"error", err,
			"tenant_id", tenantID,
			"room_id", roomID,
		)
		return
	}

	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeStatistics, stats)
}

// PushDanmaku pushes a new danmaku/comment to a room
func (p *LiveScreenDataPusher) PushDanmaku(tenantID, roomID string, danmaku interface{}) {
	// 统一使用 roomID 频道
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeDanmaku, danmaku)
}

// PushAnnouncement pushes an announcement to a room
func (p *LiveScreenDataPusher) PushAnnouncement(tenantID, roomID string, announcement interface{}) {
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeAnnouncement, announcement)
}

// PushProductUpdate pushes a product status update to a room
func (p *LiveScreenDataPusher) PushProductUpdate(tenantID, roomID string, product interface{}) {
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeProductUpdate, product)
}

// PushUserJoin pushes a user join event to a room
func (p *LiveScreenDataPusher) PushUserJoin(tenantID, roomID string, user interface{}) {
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeUserJoin, user)
}

// PushUserLeave pushes a user leave event to a room
func (p *LiveScreenDataPusher) PushUserLeave(tenantID, roomID string, user interface{}) {
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeUserLeave, user)
}

// PushStreamStatus pushes stream status change to a room
func (p *LiveScreenDataPusher) PushStreamStatus(tenantID, roomID string, status interface{}) {
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeStreamStatus, status)
}

// PushOrderCreated pushes a new order event to a room
func (p *LiveScreenDataPusher) PushOrderCreated(tenantID, roomID string, order interface{}) {
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeOrderCreated, order)
}

// PushSalesUpdate pushes sales data update to a room
func (p *LiveScreenDataPusher) PushSalesUpdate(tenantID, roomID string, sales interface{}) {
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeSalesUpdate, sales)
}

// PushInteraction pushes interaction update (likes, shares) to a room
func (p *LiveScreenDataPusher) PushInteraction(tenantID, roomID string, interaction interface{}) {
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeInteraction, interaction)
}

// PushRobotMessage pushes a robot message to a room
func (p *LiveScreenDataPusher) PushRobotMessage(tenantID, roomID string, message interface{}) {
	p.hub.BroadcastToRoom(tenantID, roomID, websocket.MsgTypeRobotMessage, message)
}

// getRoomKey generates a unique key for a tenant's room
func (p *LiveScreenDataPusher) getRoomKey(tenantID, roomID string) string {
	return tenantID + ":" + roomID
}

// GetActiveRoomCount returns the number of rooms being actively pushed
func (p *LiveScreenDataPusher) GetActiveRoomCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.activeRooms)
}

// IsRoomActive checks if a room is being actively pushed
func (p *LiveScreenDataPusher) IsRoomActive(tenantID, roomID string) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	key := p.getRoomKey(tenantID, roomID)
	_, exists := p.activeRooms[key]
	return exists
}
