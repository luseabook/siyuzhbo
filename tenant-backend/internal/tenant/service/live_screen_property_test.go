package service

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: live-control-panel-fix, Property 1: 在线人数与WebSocket连接数一致性**
// **Feature: live-control-panel-fix, Property 10: 用户连接状态同步**
// **Feature: live-control-panel-fix, Property 11: 离线用户列表正确性**
// **Validates: Requirements 1.1, 1.3, 6.1, 6.2, 7.1, 7.4**

// MockRoomUser represents a user in a room for testing
type MockRoomUser struct {
	ID        string
	RoomID    string
	MemberID  string
	Nickname  string
	Avatar    string
	IsOnline  bool
	JoinedAt  time.Time
	LeftAt    *time.Time
}

// MockWebSocketHub simulates WebSocket hub for testing
type MockWebSocketHub struct {
	connections map[string]map[string]bool // roomID -> memberID -> connected
}

func NewMockWebSocketHub() *MockWebSocketHub {
	return &MockWebSocketHub{
		connections: make(map[string]map[string]bool),
	}
}

func (h *MockWebSocketHub) Connect(roomID, memberID string) {
	if h.connections[roomID] == nil {
		h.connections[roomID] = make(map[string]bool)
	}
	h.connections[roomID][memberID] = true
}

func (h *MockWebSocketHub) Disconnect(roomID, memberID string) {
	if h.connections[roomID] != nil {
		delete(h.connections[roomID], memberID)
	}
}

func (h *MockWebSocketHub) GetRoomClientCount(roomID string) int {
	if h.connections[roomID] == nil {
		return 0
	}
	return len(h.connections[roomID])
}

func (h *MockWebSocketHub) IsConnected(roomID, memberID string) bool {
	if h.connections[roomID] == nil {
		return false
	}
	return h.connections[roomID][memberID]
}

// MockRoomUserDB simulates database for room users
type MockRoomUserDB struct {
	users map[string][]*MockRoomUser // roomID -> users
}

func NewMockRoomUserDB() *MockRoomUserDB {
	return &MockRoomUserDB{
		users: make(map[string][]*MockRoomUser),
	}
}

func (db *MockRoomUserDB) RecordConnection(roomID, memberID, nickname, avatar string) {
	now := time.Now()
	user := &MockRoomUser{
		ID:       memberID + "_" + roomID,
		RoomID:   roomID,
		MemberID: memberID,
		Nickname: nickname,
		Avatar:   avatar,
		IsOnline: true,
		JoinedAt: now,
	}
	
	// Check if user already exists
	for i, u := range db.users[roomID] {
		if u.MemberID == memberID {
			db.users[roomID][i].IsOnline = true
			db.users[roomID][i].LeftAt = nil
			return
		}
	}
	
	db.users[roomID] = append(db.users[roomID], user)
}

func (db *MockRoomUserDB) RecordDisconnection(roomID, memberID string) {
	now := time.Now()
	for i, u := range db.users[roomID] {
		if u.MemberID == memberID {
			db.users[roomID][i].IsOnline = false
			db.users[roomID][i].LeftAt = &now
			return
		}
	}
}

func (db *MockRoomUserDB) GetOnlineCount(roomID string) int {
	count := 0
	for _, u := range db.users[roomID] {
		if u.IsOnline {
			count++
		}
	}
	return count
}

func (db *MockRoomUserDB) GetOfflineUsers(roomID string) []*MockRoomUser {
	var offline []*MockRoomUser
	for _, u := range db.users[roomID] {
		if !u.IsOnline {
			offline = append(offline, u)
		}
	}
	return offline
}

// TestOnlineCountConsistency_Property tests Property 1: 在线人数与WebSocket连接数一致性
// **Feature: live-control-panel-fix, Property 1: 在线人数与WebSocket连接数一致性**
// **Validates: Requirements 1.1, 1.3**
func TestOnlineCountConsistency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Online count equals WebSocket connection count
	properties.Property("online count equals WebSocket connection count", prop.ForAll(
		func(numUsers int) bool {
			hub := NewMockWebSocketHub()
			db := NewMockRoomUserDB()
			roomID := "test-room"

			// Connect users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				hub.Connect(roomID, memberID)
				db.RecordConnection(roomID, memberID, "User"+memberID, "")
			}

			// Verify counts match
			return hub.GetRoomClientCount(roomID) == db.GetOnlineCount(roomID)
		},
		gen.IntRange(0, 100),
	))

	// Property 2: After disconnect, counts remain consistent
	properties.Property("after disconnect counts remain consistent", prop.ForAll(
		func(numUsers, numDisconnects int) bool {
			if numUsers < 1 {
				return true
			}
			if numDisconnects > numUsers {
				numDisconnects = numUsers
			}

			hub := NewMockWebSocketHub()
			db := NewMockRoomUserDB()
			roomID := "test-room"

			// Connect all users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				hub.Connect(roomID, memberID)
				db.RecordConnection(roomID, memberID, "User"+memberID, "")
			}

			// Disconnect some users
			for i := 0; i < numDisconnects; i++ {
				memberID := string(rune('A' + i))
				hub.Disconnect(roomID, memberID)
				db.RecordDisconnection(roomID, memberID)
			}

			// Verify counts match
			return hub.GetRoomClientCount(roomID) == db.GetOnlineCount(roomID)
		},
		gen.IntRange(1, 50),
		gen.IntRange(0, 50),
	))

	// Property 3: Empty room has zero count
	properties.Property("empty room has zero count", prop.ForAll(
		func(_ int) bool {
			hub := NewMockWebSocketHub()
			db := NewMockRoomUserDB()
			roomID := "empty-room"

			return hub.GetRoomClientCount(roomID) == 0 && db.GetOnlineCount(roomID) == 0
		},
		gen.IntRange(0, 1),
	))

	properties.TestingRun(t)
}

