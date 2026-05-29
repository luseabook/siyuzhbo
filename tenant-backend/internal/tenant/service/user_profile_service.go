package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/jackc/pgx/v5"
)

// UserProfileResponse represents the user profile data returned to clients
// Requirements 1.1: Return user's nickname, avatar, phone, gender, and registration date
type UserProfileResponse struct {
	ID        string    `json:"id"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	Phone     string    `json:"phone"`
	Gender    int       `json:"gender"`     // 0: unknown, 1: male, 2: female
	Level     string    `json:"level"`      // Member level
	CreatedAt time.Time `json:"created_at"` // Registration date
}

// UpdateUserProfileRequest represents the request to update user profile
// Requirements 2.1-2.5: Profile update with validation
type UpdateUserProfileRequest struct {
	Nickname *string `json:"nickname"`
	Avatar   *string `json:"avatar"`
	Gender   *int    `json:"gender"`
}

// Validation errors
var (
	ErrUserNotFound     = errors.New("user not found")
	ErrEmptyNickname    = errors.New("nickname cannot be empty")
	ErrNicknameTooLong  = errors.New("nickname exceeds 50 characters")
	ErrInvalidAvatarURL = errors.New("invalid avatar URL format")
	ErrTenantNotFound   = errors.New("tenant context not found")
)

// UserProfileService handles user profile operations
type UserProfileService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewUserProfileService creates a new UserProfileService
func NewUserProfileService(db *database.PostgresPool, log *logger.Logger) *UserProfileService {
	return &UserProfileService{db: db, log: log}
}

// GetProfile retrieves the user profile by user ID
// Requirements 1.1, 1.4, 3.1: Get profile with tenant isolation
func (s *UserProfileService) GetProfile(ctx context.Context, userID string) (*UserProfileResponse, error) {
	// Get tenant schema from context
	// Requirements 3.1: Only query data within the user's tenant schema
	schemaVal := ctx.Value("tenant_schema")
	if schemaVal == nil {
		return nil, ErrTenantNotFound
	}
	schema := schemaVal.(string)

	query := fmt.Sprintf(`
		SELECT id, nickname, avatar, phone, gender, level, created_at
		FROM %s.members
		WHERE id = $1 AND status != 'removed'
	`, schema)

	var profile UserProfileResponse
	var avatar, phone sql.NullString

	err := s.db.Pool().QueryRow(ctx, query, userID).Scan(
		&profile.ID,
		&profile.Nickname,
		&avatar,
		&phone,
		&profile.Gender,
		&profile.Level,
		&profile.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		s.log.Error("Failed to get user profile", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	// Set nullable fields
	if avatar.Valid {
		profile.Avatar = avatar.String
	}
	if phone.Valid {
		profile.Phone = phone.String
	}

	return &profile, nil
}

// ValidateUpdateRequest validates the update profile request
// Requirements 2.2, 2.3, 2.4: Validate nickname and avatar
func (s *UserProfileService) ValidateUpdateRequest(req *UpdateUserProfileRequest) error {
	// Validate nickname if provided
	// Requirements 2.2: Reject empty nickname
	// Requirements 2.3: Reject nickname exceeding 50 characters
	if req.Nickname != nil {
		nickname := strings.TrimSpace(*req.Nickname)
		if nickname == "" {
			return ErrEmptyNickname
		}
		if utf8.RuneCountInString(nickname) > 50 {
			return ErrNicknameTooLong
		}
	}

	// Validate avatar URL if provided
	// Requirements 2.4: Reject invalid avatar URL
	if req.Avatar != nil {
		avatar := strings.TrimSpace(*req.Avatar)
		if avatar != "" && !isValidAvatarURL(avatar) {
			return ErrInvalidAvatarURL
		}
	}

	// Validate gender if provided (0, 1, or 2)
	if req.Gender != nil {
		if *req.Gender < 0 || *req.Gender > 2 {
			return fmt.Errorf("invalid gender value: must be 0, 1, or 2")
		}
	}

	return nil
}

func isValidAvatarURL(str string) bool {
	return isValidURL(str) || isValidUploadPath(str)
}

// isValidURL checks if a string is a valid URL
func isValidURL(str string) bool {
	u, err := url.Parse(str)
	if err != nil {
		return false
	}
	// Must have scheme (http or https) and host
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func isValidUploadPath(str string) bool {
	if !strings.HasPrefix(str, "/uploads/") {
		return false
	}

	cleaned := path.Clean(str)
	return cleaned == str && strings.HasPrefix(cleaned, "/uploads/")
}

// UpdateProfile updates the user profile
// Requirements 2.1, 2.5, 3.2: Update profile with validation and tenant isolation
func (s *UserProfileService) UpdateProfile(ctx context.Context, userID string, req *UpdateUserProfileRequest) (*UserProfileResponse, error) {
	// Validate request
	if err := s.ValidateUpdateRequest(req); err != nil {
		return nil, err
	}

	// Get tenant schema from context
	// Requirements 3.2: Only modify data within the user's tenant schema
	schemaVal := ctx.Value("tenant_schema")
	if schemaVal == nil {
		return nil, ErrTenantNotFound
	}
	schema := schemaVal.(string)

	// Build dynamic update query for partial updates
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Nickname != nil {
		updates = append(updates, fmt.Sprintf("nickname = $%d", argIndex))
		args = append(args, strings.TrimSpace(*req.Nickname))
		argIndex++
	}

	if req.Avatar != nil {
		updates = append(updates, fmt.Sprintf("avatar = $%d", argIndex))
		avatar := strings.TrimSpace(*req.Avatar)
		if avatar == "" {
			args = append(args, sql.NullString{})
		} else {
			args = append(args, avatar)
		}
		argIndex++
	}

	if req.Gender != nil {
		updates = append(updates, fmt.Sprintf("gender = $%d", argIndex))
		args = append(args, *req.Gender)
		argIndex++
	}

	// If no fields to update, just return current profile
	if len(updates) == 0 {
		return s.GetProfile(ctx, userID)
	}

	// Add updated_at timestamp
	updates = append(updates, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	// Add user ID to args
	args = append(args, userID)

	query := fmt.Sprintf(`
		UPDATE %s.members 
		SET %s 
		WHERE id = $%d AND status != 'removed'
	`, schema, strings.Join(updates, ", "), argIndex)

	result, err := s.db.Pool().Exec(ctx, query, args...)
	if err != nil {
		s.log.Error("Failed to update user profile", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to update user profile: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, ErrUserNotFound
	}

	s.log.Info("User profile updated", "user_id", userID)

	// Return updated profile
	// Requirements 2.5: Return the updated profile data
	return s.GetProfile(ctx, userID)
}
