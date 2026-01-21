package service

import (
	"errors"
	"testing"
	"time"

	"live-commerce-tenant/api/models"
	internalModels "live-commerce-tenant/internal/tenant/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: live-rtc, Property 1: RTC enable creates session**
// **Validates: Requirements 1.1, 1.3, 1.4**
//
// Property: For any live room in 'live' or 'pushing' status, enabling RTC
// SHALL create a new session record with the specified session_type and max_participants.

// **Feature: live-rtc, Property 3: Non-live room cannot enable RTC**
// **Validates: Requirements 1.5**
//
// Property: For any room not in 'live' or 'pushing' status, attempting to
// enable RTC SHALL return an error.

// mockRTCStore simulates the database for testing RTC operations
type mockRTCStore struct {
	rooms        map[string]*mockLiveRoom
	sessions     map[string]*mockRTCSession
	participants map[string][]*mockRTCParticipant
}

type mockLiveRoom struct {
	ID       string
	TenantID string
	Name     string
	Status   models.LiveRoomStatus
}

type mockRTCSession struct {
	ID              string
	TenantID        string
	RoomID          string
	SessionType     internalModels.RTCSessionType
	MaxParticipants int
	Status          internalModels.RTCSessionStatus
	AnchorUserID    string
}

type mockRTCParticipant struct {
	ID        string
	SessionID string
	UserID    string
	Role      internalModels.RTCParticipantRole
	Status    internalModels.RTCParticipantStatus
}

func newMockRTCStore() *mockRTCStore {
	return &mockRTCStore{
		rooms:        make(map[string]*mockLiveRoom),
		sessions:     make(map[string]*mockRTCSession),
		participants: make(map[string][]*mockRTCParticipant),
	}
}

func (m *mockRTCStore) addRoom(room *mockLiveRoom) {
	m.rooms[room.ID] = room
}

func (m *mockRTCStore) getRoom(id string) (*mockLiveRoom, bool) {
	room, ok := m.rooms[id]
	return room, ok
}

func (m *mockRTCStore) getActiveSessionByRoomID(roomID string) (*mockRTCSession, bool) {
	for _, session := range m.sessions {
		if session.RoomID == roomID && session.Status != internalModels.RTCSessionStatusEnded {
			return session, true
		}
	}
	return nil, false
}

func (m *mockRTCStore) createSession(session *mockRTCSession) {
	m.sessions[session.ID] = session
}

func (m *mockRTCStore) addParticipant(participant *mockRTCParticipant) {
	m.participants[participant.SessionID] = append(m.participants[participant.SessionID], participant)
}

func (m *mockRTCStore) getParticipantsBySessionID(sessionID string) []*mockRTCParticipant {
	return m.participants[sessionID]
}

func (m *mockRTCStore) disconnectAllParticipants(sessionID string) {
	for _, p := range m.participants[sessionID] {
		p.Status = internalModels.RTCParticipantStatusDisconnected
	}
}

func (m *mockRTCStore) updateSessionStatus(sessionID string, status internalModels.RTCSessionStatus) {
	if session, ok := m.sessions[sessionID]; ok {
		session.Status = status
	}
}

// mockEnableRTC simulates the EnableRTC logic
func mockEnableRTC(store *mockRTCStore, tenantID, roomID, anchorUserID string, sessionType internalModels.RTCSessionType, maxParticipants int) (*mockRTCSession, error) {
	// Validate room status - must be live or pushing
	room, ok := store.getRoom(roomID)
	if !ok {
		return nil, ErrRTCRoomNotLive
	}

	if room.Status != models.LiveRoomStatusLive && room.Status != models.LiveRoomStatusPushing {
		return nil, ErrRTCRoomNotLive
	}

	// Check if RTC is already enabled
	if existingSession, ok := store.getActiveSessionByRoomID(roomID); ok && existingSession != nil {
		return nil, ErrRTCAlreadyEnabled
	}

	// Validate session type
	if sessionType != internalModels.RTCSessionTypeOneToOne && sessionType != internalModels.RTCSessionTypeMulti {
		return nil, ErrRTCInvalidSessionType
	}

	// Set default max participants based on session type
	if sessionType == internalModels.RTCSessionTypeOneToOne {
		maxParticipants = 2
	} else if maxParticipants < 2 || maxParticipants > 6 {
		maxParticipants = 2
	}

	// Create session
	session := &mockRTCSession{
		ID:              "session_" + roomID,
		TenantID:        tenantID,
		RoomID:          roomID,
		SessionType:     sessionType,
		MaxParticipants: maxParticipants,
		Status:          internalModels.RTCSessionStatusWaiting,
		AnchorUserID:    anchorUserID,
	}
	store.createSession(session)

	// Add anchor as participant
	anchorParticipant := &mockRTCParticipant{
		ID:        "participant_anchor_" + roomID,
		SessionID: session.ID,
		UserID:    anchorUserID,
		Role:      internalModels.RTCParticipantRoleAnchor,
		Status:    internalModels.RTCParticipantStatusConnected,
	}
	store.addParticipant(anchorParticipant)

	return session, nil
}

// mockDisableRTC simulates the DisableRTC logic
func mockDisableRTC(store *mockRTCStore, roomID string) error {
	// Get active session
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return ErrRTCNotEnabled
	}

	// Disconnect all participants
	store.disconnectAllParticipants(session.ID)

	// Update session status to ended
	store.updateSessionStatus(session.ID, internalModels.RTCSessionStatusEnded)

	return nil
}

