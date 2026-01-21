package service

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: live-control-panel-fix, Property 12: 禁言功能完整性**
// **Feature: live-control-panel-fix, Property 13: 拉黑功能完整性**
// **Validates: Requirements 8.1, 8.4, 8.6, 8.8, 9.1, 9.2, 9.3, 9.5**

// MockUserMuteRecord represents a mute record for testing
type MockUserMuteRecord struct {
	ID           string
	TenantID     string
	MemberID     string
	DurationType string // '10min', '30min', '1hour', '24hour', 'permanent'
	MutedAt      time.Time
	ExpiresAt    *time.Time
	Reason       string
}

// MockUserBanRecord represents a ban record for testing
type MockUserBanRecord struct {
	ID       string
	TenantID string
	MemberID string
	BannedAt time.Time
	Reason   string
}

// MockGlobalUserStatusService simulates global user status service for testing
type MockGlobalUserStatusService struct {
	muteRecords map[string]map[string]*MockUserMuteRecord // tenantID -> memberID -> record
	banRecords  map[string]map[string]*MockUserBanRecord  // tenantID -> memberID -> record
	connections map[string]map[string]bool                // tenantID -> memberID -> connected
}

func NewMockGlobalUserStatusService() *MockGlobalUserStatusService {
	return &MockGlobalUserStatusService{
		muteRecords: make(map[string]map[string]*MockUserMuteRecord),
		banRecords:  make(map[string]map[string]*MockUserBanRecord),
		connections: make(map[string]map[string]bool),
	}
}

// Connect simulates user connection
func (s *MockGlobalUserStatusService) Connect(tenantID, memberID string) {
	if s.connections[tenantID] == nil {
		s.connections[tenantID] = make(map[string]bool)
	}
	s.connections[tenantID][memberID] = true
}

// Disconnect simulates user disconnection
func (s *MockGlobalUserStatusService) Disconnect(tenantID, memberID string) {
	if s.connections[tenantID] != nil {
		delete(s.connections[tenantID], memberID)
	}
}

// IsConnected checks if user is connected
func (s *MockGlobalUserStatusService) IsConnected(tenantID, memberID string) bool {
	if s.connections[tenantID] == nil {
		return false
	}
	return s.connections[tenantID][memberID]
}

// GlobalMuteUser mutes a user globally
// Requirements 8.1, 8.2: Global mute with duration options
func (s *MockGlobalUserStatusService) GlobalMuteUser(tenantID, memberID, durationType, reason string) *MockUserMuteRecord {
	if s.muteRecords[tenantID] == nil {
		s.muteRecords[tenantID] = make(map[string]*MockUserMuteRecord)
	}

	now := time.Now()
	var expiresAt *time.Time

	switch durationType {
	case "10min":
		t := now.Add(10 * time.Minute)
		expiresAt = &t
	case "30min":
		t := now.Add(30 * time.Minute)
		expiresAt = &t
	case "1hour":
		t := now.Add(1 * time.Hour)
		expiresAt = &t
	case "24hour":
		t := now.Add(24 * time.Hour)
		expiresAt = &t
	case "permanent":
		expiresAt = nil
	}

	record := &MockUserMuteRecord{
		ID:           memberID + "_mute",
		TenantID:     tenantID,
		MemberID:     memberID,
		DurationType: durationType,
		MutedAt:      now,
		ExpiresAt:    expiresAt,
		Reason:       reason,
	}

	s.muteRecords[tenantID][memberID] = record
	return record
}

// GlobalUnmuteUser unmutes a user
// Requirements 8.8: Unmute user
func (s *MockGlobalUserStatusService) GlobalUnmuteUser(tenantID, memberID string) {
	if s.muteRecords[tenantID] != nil {
		delete(s.muteRecords[tenantID], memberID)
	}
}

// IsUserGloballyMuted checks if user is muted (and not expired)
// Requirements 8.4: Check mute status
func (s *MockGlobalUserStatusService) IsUserGloballyMuted(tenantID, memberID string) (bool, *MockUserMuteRecord) {
	if s.muteRecords[tenantID] == nil {
		return false, nil
	}

	record := s.muteRecords[tenantID][memberID]
	if record == nil {
		return false, nil
	}

	// Check expiration
	if record.ExpiresAt != nil && time.Now().After(*record.ExpiresAt) {
		// Expired, auto-remove
		delete(s.muteRecords[tenantID], memberID)
		return false, nil
	}

	return true, record
}

