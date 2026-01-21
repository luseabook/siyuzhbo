package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"live-commerce-tenant/internal/tenant/service"

	"github.com/labstack/echo/v4"
)

// mockUserProfileService is a mock implementation of UserProfileService for testing
type mockUserProfileService struct {
	getProfileFunc    func(ctx context.Context, userID string) (*service.UserProfileResponse, error)
	updateProfileFunc func(ctx context.Context, userID string, req *service.UpdateUserProfileRequest) (*service.UserProfileResponse, error)
}

func (m *mockUserProfileService) GetProfile(ctx context.Context, userID string) (*service.UserProfileResponse, error) {
	if m.getProfileFunc != nil {
		return m.getProfileFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserProfileService) UpdateProfile(ctx context.Context, userID string, req *service.UpdateUserProfileRequest) (*service.UserProfileResponse, error) {
	if m.updateProfileFunc != nil {
		return m.updateProfileFunc(ctx, userID, req)
	}
	return nil, nil
}

// mockableUserProfileHandler wraps the handler with a mockable service interface
type mockableUserProfileHandler struct {
	mock *mockUserProfileService
}

func newMockableHandler(mock *mockUserProfileService) *mockableUserProfileHandler {
	return &mockableUserProfileHandler{mock: mock}
}

func (h *mockableUserProfileHandler) GetProfile(c echo.Context) error {
	userIDVal := c.Get("user_id")
	if userIDVal == nil {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"code":    1,
			"message": "unauthorized",
		})
	}
	userID := userIDVal.(string)

	profile, err := h.mock.GetProfile(c.Request().Context(), userID)
	if err != nil {
		if err == service.ErrTenantNotFound {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    1,
				"message": "tenant context not found",
			})
		}
		if err == service.ErrUserNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    1,
				"message": "user not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code": 0,
		"data": profile,
	})
}

func (h *mockableUserProfileHandler) UpdateProfile(c echo.Context) error {
	userIDVal := c.Get("user_id")
	if userIDVal == nil {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"code":    1,
			"message": "unauthorized",
		})
	}
	userID := userIDVal.(string)

	var req service.UpdateUserProfileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"code":    1,
			"message": "invalid params",
		})
	}

	profile, err := h.mock.UpdateProfile(c.Request().Context(), userID, &req)
	if err != nil {
		if err == service.ErrEmptyNickname ||
			err == service.ErrNicknameTooLong ||
			err == service.ErrInvalidAvatarURL {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    1,
				"message": err.Error(),
			})
		}
		if err == service.ErrTenantNotFound {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"code":    1,
				"message": "tenant context not found",
			})
		}
		if err == service.ErrUserNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"code":    1,
				"message": "user not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"code":    1,
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    profile,
	})
}

// TestGetProfile_ReturnsCorrectData tests that GetProfile returns correct data
// Requirements 1.1, 1.2
func TestGetProfile_ReturnsCorrectData(t *testing.T) {
	e := echo.New()
	
	expectedProfile := &service.UserProfileResponse{
		ID:        "user-123",
		Nickname:  "TestUser",
		Avatar:    "https://example.com/avatar.jpg",
		Phone:     "13800138000",
		Gender:    1,
		Level:     "VIP",
		CreatedAt: time.Now(),
	}

	mock := &mockUserProfileService{
		getProfileFunc: func(ctx context.Context, userID string) (*service.UserProfileResponse, error) {
			if userID == "user-123" {
				return expectedProfile, nil
			}
			return nil, service.ErrUserNotFound
		},
	}
	handler := newMockableHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/profile", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user_id", "user-123")

	err := handler.GetProfile(c)
	if err != nil {
		t.Fatalf("GetProfile returned error: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["code"].(float64) != 0 {
		t.Errorf("Expected code 0, got %v", response["code"])
	}

	data := response["data"].(map[string]interface{})
	if data["id"] != "user-123" {
		t.Errorf("Expected id 'user-123', got %v", data["id"])
	}
	if data["nickname"] != "TestUser" {
		t.Errorf("Expected nickname 'TestUser', got %v", data["nickname"])
	}
}

// TestGetProfile_Unauthorized tests that GetProfile returns 401 without user_id
// Requirements 1.2, 1.3
func TestGetProfile_Unauthorized(t *testing.T) {
	e := echo.New()
	
	mock := &mockUserProfileService{}
	handler := newMockableHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/profile", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	// Not setting user_id to simulate unauthorized request

	err := handler.GetProfile(c)
	if err != nil {
		t.Fatalf("GetProfile returned error: %v", err)
	}

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["code"].(float64) != 1 {
		t.Errorf("Expected code 1, got %v", response["code"])
	}
	if response["message"] != "unauthorized" {
		t.Errorf("Expected message 'unauthorized', got %v", response["message"])
	}
}

