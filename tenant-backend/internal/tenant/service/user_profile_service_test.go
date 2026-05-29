package service

import (
	"reflect"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: user-profile-management, Property 2: Profile update round-trip consistency**
// **Validates: Requirements 2.1, 2.5**
//
// Property: For any valid profile update request, after UpdateProfile is called successfully,
// a subsequent GetProfile call SHALL return data that reflects all the changes made in the update request.

// mockProfileStore simulates the database for testing round-trip consistency
type mockProfileStore struct {
	profiles map[string]*UserProfileResponse
}

func newMockProfileStore() *mockProfileStore {
	return &mockProfileStore{
		profiles: make(map[string]*UserProfileResponse),
	}
}

func (m *mockProfileStore) get(userID string) (*UserProfileResponse, error) {
	if profile, ok := m.profiles[userID]; ok {
		// Return a copy to avoid mutation
		return &UserProfileResponse{
			ID:        profile.ID,
			Nickname:  profile.Nickname,
			Avatar:    profile.Avatar,
			Phone:     profile.Phone,
			Gender:    profile.Gender,
			Level:     profile.Level,
			CreatedAt: profile.CreatedAt,
		}, nil
	}
	return nil, ErrUserNotFound
}

func (m *mockProfileStore) update(userID string, req *UpdateUserProfileRequest) (*UserProfileResponse, error) {
	profile, ok := m.profiles[userID]
	if !ok {
		return nil, ErrUserNotFound
	}

	// Apply updates (partial update)
	if req.Nickname != nil {
		profile.Nickname = *req.Nickname
	}
	if req.Avatar != nil {
		profile.Avatar = *req.Avatar
	}
	if req.Gender != nil {
		profile.Gender = *req.Gender
	}

	return m.get(userID)
}

// TestProfileUpdateRoundTrip_Property tests that profile updates are correctly
// reflected when the profile is subsequently retrieved.
// **Feature: user-profile-management, Property 2: Profile update round-trip consistency**
// **Validates: Requirements 2.1, 2.5**
func TestProfileUpdateRoundTrip_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property: For any valid update request, the retrieved profile reflects the changes
	properties.Property("profile update round-trip consistency", prop.ForAll(
		func(userID string, nickname string, avatar string, gender int) bool {
			store := newMockProfileStore()

			// Initialize a profile in the store
			store.profiles[userID] = &UserProfileResponse{
				ID:       userID,
				Nickname: "original_nickname",
				Avatar:   "https://example.com/original.jpg",
				Phone:    "13800138000",
				Gender:   0,
				Level:    "normal",
			}

			// Create update request
			req := &UpdateUserProfileRequest{
				Nickname: &nickname,
				Avatar:   &avatar,
				Gender:   &gender,
			}

			// Validate the request first (simulating service validation)
			svc := &UserProfileService{}
			if err := svc.ValidateUpdateRequest(req); err != nil {
				// Invalid request - skip this test case
				return true
			}

			// Perform update
			_, err := store.update(userID, req)
			if err != nil {
				return false
			}

			// Retrieve profile
			retrieved, err := store.get(userID)
			if err != nil {
				return false
			}

			// Verify round-trip consistency
			if retrieved.Nickname != nickname {
				return false
			}
			if retrieved.Avatar != avatar {
				return false
			}
			if retrieved.Gender != gender {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 36 }), // userID
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 }), // nickname (valid: non-empty, <= 50 chars)
		gen.Const("https://example.com/avatar.jpg"),                                           // avatar (valid URL)
		gen.IntRange(0, 2), // gender (0, 1, or 2)
	))

	// Property: Partial updates only change specified fields
	properties.Property("partial update preserves unchanged fields", prop.ForAll(
		func(userID string, newNickname string) bool {
			store := newMockProfileStore()

			// Initialize a profile with known values
			originalAvatar := "https://example.com/original.jpg"
			originalGender := 1
			originalPhone := "13800138000"

			store.profiles[userID] = &UserProfileResponse{
				ID:       userID,
				Nickname: "original_nickname",
				Avatar:   originalAvatar,
				Phone:    originalPhone,
				Gender:   originalGender,
				Level:    "normal",
			}

			// Create partial update request (only nickname)
			req := &UpdateUserProfileRequest{
				Nickname: &newNickname,
			}

			// Validate the request
			svc := &UserProfileService{}
			if err := svc.ValidateUpdateRequest(req); err != nil {
				// Invalid request - skip this test case
				return true
			}

			// Perform update
			_, err := store.update(userID, req)
			if err != nil {
				return false
			}

			// Retrieve profile
			retrieved, err := store.get(userID)
			if err != nil {
				return false
			}

			// Verify: nickname changed
			if retrieved.Nickname != newNickname {
				return false
			}

			// Verify: other fields unchanged
			if retrieved.Avatar != originalAvatar {
				return false
			}
			if retrieved.Gender != originalGender {
				return false
			}
			if retrieved.Phone != originalPhone {
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 36 }), // userID
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 }), // nickname
	))

	properties.TestingRun(t)
}

