package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/golang-jwt/jwt/v5"
)

// OperatorAuthService handles operator authentication
type OperatorAuthService struct {
	db              *database.PostgresPool
	repo            *repository.OperatorRepository
	log             *logger.Logger
	jwtSecret       string
	jwtConfigSvc    *JWTConfigService // For SaaS multi-tenant JWT support
}

// NewOperatorAuthService creates a new OperatorAuthService with static JWT secret
func NewOperatorAuthService(db *database.PostgresPool, log *logger.Logger, jwtSecret string) *OperatorAuthService {
	return &OperatorAuthService{
		db:        db,
		repo:      repository.NewOperatorRepository(db),
		log:       log,
		jwtSecret: jwtSecret,
	}
}

// NewOperatorAuthServiceWithJWTProvider creates a new OperatorAuthService with dynamic JWT support
func NewOperatorAuthServiceWithJWTProvider(db *database.PostgresPool, log *logger.Logger, jwtConfigSvc *JWTConfigService, defaultSecret string) *OperatorAuthService {
	return &OperatorAuthService{
		db:           db,
		repo:         repository.NewOperatorRepository(db),
		log:          log,
		jwtSecret:    defaultSecret,
		jwtConfigSvc: jwtConfigSvc,
	}
}

// getJWTSecret returns the JWT secret for a tenant (SaaS support)
func (s *OperatorAuthService) getJWTSecret(ctx context.Context, tenantID string) string {
	if s.jwtConfigSvc != nil {
		return s.jwtConfigSvc.GetOperatorSecret(ctx, tenantID)
	}
	return s.jwtSecret
}

// OperatorClaims represents JWT claims for operator
type OperatorClaims struct {
	OperatorID string `json:"operator_id"`
	TenantID   string `json:"tenant_id"`
	Username   string `json:"username"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	jwt.RegisteredClaims
}

// LoginRequest represents login request
type LoginRequest struct {
	Username string `json:"username"` // phone number
	Password string `json:"password"`
}

// LoginResponse represents login response
type LoginResponse struct {
	Token    string        `json:"token"`
	TenantID string        `json:"tenant_id"`
	Operator *OperatorInfo `json:"operator"`
}

// OperatorInfo represents operator info in response
type OperatorInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
	Avatar string `json:"avatar"`
	Role   string `json:"role"`
}

// Login authenticates operator and returns JWT token
func (s *OperatorAuthService) Login(ctx context.Context, tenantID string, req *LoginRequest, clientIP string) (*LoginResponse, error) {
	schema := database.GetSchemaName(tenantID)
	s.log.Info("Login attempt", "tenant_id", tenantID, "schema", schema, "username", req.Username)

	// Get operator by username
	operator, err := s.repo.GetByUsername(ctx, schema, req.Username)
	if err != nil {
		s.log.Error("Failed to get operator", "error", err, "schema", schema, "username", req.Username)
		if err == repository.ErrOperatorNotFound {
			return nil, fmt.Errorf("用户名或密码错误")
		}
		return nil, fmt.Errorf("登录失败: %w", err)
	}

	s.log.Info("Operator found", "operator_id", operator.ID, "status", operator.Status)

	// Check if operator is disabled
	if operator.Status != "active" {
		return nil, fmt.Errorf("账号已被禁用")
	}

	// Validate password
	if err := s.repo.ValidatePassword(operator, req.Password); err != nil {
		s.log.Error("Password validation failed", "error", err)
		return nil, fmt.Errorf("用户名或密码错误")
	}

	// Generate JWT token with tenant-specific secret
	token, err := s.generateToken(ctx, operator, tenantID)
	if err != nil {
		return nil, fmt.Errorf("生成令牌失败: %w", err)
	}

	// Update last login
	_ = s.repo.UpdateLastLogin(ctx, schema, operator.ID, clientIP)

	s.log.Info("Operator logged in", "tenant_id", tenantID, "operator_id", operator.ID, "username", operator.Username)

	return &LoginResponse{
		Token:    token,
		TenantID: tenantID,
		Operator: &OperatorInfo{
			ID:     operator.ID,
			Name:   operator.Name,
			Phone:  operator.Phone,
			Email:  operator.Email,
			Avatar: operator.Avatar,
			Role:   operator.Role,
		},
	}, nil
}

// generateToken generates JWT token for operator
func (s *OperatorAuthService) generateToken(ctx context.Context, operator *repository.Operator, tenantID string) (string, error) {
	// Get expire hours from config
	expireHours := 168 // Default 7 days
	if s.jwtConfigSvc != nil {
		expireHours = s.jwtConfigSvc.GetOperatorExpireHours(ctx, tenantID)
	}

	claims := &OperatorClaims{
		OperatorID: operator.ID,
		TenantID:   tenantID,
		Username:   operator.Username,
		Name:       operator.Name,
		Role:       operator.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   operator.ID,
		},
	}

	// Get tenant-specific JWT secret
	secret := s.getJWTSecret(ctx, tenantID)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateToken validates JWT token and returns claims
func (s *OperatorAuthService) ValidateToken(tokenString string) (*OperatorClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &OperatorClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*OperatorClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// ValidateTokenForTenant validates JWT token with tenant-specific secret
func (s *OperatorAuthService) ValidateTokenForTenant(ctx context.Context, tokenString, tenantID string) (*OperatorClaims, error) {
	secret := s.getJWTSecret(ctx, tenantID)
	
	token, err := jwt.ParseWithClaims(tokenString, &OperatorClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*OperatorClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// ChangePassword changes operator password
func (s *OperatorAuthService) ChangePassword(ctx context.Context, tenantID, operatorID, oldPassword, newPassword string) error {
	schema := database.GetSchemaName(tenantID)

	// Get operator by ID
	operator, err := s.repo.GetByID(ctx, schema, operatorID)
	if err != nil {
		return err
	}

	// Validate old password
	if err := s.repo.ValidatePassword(operator, oldPassword); err != nil {
		return fmt.Errorf("原密码错误")
	}

	// Update password
	if err := s.repo.UpdatePassword(ctx, schema, operator.ID, newPassword); err != nil {
		return err
	}

	s.log.Info("Operator password changed", "tenant_id", tenantID, "operator_id", operatorID)
	return nil
}