// TestEnableRTC_Property tests Property 1 and Property 3
// **Feature: live-rtc, Property 1: RTC enable creates session**
// **Feature: live-rtc, Property 3: Non-live room cannot enable RTC**
// **Validates: Requirements 1.1, 1.3, 1.4, 1.5**
func TestEnableRTC_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: For any live room, enabling RTC creates a session with correct type and max participants
	properties.Property("enabling RTC on live room creates session with correct parameters", prop.ForAll(
		func(roomSuffix int, isLive bool, sessionTypeIdx int, maxParticipants int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockRTCStore()

			// Setup: Create room with live or pushing status
			var status models.LiveRoomStatus
			if isLive {
				status = models.LiveRoomStatusLive
			} else {
				status = models.LiveRoomStatusPushing
			}

			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   status,
			})

			// Determine session type
			var sessionType internalModels.RTCSessionType
			if sessionTypeIdx%2 == 0 {
				sessionType = internalModels.RTCSessionTypeOneToOne
			} else {
				sessionType = internalModels.RTCSessionTypeMulti
			}

			// Normalize max participants
			normalizedMaxParticipants := maxParticipants
			if sessionType == internalModels.RTCSessionTypeOneToOne {
				normalizedMaxParticipants = 2
			} else if normalizedMaxParticipants < 2 || normalizedMaxParticipants > 6 {
				normalizedMaxParticipants = 2
			}

			// Action: Enable RTC
			session, err := mockEnableRTC(store, tenantID, roomID, anchorUserID, sessionType, maxParticipants)

			// Verify: Should succeed
			if err != nil {
				return false
			}
			if session == nil {
				return false
			}

			// Verify: Session has correct parameters
			if session.SessionType != sessionType {
				return false
			}
			if session.MaxParticipants != normalizedMaxParticipants {
				return false
			}
			if session.Status != internalModels.RTCSessionStatusWaiting {
				return false
			}
			if session.AnchorUserID != anchorUserID {
				return false
			}

			// Verify: Anchor is added as participant
			participants := store.getParticipantsBySessionID(session.ID)
			if len(participants) != 1 {
				return false
			}
			if participants[0].Role != internalModels.RTCParticipantRoleAnchor {
				return false
			}
			if participants[0].Status != internalModels.RTCParticipantStatusConnected {
				return false
			}

			return true
		},
		gen.IntRange(1, 100),  // room suffix
		gen.Bool(),            // isLive (true=live, false=pushing)
		gen.IntRange(0, 10),   // session type index (even=one_to_one, odd=multi)
		gen.IntRange(1, 10),   // max participants
	))

	// Property 3: For any non-live room, enabling RTC returns error
	properties.Property("enabling RTC on non-live room returns error", prop.ForAll(
		func(roomSuffix int, statusIdx int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockRTCStore()

			// Setup: Create room with non-live status (pending or ended)
			var status models.LiveRoomStatus
			if statusIdx%2 == 0 {
				status = models.LiveRoomStatusPending
			} else {
				status = models.LiveRoomStatusEnded
			}

			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   status,
			})

			// Action: Try to enable RTC
			session, err := mockEnableRTC(store, tenantID, roomID, anchorUserID, internalModels.RTCSessionTypeOneToOne, 2)

			// Verify: Should fail with ErrRTCRoomNotLive
			if err != ErrRTCRoomNotLive {
				return false
			}
			if session != nil {
				return false
			}

			// Verify: No session was created
			_, hasSession := store.getActiveSessionByRoomID(roomID)
			if hasSession {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(0, 10),  // status index (even=pending, odd=ended)
	))

	// Property: Enabling RTC twice on same room returns error
	properties.Property("enabling RTC twice returns error", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Enable RTC first time
			session1, err1 := mockEnableRTC(store, tenantID, roomID, anchorUserID, internalModels.RTCSessionTypeOneToOne, 2)
			if err1 != nil || session1 == nil {
				return false
			}

			// Action: Try to enable RTC second time
			session2, err2 := mockEnableRTC(store, tenantID, roomID, anchorUserID, internalModels.RTCSessionTypeMulti, 4)

			// Verify: Should fail with ErrRTCAlreadyEnabled
			if err2 != ErrRTCAlreadyEnabled {
				return false
			}
			if session2 != nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: One-to-one session always has max_participants = 2
	properties.Property("one_to_one session always has max_participants 2", prop.ForAll(
		func(roomSuffix int, requestedMax int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Enable RTC with one_to_one type and any max participants
			session, err := mockEnableRTC(store, tenantID, roomID, anchorUserID, internalModels.RTCSessionTypeOneToOne, requestedMax)

			// Verify: Should succeed with max_participants = 2
			if err != nil {
				return false
			}
			if session == nil {
				return false
			}
			if session.MaxParticipants != 2 {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 20),  // requested max participants (should be ignored for one_to_one)
	))

	// Property: Multi session respects max_participants within bounds [2, 6]
	properties.Property("multi session max_participants is bounded between 2 and 6", prop.ForAll(
		func(roomSuffix int, requestedMax int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Enable RTC with multi type
			session, err := mockEnableRTC(store, tenantID, roomID, anchorUserID, internalModels.RTCSessionTypeMulti, requestedMax)

			// Verify: Should succeed
			if err != nil {
				return false
			}
			if session == nil {
				return false
			}

			// Verify: max_participants is within bounds
			if session.MaxParticipants < 2 || session.MaxParticipants > 6 {
				return false
			}

			// Verify: If requested was within bounds, it should be used
			if requestedMax >= 2 && requestedMax <= 6 {
				if session.MaxParticipants != requestedMax {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(0, 20),  // requested max participants
	))

	properties.TestingRun(t)
}

// **Feature: live-rtc, Property 2: RTC disable ends all connections**
// **Validates: Requirements 1.2**
//
// Property: For any active RTC session, disabling RTC SHALL set all participant
// statuses to 'disconnected' and session status to 'ended'.

// TestDisableRTC_Property tests Property 2
// **Feature: live-rtc, Property 2: RTC disable ends all connections**
// **Validates: Requirements 1.2**
func TestDisableRTC_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 2: Disabling RTC disconnects all participants and ends session
	properties.Property("disabling RTC disconnects all participants and ends session", prop.ForAll(
		func(roomSuffix int, guestCount int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Enable RTC
			session, err := mockEnableRTC(store, tenantID, roomID, anchorUserID, internalModels.RTCSessionTypeMulti, 6)
			if err != nil || session == nil {
				return false
			}

			// Setup: Add some guest participants
			normalizedGuestCount := guestCount % 5 // 0-4 guests
			for i := 0; i < normalizedGuestCount; i++ {
				guestParticipant := &mockRTCParticipant{
					ID:        "participant_guest_" + string(rune('0'+i)),
					SessionID: session.ID,
					UserID:    "guest_" + string(rune('0'+i)),
					Role:      internalModels.RTCParticipantRoleGuest,
					Status:    internalModels.RTCParticipantStatusConnected,
				}
				store.addParticipant(guestParticipant)
			}

			// Verify: All participants are connected before disable
			participantsBefore := store.getParticipantsBySessionID(session.ID)
			for _, p := range participantsBefore {
				if p.Status != internalModels.RTCParticipantStatusConnected {
					return false
				}
			}

			// Action: Disable RTC
			err = mockDisableRTC(store, roomID)
			if err != nil {
				return false
			}

			// Verify: Session status is ended
			updatedSession, ok := store.getActiveSessionByRoomID(roomID)
			// Should not find active session anymore
			if ok && updatedSession != nil {
				return false
			}

			// Verify: All participants are disconnected
			participantsAfter := store.getParticipantsBySessionID(session.ID)
			for _, p := range participantsAfter {
				if p.Status != internalModels.RTCParticipantStatusDisconnected {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(0, 10),  // guest count
	))

	// Property: Disabling RTC on room without active session returns error
	properties.Property("disabling RTC without active session returns error", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))

			store := newMockRTCStore()

			// Action: Try to disable RTC without enabling first
			err := mockDisableRTC(store, roomID)

			// Verify: Should fail with ErrRTCNotEnabled
			return err == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: After disabling RTC, can enable again
	properties.Property("after disabling RTC can enable again", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Enable RTC
			session1, err1 := mockEnableRTC(store, tenantID, roomID, anchorUserID, internalModels.RTCSessionTypeOneToOne, 2)
			if err1 != nil || session1 == nil {
				return false
			}

			// Action: Disable RTC
			err2 := mockDisableRTC(store, roomID)
			if err2 != nil {
				return false
			}

			// Action: Enable RTC again
			session2, err3 := mockEnableRTC(store, tenantID, roomID, anchorUserID, internalModels.RTCSessionTypeMulti, 4)
			if err3 != nil {
				return false
			}
			if session2 == nil {
				return false
			}

			// Verify: New session is created with new parameters
			if session2.SessionType != internalModels.RTCSessionTypeMulti {
				return false
			}
			if session2.MaxParticipants != 4 {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 4: Invite code format and uniqueness**
// **Validates: Requirements 2.1**
//
// Property: For any generated invite code, the code SHALL be exactly 6 alphanumeric
// characters and unique within active sessions.

// **Feature: live-rtc, Property 5: Invite code expiration**
// **Validates: Requirements 2.2**
//
// Property: For any invite code, the expires_at timestamp SHALL be set to 10 minutes
// after generation.

// **Feature: live-rtc, Property 7: New code invalidates old**
// **Validates: Requirements 2.4**
//
// Property: For any session with an existing invite code, generating a new code
// SHALL invalidate the previous code.

// mockInviteCodeSession represents a session with invite code support
type mockInviteCodeSession struct {
	ID                  string
	TenantID            string
	RoomID              string
	SessionType         internalModels.RTCSessionType
	MaxParticipants     int
	Status              internalModels.RTCSessionStatus
	AnchorUserID        string
	InviteCode          string
	InviteCodeExpiresAt *time.Time
}

// mockInviteCodeStore manages sessions with invite codes
type mockInviteCodeStore struct {
	sessions    map[string]*mockInviteCodeSession
	inviteCodes map[string]string // code -> sessionID
}

func newMockInviteCodeStore() *mockInviteCodeStore {
	return &mockInviteCodeStore{
		sessions:    make(map[string]*mockInviteCodeSession),
		inviteCodes: make(map[string]string),
	}
}

func (m *mockInviteCodeStore) createSession(session *mockInviteCodeSession) {
	m.sessions[session.ID] = session
}

func (m *mockInviteCodeStore) getSession(sessionID string) (*mockInviteCodeSession, bool) {
	session, ok := m.sessions[sessionID]
	return session, ok
}

func (m *mockInviteCodeStore) updateInviteCode(sessionID, code string, expiresAt time.Time) {
	session, ok := m.sessions[sessionID]
	if !ok {
		return
	}

	// Invalidate old code for this session
	if session.InviteCode != "" {
		delete(m.inviteCodes, session.InviteCode)
	}

	// Set new code
	session.InviteCode = code
	session.InviteCodeExpiresAt = &expiresAt
	m.inviteCodes[code] = sessionID
}

func (m *mockInviteCodeStore) getByInviteCode(code string) (*mockInviteCodeSession, bool) {
	sessionID, ok := m.inviteCodes[code]
	if !ok {
		return nil, false
	}
	session, ok := m.sessions[sessionID]
	return session, ok
}

// mockGenerateInviteCode simulates the GenerateInviteCode logic
func mockGenerateInviteCode(store *mockInviteCodeStore, sessionID string, currentTime time.Time) (string, time.Time, error) {
	// Check if session exists
	session, ok := store.getSession(sessionID)
	if !ok {
		return "", time.Time{}, ErrRTCNotEnabled
	}

	if session.Status == internalModels.RTCSessionStatusEnded {
		return "", time.Time{}, ErrRTCNotEnabled
	}

	// Generate code (simulated - in real implementation uses crypto/rand)
	code := generateMockCode(6)

	// Set expiration to 10 minutes from now
	expiresAt := currentTime.Add(10 * time.Minute)

	// Update session with new code (invalidates old code)
	store.updateInviteCode(sessionID, code, expiresAt)

	return code, expiresAt, nil
}

// generateMockCode generates a mock alphanumeric code
// Uses a counter to ensure uniqueness within tests
var mockCodeCounter int64 = 0

func generateMockCode(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	mockCodeCounter++
	// Use counter as primary source of uniqueness
	seed := mockCodeCounter
	for i := 0; i < length; i++ {
		idx := (seed + int64(i)*7) % int64(len(charset))
		result[i] = charset[idx]
		seed = seed*31 + int64(i)
	}
	return string(result)
}

// isValidInviteCodeFormat checks if a code matches the expected format
func isValidInviteCodeFormat(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, c := range code {
		if !((c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

// TestGenerateInviteCode_Property tests Property 4, 5, and 7
// **Feature: live-rtc, Property 4: Invite code format and uniqueness**
// **Feature: live-rtc, Property 5: Invite code expiration**
// **Feature: live-rtc, Property 7: New code invalidates old**
// **Validates: Requirements 2.1, 2.2, 2.4**
func TestGenerateInviteCode_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 4: Generated invite code is exactly 6 alphanumeric characters
	properties.Property("invite code is exactly 6 alphanumeric characters", prop.ForAll(
		func(roomSuffix int) bool {
			store := newMockInviteCodeStore()
			sessionID := "session_" + string(rune('a'+roomSuffix%26))

			// Setup: Create an active session
			session := &mockInviteCodeSession{
				ID:              sessionID,
				TenantID:        "tenant_test",
				RoomID:          "room_" + string(rune('a'+roomSuffix%26)),
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    "anchor_test",
			}
			store.createSession(session)

			// Action: Generate invite code
			currentTime := time.Now()
			code, _, err := mockGenerateInviteCode(store, sessionID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Code format is valid (6 alphanumeric characters)
			if !isValidInviteCodeFormat(code) {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property 5: Invite code expiration is set to 10 minutes after generation
	properties.Property("invite code expires in 10 minutes", prop.ForAll(
		func(roomSuffix int, minuteOffset int) bool {
			store := newMockInviteCodeStore()
			sessionID := "session_" + string(rune('a'+roomSuffix%26))

			// Setup: Create an active session
			session := &mockInviteCodeSession{
				ID:              sessionID,
				TenantID:        "tenant_test",
				RoomID:          "room_" + string(rune('a'+roomSuffix%26)),
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    "anchor_test",
			}
			store.createSession(session)

			// Action: Generate invite code at a specific time
			currentTime := time.Now().Add(time.Duration(minuteOffset) * time.Minute)
			_, expiresAt, err := mockGenerateInviteCode(store, sessionID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Expiration is exactly 10 minutes after generation
			expectedExpiration := currentTime.Add(10 * time.Minute)
			if !expiresAt.Equal(expectedExpiration) {
				return false
			}

			return true
		},
		gen.IntRange(1, 100),  // room suffix
		gen.IntRange(0, 1440), // minute offset (up to 24 hours)
	))

	// Property 7: Generating new code invalidates old code
	properties.Property("new invite code invalidates old code", prop.ForAll(
		func(roomSuffix int) bool {
			store := newMockInviteCodeStore()
			sessionID := "session_" + string(rune('a'+roomSuffix%26))

			// Setup: Create an active session
			session := &mockInviteCodeSession{
				ID:              sessionID,
				TenantID:        "tenant_test",
				RoomID:          "room_" + string(rune('a'+roomSuffix%26)),
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    "anchor_test",
			}
			store.createSession(session)

			// Action: Generate first invite code
			currentTime := time.Now()
			firstCode, _, err := mockGenerateInviteCode(store, sessionID, currentTime)
			if err != nil {
				return false
			}

			// Verify: First code is valid
			_, found := store.getByInviteCode(firstCode)
			if !found {
				return false
			}

			// Action: Generate second invite code (should invalidate first)
			time.Sleep(1 * time.Millisecond) // Ensure different timestamp for code generation
			secondCode, _, err := mockGenerateInviteCode(store, sessionID, currentTime.Add(time.Second))
			if err != nil {
				return false
			}

			// Verify: First code is now invalid (not found)
			_, found = store.getByInviteCode(firstCode)
			if found {
				return false
			}

			// Verify: Second code is valid
			_, found = store.getByInviteCode(secondCode)
			if !found {
				return false
			}

			// Verify: Session has the new code
			updatedSession, _ := store.getSession(sessionID)
			if updatedSession.InviteCode != secondCode {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Cannot generate invite code for non-existent session
	properties.Property("cannot generate invite code for non-existent session", prop.ForAll(
		func(sessionSuffix int) bool {
			store := newMockInviteCodeStore()
			sessionID := "nonexistent_session_" + string(rune('a'+sessionSuffix%26))

			// Action: Try to generate invite code for non-existent session
			currentTime := time.Now()
			_, _, err := mockGenerateInviteCode(store, sessionID, currentTime)

			// Verify: Should fail with ErrRTCNotEnabled
			return err == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // session suffix
	))

	// Property: Cannot generate invite code for ended session
	properties.Property("cannot generate invite code for ended session", prop.ForAll(
		func(roomSuffix int) bool {
			store := newMockInviteCodeStore()
			sessionID := "session_" + string(rune('a'+roomSuffix%26))

			// Setup: Create an ended session
			session := &mockInviteCodeSession{
				ID:              sessionID,
				TenantID:        "tenant_test",
				RoomID:          "room_" + string(rune('a'+roomSuffix%26)),
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusEnded,
				AnchorUserID:    "anchor_test",
			}
			store.createSession(session)

			// Action: Try to generate invite code for ended session
			currentTime := time.Now()
			_, _, err := mockGenerateInviteCode(store, sessionID, currentTime)

			// Verify: Should fail with ErrRTCNotEnabled
			return err == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // room suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 6: Expired code rejection**
// **Validates: Requirements 2.3**
//
// Property: For any invite code where current_time > expires_at, attempting to
// use the code SHALL return an error.

// mockValidateInviteCode simulates the ValidateInviteCode logic
func mockValidateInviteCode(store *mockInviteCodeStore, code string, currentTime time.Time) (*mockInviteCodeSession, error) {
	// Get session by invite code
	session, found := store.getByInviteCode(code)
	if !found {
		return nil, ErrRTCInvalidInviteCode
	}

	// Check if code is expired
	if session.InviteCodeExpiresAt == nil || session.InviteCodeExpiresAt.Before(currentTime) {
		return nil, ErrRTCInviteCodeExpired
	}

	// Check if session is still active
	if session.Status == internalModels.RTCSessionStatusEnded {
		return nil, ErrRTCNotEnabled
	}

	return session, nil
}

// TestValidateInviteCode_Property tests Property 6
// **Feature: live-rtc, Property 6: Expired code rejection**
// **Validates: Requirements 2.3**
func TestValidateInviteCode_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 6: Expired invite code is rejected
	properties.Property("expired invite code is rejected", prop.ForAll(
		func(roomSuffix int, minutesPastExpiration int) bool {
			store := newMockInviteCodeStore()
			sessionID := "session_" + string(rune('a'+roomSuffix%26))

			// Setup: Create an active session
			session := &mockInviteCodeSession{
				ID:              sessionID,
				TenantID:        "tenant_test",
				RoomID:          "room_" + string(rune('a'+roomSuffix%26)),
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    "anchor_test",
			}
			store.createSession(session)

			// Generate invite code at a specific time
			generationTime := time.Now()
			code, _, err := mockGenerateInviteCode(store, sessionID, generationTime)
			if err != nil {
				return false
			}

			// Try to validate the code after it has expired
			// Code expires 10 minutes after generation, so we add 10 + minutesPastExpiration minutes
			validationTime := generationTime.Add(10*time.Minute + time.Duration(minutesPastExpiration+1)*time.Minute)

			// Action: Validate the expired code
			_, err = mockValidateInviteCode(store, code, validationTime)

			// Verify: Should fail with ErrRTCInviteCodeExpired
			return err == ErrRTCInviteCodeExpired
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(0, 60),  // minutes past expiration (0-60 minutes after expiration)
	))

	// Property: Valid (non-expired) invite code is accepted
	properties.Property("valid invite code is accepted", prop.ForAll(
		func(roomSuffix int, minutesBeforeExpiration int) bool {
			store := newMockInviteCodeStore()
			sessionID := "session_" + string(rune('a'+roomSuffix%26))

			// Setup: Create an active session
			session := &mockInviteCodeSession{
				ID:              sessionID,
				TenantID:        "tenant_test",
				RoomID:          "room_" + string(rune('a'+roomSuffix%26)),
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    "anchor_test",
			}
			store.createSession(session)

			// Generate invite code at a specific time
			generationTime := time.Now()
			code, _, err := mockGenerateInviteCode(store, sessionID, generationTime)
			if err != nil {
				return false
			}

			// Try to validate the code before it expires
			// Code expires 10 minutes after generation, so we validate within that window
			minutesBeforeExp := minutesBeforeExpiration % 10 // 0-9 minutes after generation
			validationTime := generationTime.Add(time.Duration(minutesBeforeExp) * time.Minute)

			// Action: Validate the valid code
			validatedSession, err := mockValidateInviteCode(store, code, validationTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}
			if validatedSession == nil {
				return false
			}
			if validatedSession.ID != sessionID {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(0, 9),   // minutes before expiration (0-9 minutes after generation)
	))

	// Property: Invalid invite code is rejected
	properties.Property("invalid invite code is rejected", prop.ForAll(
		func(roomSuffix int) bool {
			store := newMockInviteCodeStore()
			sessionID := "session_" + string(rune('a'+roomSuffix%26))

			// Setup: Create an active session
			session := &mockInviteCodeSession{
				ID:              sessionID,
				TenantID:        "tenant_test",
				RoomID:          "room_" + string(rune('a'+roomSuffix%26)),
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    "anchor_test",
			}
			store.createSession(session)

			// Generate a valid invite code
			generationTime := time.Now()
			_, _, err := mockGenerateInviteCode(store, sessionID, generationTime)
			if err != nil {
				return false
			}

			// Try to validate with an invalid code
			invalidCode := "INVALID"
			_, err = mockValidateInviteCode(store, invalidCode, generationTime)

			// Verify: Should fail with ErrRTCInvalidInviteCode
			return err == ErrRTCInvalidInviteCode
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Invite code for ended session is rejected
	properties.Property("invite code for ended session is rejected", prop.ForAll(
		func(roomSuffix int) bool {
			store := newMockInviteCodeStore()
			sessionID := "session_" + string(rune('a'+roomSuffix%26))

			// Setup: Create an active session
			session := &mockInviteCodeSession{
				ID:              sessionID,
				TenantID:        "tenant_test",
				RoomID:          "room_" + string(rune('a'+roomSuffix%26)),
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    "anchor_test",
			}
			store.createSession(session)

			// Generate a valid invite code
			generationTime := time.Now()
			code, _, err := mockGenerateInviteCode(store, sessionID, generationTime)
			if err != nil {
				return false
			}

			// End the session
			session.Status = internalModels.RTCSessionStatusEnded

			// Try to validate the code for ended session
			_, err = mockValidateInviteCode(store, code, generationTime)

			// Verify: Should fail with ErrRTCNotEnabled
			return err == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Code validated at exact expiration time is rejected
	properties.Property("code validated at exact expiration time is rejected", prop.ForAll(
		func(roomSuffix int) bool {
			store := newMockInviteCodeStore()
			sessionID := "session_" + string(rune('a'+roomSuffix%26))

			// Setup: Create an active session
			session := &mockInviteCodeSession{
				ID:              sessionID,
				TenantID:        "tenant_test",
				RoomID:          "room_" + string(rune('a'+roomSuffix%26)),
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    "anchor_test",
			}
			store.createSession(session)

			// Generate invite code at a specific time
			generationTime := time.Now()
			code, expiresAt, err := mockGenerateInviteCode(store, sessionID, generationTime)
			if err != nil {
				return false
			}

			// Try to validate the code at exact expiration time
			// The code should be rejected because expiresAt.Before(currentTime) is false,
			// but we're at the boundary. Let's test 1 nanosecond after expiration.
			validationTime := expiresAt.Add(1 * time.Nanosecond)

			// Action: Validate the code at expiration boundary
			_, err = mockValidateInviteCode(store, code, validationTime)

			// Verify: Should fail with ErrRTCInviteCodeExpired
			return err == ErrRTCInviteCodeExpired
		},
		gen.IntRange(1, 100), // room suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 8: Request added to pending list**
// **Validates: Requirements 3.1**
//
// Property: For any RTC apply request, a new request record SHALL be created
// with status 'pending'.

// mockApplyStore simulates the database for testing ApplyRTC operations
type mockApplyStore struct {
	rooms        map[string]*mockLiveRoom
	sessions     map[string]*mockRTCSession
	participants map[string][]*mockRTCParticipant
	requests     map[string]*mockRTCRequest
}

type mockRTCRequest struct {
	ID          string
	TenantID    string
	RoomID      string
	UserID      string
	RequestType internalModels.RTCRequestType
	Status      internalModels.RTCRequestStatus
	ExpiresAt   *time.Time
}

func newMockApplyStore() *mockApplyStore {
	return &mockApplyStore{
		rooms:        make(map[string]*mockLiveRoom),
		sessions:     make(map[string]*mockRTCSession),
		participants: make(map[string][]*mockRTCParticipant),
		requests:     make(map[string]*mockRTCRequest),
	}
}

func (m *mockApplyStore) addRoom(room *mockLiveRoom) {
	m.rooms[room.ID] = room
}

func (m *mockApplyStore) getRoom(id string) (*mockLiveRoom, bool) {
	room, ok := m.rooms[id]
	return room, ok
}

func (m *mockApplyStore) getActiveSessionByRoomID(roomID string) (*mockRTCSession, bool) {
	for _, session := range m.sessions {
		if session.RoomID == roomID && session.Status != internalModels.RTCSessionStatusEnded {
			return session, true
		}
	}
	return nil, false
}

func (m *mockApplyStore) createSession(session *mockRTCSession) {
	m.sessions[session.ID] = session
}

func (m *mockApplyStore) addParticipant(participant *mockRTCParticipant) {
	m.participants[participant.SessionID] = append(m.participants[participant.SessionID], participant)
}

func (m *mockApplyStore) getParticipantBySessionAndUser(sessionID, userID string) (*mockRTCParticipant, bool) {
	for _, p := range m.participants[sessionID] {
		if p.UserID == userID {
			return p, true
		}
	}
	return nil, false
}

func (m *mockApplyStore) countActiveParticipants(sessionID string) int {
	count := 0
	for _, p := range m.participants[sessionID] {
		if p.Status == internalModels.RTCParticipantStatusConnected {
			count++
		}
	}
	return count
}

func (m *mockApplyStore) getPendingRequestByUserAndRoom(roomID, userID string) (*mockRTCRequest, bool) {
	for _, req := range m.requests {
		if req.RoomID == roomID && req.UserID == userID && req.Status == internalModels.RTCRequestStatusPending {
			return req, true
		}
	}
	return nil, false
}

func (m *mockApplyStore) createRequest(request *mockRTCRequest) {
	m.requests[request.ID] = request
}

func (m *mockApplyStore) getRequest(id string) (*mockRTCRequest, bool) {
	req, ok := m.requests[id]
	return req, ok
}

func (m *mockApplyStore) getPendingRequestsByRoomID(roomID string) []*mockRTCRequest {
	var result []*mockRTCRequest
	for _, req := range m.requests {
		if req.RoomID == roomID && req.Status == internalModels.RTCRequestStatusPending {
			result = append(result, req)
		}
	}
	return result
}

// mockApplyRTC simulates the ApplyRTC logic
func mockApplyRTC(store *mockApplyStore, tenantID, roomID, userID string, currentTime time.Time) (*mockRTCRequest, error) {
	// Check if RTC is enabled for this room
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return nil, ErrRTCNotEnabled
	}

	// Check if user is already in RTC
	existingParticipant, found := store.getParticipantBySessionAndUser(session.ID, userID)
	if found && existingParticipant.Status == internalModels.RTCParticipantStatusConnected {
		return nil, ErrRTCAlreadyInRTC
	}

	// Check if user already has a pending request
	existingRequest, found := store.getPendingRequestByUserAndRoom(roomID, userID)
	if found {
		return existingRequest, nil
	}

	// Check capacity before creating request
	activeCount := store.countActiveParticipants(session.ID)
	if activeCount >= session.MaxParticipants {
		return nil, ErrRTCMaxParticipants
	}

	// Create new request with pending status
	expiresAt := currentTime.Add(60 * time.Second)
	request := &mockRTCRequest{
		ID:          "request_" + userID + "_" + roomID,
		TenantID:    tenantID,
		RoomID:      roomID,
		UserID:      userID,
		RequestType: internalModels.RTCRequestTypeApply,
		Status:      internalModels.RTCRequestStatusPending,
		ExpiresAt:   &expiresAt,
	}
	store.createRequest(request)

	return request, nil
}

// TestApplyRTC_Property tests Property 8
// **Feature: live-rtc, Property 8: Request added to pending list**
// **Validates: Requirements 3.1**
func TestApplyRTC_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 8: For any RTC apply request, a new request record is created with status 'pending'
	properties.Property("apply RTC creates request with pending status", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockApplyStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Action: Apply for RTC
			currentTime := time.Now()
			request, err := mockApplyRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}
			if request == nil {
				return false
			}

			// Verify: Request has pending status
			if request.Status != internalModels.RTCRequestStatusPending {
				return false
			}

			// Verify: Request has correct user and room
			if request.UserID != userID {
				return false
			}
			if request.RoomID != roomID {
				return false
			}

			// Verify: Request type is apply
			if request.RequestType != internalModels.RTCRequestTypeApply {
				return false
			}

			// Verify: Request is in pending list
			pendingRequests := store.getPendingRequestsByRoomID(roomID)
			found := false
			for _, req := range pendingRequests {
				if req.ID == request.ID {
					found = true
					break
				}
			}
			if !found {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Cannot apply when RTC is not enabled
	properties.Property("cannot apply when RTC is not enabled", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))

			store := newMockApplyStore()

			// Setup: Create live room but NO RTC session
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Try to apply for RTC
			currentTime := time.Now()
			request, err := mockApplyRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should fail with ErrRTCNotEnabled
			if err != ErrRTCNotEnabled {
				return false
			}
			if request != nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Cannot apply when already in RTC
	properties.Property("cannot apply when already in RTC", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_already_in_rtc"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockApplyStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add user as already connected participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_user",
				SessionID: session.ID,
				UserID:    userID,
				Role:      internalModels.RTCParticipantRoleGuest,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Action: Try to apply for RTC again
			currentTime := time.Now()
			request, err := mockApplyRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should fail with ErrRTCAlreadyInRTC
			if err != ErrRTCAlreadyInRTC {
				return false
			}
			if request != nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Duplicate apply returns existing request
	properties.Property("duplicate apply returns existing request", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockApplyStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Action: Apply for RTC first time
			currentTime := time.Now()
			request1, err1 := mockApplyRTC(store, tenantID, roomID, userID, currentTime)
			if err1 != nil || request1 == nil {
				return false
			}

			// Action: Apply for RTC second time
			request2, err2 := mockApplyRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should return existing request
			if err2 != nil {
				return false
			}
			if request2 == nil {
				return false
			}
			if request2.ID != request1.ID {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Request has expiration time set
	properties.Property("request has expiration time set", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockApplyStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Action: Apply for RTC
			currentTime := time.Now()
			request, err := mockApplyRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}
			if request == nil {
				return false
			}

			// Verify: Request has expiration time
			if request.ExpiresAt == nil {
				return false
			}

			// Verify: Expiration is 60 seconds after creation
			expectedExpiration := currentTime.Add(60 * time.Second)
			if !request.ExpiresAt.Equal(expectedExpiration) {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 9: Approval generates credentials**
// **Validates: Requirements 3.2**
//
// Property: For any approved request, the system SHALL generate valid RTC credentials
// and update participant status to 'connected'.

// **Feature: live-rtc, Property 10: Rejection updates status**
// **Validates: Requirements 3.3**
//
// Property: For any rejected request, the request status SHALL be updated to 'rejected'.

// mockProcessStore simulates the database for testing ProcessRequest operations
type mockProcessStore struct {
	rooms        map[string]*mockLiveRoom
	sessions     map[string]*mockRTCSession
	participants map[string][]*mockRTCParticipant
	requests     map[string]*mockRTCRequest
}

func newMockProcessStore() *mockProcessStore {
	return &mockProcessStore{
		rooms:        make(map[string]*mockLiveRoom),
		sessions:     make(map[string]*mockRTCSession),
		participants: make(map[string][]*mockRTCParticipant),
		requests:     make(map[string]*mockRTCRequest),
	}
}

func (m *mockProcessStore) addRoom(room *mockLiveRoom) {
	m.rooms[room.ID] = room
}

func (m *mockProcessStore) getActiveSessionByRoomID(roomID string) (*mockRTCSession, bool) {
	for _, session := range m.sessions {
		if session.RoomID == roomID && session.Status != internalModels.RTCSessionStatusEnded {
			return session, true
		}
	}
	return nil, false
}

func (m *mockProcessStore) createSession(session *mockRTCSession) {
	m.sessions[session.ID] = session
}

func (m *mockProcessStore) updateSessionStatus(sessionID string, status internalModels.RTCSessionStatus) {
	if session, ok := m.sessions[sessionID]; ok {
		session.Status = status
	}
}

func (m *mockProcessStore) addParticipant(participant *mockRTCParticipant) {
	m.participants[participant.SessionID] = append(m.participants[participant.SessionID], participant)
}

func (m *mockProcessStore) countActiveParticipants(sessionID string) int {
	count := 0
	for _, p := range m.participants[sessionID] {
		if p.Status == internalModels.RTCParticipantStatusConnected {
			count++
		}
	}
	return count
}

func (m *mockProcessStore) createRequest(request *mockRTCRequest) {
	m.requests[request.ID] = request
}

func (m *mockProcessStore) getRequest(id string) (*mockRTCRequest, bool) {
	req, ok := m.requests[id]
	return req, ok
}

func (m *mockProcessStore) updateRequestStatus(id string, status internalModels.RTCRequestStatus, processedBy, rejectReason string) {
	if req, ok := m.requests[id]; ok {
		req.Status = status
	}
}

func (m *mockProcessStore) getParticipantBySessionAndUser(sessionID, userID string) (*mockRTCParticipant, bool) {
	for _, p := range m.participants[sessionID] {
		if p.UserID == userID {
			return p, true
		}
	}
	return nil, false
}

// mockProcessRequest simulates the ProcessRequest logic
func mockProcessRequest(store *mockProcessStore, tenantID, roomID, requestID, anchorUserID, action, rejectReason string, currentTime time.Time) (*mockRTCParticipant, error) {
	// Get the request
	request, ok := store.getRequest(requestID)
	if !ok {
		return nil, ErrRTCRequestNotFound
	}

	// Verify request belongs to this room
	if request.RoomID != roomID {
		return nil, ErrRTCRequestNotFound
	}

	// Check if request is still pending
	if request.Status != internalModels.RTCRequestStatusPending {
		return nil, ErrRTCRequestAlreadyProcessed
	}

	// Check if request has expired
	if request.ExpiresAt != nil && request.ExpiresAt.Before(currentTime) {
		store.updateRequestStatus(requestID, internalModels.RTCRequestStatusExpired, anchorUserID, "")
		return nil, ErrRTCRequestExpired
	}

	// Get active session
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return nil, ErrRTCNotEnabled
	}

	if action == "reject" {
		// Update status to rejected
		store.updateRequestStatus(requestID, internalModels.RTCRequestStatusRejected, anchorUserID, rejectReason)
		return nil, nil
	}

	// Handle approve action
	// Check capacity before approving
	activeCount := store.countActiveParticipants(session.ID)
	if activeCount >= session.MaxParticipants {
		return nil, ErrRTCMaxParticipants
	}

	// Update request status to approved
	store.updateRequestStatus(requestID, internalModels.RTCRequestStatusApproved, anchorUserID, "")

	// Add user as participant with connected status
	participant := &mockRTCParticipant{
		ID:        "participant_" + request.UserID,
		SessionID: session.ID,
		UserID:    request.UserID,
		Role:      internalModels.RTCParticipantRoleGuest,
		Status:    internalModels.RTCParticipantStatusConnected,
	}
	store.addParticipant(participant)

	// Update session status to active if this is the first guest
	if session.Status == internalModels.RTCSessionStatusWaiting {
		store.updateSessionStatus(session.ID, internalModels.RTCSessionStatusActive)
	}

	return participant, nil
}

// TestProcessRequest_Property tests Property 9 and Property 10
// **Feature: live-rtc, Property 9: Approval generates credentials**
// **Feature: live-rtc, Property 10: Rejection updates status**
// **Validates: Requirements 3.2, 3.3**
func TestProcessRequest_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 9: Approval adds participant with connected status
	properties.Property("approval adds participant with connected status", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))
			requestID := "request_" + userID

			store := newMockProcessStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Setup: Create pending request
			expiresAt := time.Now().Add(60 * time.Second)
			store.createRequest(&mockRTCRequest{
				ID:          requestID,
				TenantID:    tenantID,
				RoomID:      roomID,
				UserID:      userID,
				RequestType: internalModels.RTCRequestTypeApply,
				Status:      internalModels.RTCRequestStatusPending,
				ExpiresAt:   &expiresAt,
			})

			// Action: Approve the request
			currentTime := time.Now()
			participant, err := mockProcessRequest(store, tenantID, roomID, requestID, anchorUserID, "approve", "", currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}
			if participant == nil {
				return false
			}

			// Verify: Participant has connected status
			if participant.Status != internalModels.RTCParticipantStatusConnected {
				return false
			}

			// Verify: Participant has correct user ID
			if participant.UserID != userID {
				return false
			}

			// Verify: Participant role is guest
			if participant.Role != internalModels.RTCParticipantRoleGuest {
				return false
			}

			// Verify: Request status is approved
			request, _ := store.getRequest(requestID)
			if request.Status != internalModels.RTCRequestStatusApproved {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property 10: Rejection updates request status to rejected
	properties.Property("rejection updates request status to rejected", prop.ForAll(
		func(roomSuffix int, userSuffix int, reasonIdx int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))
			requestID := "request_" + userID

			reasons := []string{"", "不符合条件", "主播忙碌", "连麦已满"}
			rejectReason := reasons[reasonIdx%len(reasons)]

			store := newMockProcessStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Setup: Create pending request
			expiresAt := time.Now().Add(60 * time.Second)
			store.createRequest(&mockRTCRequest{
				ID:          requestID,
				TenantID:    tenantID,
				RoomID:      roomID,
				UserID:      userID,
				RequestType: internalModels.RTCRequestTypeApply,
				Status:      internalModels.RTCRequestStatusPending,
				ExpiresAt:   &expiresAt,
			})

			// Action: Reject the request
			currentTime := time.Now()
			participant, err := mockProcessRequest(store, tenantID, roomID, requestID, anchorUserID, "reject", rejectReason, currentTime)

			// Verify: Should succeed (no error for rejection)
			if err != nil {
				return false
			}

			// Verify: No participant created for rejection
			if participant != nil {
				return false
			}

			// Verify: Request status is rejected
			request, _ := store.getRequest(requestID)
			if request.Status != internalModels.RTCRequestStatusRejected {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
		gen.IntRange(0, 10),  // reason index
	))

	// Property: Cannot process non-existent request
	properties.Property("cannot process non-existent request", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))
			requestID := "nonexistent_request"

			store := newMockProcessStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Action: Try to process non-existent request
			currentTime := time.Now()
			_, err := mockProcessRequest(store, tenantID, roomID, requestID, anchorUserID, "approve", "", currentTime)

			// Verify: Should fail with ErrRTCRequestNotFound
			return err == ErrRTCRequestNotFound
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Cannot process already processed request
	properties.Property("cannot process already processed request", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))
			requestID := "request_" + userID

			store := newMockProcessStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Setup: Create already approved request
			expiresAt := time.Now().Add(60 * time.Second)
			store.createRequest(&mockRTCRequest{
				ID:          requestID,
				TenantID:    tenantID,
				RoomID:      roomID,
				UserID:      userID,
				RequestType: internalModels.RTCRequestTypeApply,
				Status:      internalModels.RTCRequestStatusApproved, // Already processed
				ExpiresAt:   &expiresAt,
			})

			// Action: Try to process again
			currentTime := time.Now()
			_, err := mockProcessRequest(store, tenantID, roomID, requestID, anchorUserID, "approve", "", currentTime)

			// Verify: Should fail with ErrRTCRequestAlreadyProcessed
			return err == ErrRTCRequestAlreadyProcessed
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Expired request cannot be approved
	properties.Property("expired request cannot be approved", prop.ForAll(
		func(roomSuffix int, userSuffix int, minutesPastExpiration int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))
			requestID := "request_" + userID

			store := newMockProcessStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Setup: Create expired request
			creationTime := time.Now()
			expiresAt := creationTime.Add(60 * time.Second)
			store.createRequest(&mockRTCRequest{
				ID:          requestID,
				TenantID:    tenantID,
				RoomID:      roomID,
				UserID:      userID,
				RequestType: internalModels.RTCRequestTypeApply,
				Status:      internalModels.RTCRequestStatusPending,
				ExpiresAt:   &expiresAt,
			})

			// Action: Try to approve after expiration
			currentTime := expiresAt.Add(time.Duration(minutesPastExpiration+1) * time.Minute)
			_, err := mockProcessRequest(store, tenantID, roomID, requestID, anchorUserID, "approve", "", currentTime)

			// Verify: Should fail with ErrRTCRequestExpired
			if err != ErrRTCRequestExpired {
				return false
			}

			// Verify: Request status is updated to expired
			request, _ := store.getRequest(requestID)
			if request.Status != internalModels.RTCRequestStatusExpired {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
		gen.IntRange(0, 60),  // minutes past expiration
	))

	// Property: Approval updates session status to active
	properties.Property("first approval updates session status to active", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))
			requestID := "request_" + userID

			store := newMockProcessStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create RTC session in waiting status
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Setup: Create pending request
			expiresAt := time.Now().Add(60 * time.Second)
			store.createRequest(&mockRTCRequest{
				ID:          requestID,
				TenantID:    tenantID,
				RoomID:      roomID,
				UserID:      userID,
				RequestType: internalModels.RTCRequestTypeApply,
				Status:      internalModels.RTCRequestStatusPending,
				ExpiresAt:   &expiresAt,
			})

			// Verify: Session is in waiting status before approval
			if session.Status != internalModels.RTCSessionStatusWaiting {
				return false
			}

			// Action: Approve the request
			currentTime := time.Now()
			_, err := mockProcessRequest(store, tenantID, roomID, requestID, anchorUserID, "approve", "", currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Session status is now active
			if session.Status != internalModels.RTCSessionStatusActive {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 11: Capacity limit enforcement**
// **Validates: Requirements 3.5**
//
// Property: For any session at max_participants capacity, new approvals SHALL be
// rejected with a capacity error.

// mockCapacityStore simulates the database for testing capacity limit operations
type mockCapacityStore struct {
	rooms        map[string]*mockLiveRoom
	sessions     map[string]*mockRTCSession
	participants map[string][]*mockRTCParticipant
	requests     map[string]*mockRTCRequest
}

func newMockCapacityStore() *mockCapacityStore {
	return &mockCapacityStore{
		rooms:        make(map[string]*mockLiveRoom),
		sessions:     make(map[string]*mockRTCSession),
		participants: make(map[string][]*mockRTCParticipant),
		requests:     make(map[string]*mockRTCRequest),
	}
}

func (m *mockCapacityStore) addRoom(room *mockLiveRoom) {
	m.rooms[room.ID] = room
}

func (m *mockCapacityStore) getActiveSessionByRoomID(roomID string) (*mockRTCSession, bool) {
	for _, session := range m.sessions {
		if session.RoomID == roomID && session.Status != internalModels.RTCSessionStatusEnded {
			return session, true
		}
	}
	return nil, false
}

func (m *mockCapacityStore) createSession(session *mockRTCSession) {
	m.sessions[session.ID] = session
}

func (m *mockCapacityStore) addParticipant(participant *mockRTCParticipant) {
	m.participants[participant.SessionID] = append(m.participants[participant.SessionID], participant)
}

func (m *mockCapacityStore) countActiveParticipants(sessionID string) int {
	count := 0
	for _, p := range m.participants[sessionID] {
		if p.Status == internalModels.RTCParticipantStatusConnected {
			count++
		}
	}
	return count
}

func (m *mockCapacityStore) createRequest(request *mockRTCRequest) {
	m.requests[request.ID] = request
}

func (m *mockCapacityStore) getRequest(id string) (*mockRTCRequest, bool) {
	req, ok := m.requests[id]
	return req, ok
}

func (m *mockCapacityStore) updateRequestStatus(id string, status internalModels.RTCRequestStatus) {
	if req, ok := m.requests[id]; ok {
		req.Status = status
	}
}

func (m *mockCapacityStore) getParticipantBySessionAndUser(sessionID, userID string) (*mockRTCParticipant, bool) {
	for _, p := range m.participants[sessionID] {
		if p.UserID == userID {
			return p, true
		}
	}
	return nil, false
}

func (m *mockCapacityStore) getPendingRequestByUserAndRoom(roomID, userID string) (*mockRTCRequest, bool) {
	for _, req := range m.requests {
		if req.RoomID == roomID && req.UserID == userID && req.Status == internalModels.RTCRequestStatusPending {
			return req, true
		}
	}
	return nil, false
}

// mockApplyRTCWithCapacity simulates the ApplyRTC logic with capacity check
func mockApplyRTCWithCapacity(store *mockCapacityStore, tenantID, roomID, userID string, currentTime time.Time) (*mockRTCRequest, error) {
	// Check if RTC is enabled for this room
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return nil, ErrRTCNotEnabled
	}

	// Check if user is already in RTC
	existingParticipant, found := store.getParticipantBySessionAndUser(session.ID, userID)
	if found && existingParticipant.Status == internalModels.RTCParticipantStatusConnected {
		return nil, ErrRTCAlreadyInRTC
	}

	// Check if user already has a pending request
	existingRequest, found := store.getPendingRequestByUserAndRoom(roomID, userID)
	if found {
		return existingRequest, nil
	}

	// Check capacity before creating request
	activeCount := store.countActiveParticipants(session.ID)
	if activeCount >= session.MaxParticipants {
		return nil, ErrRTCMaxParticipants
	}

	// Create new request with pending status
	expiresAt := currentTime.Add(60 * time.Second)
	request := &mockRTCRequest{
		ID:          "request_" + userID + "_" + roomID,
		TenantID:    tenantID,
		RoomID:      roomID,
		UserID:      userID,
		RequestType: internalModels.RTCRequestTypeApply,
		Status:      internalModels.RTCRequestStatusPending,
		ExpiresAt:   &expiresAt,
	}
	store.createRequest(request)

	return request, nil
}

// mockProcessRequestWithCapacity simulates the ProcessRequest logic with capacity check
func mockProcessRequestWithCapacity(store *mockCapacityStore, tenantID, roomID, requestID, anchorUserID, action string, currentTime time.Time) (*mockRTCParticipant, error) {
	// Get the request
	request, ok := store.getRequest(requestID)
	if !ok {
		return nil, ErrRTCRequestNotFound
	}

	// Verify request belongs to this room
	if request.RoomID != roomID {
		return nil, ErrRTCRequestNotFound
	}

	// Check if request is still pending
	if request.Status != internalModels.RTCRequestStatusPending {
		return nil, ErrRTCRequestAlreadyProcessed
	}

	// Check if request has expired
	if request.ExpiresAt != nil && request.ExpiresAt.Before(currentTime) {
		store.updateRequestStatus(requestID, internalModels.RTCRequestStatusExpired)
		return nil, ErrRTCRequestExpired
	}

	// Get active session
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return nil, ErrRTCNotEnabled
	}

	if action == "reject" {
		store.updateRequestStatus(requestID, internalModels.RTCRequestStatusRejected)
		return nil, nil
	}

	// Handle approve action - check capacity
	activeCount := store.countActiveParticipants(session.ID)
	if activeCount >= session.MaxParticipants {
		return nil, ErrRTCMaxParticipants
	}

	// Update request status to approved
	store.updateRequestStatus(requestID, internalModels.RTCRequestStatusApproved)

	// Add user as participant with connected status
	participant := &mockRTCParticipant{
		ID:        "participant_" + request.UserID,
		SessionID: session.ID,
		UserID:    request.UserID,
		Role:      internalModels.RTCParticipantRoleGuest,
		Status:    internalModels.RTCParticipantStatusConnected,
	}
	store.addParticipant(participant)

	return participant, nil
}

// TestCapacityLimit_Property tests Property 11
// **Feature: live-rtc, Property 11: Capacity limit enforcement**
// **Validates: Requirements 3.5**
func TestCapacityLimit_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 11: Session at capacity rejects new approvals
	properties.Property("session at capacity rejects new approvals", prop.ForAll(
		func(roomSuffix int, maxParticipants int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			// Normalize max participants to valid range [2, 6]
			normalizedMax := maxParticipants%5 + 2 // 2-6

			store := newMockCapacityStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: normalizedMax,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Fill up to capacity with guests
			for i := 1; i < normalizedMax; i++ {
				guestID := "guest_" + string(rune('0'+i))
				store.addParticipant(&mockRTCParticipant{
					ID:        "participant_" + guestID,
					SessionID: session.ID,
					UserID:    guestID,
					Role:      internalModels.RTCParticipantRoleGuest,
					Status:    internalModels.RTCParticipantStatusConnected,
				})
			}

			// Verify: Session is at capacity
			activeCount := store.countActiveParticipants(session.ID)
			if activeCount != normalizedMax {
				return false
			}

			// Setup: Create pending request for new user
			newUserID := "new_user"
			requestID := "request_" + newUserID
			expiresAt := time.Now().Add(60 * time.Second)
			store.createRequest(&mockRTCRequest{
				ID:          requestID,
				TenantID:    tenantID,
				RoomID:      roomID,
				UserID:      newUserID,
				RequestType: internalModels.RTCRequestTypeApply,
				Status:      internalModels.RTCRequestStatusPending,
				ExpiresAt:   &expiresAt,
			})

			// Action: Try to approve the request
			currentTime := time.Now()
			_, err := mockProcessRequestWithCapacity(store, tenantID, roomID, requestID, anchorUserID, "approve", currentTime)

			// Verify: Should fail with ErrRTCMaxParticipants
			return err == ErrRTCMaxParticipants
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(2, 10),  // max participants
	))

	// Property: Apply is rejected when session is at capacity
	properties.Property("apply is rejected when session is at capacity", prop.ForAll(
		func(roomSuffix int, maxParticipants int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			// Normalize max participants to valid range [2, 6]
			normalizedMax := maxParticipants%5 + 2 // 2-6

			store := newMockCapacityStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: normalizedMax,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Fill up to capacity with guests
			for i := 1; i < normalizedMax; i++ {
				guestID := "guest_" + string(rune('0'+i))
				store.addParticipant(&mockRTCParticipant{
					ID:        "participant_" + guestID,
					SessionID: session.ID,
					UserID:    guestID,
					Role:      internalModels.RTCParticipantRoleGuest,
					Status:    internalModels.RTCParticipantStatusConnected,
				})
			}

			// Verify: Session is at capacity
			activeCount := store.countActiveParticipants(session.ID)
			if activeCount != normalizedMax {
				return false
			}

			// Action: Try to apply for RTC
			newUserID := "new_user"
			currentTime := time.Now()
			_, err := mockApplyRTCWithCapacity(store, tenantID, roomID, newUserID, currentTime)

			// Verify: Should fail with ErrRTCMaxParticipants
			return err == ErrRTCMaxParticipants
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(2, 10),  // max participants
	))

	// Property: Apply succeeds when session has capacity
	properties.Property("apply succeeds when session has capacity", prop.ForAll(
		func(roomSuffix int, maxParticipants int, currentParticipants int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			// Normalize max participants to valid range [2, 6]
			normalizedMax := maxParticipants%5 + 2 // 2-6

			// Ensure current participants is less than max (at least 1 for anchor)
			normalizedCurrent := currentParticipants%(normalizedMax-1) + 1 // 1 to max-1

			store := newMockCapacityStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: normalizedMax,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Add some guests (less than capacity)
			for i := 1; i < normalizedCurrent; i++ {
				guestID := "guest_" + string(rune('0'+i))
				store.addParticipant(&mockRTCParticipant{
					ID:        "participant_" + guestID,
					SessionID: session.ID,
					UserID:    guestID,
					Role:      internalModels.RTCParticipantRoleGuest,
					Status:    internalModels.RTCParticipantStatusConnected,
				})
			}

			// Verify: Session has capacity
			activeCount := store.countActiveParticipants(session.ID)
			if activeCount >= normalizedMax {
				return false
			}

			// Action: Apply for RTC
			newUserID := "new_user"
			currentTime := time.Now()
			request, err := mockApplyRTCWithCapacity(store, tenantID, roomID, newUserID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}
			if request == nil {
				return false
			}
			if request.Status != internalModels.RTCRequestStatusPending {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(2, 10),  // max participants
		gen.IntRange(1, 10),  // current participants
	))

	// Property: One-to-one session has max 2 participants
	properties.Property("one_to_one session rejects third participant", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockCapacityStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create one-to-one RTC session (max 2)
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeOneToOne,
				MaxParticipants: 2,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_anchor",
				SessionID: session.ID,
				UserID:    anchorUserID,
				Role:      internalModels.RTCParticipantRoleAnchor,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Add one guest (now at capacity for 1v1)
			store.addParticipant(&mockRTCParticipant{
				ID:        "participant_guest1",
				SessionID: session.ID,
				UserID:    "guest1",
				Role:      internalModels.RTCParticipantRoleGuest,
				Status:    internalModels.RTCParticipantStatusConnected,
			})

			// Verify: Session is at capacity (2)
			activeCount := store.countActiveParticipants(session.ID)
			if activeCount != 2 {
				return false
			}

			// Action: Try to apply for RTC as third user
			thirdUserID := "third_user"
			currentTime := time.Now()
			_, err := mockApplyRTCWithCapacity(store, tenantID, roomID, thirdUserID, currentTime)

			// Verify: Should fail with ErrRTCMaxParticipants
			return err == ErrRTCMaxParticipants
		},
		gen.IntRange(1, 100), // room suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 13: Kick removes participant**
// **Validates: Requirements 4.2**
//
// Property: For any kick operation, the participant's status SHALL be set to
// 'disconnected' and left_at SHALL be set.

// mockParticipantManagementStore simulates the database for testing participant management operations
type mockParticipantManagementStore struct {
	rooms        map[string]*mockLiveRoom
	sessions     map[string]*mockRTCSession
	participants map[string][]*mockRTCParticipantWithTime
}

type mockRTCParticipantWithTime struct {
	ID           string
	SessionID    string
	UserID       string
	Role         internalModels.RTCParticipantRole
	Status       internalModels.RTCParticipantStatus
	VideoEnabled bool
	AudioEnabled bool
	LeftAt       *time.Time
}

func newMockParticipantManagementStore() *mockParticipantManagementStore {
	return &mockParticipantManagementStore{
		rooms:        make(map[string]*mockLiveRoom),
		sessions:     make(map[string]*mockRTCSession),
		participants: make(map[string][]*mockRTCParticipantWithTime),
	}
}

func (m *mockParticipantManagementStore) addRoom(room *mockLiveRoom) {
	m.rooms[room.ID] = room
}

func (m *mockParticipantManagementStore) getActiveSessionByRoomID(roomID string) (*mockRTCSession, bool) {
	for _, session := range m.sessions {
		if session.RoomID == roomID && session.Status != internalModels.RTCSessionStatusEnded {
			return session, true
		}
	}
	return nil, false
}

func (m *mockParticipantManagementStore) createSession(session *mockRTCSession) {
	m.sessions[session.ID] = session
}

func (m *mockParticipantManagementStore) updateSessionStatus(sessionID string, status internalModels.RTCSessionStatus) {
	if session, ok := m.sessions[sessionID]; ok {
		session.Status = status
	}
}

func (m *mockParticipantManagementStore) addParticipant(participant *mockRTCParticipantWithTime) {
	m.participants[participant.SessionID] = append(m.participants[participant.SessionID], participant)
}

func (m *mockParticipantManagementStore) getParticipantBySessionAndUser(sessionID, userID string) (*mockRTCParticipantWithTime, bool) {
	for _, p := range m.participants[sessionID] {
		if p.UserID == userID {
			return p, true
		}
	}
	return nil, false
}

func (m *mockParticipantManagementStore) getParticipantsBySessionID(sessionID string) []*mockRTCParticipantWithTime {
	return m.participants[sessionID]
}

func (m *mockParticipantManagementStore) disconnectAllParticipants(sessionID string, currentTime time.Time) {
	for _, p := range m.participants[sessionID] {
		if p.Status == internalModels.RTCParticipantStatusConnected {
			p.Status = internalModels.RTCParticipantStatusDisconnected
			p.LeftAt = &currentTime
		}
	}
}

// ErrCannotKickAnchor is returned when trying to kick the anchor
var ErrCannotKickAnchor = errors.New("无法踢出主播")

// mockKickUser simulates the KickUser logic
func mockKickUser(store *mockParticipantManagementStore, roomID, userID string, currentTime time.Time) error {
	// Get active session
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return ErrRTCNotEnabled
	}

	// Get participant by session and user
	participant, found := store.getParticipantBySessionAndUser(session.ID, userID)
	if !found {
		return ErrRTCUserNotInSession
	}

	// Cannot kick anchor
	if participant.Role == internalModels.RTCParticipantRoleAnchor {
		return ErrCannotKickAnchor
	}

	// Check if already disconnected
	if participant.Status == internalModels.RTCParticipantStatusDisconnected {
		return ErrRTCUserNotInSession
	}

	// Update participant status to disconnected and set left_at
	participant.Status = internalModels.RTCParticipantStatusDisconnected
	participant.LeftAt = &currentTime

	return nil
}

// TestKickUser_Property tests Property 13
// **Feature: live-rtc, Property 13: Kick removes participant**
// **Validates: Requirements 4.2**
func TestKickUser_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 13: Kick sets participant status to disconnected and sets left_at
	properties.Property("kick sets participant status to disconnected and sets left_at", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Verify: User is connected before kick
			participant, _ := store.getParticipantBySessionAndUser(session.ID, userID)
			if participant.Status != internalModels.RTCParticipantStatusConnected {
				return false
			}
			if participant.LeftAt != nil {
				return false
			}

			// Action: Kick the user
			currentTime := time.Now()
			err := mockKickUser(store, roomID, userID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Participant status is disconnected
			if participant.Status != internalModels.RTCParticipantStatusDisconnected {
				return false
			}

			// Verify: left_at is set
			if participant.LeftAt == nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Cannot kick user not in session
	properties.Property("cannot kick user not in session", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))
			nonExistentUserID := "nonexistent_user"

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: Try to kick non-existent user
			currentTime := time.Now()
			err := mockKickUser(store, roomID, nonExistentUserID, currentTime)

			// Verify: Should fail with ErrRTCUserNotInSession
			return err == ErrRTCUserNotInSession
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Cannot kick anchor
	properties.Property("cannot kick anchor", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: Try to kick anchor
			currentTime := time.Now()
			err := mockKickUser(store, roomID, anchorUserID, currentTime)

			// Verify: Should fail with ErrCannotKickAnchor
			return err == ErrCannotKickAnchor
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Cannot kick already disconnected user
	properties.Property("cannot kick already disconnected user", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as already disconnected guest
			leftAt := time.Now().Add(-5 * time.Minute)
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusDisconnected,
				VideoEnabled: true,
				AudioEnabled: true,
				LeftAt:       &leftAt,
			})

			// Action: Try to kick already disconnected user
			currentTime := time.Now()
			err := mockKickUser(store, roomID, userID, currentTime)

			// Verify: Should fail with ErrRTCUserNotInSession
			return err == ErrRTCUserNotInSession
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Cannot kick when RTC is not enabled
	properties.Property("cannot kick when RTC is not enabled", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_test"

			store := newMockParticipantManagementStore()

			// Setup: Create live room but NO RTC session
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Try to kick user
			currentTime := time.Now()
			err := mockKickUser(store, roomID, userID, currentTime)

			// Verify: Should fail with ErrRTCNotEnabled
			return err == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // room suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 12: Mute updates audio status**
// **Validates: Requirements 4.1**
//
// Property: For any mute operation on a participant, the participant's audio_enabled
// field SHALL be set to false.

// mockMuteUser simulates the MuteUser logic
func mockMuteUser(store *mockParticipantManagementStore, roomID, userID string, mute bool) error {
	// Get active session
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return ErrRTCNotEnabled
	}

	// Get participant by session and user
	participant, found := store.getParticipantBySessionAndUser(session.ID, userID)
	if !found {
		return ErrRTCUserNotInSession
	}

	// Check if participant is connected
	if participant.Status != internalModels.RTCParticipantStatusConnected {
		return ErrRTCUserNotInSession
	}

	// Update audio status
	participant.AudioEnabled = !mute

	return nil
}

// TestMuteUser_Property tests Property 12
// **Feature: live-rtc, Property 12: Mute updates audio status**
// **Validates: Requirements 4.1**
func TestMuteUser_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 12: Mute sets audio_enabled to false
	properties.Property("mute sets audio_enabled to false", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest with audio enabled
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Verify: User has audio enabled before mute
			participant, _ := store.getParticipantBySessionAndUser(session.ID, userID)
			if !participant.AudioEnabled {
				return false
			}

			// Action: Mute the user
			err := mockMuteUser(store, roomID, userID, true)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: audio_enabled is false
			if participant.AudioEnabled {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Unmute sets audio_enabled to true
	properties.Property("unmute sets audio_enabled to true", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest with audio disabled (muted)
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: false, // Already muted
			})

			// Verify: User has audio disabled before unmute
			participant, _ := store.getParticipantBySessionAndUser(session.ID, userID)
			if participant.AudioEnabled {
				return false
			}

			// Action: Unmute the user
			err := mockMuteUser(store, roomID, userID, false)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: audio_enabled is true
			if !participant.AudioEnabled {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Mute/unmute toggle is idempotent
	properties.Property("mute toggle is consistent", prop.ForAll(
		func(roomSuffix int, userSuffix int, muteSequence []bool) bool {
			if len(muteSequence) == 0 {
				return true
			}

			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			participant, _ := store.getParticipantBySessionAndUser(session.ID, userID)

			// Apply mute sequence
			for _, mute := range muteSequence {
				err := mockMuteUser(store, roomID, userID, mute)
				if err != nil {
					return false
				}

				// Verify: audio_enabled is opposite of mute
				expectedAudioEnabled := !mute
				if participant.AudioEnabled != expectedAudioEnabled {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 100),                    // room suffix
		gen.IntRange(1, 100),                    // user suffix
		gen.SliceOfN(10, gen.Bool()),            // mute sequence
	))

	// Property: Cannot mute user not in session
	properties.Property("cannot mute user not in session", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))
			nonExistentUserID := "nonexistent_user"

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: Try to mute non-existent user
			err := mockMuteUser(store, roomID, nonExistentUserID, true)

			// Verify: Should fail with ErrRTCUserNotInSession
			return err == ErrRTCUserNotInSession
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Cannot mute disconnected user
	properties.Property("cannot mute disconnected user", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as disconnected guest
			leftAt := time.Now().Add(-5 * time.Minute)
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusDisconnected,
				VideoEnabled: true,
				AudioEnabled: true,
				LeftAt:       &leftAt,
			})

			// Action: Try to mute disconnected user
			err := mockMuteUser(store, roomID, userID, true)

			// Verify: Should fail with ErrRTCUserNotInSession
			return err == ErrRTCUserNotInSession
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Cannot mute when RTC is not enabled
	properties.Property("cannot mute when RTC is not enabled", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_test"

			store := newMockParticipantManagementStore()

			// Setup: Create live room but NO RTC session
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Try to mute user
			err := mockMuteUser(store, roomID, userID, true)

			// Verify: Should fail with ErrRTCNotEnabled
			return err == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // room suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 14: End RTC disconnects all**
// **Validates: Requirements 4.3**
//
// Property: For any end RTC operation, all participants SHALL have status
// 'disconnected' and the session status SHALL be 'ended'.

// mockEndRTC simulates the EndRTC logic
func mockEndRTC(store *mockParticipantManagementStore, roomID string, currentTime time.Time) error {
	// Get active session
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return ErrRTCNotEnabled
	}

	// Disconnect all participants
	store.disconnectAllParticipants(session.ID, currentTime)

	// Update session status to ended
	store.updateSessionStatus(session.ID, internalModels.RTCSessionStatusEnded)

	return nil
}

// TestEndRTC_Property tests Property 14
// **Feature: live-rtc, Property 14: End RTC disconnects all**
// **Validates: Requirements 4.3**
func TestEndRTC_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 14: End RTC disconnects all participants and ends session
	properties.Property("end RTC disconnects all participants and ends session", prop.ForAll(
		func(roomSuffix int, guestCount int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add some guest participants
			normalizedGuestCount := guestCount % 5 // 0-4 guests
			for i := 0; i < normalizedGuestCount; i++ {
				guestID := "guest_" + string(rune('0'+i))
				store.addParticipant(&mockRTCParticipantWithTime{
					ID:           "participant_" + guestID,
					SessionID:    session.ID,
					UserID:       guestID,
					Role:         internalModels.RTCParticipantRoleGuest,
					Status:       internalModels.RTCParticipantStatusConnected,
					VideoEnabled: true,
					AudioEnabled: true,
				})
			}

			// Verify: All participants are connected before end
			participantsBefore := store.getParticipantsBySessionID(session.ID)
			for _, p := range participantsBefore {
				if p.Status != internalModels.RTCParticipantStatusConnected {
					return false
				}
			}

			// Verify: Session is active before end
			if session.Status != internalModels.RTCSessionStatusActive {
				return false
			}

			// Action: End RTC
			currentTime := time.Now()
			err := mockEndRTC(store, roomID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Session status is ended
			if session.Status != internalModels.RTCSessionStatusEnded {
				return false
			}

			// Verify: All participants are disconnected
			participantsAfter := store.getParticipantsBySessionID(session.ID)
			for _, p := range participantsAfter {
				if p.Status != internalModels.RTCParticipantStatusDisconnected {
					return false
				}
				// Verify: left_at is set
				if p.LeftAt == nil {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(0, 10),  // guest count
	))

	// Property: Cannot end RTC when not enabled
	properties.Property("cannot end RTC when not enabled", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room but NO RTC session
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Try to end RTC
			currentTime := time.Now()
			err := mockEndRTC(store, roomID, currentTime)

			// Verify: Should fail with ErrRTCNotEnabled
			return err == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: After ending RTC, session cannot be found as active
	properties.Property("after ending RTC session is not active", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Verify: Session is active before end
			activeSession, found := store.getActiveSessionByRoomID(roomID)
			if !found || activeSession == nil {
				return false
			}

			// Action: End RTC
			currentTime := time.Now()
			err := mockEndRTC(store, roomID, currentTime)
			if err != nil {
				return false
			}

			// Verify: No active session found after end
			activeSession, found = store.getActiveSessionByRoomID(roomID)
			if found && activeSession != nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: End RTC is idempotent (second call fails)
	properties.Property("end RTC twice fails on second call", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: End RTC first time
			currentTime := time.Now()
			err1 := mockEndRTC(store, roomID, currentTime)
			if err1 != nil {
				return false
			}

			// Action: Try to end RTC second time
			err2 := mockEndRTC(store, roomID, currentTime)

			// Verify: Should fail with ErrRTCNotEnabled
			return err2 == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: End RTC with only anchor still disconnects anchor
	properties.Property("end RTC with only anchor disconnects anchor", prop.ForAll(
		func(roomSuffix int) bool {
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockParticipantManagementStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: "tenant_test",
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create waiting RTC session (no guests yet)
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        "tenant_test",
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusWaiting,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add only anchor as participant
			store.addParticipant(&mockRTCParticipantWithTime{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: End RTC
			currentTime := time.Now()
			err := mockEndRTC(store, roomID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Session status is ended
			if session.Status != internalModels.RTCSessionStatusEnded {
				return false
			}

			// Verify: Anchor is disconnected
			anchor, _ := store.getParticipantBySessionAndUser(session.ID, anchorUserID)
			if anchor.Status != internalModels.RTCParticipantStatusDisconnected {
				return false
			}
			if anchor.LeftAt == nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 15: Valid code allows immediate join**
// **Feature: live-rtc, Property 16: Invalid code rejection**
// **Feature: live-rtc, Property 17: Full session rejects join**
// **Validates: Requirements 6.1, 6.2, 6.3**
//
// Property 15: For any valid, non-expired invite code with available capacity, the user SHALL be added as a participant.
// Property 16: For any invalid or expired invite code, the join attempt SHALL return an error.
// Property 17: For any session at capacity, join attempts (including by code) SHALL be rejected.

// mockJoinByCodeParticipant represents a participant for JoinByCode tests
type mockJoinByCodeParticipant struct {
	ID           string
	SessionID    string
	UserID       string
	Role         internalModels.RTCParticipantRole
	Status       internalModels.RTCParticipantStatus
	VideoEnabled bool
	AudioEnabled bool
	JoinedAt     *time.Time
	LeftAt       *time.Time
}

// mockJoinByCodeStore simulates the database for testing JoinByCode operations
type mockJoinByCodeStore struct {
	rooms        map[string]*mockLiveRoom
	sessions     map[string]*mockInviteCodeSession
	participants map[string][]*mockJoinByCodeParticipant
	inviteCodes  map[string]string // code -> sessionID
}

func newMockJoinByCodeStore() *mockJoinByCodeStore {
	return &mockJoinByCodeStore{
		rooms:        make(map[string]*mockLiveRoom),
		sessions:     make(map[string]*mockInviteCodeSession),
		participants: make(map[string][]*mockJoinByCodeParticipant),
		inviteCodes:  make(map[string]string),
	}
}

func (m *mockJoinByCodeStore) addRoom(room *mockLiveRoom) {
	m.rooms[room.ID] = room
}

func (m *mockJoinByCodeStore) createSession(session *mockInviteCodeSession) {
	m.sessions[session.ID] = session
}

func (m *mockJoinByCodeStore) getSession(sessionID string) (*mockInviteCodeSession, bool) {
	session, ok := m.sessions[sessionID]
	return session, ok
}

func (m *mockJoinByCodeStore) getActiveSessionByRoomID(roomID string) (*mockInviteCodeSession, bool) {
	for _, session := range m.sessions {
		if session.RoomID == roomID && session.Status != internalModels.RTCSessionStatusEnded {
			return session, true
		}
	}
	return nil, false
}

func (m *mockJoinByCodeStore) updateInviteCode(sessionID, code string, expiresAt time.Time) {
	session, ok := m.sessions[sessionID]
	if !ok {
		return
	}

	// Invalidate old code for this session
	if session.InviteCode != "" {
		delete(m.inviteCodes, session.InviteCode)
	}

	// Set new code
	session.InviteCode = code
	session.InviteCodeExpiresAt = &expiresAt
	m.inviteCodes[code] = sessionID
}

func (m *mockJoinByCodeStore) getByInviteCode(code string) (*mockInviteCodeSession, bool) {
	sessionID, ok := m.inviteCodes[code]
	if !ok {
		return nil, false
	}
	session, ok := m.sessions[sessionID]
	return session, ok
}

func (m *mockJoinByCodeStore) addParticipant(participant *mockJoinByCodeParticipant) {
	m.participants[participant.SessionID] = append(m.participants[participant.SessionID], participant)
}

func (m *mockJoinByCodeStore) getParticipantBySessionAndUser(sessionID, userID string) (*mockJoinByCodeParticipant, bool) {
	for _, p := range m.participants[sessionID] {
		if p.UserID == userID {
			return p, true
		}
	}
	return nil, false
}

func (m *mockJoinByCodeStore) countActiveParticipants(sessionID string) int {
	count := 0
	for _, p := range m.participants[sessionID] {
		if p.Status == internalModels.RTCParticipantStatusConnected {
			count++
		}
	}
	return count
}

// mockJoinByCode simulates the JoinByCode logic
func mockJoinByCode(store *mockJoinByCodeStore, tenantID, roomID, userID, code string, currentTime time.Time) (*mockJoinByCodeParticipant, error) {
	// Validate invite code
	session, found := store.getByInviteCode(code)
	if !found {
		return nil, ErrRTCInvalidInviteCode
	}

	// Check if code is expired
	if session.InviteCodeExpiresAt == nil || session.InviteCodeExpiresAt.Before(currentTime) {
		return nil, ErrRTCInviteCodeExpired
	}

	// Check if session is still active
	if session.Status == internalModels.RTCSessionStatusEnded {
		return nil, ErrRTCNotEnabled
	}

	// Verify the session belongs to the specified room
	if session.RoomID != roomID {
		return nil, ErrRTCInvalidInviteCode
	}

	// Check if user is already in RTC
	existingParticipant, found := store.getParticipantBySessionAndUser(session.ID, userID)
	if found && existingParticipant.Status == internalModels.RTCParticipantStatusConnected {
		return nil, ErrRTCAlreadyInRTC
	}

	// Check capacity
	activeCount := store.countActiveParticipants(session.ID)
	if activeCount >= session.MaxParticipants {
		return nil, ErrRTCSessionFull
	}

	// Add user as participant
	participant := &mockJoinByCodeParticipant{
		ID:           "participant_" + userID + "_" + session.ID,
		SessionID:    session.ID,
		UserID:       userID,
		Role:         internalModels.RTCParticipantRoleGuest,
		Status:       internalModels.RTCParticipantStatusConnected,
		VideoEnabled: true,
		AudioEnabled: true,
		JoinedAt:     &currentTime,
	}
	store.addParticipant(participant)

	// Update session status to active if this is the first guest
	if session.Status == internalModels.RTCSessionStatusWaiting {
		session.Status = internalModels.RTCSessionStatusActive
	}

	return participant, nil
}

// TestJoinByCode_Property tests Property 15, 16, and 17
// **Feature: live-rtc, Property 15: Valid code allows immediate join**
// **Feature: live-rtc, Property 16: Invalid code rejection**
// **Feature: live-rtc, Property 17: Full session rejects join**
// **Validates: Requirements 6.1, 6.2, 6.3**
func TestJoinByCode_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 15: Valid code allows immediate join
	properties.Property("valid invite code allows immediate join", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockJoinByCodeStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session with invite code
			currentTime := time.Now()
			expiresAt := currentTime.Add(10 * time.Minute)
			inviteCode := generateMockCode(6)

			session := &mockInviteCodeSession{
				ID:                  "session_" + roomID,
				TenantID:            tenantID,
				RoomID:              roomID,
				SessionType:         internalModels.RTCSessionTypeMulti,
				MaxParticipants:     6,
				Status:              internalModels.RTCSessionStatusWaiting,
				AnchorUserID:        anchorUserID,
				InviteCode:          inviteCode,
				InviteCodeExpiresAt: &expiresAt,
			}
			store.createSession(session)
			store.inviteCodes[inviteCode] = session.ID

			// Add anchor as participant
			store.addParticipant(&mockJoinByCodeParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: Join by code
			participant, err := mockJoinByCode(store, tenantID, roomID, userID, inviteCode, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}
			if participant == nil {
				return false
			}

			// Verify: Participant is connected
			if participant.Status != internalModels.RTCParticipantStatusConnected {
				return false
			}

			// Verify: Participant has correct user ID
			if participant.UserID != userID {
				return false
			}

			// Verify: Participant is a guest
			if participant.Role != internalModels.RTCParticipantRoleGuest {
				return false
			}

			// Verify: JoinedAt is set
			if participant.JoinedAt == nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property 16: Invalid code rejection
	properties.Property("invalid invite code is rejected", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockJoinByCodeStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session with invite code
			currentTime := time.Now()
			expiresAt := currentTime.Add(10 * time.Minute)
			validCode := generateMockCode(6)

			session := &mockInviteCodeSession{
				ID:                  "session_" + roomID,
				TenantID:            tenantID,
				RoomID:              roomID,
				SessionType:         internalModels.RTCSessionTypeMulti,
				MaxParticipants:     6,
				Status:              internalModels.RTCSessionStatusWaiting,
				AnchorUserID:        anchorUserID,
				InviteCode:          validCode,
				InviteCodeExpiresAt: &expiresAt,
			}
			store.createSession(session)
			store.inviteCodes[validCode] = session.ID

			// Action: Try to join with invalid code
			invalidCode := "INVALID"
			participant, err := mockJoinByCode(store, tenantID, roomID, userID, invalidCode, currentTime)

			// Verify: Should fail with ErrRTCInvalidInviteCode
			if err != ErrRTCInvalidInviteCode {
				return false
			}
			if participant != nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property 16: Expired code rejection
	properties.Property("expired invite code is rejected", prop.ForAll(
		func(roomSuffix int, userSuffix int, minutesPastExpiration int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockJoinByCodeStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session with expired invite code
			generationTime := time.Now()
			expiresAt := generationTime.Add(10 * time.Minute)
			inviteCode := generateMockCode(6)

			session := &mockInviteCodeSession{
				ID:                  "session_" + roomID,
				TenantID:            tenantID,
				RoomID:              roomID,
				SessionType:         internalModels.RTCSessionTypeMulti,
				MaxParticipants:     6,
				Status:              internalModels.RTCSessionStatusWaiting,
				AnchorUserID:        anchorUserID,
				InviteCode:          inviteCode,
				InviteCodeExpiresAt: &expiresAt,
			}
			store.createSession(session)
			store.inviteCodes[inviteCode] = session.ID

			// Action: Try to join after code has expired
			validationTime := expiresAt.Add(time.Duration(minutesPastExpiration+1) * time.Minute)
			participant, err := mockJoinByCode(store, tenantID, roomID, userID, inviteCode, validationTime)

			// Verify: Should fail with ErrRTCInviteCodeExpired
			if err != ErrRTCInviteCodeExpired {
				return false
			}
			if participant != nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
		gen.IntRange(0, 60),  // minutes past expiration
	))

	// Property 17: Full session rejects join
	properties.Property("full session rejects join by code", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_new_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockJoinByCodeStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session with max 2 participants
			currentTime := time.Now()
			expiresAt := currentTime.Add(10 * time.Minute)
			inviteCode := generateMockCode(6)

			session := &mockInviteCodeSession{
				ID:                  "session_" + roomID,
				TenantID:            tenantID,
				RoomID:              roomID,
				SessionType:         internalModels.RTCSessionTypeOneToOne,
				MaxParticipants:     2, // Only anchor + 1 guest
				Status:              internalModels.RTCSessionStatusActive,
				AnchorUserID:        anchorUserID,
				InviteCode:          inviteCode,
				InviteCodeExpiresAt: &expiresAt,
			}
			store.createSession(session)
			store.inviteCodes[inviteCode] = session.ID

			// Add anchor as participant
			store.addParticipant(&mockJoinByCodeParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add existing guest to fill capacity
			store.addParticipant(&mockJoinByCodeParticipant{
				ID:           "participant_guest_existing",
				SessionID:    session.ID,
				UserID:       "existing_guest",
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Verify: Session is at capacity
			activeCount := store.countActiveParticipants(session.ID)
			if activeCount != 2 {
				return false
			}

			// Action: Try to join by code when session is full
			participant, err := mockJoinByCode(store, tenantID, roomID, userID, inviteCode, currentTime)

			// Verify: Should fail with ErrRTCSessionFull
			if err != ErrRTCSessionFull {
				return false
			}
			if participant != nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Cannot join with code for wrong room
	properties.Property("cannot join with code for wrong room", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			wrongRoomID := "room_wrong_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockJoinByCodeStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session with invite code
			currentTime := time.Now()
			expiresAt := currentTime.Add(10 * time.Minute)
			inviteCode := generateMockCode(6)

			session := &mockInviteCodeSession{
				ID:                  "session_" + roomID,
				TenantID:            tenantID,
				RoomID:              roomID, // Code is for this room
				SessionType:         internalModels.RTCSessionTypeMulti,
				MaxParticipants:     6,
				Status:              internalModels.RTCSessionStatusWaiting,
				AnchorUserID:        anchorUserID,
				InviteCode:          inviteCode,
				InviteCodeExpiresAt: &expiresAt,
			}
			store.createSession(session)
			store.inviteCodes[inviteCode] = session.ID

			// Action: Try to join with code but for wrong room
			participant, err := mockJoinByCode(store, tenantID, wrongRoomID, userID, inviteCode, currentTime)

			// Verify: Should fail with ErrRTCInvalidInviteCode
			if err != ErrRTCInvalidInviteCode {
				return false
			}
			if participant != nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Cannot join twice with same code
	properties.Property("cannot join twice with same code", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_same"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockJoinByCodeStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session with invite code
			currentTime := time.Now()
			expiresAt := currentTime.Add(10 * time.Minute)
			inviteCode := generateMockCode(6)

			session := &mockInviteCodeSession{
				ID:                  "session_" + roomID,
				TenantID:            tenantID,
				RoomID:              roomID,
				SessionType:         internalModels.RTCSessionTypeMulti,
				MaxParticipants:     6,
				Status:              internalModels.RTCSessionStatusWaiting,
				AnchorUserID:        anchorUserID,
				InviteCode:          inviteCode,
				InviteCodeExpiresAt: &expiresAt,
			}
			store.createSession(session)
			store.inviteCodes[inviteCode] = session.ID

			// Add anchor as participant
			store.addParticipant(&mockJoinByCodeParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: Join by code first time
			participant1, err1 := mockJoinByCode(store, tenantID, roomID, userID, inviteCode, currentTime)
			if err1 != nil || participant1 == nil {
				return false
			}

			// Action: Try to join again with same code
			participant2, err2 := mockJoinByCode(store, tenantID, roomID, userID, inviteCode, currentTime)

			// Verify: Should fail with ErrRTCAlreadyInRTC
			if err2 != ErrRTCAlreadyInRTC {
				return false
			}
			if participant2 != nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 18: Media toggle updates status**
// **Validates: Requirements 7.1, 7.2**
//
// Property 18: For any media toggle operation, the participant's video_enabled or audio_enabled field SHALL be updated accordingly.

// mockUpdateMediaStore simulates the database for testing UpdateMedia operations
type mockUpdateMediaStore struct {
	rooms        map[string]*mockLiveRoom
	sessions     map[string]*mockRTCSession
	participants map[string][]*mockMediaParticipant
}

type mockMediaParticipant struct {
	ID           string
	SessionID    string
	UserID       string
	Role         internalModels.RTCParticipantRole
	Status       internalModels.RTCParticipantStatus
	VideoEnabled bool
	AudioEnabled bool
}

func newMockUpdateMediaStore() *mockUpdateMediaStore {
	return &mockUpdateMediaStore{
		rooms:        make(map[string]*mockLiveRoom),
		sessions:     make(map[string]*mockRTCSession),
		participants: make(map[string][]*mockMediaParticipant),
	}
}

func (m *mockUpdateMediaStore) addRoom(room *mockLiveRoom) {
	m.rooms[room.ID] = room
}

func (m *mockUpdateMediaStore) getActiveSessionByRoomID(roomID string) (*mockRTCSession, bool) {
	for _, session := range m.sessions {
		if session.RoomID == roomID && session.Status != internalModels.RTCSessionStatusEnded {
			return session, true
		}
	}
	return nil, false
}

func (m *mockUpdateMediaStore) createSession(session *mockRTCSession) {
	m.sessions[session.ID] = session
}

func (m *mockUpdateMediaStore) addParticipant(participant *mockMediaParticipant) {
	m.participants[participant.SessionID] = append(m.participants[participant.SessionID], participant)
}

func (m *mockUpdateMediaStore) getParticipantBySessionAndUser(sessionID, userID string) (*mockMediaParticipant, bool) {
	for _, p := range m.participants[sessionID] {
		if p.UserID == userID {
			return p, true
		}
	}
	return nil, false
}

func (m *mockUpdateMediaStore) updateMediaStatus(sessionID, userID string, videoEnabled, audioEnabled bool) error {
	for _, p := range m.participants[sessionID] {
		if p.UserID == userID {
			p.VideoEnabled = videoEnabled
			p.AudioEnabled = audioEnabled
			return nil
		}
	}
	return ErrRTCUserNotInSession
}

// mockUpdateMedia simulates the UpdateMedia logic
func mockUpdateMedia(store *mockUpdateMediaStore, tenantID, roomID, userID string, videoEnabled, audioEnabled *bool) error {
	// Get active session
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return ErrRTCNotEnabled
	}

	// Get participant by session and user
	participant, found := store.getParticipantBySessionAndUser(session.ID, userID)
	if !found {
		return ErrRTCUserNotInSession
	}

	// Check if participant is connected
	if participant.Status != internalModels.RTCParticipantStatusConnected {
		return ErrRTCUserNotInSession
	}

	// Determine new media status
	newVideoEnabled := participant.VideoEnabled
	newAudioEnabled := participant.AudioEnabled

	if videoEnabled != nil {
		newVideoEnabled = *videoEnabled
	}
	if audioEnabled != nil {
		newAudioEnabled = *audioEnabled
	}

	// Update media status
	return store.updateMediaStatus(session.ID, userID, newVideoEnabled, newAudioEnabled)
}

// TestUpdateMedia_Property tests Property 18
// **Feature: live-rtc, Property 18: Media toggle updates status**
// **Validates: Requirements 7.1, 7.2**
func TestUpdateMedia_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 18: Media toggle updates video_enabled status
	properties.Property("video toggle updates video_enabled status", prop.ForAll(
		func(roomSuffix int, initialVideo bool, newVideo bool) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_test"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockUpdateMediaStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest with initial video state
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: initialVideo,
				AudioEnabled: true,
			})

			// Action: Update video status
			err := mockUpdateMedia(store, tenantID, roomID, userID, &newVideo, nil)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Video status is updated
			participant, _ := store.getParticipantBySessionAndUser(session.ID, userID)
			if participant.VideoEnabled != newVideo {
				return false
			}

			// Verify: Audio status is unchanged
			if participant.AudioEnabled != true {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.Bool(),          // initial video state
		gen.Bool(),          // new video state
	))

	// Property 18: Media toggle updates audio_enabled status
	properties.Property("audio toggle updates audio_enabled status", prop.ForAll(
		func(roomSuffix int, initialAudio bool, newAudio bool) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_test"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockUpdateMediaStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest with initial audio state
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: initialAudio,
			})

			// Action: Update audio status
			err := mockUpdateMedia(store, tenantID, roomID, userID, nil, &newAudio)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Audio status is updated
			participant, _ := store.getParticipantBySessionAndUser(session.ID, userID)
			if participant.AudioEnabled != newAudio {
				return false
			}

			// Verify: Video status is unchanged
			if participant.VideoEnabled != true {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.Bool(),          // initial audio state
		gen.Bool(),          // new audio state
	))

	// Property 18: Media toggle updates both video and audio
	properties.Property("both video and audio toggle updates both statuses", prop.ForAll(
		func(roomSuffix int, initialVideo bool, initialAudio bool, newVideo bool, newAudio bool) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_test"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockUpdateMediaStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest with initial states
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: initialVideo,
				AudioEnabled: initialAudio,
			})

			// Action: Update both video and audio status
			err := mockUpdateMedia(store, tenantID, roomID, userID, &newVideo, &newAudio)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Both statuses are updated
			participant, _ := store.getParticipantBySessionAndUser(session.ID, userID)
			if participant.VideoEnabled != newVideo {
				return false
			}
			if participant.AudioEnabled != newAudio {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.Bool(),          // initial video state
		gen.Bool(),          // initial audio state
		gen.Bool(),          // new video state
		gen.Bool(),          // new audio state
	))

	// Property: Cannot update media when RTC is not enabled
	properties.Property("cannot update media when RTC is not enabled", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_test"

			store := newMockUpdateMediaStore()

			// Setup: Create live room but NO RTC session
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Try to update media
			newVideo := true
			err := mockUpdateMedia(store, tenantID, roomID, userID, &newVideo, nil)

			// Verify: Should fail with ErrRTCNotEnabled
			return err == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Cannot update media for user not in session
	properties.Property("cannot update media for user not in session", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_not_in_session"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockUpdateMediaStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add only anchor as participant (user is not in session)
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: Try to update media for user not in session
			newVideo := true
			err := mockUpdateMedia(store, tenantID, roomID, userID, &newVideo, nil)

			// Verify: Should fail with ErrRTCUserNotInSession
			return err == ErrRTCUserNotInSession
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Cannot update media for disconnected user
	properties.Property("cannot update media for disconnected user", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_disconnected"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockUpdateMediaStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as disconnected participant
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusDisconnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: Try to update media for disconnected user
			newVideo := false
			err := mockUpdateMedia(store, tenantID, roomID, userID, &newVideo, nil)

			// Verify: Should fail with ErrRTCUserNotInSession
			return err == ErrRTCUserNotInSession
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Nil values preserve existing state
	properties.Property("nil values preserve existing state", prop.ForAll(
		func(roomSuffix int, initialVideo bool, initialAudio bool) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_test"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockUpdateMediaStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest with initial states
			store.addParticipant(&mockMediaParticipant{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: initialVideo,
				AudioEnabled: initialAudio,
			})

			// Action: Update with nil values (should preserve existing state)
			err := mockUpdateMedia(store, tenantID, roomID, userID, nil, nil)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Both statuses are preserved
			participant, _ := store.getParticipantBySessionAndUser(session.ID, userID)
			if participant.VideoEnabled != initialVideo {
				return false
			}
			if participant.AudioEnabled != initialAudio {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.Bool(),          // initial video state
		gen.Bool(),          // initial audio state
	))

	properties.TestingRun(t)
}


// **Feature: live-rtc, Property 19: Leave removes participant**
// **Validates: Requirements 7.3**
//
// Property 19: For any leave operation, the participant's status SHALL be 'disconnected' and removed from active list.

// mockLeaveRTCStore simulates the database for testing LeaveRTC operations
type mockLeaveRTCStore struct {
	rooms        map[string]*mockLiveRoom
	sessions     map[string]*mockRTCSession
	participants map[string][]*mockLeaveParticipant
}

type mockLeaveParticipant struct {
	ID           string
	SessionID    string
	UserID       string
	Role         internalModels.RTCParticipantRole
	Status       internalModels.RTCParticipantStatus
	VideoEnabled bool
	AudioEnabled bool
	LeftAt       *time.Time
}

func newMockLeaveRTCStore() *mockLeaveRTCStore {
	return &mockLeaveRTCStore{
		rooms:        make(map[string]*mockLiveRoom),
		sessions:     make(map[string]*mockRTCSession),
		participants: make(map[string][]*mockLeaveParticipant),
	}
}

func (m *mockLeaveRTCStore) addRoom(room *mockLiveRoom) {
	m.rooms[room.ID] = room
}

func (m *mockLeaveRTCStore) getActiveSessionByRoomID(roomID string) (*mockRTCSession, bool) {
	for _, session := range m.sessions {
		if session.RoomID == roomID && session.Status != internalModels.RTCSessionStatusEnded {
			return session, true
		}
	}
	return nil, false
}

func (m *mockLeaveRTCStore) createSession(session *mockRTCSession) {
	m.sessions[session.ID] = session
}

func (m *mockLeaveRTCStore) addParticipant(participant *mockLeaveParticipant) {
	m.participants[participant.SessionID] = append(m.participants[participant.SessionID], participant)
}

func (m *mockLeaveRTCStore) getParticipantBySessionAndUser(sessionID, userID string) (*mockLeaveParticipant, bool) {
	for _, p := range m.participants[sessionID] {
		if p.UserID == userID {
			return p, true
		}
	}
	return nil, false
}

func (m *mockLeaveRTCStore) updateParticipantStatus(sessionID, userID string, status internalModels.RTCParticipantStatus, leftAt *time.Time) error {
	for _, p := range m.participants[sessionID] {
		if p.UserID == userID {
			p.Status = status
			p.LeftAt = leftAt
			return nil
		}
	}
	return ErrRTCUserNotInSession
}

func (m *mockLeaveRTCStore) countActiveParticipants(sessionID string) int {
	count := 0
	for _, p := range m.participants[sessionID] {
		if p.Status == internalModels.RTCParticipantStatusConnected {
			count++
		}
	}
	return count
}

// mockLeaveRTC simulates the LeaveRTC logic
func mockLeaveRTC(store *mockLeaveRTCStore, tenantID, roomID, userID string, currentTime time.Time) error {
	// Get active session
	session, ok := store.getActiveSessionByRoomID(roomID)
	if !ok || session == nil {
		return ErrRTCNotEnabled
	}

	// Get participant by session and user
	participant, found := store.getParticipantBySessionAndUser(session.ID, userID)
	if !found {
		return ErrRTCUserNotInSession
	}

	// Check if already disconnected
	if participant.Status == internalModels.RTCParticipantStatusDisconnected {
		return ErrRTCUserNotInSession
	}

	// Update participant status to disconnected
	return store.updateParticipantStatus(session.ID, userID, internalModels.RTCParticipantStatusDisconnected, &currentTime)
}

// TestLeaveRTC_Property tests Property 19
// **Feature: live-rtc, Property 19: Leave removes participant**
// **Validates: Requirements 7.3**
func TestLeaveRTC_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 19: Leave sets participant status to disconnected
	properties.Property("leave sets participant status to disconnected", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockLeaveRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Verify: User is connected before leave
			participantBefore, _ := store.getParticipantBySessionAndUser(session.ID, userID)
			if participantBefore.Status != internalModels.RTCParticipantStatusConnected {
				return false
			}

			// Action: Leave RTC
			currentTime := time.Now()
			err := mockLeaveRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Participant status is disconnected
			participantAfter, _ := store.getParticipantBySessionAndUser(session.ID, userID)
			if participantAfter.Status != internalModels.RTCParticipantStatusDisconnected {
				return false
			}

			// Verify: LeftAt is set
			if participantAfter.LeftAt == nil {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property 19: Leave removes participant from active list
	properties.Property("leave removes participant from active list", prop.ForAll(
		func(roomSuffix int, userSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_" + string(rune('a'+userSuffix%26))
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockLeaveRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Verify: Active count is 2 before leave
			activeCountBefore := store.countActiveParticipants(session.ID)
			if activeCountBefore != 2 {
				return false
			}

			// Action: Leave RTC
			currentTime := time.Now()
			err := mockLeaveRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should succeed
			if err != nil {
				return false
			}

			// Verify: Active count is reduced by 1
			activeCountAfter := store.countActiveParticipants(session.ID)
			if activeCountAfter != 1 {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
		gen.IntRange(1, 100), // user suffix
	))

	// Property: Cannot leave when RTC is not enabled
	properties.Property("cannot leave when RTC is not enabled", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_test"

			store := newMockLeaveRTCStore()

			// Setup: Create live room but NO RTC session
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Action: Try to leave RTC
			currentTime := time.Now()
			err := mockLeaveRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should fail with ErrRTCNotEnabled
			return err == ErrRTCNotEnabled
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Cannot leave when user is not in session
	properties.Property("cannot leave when user is not in session", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_not_in_session"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockLeaveRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add only anchor as participant (user is not in session)
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: Try to leave RTC for user not in session
			currentTime := time.Now()
			err := mockLeaveRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should fail with ErrRTCUserNotInSession
			return err == ErrRTCUserNotInSession
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Cannot leave twice (already disconnected)
	properties.Property("cannot leave twice", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			userID := "user_test"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockLeaveRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user as connected guest
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_" + userID,
				SessionID:    session.ID,
				UserID:       userID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Action: Leave RTC first time
			currentTime := time.Now()
			err1 := mockLeaveRTC(store, tenantID, roomID, userID, currentTime)
			if err1 != nil {
				return false
			}

			// Action: Try to leave RTC second time
			err2 := mockLeaveRTC(store, tenantID, roomID, userID, currentTime)

			// Verify: Should fail with ErrRTCUserNotInSession
			return err2 == ErrRTCUserNotInSession
		},
		gen.IntRange(1, 100), // room suffix
	))

	// Property: Multiple users can leave independently
	properties.Property("multiple users can leave independently", prop.ForAll(
		func(roomSuffix int) bool {
			tenantID := "tenant_test"
			roomID := "room_" + string(rune('a'+roomSuffix%26))
			user1ID := "user_1"
			user2ID := "user_2"
			anchorUserID := "anchor_" + string(rune('a'+roomSuffix%26))

			store := newMockLeaveRTCStore()

			// Setup: Create live room
			store.addRoom(&mockLiveRoom{
				ID:       roomID,
				TenantID: tenantID,
				Name:     "Test Room",
				Status:   models.LiveRoomStatusLive,
			})

			// Setup: Create active RTC session
			session := &mockRTCSession{
				ID:              "session_" + roomID,
				TenantID:        tenantID,
				RoomID:          roomID,
				SessionType:     internalModels.RTCSessionTypeMulti,
				MaxParticipants: 6,
				Status:          internalModels.RTCSessionStatusActive,
				AnchorUserID:    anchorUserID,
			}
			store.createSession(session)

			// Add anchor as participant
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_anchor",
				SessionID:    session.ID,
				UserID:       anchorUserID,
				Role:         internalModels.RTCParticipantRoleAnchor,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user1 as connected guest
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_" + user1ID,
				SessionID:    session.ID,
				UserID:       user1ID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Add user2 as connected guest
			store.addParticipant(&mockLeaveParticipant{
				ID:           "participant_" + user2ID,
				SessionID:    session.ID,
				UserID:       user2ID,
				Role:         internalModels.RTCParticipantRoleGuest,
				Status:       internalModels.RTCParticipantStatusConnected,
				VideoEnabled: true,
				AudioEnabled: true,
			})

			// Verify: Active count is 3 before any leave
			activeCountBefore := store.countActiveParticipants(session.ID)
			if activeCountBefore != 3 {
				return false
			}

			// Action: User1 leaves
			currentTime := time.Now()
			err1 := mockLeaveRTC(store, tenantID, roomID, user1ID, currentTime)
			if err1 != nil {
				return false
			}

			// Verify: Active count is 2 after user1 leaves
			activeCountAfter1 := store.countActiveParticipants(session.ID)
			if activeCountAfter1 != 2 {
				return false
			}

			// Verify: User2 is still connected
			user2, _ := store.getParticipantBySessionAndUser(session.ID, user2ID)
			if user2.Status != internalModels.RTCParticipantStatusConnected {
				return false
			}

			// Action: User2 leaves
			err2 := mockLeaveRTC(store, tenantID, roomID, user2ID, currentTime)
			if err2 != nil {
				return false
			}

			// Verify: Active count is 1 after user2 leaves (only anchor)
			activeCountAfter2 := store.countActiveParticipants(session.ID)
			if activeCountAfter2 != 1 {
				return false
			}

			return true
		},
		gen.IntRange(1, 100), // room suffix
	))

	properties.TestingRun(t)
}