// CanUserSendMessage checks if user can send message
// Requirements 8.4: Muted users cannot send danmaku
func (s *MockGlobalUserStatusService) CanUserSendMessage(tenantID, memberID string) (bool, string) {
	muted, record := s.IsUserGloballyMuted(tenantID, memberID)
	if muted && record != nil {
		if record.ExpiresAt == nil {
			return false, "您已被永久禁言"
		}
		return false, "您已被禁言"
	}
	return true, ""
}

// GlobalBanUser bans a user globally
// Requirements 9.1, 9.2: Global ban and kick from all rooms
func (s *MockGlobalUserStatusService) GlobalBanUser(tenantID, memberID, reason string) *MockUserBanRecord {
	if s.banRecords[tenantID] == nil {
		s.banRecords[tenantID] = make(map[string]*MockUserBanRecord)
	}

	record := &MockUserBanRecord{
		ID:       memberID + "_ban",
		TenantID: tenantID,
		MemberID: memberID,
		BannedAt: time.Now(),
		Reason:   reason,
	}

	s.banRecords[tenantID][memberID] = record

	// Requirements 9.2: Kick user from all rooms
	s.Disconnect(tenantID, memberID)

	return record
}

// GlobalUnbanUser unbans a user
// Requirements 9.5: Unban user
func (s *MockGlobalUserStatusService) GlobalUnbanUser(tenantID, memberID string) {
	if s.banRecords[tenantID] != nil {
		delete(s.banRecords[tenantID], memberID)
	}
}

// IsUserGloballyBanned checks if user is banned
// Requirements 9.3: Check ban status
func (s *MockGlobalUserStatusService) IsUserGloballyBanned(tenantID, memberID string) bool {
	if s.banRecords[tenantID] == nil {
		return false
	}
	return s.banRecords[tenantID][memberID] != nil
}

// CanUserConnect checks if user can connect
// Requirements 9.3: Banned users cannot enter any live room
func (s *MockGlobalUserStatusService) CanUserConnect(tenantID, memberID string) (bool, string) {
	if s.IsUserGloballyBanned(tenantID, memberID) {
		return false, "多次尝试连接失败"
	}
	return true, ""
}

// ListGlobalMutedUsers lists all muted users
func (s *MockGlobalUserStatusService) ListGlobalMutedUsers(tenantID string) []*MockUserMuteRecord {
	var records []*MockUserMuteRecord
	if s.muteRecords[tenantID] != nil {
		for _, r := range s.muteRecords[tenantID] {
			// Skip expired records
			if r.ExpiresAt != nil && time.Now().After(*r.ExpiresAt) {
				continue
			}
			records = append(records, r)
		}
	}
	return records
}

// ListGlobalBannedUsers lists all banned users
func (s *MockGlobalUserStatusService) ListGlobalBannedUsers(tenantID string) []*MockUserBanRecord {
	var records []*MockUserBanRecord
	if s.banRecords[tenantID] != nil {
		for _, r := range s.banRecords[tenantID] {
			records = append(records, r)
		}
	}
	return records
}