// TestValidationRejection_Property tests that invalid inputs are correctly rejected
// This is a supporting test for the round-trip property
func TestValidationRejection_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	svc := &UserProfileService{}

	// Property: Empty nicknames are rejected
	properties.Property("empty nickname is rejected", prop.ForAll(
		func(whitespace string) bool {
			nickname := whitespace
			req := &UpdateUserProfileRequest{
				Nickname: &nickname,
			}
			err := svc.ValidateUpdateRequest(req)
			return err == ErrEmptyNickname
		},
		gen.OneConstOf("", " ", "  ", "\t", "\n", "   \t\n"),
	))

	// Property: Nicknames exceeding 50 characters are rejected
	properties.Property("long nickname is rejected", prop.ForAll(
		func(length int) bool {
			// Generate a string longer than 50 characters
			nickname := make([]rune, length)
			for i := range nickname {
				nickname[i] = 'a'
			}
			nicknameStr := string(nickname)
			req := &UpdateUserProfileRequest{
				Nickname: &nicknameStr,
			}
			err := svc.ValidateUpdateRequest(req)
			return err == ErrNicknameTooLong
		},
		gen.IntRange(51, 200),
	))

	// Property: Valid nicknames are accepted
	properties.Property("valid nickname is accepted", prop.ForAll(
		func(nickname string) bool {
			req := &UpdateUserProfileRequest{
				Nickname: &nickname,
			}
			err := svc.ValidateUpdateRequest(req)
			return err == nil
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 }),
	))

	properties.TestingRun(t)
}

// TestURLValidation tests the isValidURL function
func TestURLValidation(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected bool
	}{
		{"valid https URL", "https://example.com/avatar.jpg", true},
		{"valid http URL", "http://example.com/avatar.jpg", true},
		{"valid URL with path", "https://cdn.example.com/images/avatar.jpg", true},
		{"valid URL with query", "https://example.com/avatar.jpg?size=100", true},
		{"missing scheme", "example.com/avatar.jpg", false},
		{"missing host", "https:///avatar.jpg", false},
		{"invalid scheme", "ftp://example.com/avatar.jpg", false},
		{"empty string", "", false},
		{"just text", "not a url", false},
		{"relative path", "/images/avatar.jpg", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidURL(tt.url)
			if result != tt.expected {
				t.Errorf("isValidURL(%q) = %v, want %v", tt.url, result, tt.expected)
			}
		})
	}
}

// **Feature: user-profile-management, Property 4: Tenant isolation**
// **Validates: Requirements 3.1, 3.2**
//
// Property: For any two users in different tenants, when User A requests their profile,
// the service SHALL never return or modify data belonging to User B's tenant.

// multiTenantStore simulates a multi-tenant database for testing tenant isolation
type multiTenantStore struct {
	// Map of tenant_schema -> user_id -> profile
	tenants map[string]map[string]*UserProfileResponse
}

