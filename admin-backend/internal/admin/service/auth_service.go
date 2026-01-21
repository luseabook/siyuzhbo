package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/internal/config"
	"live-commerce-admin/pkg/redis"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserDisabled       = errors.New("user is disabled")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
)

// AdminClaims represents JWT claims for admin users
type AdminClaims struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	Permissions []string `json:"permissions"`
	jwt.RegisteredClaims
}

// AuthService handles authentication operations
type AuthService struct {
	userRepo    *repository.AdminUserRepository
	logRepo     *repository.LogRepository
	redisClient *redis.Client
	jwtSecret   []byte
	jwtExpire   time.Duration
}

// NewAuthService creates a new AuthService
func NewAuthService(
	userRepo *repository.AdminUserRepository,
	redisClient *redis.Client,
	jwtConfig config.JWTConfig,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		redisClient: redisClient,
		jwtSecret:   []byte(jwtConfig.Secret),
		jwtExpire:   time.Duration(jwtConfig.ExpireTime) * time.Hour,
	}
}

// NewAuthServiceWithLogs creates a new AuthService with log repository
func NewAuthServiceWithLogs(
	userRepo *repository.AdminUserRepository,
	logRepo *repository.LogRepository,
	redisClient *redis.Client,
	jwtConfig config.JWTConfig,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		logRepo:     logRepo,
		redisClient: redisClient,
		jwtSecret:   []byte(jwtConfig.Secret),
		jwtExpire:   time.Duration(jwtConfig.ExpireTime) * time.Hour,
	}
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(ctx context.Context, req *models.LoginRequest, ip string) (*models.LoginResponse, error) {
	// Helper to record login log
	recordLoginLog := func(userID, username string, success bool) {
		if s.logRepo != nil {
			log := &models.LoginLog{
				UserID:    userID,
				Username:  username,
				IPAddress: ip,
				Success:   success,
			}
			go func() {
				_ = s.logRepo.CreateLoginLog(ctx, log)
			}()
		}
	}

	// Get user by username
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			recordLoginLog("", req.Username, false)
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Check user status
	if user.Status != "active" {
		recordLoginLog(user.ID, user.Username, false)
		return nil, ErrUserDisabled
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		recordLoginLog(user.ID, user.Username, false)
		return nil, ErrInvalidCredentials
	}

	// Get user permissions
	permissions, err := s.userRepo.GetUserPermissions(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}

	// Generate tokens
	token, expiresAt, err := s.generateToken(user, permissions)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	refreshToken, err := s.generateRefreshToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token in Redis
	err = s.storeRefreshToken(ctx, user.ID, refreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	// Update login info
	_ = s.userRepo.UpdateLoginInfo(ctx, user.ID, ip)

	// Record successful login
	recordLoginLog(user.ID, user.Username, true)

	// Clear password hash before returning
	user.PasswordHash = ""

	return &models.LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		User:         user,
	}, nil
}

// Logout invalidates user tokens
func (s *AuthService) Logout(ctx context.Context, userID string) error {
	// Delete refresh token from Redis
	key := fmt.Sprintf("admin:refresh_token:%s", userID)
	return s.redisClient.Delete(ctx, key)
}

// RefreshToken refreshes the access token
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*models.RefreshTokenResponse, error) {
	// Parse refresh token
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(refreshToken, claims, func(token *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	userID := claims.Subject
	if userID == "" {
		return nil, ErrInvalidToken
	}

	// Verify refresh token in Redis
	key := fmt.Sprintf("admin:refresh_token:%s", userID)
	storedToken, err := s.redisClient.Get(ctx, key)
	if err != nil || storedToken != refreshToken {
		return nil, ErrInvalidToken
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if user.Status != "active" {
		return nil, ErrUserDisabled
	}

	// Get permissions
	permissions, err := s.userRepo.GetUserPermissions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}

	// Generate new access token
	newToken, expiresAt, err := s.generateToken(user, permissions)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &models.RefreshTokenResponse{
		Token:     newToken,
		ExpiresAt: expiresAt,
	}, nil
}

// ValidateToken validates a JWT token and returns claims
func (s *AuthService) ValidateToken(tokenString string) (*AdminClaims, error) {
	claims := &AdminClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return nil, ErrInvalidToken
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// generateToken generates a JWT access token
func (s *AuthService) generateToken(user *models.AdminUser, permissions []string) (string, time.Time, error) {
	expiresAt := time.Now().Add(s.jwtExpire)
	claims := &AdminClaims{
		UserID:      user.ID,
		Username:    user.Username,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID,
			Issuer:    "live-commerce-admin",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expiresAt, nil
}

// generateRefreshToken generates a refresh token
func (s *AuthService) generateRefreshToken(userID string) (string, error) {
	claims := &jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)), // 7 days
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Subject:   userID,
		ID:        uuid.New().String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// storeRefreshToken stores refresh token in Redis
func (s *AuthService) storeRefreshToken(ctx context.Context, userID, token string) error {
	key := fmt.Sprintf("admin:refresh_token:%s", userID)
	return s.redisClient.Set(ctx, key, token, 7*24*time.Hour)
}

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword checks if password matches hash
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