// TestMuteFunctionCompleteness_Property tests Property 12: 禁言功能完整性
// **Feature: live-control-panel-fix, Property 12: 禁言功能完整性**
// **Validates: Requirements 8.1, 8.4, 8.6, 8.8**
func TestMuteFunctionCompleteness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Muted user cannot send message
	properties.Property("muted user cannot send message", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Mute users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalMuteUser(tenantID, memberID, "permanent", "test")
			}

			// Verify all muted users cannot send message
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				canSend, _ := svc.CanUserSendMessage(tenantID, memberID)
				if canSend {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 30),
	))

	// Property 2: Unmuted user can send message
	properties.Property("unmuted user can send message", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Mute then unmute users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalMuteUser(tenantID, memberID, "permanent", "test")
				svc.GlobalUnmuteUser(tenantID, memberID)
			}

			// Verify all users can send message
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				canSend, _ := svc.CanUserSendMessage(tenantID, memberID)
				if !canSend {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 30),
	))

	// Property 3: Mute record exists after muting
	properties.Property("mute record exists after muting", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Mute users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalMuteUser(tenantID, memberID, "permanent", "test")
			}

			// Verify records exist
			records := svc.ListGlobalMutedUsers(tenantID)
			return len(records) == numUsers
		},
		gen.IntRange(1, 30),
	))

	// Property 4: Mute record deleted after unmuting
	properties.Property("mute record deleted after unmuting", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Mute then unmute users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalMuteUser(tenantID, memberID, "permanent", "test")
			}

			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalUnmuteUser(tenantID, memberID)
			}

			// Verify no records exist
			records := svc.ListGlobalMutedUsers(tenantID)
			return len(records) == 0
		},
		gen.IntRange(1, 30),
	))

	// Property 5: Duration types are correctly set
	properties.Property("duration types are correctly set", prop.ForAll(
		func(durationIdx int) bool {
			durationTypes := []string{"10min", "30min", "1hour", "24hour", "permanent"}
			durationType := durationTypes[durationIdx%len(durationTypes)]

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"
			memberID := "test-user"

			record := svc.GlobalMuteUser(tenantID, memberID, durationType, "test")

			// Verify duration type
			if record.DurationType != durationType {
				return false
			}

			// Verify expiration
			if durationType == "permanent" {
				return record.ExpiresAt == nil
			}
			return record.ExpiresAt != nil
		},
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}

// TestBanFunctionCompleteness_Property tests Property 13: 拉黑功能完整性
// **Feature: live-control-panel-fix, Property 13: 拉黑功能完整性**
// **Validates: Requirements 9.1, 9.2, 9.3, 9.5**
func TestBanFunctionCompleteness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Banned user cannot connect
	properties.Property("banned user cannot connect", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Ban users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalBanUser(tenantID, memberID, "test")
			}

			// Verify all banned users cannot connect
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				canConnect, _ := svc.CanUserConnect(tenantID, memberID)
				if canConnect {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 30),
	))

	// Property 2: Unbanned user can connect
	properties.Property("unbanned user can connect", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Ban then unban users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalBanUser(tenantID, memberID, "test")
				svc.GlobalUnbanUser(tenantID, memberID)
			}

			// Verify all users can connect
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				canConnect, _ := svc.CanUserConnect(tenantID, memberID)
				if !canConnect {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 30),
	))

	// Property 3: Banning kicks user from all rooms
	properties.Property("banning kicks user from all rooms", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Connect users first
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.Connect(tenantID, memberID)
			}

			// Verify all connected
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				if !svc.IsConnected(tenantID, memberID) {
					return false
				}
			}

			// Ban users (should disconnect)
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalBanUser(tenantID, memberID, "test")
			}

			// Verify all disconnected
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				if svc.IsConnected(tenantID, memberID) {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 30),
	))

	// Property 4: Ban record exists after banning
	properties.Property("ban record exists after banning", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Ban users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalBanUser(tenantID, memberID, "test")
			}

			// Verify records exist
			records := svc.ListGlobalBannedUsers(tenantID)
			return len(records) == numUsers
		},
		gen.IntRange(1, 30),
	))

	// Property 5: Ban record deleted after unbanning
	properties.Property("ban record deleted after unbanning", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Ban then unban users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalBanUser(tenantID, memberID, "test")
			}

			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalUnbanUser(tenantID, memberID)
			}

			// Verify no records exist
			records := svc.ListGlobalBannedUsers(tenantID)
			return len(records) == 0
		},
		gen.IntRange(1, 30),
	))

	// Property 6: Banned user returns correct error message
	properties.Property("banned user returns correct error message", prop.ForAll(
		func(numUsers int) bool {
			if numUsers < 1 {
				return true
			}

			svc := NewMockGlobalUserStatusService()
			tenantID := "test-tenant"

			// Ban users
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				svc.GlobalBanUser(tenantID, memberID, "test")
			}

			// Verify error message
			for i := 0; i < numUsers; i++ {
				memberID := string(rune('A' + i))
				_, msg := svc.CanUserConnect(tenantID, memberID)
				if msg != "多次尝试连接失败" {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 30),
	))

	properties.TestingRun(t)
}