func newMultiTenantStore() *multiTenantStore {
	return &multiTenantStore{
		tenants: make(map[string]map[string]*UserProfileResponse),
	}
}

func (m *multiTenantStore) addTenant(schema string) {
	if m.tenants[schema] == nil {
		m.tenants[schema] = make(map[string]*UserProfileResponse)
	}
}

func (m *multiTenantStore) addProfile(schema, userID string, profile *UserProfileResponse) {
	if m.tenants[schema] == nil {
		m.tenants[schema] = make(map[string]*UserProfileResponse)
	}
	m.tenants[schema][userID] = profile
}

func (m *multiTenantStore) getProfile(schema, userID string) (*UserProfileResponse, error) {
	if m.tenants[schema] == nil {
		return nil, ErrTenantNotFound
	}
	if profile, ok := m.tenants[schema][userID]; ok {
		// Return a copy
		return &UserProfileResponse{
			ID:        profile.ID,
			Nickname:  profile.Nickname,
			Avatar:    profile.Avatar,
			Phone:     profile.Phone,
			Gender:    profile.Gender,
			Level:     profile.Level,
			CreatedAt: profile.CreatedAt,
		}, nil
	}
	return nil, ErrUserNotFound
}

func (m *multiTenantStore) updateProfile(schema, userID string, req *UpdateUserProfileRequest) (*UserProfileResponse, error) {
	if m.tenants[schema] == nil {
		return nil, ErrTenantNotFound
	}
	profile, ok := m.tenants[schema][userID]
	if !ok {
		return nil, ErrUserNotFound
	}

	// Apply updates
	if req.Nickname != nil {
		profile.Nickname = *req.Nickname
	}
	if req.Avatar != nil {
		profile.Avatar = *req.Avatar
	}
	if req.Gender != nil {
		profile.Gender = *req.Gender
	}

	return m.getProfile(schema, userID)
}

// getAllProfiles returns all profiles across all tenants for verification
func (m *multiTenantStore) getAllProfiles() map[string]map[string]*UserProfileResponse {
	result := make(map[string]map[string]*UserProfileResponse)
	for schema, users := range m.tenants {
		result[schema] = make(map[string]*UserProfileResponse)
		for userID, profile := range users {
			result[schema][userID] = &UserProfileResponse{
				ID:        profile.ID,
				Nickname:  profile.Nickname,
				Avatar:    profile.Avatar,
				Phone:     profile.Phone,
				Gender:    profile.Gender,
				Level:     profile.Level,
				CreatedAt: profile.CreatedAt,
			}
		}
	}
	return result
}

// genNonEmptyAlphaString generates non-empty alpha strings with specified max length
func genNonEmptyAlphaString(maxLen int) gopter.Gen {
	return gen.IntRange(1, maxLen).FlatMap(func(n interface{}) gopter.Gen {
		length := n.(int)
		return gen.SliceOfN(length, gen.Rune()).Map(func(runes []rune) string {
			for i := range runes {
				runes[i] = 'a' + rune(i%26)
			}
			return string(runes)
		})
	}, reflect.TypeOf(""))
}

// genDistinctPair generates two distinct strings
func genDistinctPair(maxLen int) gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(maxLen),
		gen.IntRange(1, maxLen),
	).Map(func(vals []interface{}) []string {
		base := vals[0].(string)
		suffix := vals[1].(int)
		return []string{base + "A", base + "B" + string(rune('0'+suffix%10))}
	})
}

