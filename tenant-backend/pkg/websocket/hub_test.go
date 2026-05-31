package websocket

import (
	"context"
	"encoding/json"
	"testing"

	"live-commerce-tenant/pkg/logger"

	"go.uber.org/zap"
)

type testStatusChecker struct {
	canConnect    bool
	canSend       bool
	connectReason string
	sendReason    string
	remaining     int64
	connectCalls  int
	sendCalls     int
}

func (c *testStatusChecker) CanUserConnect(context.Context, string, string) (bool, string) {
	c.connectCalls++
	return c.canConnect, c.connectReason
}

func (c *testStatusChecker) CanUserSendMessage(context.Context, string, string) (bool, string, int64) {
	c.sendCalls++
	return c.canSend, c.sendReason, c.remaining
}

func newTestHub() *Hub {
	return NewHub(&logger.Logger{SugaredLogger: zap.NewNop().Sugar()})
}

func readMessageType(t *testing.T, raw []byte) string {
	t.Helper()

	var msg Message
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatalf("failed to unmarshal websocket message: %v", err)
	}
	return msg.Type
}

func TestSendToUserTargetsAuthenticatedUserID(t *testing.T) {
	hub := newTestHub()
	target := &Client{ID: "connection-id", UserID: "member-1", Send: make(chan []byte, 1)}
	other := &Client{ID: "member-1", UserID: "member-2", Send: make(chan []byte, 1)}
	otherTenant := &Client{ID: "other-tenant", UserID: "member-1", Send: make(chan []byte, 1)}

	hub.rooms[hub.getRoomKey("tenant-a", "room-1")] = map[*Client]bool{
		target: true,
		other:  true,
	}
	hub.rooms[hub.getRoomKey("tenant-a-extra", "room-1")] = map[*Client]bool{
		otherTenant: true,
	}

	hub.SendToUser("tenant-a", "member-1", "user_muted", map[string]interface{}{"muted": true})

	select {
	case raw := <-target.Send:
		if got := readMessageType(t, raw); got != "user_muted" {
			t.Fatalf("message type = %q, want user_muted", got)
		}
	default:
		t.Fatal("target user did not receive message")
	}

	select {
	case <-other.Send:
		t.Fatal("message was sent to a different user in the same tenant")
	default:
	}

	select {
	case <-otherTenant.Send:
		t.Fatal("message was sent to a user in a different tenant")
	default:
	}
}

func TestClientDanmakuUsesHandlerAndDoesNotRawBroadcast(t *testing.T) {
	hub := newTestHub()
	receiver := &Client{ID: "receiver", UserID: "member-2", Send: make(chan []byte, 1)}
	hub.rooms[hub.getRoomKey("tenant-a", "room-1")] = map[*Client]bool{receiver: true}

	var handledContent string
	hub.SetDanmakuHandler(DanmakuHandlerFunc(func(ctx context.Context, tenantID, roomID, content, userID, nickname, avatar string) error {
		handledContent = content
		return nil
	}))

	sender := NewClientWithUser(hub, nil, "tenant-a", "room-1", "member-1", "Alice", "")
	sender.handleIncomingMessage([]byte(`{"type":"danmaku","content":"hello"}`))

	if handledContent != "hello" {
		t.Fatalf("handled content = %q, want hello", handledContent)
	}

	select {
	case raw := <-receiver.Send:
		t.Fatalf("danmaku was raw-broadcast instead of delegated to handler: %s", string(raw))
	default:
	}
}

func TestClientDanmakuRejectsMutedUser(t *testing.T) {
	hub := newTestHub()
	checker := &testStatusChecker{canConnect: true, canSend: false, sendReason: "muted", remaining: 60}
	hub.SetUserStatusChecker(checker)

	receiver := &Client{ID: "receiver", UserID: "member-2", Send: make(chan []byte, 1)}
	hub.rooms[hub.getRoomKey("tenant-a", "room-1")] = map[*Client]bool{receiver: true}

	called := false
	hub.SetDanmakuHandler(DanmakuHandlerFunc(func(context.Context, string, string, string, string, string, string) error {
		called = true
		return nil
	}))

	sender := NewClientWithUser(hub, nil, "tenant-a", "room-1", "member-1", "Alice", "")
	sender.handleIncomingMessage([]byte(`{"type":"danmaku","content":"blocked"}`))

	if checker.sendCalls != 1 {
		t.Fatalf("CanUserSendMessage calls = %d, want 1", checker.sendCalls)
	}
	if called {
		t.Fatal("danmaku handler was called for a muted user")
	}

	select {
	case raw := <-sender.Send:
		if got := readMessageType(t, raw); got != "user_muted" {
			t.Fatalf("sender notification type = %q, want user_muted", got)
		}
	default:
		t.Fatal("muted sender did not receive a mute notification")
	}

	select {
	case raw := <-receiver.Send:
		t.Fatalf("muted danmaku was broadcast: %s", string(raw))
	default:
	}
}

func TestClientDanmakuRejectsBannedUser(t *testing.T) {
	hub := newTestHub()
	checker := &testStatusChecker{
		canConnect:    false,
		canSend:       true,
		connectReason: "banned",
	}
	hub.SetUserStatusChecker(checker)

	receiver := &Client{ID: "receiver", UserID: "member-2", Send: make(chan []byte, 1)}
	hub.rooms[hub.getRoomKey("tenant-a", "room-1")] = map[*Client]bool{receiver: true}

	called := false
	hub.SetDanmakuHandler(DanmakuHandlerFunc(func(context.Context, string, string, string, string, string, string) error {
		called = true
		return nil
	}))

	sender := NewClientWithUser(hub, nil, "tenant-a", "room-1", "member-1", "Alice", "")
	sender.handleIncomingMessage([]byte(`{"type":"danmaku","content":"blocked"}`))

	if checker.connectCalls != 1 {
		t.Fatalf("CanUserConnect calls = %d, want 1", checker.connectCalls)
	}
	if called {
		t.Fatal("danmaku handler was called for a banned user")
	}

	select {
	case raw := <-sender.Send:
		if got := readMessageType(t, raw); got != "user_banned" {
			t.Fatalf("sender notification type = %q, want user_banned", got)
		}
	default:
		t.Fatal("banned sender did not receive a ban notification")
	}

	select {
	case raw := <-receiver.Send:
		t.Fatalf("banned danmaku was broadcast: %s", string(raw))
	default:
	}
}

func TestClientIgnoresPrivilegedRoomEventsFromClient(t *testing.T) {
	hub := newTestHub()
	receiver := &Client{ID: "receiver", UserID: "member-2", Send: make(chan []byte, 1)}
	hub.rooms[hub.getRoomKey("tenant-a", "room-1")] = map[*Client]bool{receiver: true}

	sender := NewClientWithUser(hub, nil, "tenant-a", "room-1", "member-1", "Alice", "")
	sender.handleIncomingMessage([]byte(`{"type":"room_end"}`))

	select {
	case raw := <-receiver.Send:
		t.Fatalf("privileged event from client was broadcast: %s", string(raw))
	default:
	}
}