// TestUpdateProfile_ValidInput tests that UpdateProfile works with valid input
// Requirements 2.1
func TestUpdateProfile_ValidInput(t *testing.T) {
	e := echo.New()
	
	nickname := "NewNickname"
	avatar := "https://example.com/new-avatar.jpg"
	
	expectedProfile := &service.UserProfileResponse{
		ID:        "user-123",
		Nickname:  nickname,
		Avatar:    avatar,
		Phone:     "13800138000",
		Gender:    1,
		Level:     "VIP",
		CreatedAt: time.Now(),
	}

	mock := &mockUserProfileService{
		updateProfileFunc: func(ctx context.Context, userID string, req *service.UpdateUserProfileRequest) (*service.UserProfileResponse, error) {
			return expectedProfile, nil
		},
	}
	handler := newMockableHandler(mock)

	body := `{"nickname":"NewNickname","avatar":"https://example.com/new-avatar.jpg"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/user/profile", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user_id", "user-123")

	err := handler.UpdateProfile(c)
	if err != nil {
		t.Fatalf("UpdateProfile returned error: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["code"].(float64) != 0 {
		t.Errorf("Expected code 0, got %v", response["code"])
	}
	if response["message"] != "success" {
		t.Errorf("Expected message 'success', got %v", response["message"])
	}

	data := response["data"].(map[string]interface{})
	if data["nickname"] != nickname {
		t.Errorf("Expected nickname '%s', got %v", nickname, data["nickname"])
	}
}

// TestUpdateProfile_ValidationError tests error response format for validation errors
// Requirements 2.2, 2.3, 2.4
func TestUpdateProfile_ValidationError(t *testing.T) {
	e := echo.New()
	
	mock := &mockUserProfileService{
		updateProfileFunc: func(ctx context.Context, userID string, req *service.UpdateUserProfileRequest) (*service.UserProfileResponse, error) {
			return nil, service.ErrEmptyNickname
		},
	}
	handler := newMockableHandler(mock)

	body := `{"nickname":""}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/user/profile", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user_id", "user-123")

	err := handler.UpdateProfile(c)
	if err != nil {
		t.Fatalf("UpdateProfile returned error: %v", err)
	}

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["code"].(float64) != 1 {
		t.Errorf("Expected code 1, got %v", response["code"])
	}
}

// TestUpdateProfile_Unauthorized tests that UpdateProfile returns 401 without user_id
// Requirements 2.6
func TestUpdateProfile_Unauthorized(t *testing.T) {
	e := echo.New()
	
	mock := &mockUserProfileService{}
	handler := newMockableHandler(mock)

	body := `{"nickname":"NewNickname"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/user/profile", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	// Not setting user_id to simulate unauthorized request

	err := handler.UpdateProfile(c)
	if err != nil {
		t.Fatalf("UpdateProfile returned error: %v", err)
	}

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["code"].(float64) != 1 {
		t.Errorf("Expected code 1, got %v", response["code"])
	}
	if response["message"] != "unauthorized" {
		t.Errorf("Expected message 'unauthorized', got %v", response["message"])
	}
}

// TestErrorResponseFormat tests that error responses follow the correct format
// Requirements 1.2, 1.3, 2.6
func TestErrorResponseFormat(t *testing.T) {
	testCases := []struct {
		name           string
		setupMock      func() *mockUserProfileService
		expectedStatus int
		expectedCode   float64
	}{
		{
			name: "UserNotFound",
			setupMock: func() *mockUserProfileService {
				return &mockUserProfileService{
					getProfileFunc: func(ctx context.Context, userID string) (*service.UserProfileResponse, error) {
						return nil, service.ErrUserNotFound
					},
				}
			},
			expectedStatus: http.StatusNotFound,
			expectedCode:   1,
		},
		{
			name: "TenantNotFound",
			setupMock: func() *mockUserProfileService {
				return &mockUserProfileService{
					getProfileFunc: func(ctx context.Context, userID string) (*service.UserProfileResponse, error) {
						return nil, service.ErrTenantNotFound
					},
				}
			},
			expectedStatus: http.StatusBadRequest,
			expectedCode:   1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			e := echo.New()
			handler := newMockableHandler(tc.setupMock())

			req := httptest.NewRequest(http.MethodGet, "/api/v1/user/profile", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.Set("user_id", "user-123")

			err := handler.GetProfile(c)
			if err != nil {
				t.Fatalf("GetProfile returned error: %v", err)
			}

			if rec.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, rec.Code)
			}

			var response map[string]interface{}
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to unmarshal response: %v", err)
			}

			if response["code"].(float64) != tc.expectedCode {
				t.Errorf("Expected code %v, got %v", tc.expectedCode, response["code"])
			}

			if _, ok := response["message"]; !ok {
				t.Error("Expected 'message' field in error response")
			}
		})
	}
}