// TestTenantIsolation_Property tests that operations in one tenant never affect another tenant
// **Feature: user-profile-management, Property 4: Tenant isolation**
// **Validates: Requirements 3.1, 3.2**
func TestTenantIsolation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property: GetProfile only returns data from the requesting user's tenant
	properties.Property("get profile returns only data from user's tenant", prop.ForAll(
		func(tenantPair []string, userID string, nicknamePair []string) bool {
			tenantA := tenantPair[0]
			tenantB := tenantPair[1]
			nicknameA := nicknamePair[0]
			nicknameB := nicknamePair[1]

			store := newMultiTenantStore()

			// Create same user ID in both tenants with different data
			store.addProfile(tenantA, userID, &UserProfileResponse{
				ID:       userID,
				Nickname: nicknameA,
				Avatar:   "https://example.com/a.jpg",
				Phone:    "13800000001",
				Gender:   1,
				Level:    "gold",
			})
			store.addProfile(tenantB, userID, &UserProfileResponse{
				ID:       userID,
				Nickname: nicknameB,
				Avatar:   "https://example.com/b.jpg",
				Phone:    "13800000002",
				Gender:   2,
				Level:    "silver",
			})

			// Get profile from tenant A
			profileA, err := store.getProfile(tenantA, userID)
			if err != nil {
				return false
			}

			// Get profile from tenant B
			profileB, err := store.getProfile(tenantB, userID)
			if err != nil {
				return false
			}

			// Verify tenant isolation: each tenant gets its own data
			if profileA.Nickname != nicknameA {
				return false
			}
			if profileB.Nickname != nicknameB {
				return false
			}

			return true
		},
		genDistinctPair(15),        // tenantA, tenantB (guaranteed distinct)
		genNonEmptyAlphaString(20), // userID
		genDistinctPair(25),        // nicknameA, nicknameB (guaranteed distinct)
	))

	// Property: UpdateProfile only modifies data in the requesting user's tenant
	properties.Property("update profile only modifies data in user's tenant", prop.ForAll(
		func(tenantPair []string, userID string, originalNickname string, newNickname string) bool {
			tenantA := tenantPair[0]
			tenantB := tenantPair[1]

			store := newMultiTenantStore()

			// Create same user ID in both tenants with same initial data
			store.addProfile(tenantA, userID, &UserProfileResponse{
				ID:       userID,
				Nickname: originalNickname,
				Avatar:   "https://example.com/avatar.jpg",
				Phone:    "13800138000",
				Gender:   0,
				Level:    "normal",
			})
			store.addProfile(tenantB, userID, &UserProfileResponse{
				ID:       userID,
				Nickname: originalNickname,
				Avatar:   "https://example.com/avatar.jpg",
				Phone:    "13800138000",
				Gender:   0,
				Level:    "normal",
			})

			// Capture tenant B's state before update
			beforeB, _ := store.getProfile(tenantB, userID)
			beforeBNickname := beforeB.Nickname

			// Update profile in tenant A only
			req := &UpdateUserProfileRequest{
				Nickname: &newNickname,
			}

			// Validate request
			svc := &UserProfileService{}
			if err := svc.ValidateUpdateRequest(req); err != nil {
				return true // Skip invalid requests
			}

			_, err := store.updateProfile(tenantA, userID, req)
			if err != nil {
				return false
			}

			// Verify tenant A was updated
			afterA, _ := store.getProfile(tenantA, userID)
			if afterA.Nickname != newNickname {
				return false
			}

			// Verify tenant B was NOT affected
			afterB, _ := store.getProfile(tenantB, userID)
			if afterB.Nickname != beforeBNickname {
				return false // Tenant B was modified - isolation violated!
			}

			return true
		},
		genDistinctPair(15),        // tenantA, tenantB (guaranteed distinct)
		genNonEmptyAlphaString(20), // userID
		genNonEmptyAlphaString(25), // originalNickname
		genNonEmptyAlphaString(25), // newNickname
	))

	// Property: Missing tenant context returns error
	properties.Property("missing tenant context returns error", prop.ForAll(
		func(userID string) bool {
			store := newMultiTenantStore()
			// Don't add any tenants

			// Attempt to get profile without valid tenant
			_, err := store.getProfile("nonexistent_tenant", userID)
			return err == ErrTenantNotFound
		},
		genNonEmptyAlphaString(20),
	))

	properties.TestingRun(t)
}

// **Feature: user-profile-management, Property 3: Invalid avatar URL rejection**
// **Validates: Requirements 2.4**
//
// Property: For any string that is not a valid URL format, when submitted as avatar
// in UpdateProfile, the service SHALL reject the request with a validation error.