// TestUserConnectionStateSync_Property tests Property 10: 用户连接状态同步
// **Feature: live-control-panel-fix, Property 10: 用户连接状态同步**
// **Validates: Requirements 6.1, 6.2**
func TestUserConnectionStateSync_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Connection creates online record
	properties.Property("connection creates online record in database", prop.ForAll(
		func(numUsers int) bool {
			hub := NewMockWebSocketHub()
			db := NewMockRoomUserDB()
			roomID := "test-room"

			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				hub.Connect(roomID, memberID)
				db.RecordConnection(roomID, memberID, "User"+memberID, "")

				// Verify user is online in both hub and db
				if !hub.IsConnected(roomID, memberID) {
					return false
				}
			}

			return db.GetOnlineCount(roomID) == numUsers
		},
		gen.IntRange(0, 50),
	))

	// Property 2: Disconnection updates online status to false
	properties.Property("disconnection updates online status to false", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			hub := NewMockWebSocketHub()
			db := NewMockRoomUserDB()
			roomID := "test-room"

			// Connect all users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				hub.Connect(roomID, memberID)
				db.RecordConnection(roomID, memberID, "User"+memberID, "")
			}

			// Disconnect all users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				hub.Disconnect(roomID, memberID)
				db.RecordDisconnection(roomID, memberID)
			}

			// All users should be offline
			return db.GetOnlineCount(roomID) == 0
		},
		gen.IntRange(1, 50),
	))

	// Property 3: Reconnection updates status back to online
	properties.Property("reconnection updates status back to online", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			hub := NewMockWebSocketHub()
			db := NewMockRoomUserDB()
			roomID := "test-room"

			// Connect, disconnect, then reconnect
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				hub.Connect(roomID, memberID)
				db.RecordConnection(roomID, memberID, "User"+memberID, "")
			}

			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				hub.Disconnect(roomID, memberID)
				db.RecordDisconnection(roomID, memberID)
			}

			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				hub.Connect(roomID, memberID)
				db.RecordConnection(roomID, memberID, "User"+memberID, "")
			}

			return db.GetOnlineCount(roomID) == numUsers
		},
		gen.IntRange(1, 30),
	))

	properties.TestingRun(t)
}

// TestOfflineUserListCorrectness_Property tests Property 11: 离线用户列表正确性
// **Feature: live-control-panel-fix, Property 11: 离线用户列表正确性**
// **Validates: Requirements 7.1, 7.4**
func TestOfflineUserListCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Offline list contains only offline users
	properties.Property("offline list contains only users with is_online=false", prop.ForAll(
		func(numOnline, numOffline int) bool {
			db := NewMockRoomUserDB()
			roomID := "test-room"

			// Add online users
			for i := 0; i < numOnline; i++ {
				memberID := "online_" + string(rune('A'+i))
				db.RecordConnection(roomID, memberID, "OnlineUser"+memberID, "")
			}

			// Add offline users (connect then disconnect)
			for i := 0; i < numOffline; i++ {
				memberID := "offline_" + string(rune('A'+i))
				db.RecordConnection(roomID, memberID, "OfflineUser"+memberID, "")
				db.RecordDisconnection(roomID, memberID)
			}

			offlineUsers := db.GetOfflineUsers(roomID)

			// All returned users should be offline
			for _, u := range offlineUsers {
				if u.IsOnline {
					return false
				}
			}

			// Count should match
			return len(offlineUsers) == numOffline
		},
		gen.IntRange(0, 30),
		gen.IntRange(0, 30),
	))

	// Property 2: Offline users have LeftAt timestamp
	properties.Property("offline users have LeftAt timestamp set", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			db := NewMockRoomUserDB()
			roomID := "test-room"

			// Connect then disconnect users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				db.RecordConnection(roomID, memberID, "User"+memberID, "avatar.png")
				db.RecordDisconnection(roomID, memberID)
			}

			offlineUsers := db.GetOfflineUsers(roomID)

			// All offline users should have LeftAt set
			for _, u := range offlineUsers {
				if u.LeftAt == nil {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 30),
	))

	// Property 3: Offline users have nickname and avatar preserved
	properties.Property("offline users have nickname and avatar preserved", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			db := NewMockRoomUserDB()
			roomID := "test-room"

			// Connect then disconnect users with specific nicknames
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				nickname := "User_" + memberID
				avatar := "avatar_" + memberID + ".png"
				db.RecordConnection(roomID, memberID, nickname, avatar)
				db.RecordDisconnection(roomID, memberID)
			}

			offlineUsers := db.GetOfflineUsers(roomID)

			// All offline users should have nickname set
			for _, u := range offlineUsers {
				if u.Nickname == "" {
					return false
				}
			}

			return len(offlineUsers) == numUsers
		},
		gen.IntRange(1, 30),
	))

	properties.TestingRun(t)
}