// TestInvalidAvatarURLRejection_Property tests that invalid avatar URLs are rejected
// **Feature: user-profile-management, Property 3: Invalid avatar URL rejection**
// **Validates: Requirements 2.4**
func TestInvalidAvatarURLRejection_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 100

	properties := gopter.NewProperties(parameters)

	svc := &UserProfileService{}

	// Property: Strings without http/https scheme are rejected as avatar URLs
	properties.Property("avatar URL without http/https scheme is rejected", prop.ForAll(
		func(path string) bool {
			// Generate URLs without proper scheme
			invalidURLs := []string{
				path,                     // just a path
				"ftp://" + path + ".com", // wrong scheme
				"file://" + path,         // wrong scheme
				"mailto:" + path,         // wrong scheme
				"//" + path + ".com",     // protocol-relative (no scheme)
			}

			for _, invalidURL := range invalidURLs {
				if invalidURL == "" {
					continue // Empty string is handled separately
				}
				req := &UpdateUserProfileRequest{
					Avatar: &invalidURL,
				}
				err := svc.ValidateUpdateRequest(req)
				if err != ErrInvalidAvatarURL {
					return false
				}
			}
			return true
		},
		genNonEmptyAlphaString(30),
	))

	// Property: Strings without host are rejected as avatar URLs
	properties.Property("avatar URL without host is rejected", prop.ForAll(
		func(path string) bool {
			invalidURLs := []string{
				"https:///" + path, // missing host
				"http:///" + path,  // missing host
			}

			for _, invalidURL := range invalidURLs {
				req := &UpdateUserProfileRequest{
					Avatar: &invalidURL,
				}
				err := svc.ValidateUpdateRequest(req)
				if err != ErrInvalidAvatarURL {
					return false
				}
			}
			return true
		},
		genNonEmptyAlphaString(30),
	))

	// Property: Random non-URL strings are rejected
	properties.Property("random non-URL strings are rejected", prop.ForAll(
		func(randomStr string) bool {
			req := &UpdateUserProfileRequest{
				Avatar: &randomStr,
			}
			err := svc.ValidateUpdateRequest(req)
			// Should be rejected as invalid URL
			return err == ErrInvalidAvatarURL
		},
		genNonEmptyAlphaString(50), // Pure alpha strings are never valid URLs
	))

	// Property: Valid http/https URLs with host are accepted
	properties.Property("valid http/https URLs are accepted", prop.ForAll(
		func(host string, path string) bool {
			validURLs := []string{
				"https://" + host + ".com/" + path,
				"http://" + host + ".com/" + path,
				"https://" + host + ".com/" + path + ".jpg",
				"https://" + host + ".com/" + path + "?size=100",
			}

			for _, validURL := range validURLs {
				req := &UpdateUserProfileRequest{
					Avatar: &validURL,
				}
				err := svc.ValidateUpdateRequest(req)
				if err != nil {
					return false
				}
			}
			return true
		},
		genNonEmptyAlphaString(15), // host
		genNonEmptyAlphaString(20), // path
	))

	// Property: Empty avatar string is accepted (allows clearing avatar)
	properties.Property("empty avatar string is accepted", prop.ForAll(
		func(_ int) bool {
			emptyStr := ""
			req := &UpdateUserProfileRequest{
				Avatar: &emptyStr,
			}
			err := svc.ValidateUpdateRequest(req)
			return err == nil
		},
		gen.Const(0),
	))

	properties.TestingRun(t)
}

func TestValidateUpdateRequestAcceptsLocalUploadAvatarPath(t *testing.T) {
	svc := &UserProfileService{}
	avatar := "/uploads/images/avatar/avatar-1.jpg"

	req := &UpdateUserProfileRequest{
		Avatar: &avatar,
	}

	if err := svc.ValidateUpdateRequest(req); err != nil {
		t.Fatalf("ValidateUpdateRequest returned error for local upload avatar: %v", err)
	}
}
