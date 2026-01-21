package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/config"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
	"live-commerce-admin/pkg/redis"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrTenantVerificationFailed = errors.New("tenant verification failed")
	ErrInvalidTenantToken       = errors.New("invalid tenant token")
	ErrTenantTokenExpired       = errors.New("tenant token expired")
)

// TenantClaims represents JWT claims for tenant system tokens
type TenantClaims struct {
	TenantID   string `json:"tenant_id"`
	TenantName string `json:"tenant_name"`
	jwt.RegisteredClaims
}

// TenantVerifyService handles tenant identity verification operations
// Implements Requirements 6.1, 6.2, 6.5
type TenantVerifyService struct {
	db          *database.PostgresPool
	redisClient *redis.Client
	log         *logger.Logger
	jwtSecret   []byte
	jwtExpire   time.Duration
}

// NewTenantVerifyService creates a new TenantVerifyService
func NewTenantVerifyService(db *database.PostgresPool, redisClient *redis.Client, log *logger.Logger, jwtConfig config.JWTConfig) *TenantVerifyService {
	return &TenantVerifyService{
		db:          db,
		redisClient: redisClient,
		log:         log,
		jwtSecret:   []byte(jwtConfig.Secret),
		jwtExpire:   time.Duration(jwtConfig.ExpireTime) * time.Hour,
	}
}

// VerifyTenant verifies tenant identity and returns service configuration and token
// Implements Requirement 6.1: WHEN Tenant_System启动 THEN Tenant_System SHALL 向Admin_System发送身份验证请求
func (s *TenantVerifyService) VerifyTenant(ctx context.Context, req *models.VerifyTenantRequest) (*models.VerifyTenantResponse, error) {
	// Query tenant from database
	var tenant models.Tenant
	query := `SELECT id, name, status, secret_key FROM public.tenants WHERE id = $1`
	row := s.db.QueryRow(ctx, query, req.TenantID)
	err := row.Scan(&tenant.ID, &tenant.Name, &tenant.Status, &tenant.SecretKey)
	if err != nil {
		s.log.Warn("Tenant verification failed: tenant not found", "tenant_id", req.TenantID)
		return &models.VerifyTenantResponse{
			Valid:   false,
			Message: "tenant not found",
		}, nil
	}

	// Verify secret key
	if tenant.SecretKey != req.SecretKey {
		s.log.Warn("Tenant verification failed: invalid secret key", "tenant_id", req.TenantID)
		return &models.VerifyTenantResponse{
			Valid:   false,
			Message: "invalid secret key",
		}, nil
	}

	// Check tenant status
	if tenant.Status != "active" {
		s.log.Warn("Tenant verification failed: tenant not active", "tenant_id", req.TenantID, "status", tenant.Status)
		return &models.VerifyTenantResponse{
			Valid:   false,
			Message: fmt.Sprintf("tenant is %s", tenant.Status),
		}, nil
	}

	// Generate JWT token for tenant
	token, expiresAt, err := s.generateTenantToken(&tenant)
	if err != nil {
		s.log.Error("Failed to generate tenant token", "tenant_id", req.TenantID, "error", err)
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Store token in Redis for validation
	if err := s.storeTenantToken(ctx, tenant.ID, token, expiresAt); err != nil {
		s.log.Warn("Failed to store tenant token in Redis", "tenant_id", req.TenantID, "error", err)
		// Continue anyway, token is still valid via JWT validation
	}

	// Get tenant service configuration
	config, err := s.getTenantServiceConfig(ctx, tenant.ID, tenant.Name)
	if err != nil {
		s.log.Warn("Failed to get tenant config", "tenant_id", req.TenantID, "error", err)
		// Return basic config if detailed config fails
		config = &models.TenantServiceConfig{
			TenantID:          tenant.ID,
			TenantName:        tenant.Name,
			HeartbeatInterval: 300, // 5 minutes default
		}
	}

	s.log.Info("Tenant verified successfully", "tenant_id", req.TenantID, "name", tenant.Name)

	return &models.VerifyTenantResponse{
		Valid:     true,
		Token:     token,
		ExpiresAt: expiresAt,
		Config:    config,
	}, nil
}


// HandleHeartbeat handles heartbeat from tenant system
// Implements Requirements 6.2, 6.5:
// - 6.2: WHILE Tenant_System运行中 THEN Tenant_System SHALL 每5分钟向Admin_System发送心跳请求
// - 6.5: WHEN Admin_System收到心跳请求 THEN Admin_System SHALL 验证租户状态并返回服务配置更新
func (s *TenantVerifyService) HandleHeartbeat(ctx context.Context, req *models.HeartbeatRequest) (*models.HeartbeatResponse, error) {
	// Validate tenant token
	claims, err := s.ValidateTenantToken(req.Token)
	if err != nil {
		s.log.Warn("Heartbeat failed: invalid token", "tenant_id", req.TenantID, "error", err)
		return &models.HeartbeatResponse{
			Valid:   false,
			Message: "invalid or expired token",
		}, nil
	}

	// Verify token belongs to the requesting tenant
	if claims.TenantID != req.TenantID {
		s.log.Warn("Heartbeat failed: token tenant mismatch", "token_tenant", claims.TenantID, "request_tenant", req.TenantID)
		return &models.HeartbeatResponse{
			Valid:   false,
			Message: "token does not match tenant",
		}, nil
	}

	// Verify tenant is still active
	var status string
	query := `SELECT status FROM public.tenants WHERE id = $1`
	row := s.db.QueryRow(ctx, query, req.TenantID)
	err = row.Scan(&status)
	if err != nil {
		s.log.Warn("Heartbeat failed: tenant not found", "tenant_id", req.TenantID)
		return &models.HeartbeatResponse{
			Valid:   false,
			Message: "tenant not found",
		}, nil
	}

	if status != "active" {
		s.log.Warn("Heartbeat failed: tenant not active", "tenant_id", req.TenantID, "status", status)
		return &models.HeartbeatResponse{
			Valid:   false,
			Message: fmt.Sprintf("tenant is %s", status),
		}, nil
	}

	// Update heartbeat timestamp in Redis
	if err := s.updateHeartbeat(ctx, req.TenantID, req.Status); err != nil {
		s.log.Warn("Failed to update heartbeat timestamp", "tenant_id", req.TenantID, "error", err)
	}

	// Get updated service configuration
	config, err := s.getTenantServiceConfig(ctx, req.TenantID, claims.TenantName)
	if err != nil {
		s.log.Warn("Failed to get tenant config for heartbeat", "tenant_id", req.TenantID, "error", err)
		config = &models.TenantServiceConfig{
			TenantID:          req.TenantID,
			TenantName:        claims.TenantName,
			HeartbeatInterval: 300,
		}
	}

	s.log.Debug("Heartbeat processed", "tenant_id", req.TenantID, "status", req.Status)

	return &models.HeartbeatResponse{
		Valid:         true,
		ConfigUpdates: config,
	}, nil
}

// ValidateTenantToken validates a tenant JWT token and returns claims
func (s *TenantVerifyService) ValidateTenantToken(tokenString string) (*TenantClaims, error) {
	claims := &TenantClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return nil, ErrInvalidTenantToken
	}

	if !token.Valid {
		return nil, ErrInvalidTenantToken
	}

	// Check if token is expired
	if claims.ExpiresAt != nil && claims.ExpiresAt.Before(time.Now()) {
		return nil, ErrTenantTokenExpired
	}

	return claims, nil
}

// generateTenantToken generates a JWT token for tenant system
func (s *TenantVerifyService) generateTenantToken(tenant *models.Tenant) (string, time.Time, error) {
	expiresAt := time.Now().Add(s.jwtExpire)
	claims := &TenantClaims{
		TenantID:   tenant.ID,
		TenantName: tenant.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   tenant.ID,
			Issuer:    "live-commerce-admin",
			Audience:  jwt.ClaimStrings{"tenant-system"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expiresAt, nil
}

// storeTenantToken stores tenant token in Redis
func (s *TenantVerifyService) storeTenantToken(ctx context.Context, tenantID, token string, expiresAt time.Time) error {
	key := fmt.Sprintf("tenant:token:%s", tenantID)
	ttl := time.Until(expiresAt)
	return s.redisClient.Set(ctx, key, token, ttl)
}

// updateHeartbeat updates the heartbeat timestamp for a tenant
func (s *TenantVerifyService) updateHeartbeat(ctx context.Context, tenantID, status string) error {
	key := fmt.Sprintf("tenant:heartbeat:%s", tenantID)
	value := fmt.Sprintf("%s:%d", status, time.Now().Unix())
	// Store heartbeat with 10 minute TTL (2x heartbeat interval)
	return s.redisClient.Set(ctx, key, value, 10*time.Minute)
}

// getTenantServiceConfig retrieves the service configuration for a tenant
func (s *TenantVerifyService) getTenantServiceConfig(ctx context.Context, tenantID, tenantName string) (*models.TenantServiceConfig, error) {
	config := &models.TenantServiceConfig{
		TenantID:          tenantID,
		TenantName:        tenantName,
		HeartbeatInterval: 300, // 5 minutes default
		PushEnabled:       true,
	}

	// Get tenant config from database
	query := `
		SELECT traffic_quota, used_traffic, max_rooms, max_products, max_members
		FROM public.tenant_configs
		WHERE tenant_id = $1
	`
	row := s.db.QueryRow(ctx, query, tenantID)
	var trafficQuota, usedTraffic float64
	var maxRooms, maxProducts, maxMembers int
	err := row.Scan(&trafficQuota, &usedTraffic, &maxRooms, &maxProducts, &maxMembers)
	if err != nil {
		// Return default config if not found
		return config, nil
	}

	config.TrafficQuota = trafficQuota
	config.RemainingTraffic = trafficQuota - usedTraffic
	config.MaxRooms = maxRooms
	config.MaxProducts = maxProducts
	config.MaxMembers = maxMembers

	// Get prepaid balance from traffic allocations
	balanceQuery := `
		SELECT COALESCE(prepaid_balance, 0)
		FROM public.traffic_allocations
		WHERE tenant_id = $1
	`
	row = s.db.QueryRow(ctx, balanceQuery, tenantID)
	var prepaidBalance float64
	if err := row.Scan(&prepaidBalance); err == nil {
		config.PrepaidBalance = prepaidBalance
	}

	// Check push permission
	pushQuery := `
		SELECT push_enabled
		FROM public.tenant_push_permissions
		WHERE tenant_id = $1
	`
	row = s.db.QueryRow(ctx, pushQuery, tenantID)
	var pushEnabled bool
	if err := row.Scan(&pushEnabled); err == nil {
		config.PushEnabled = pushEnabled
	}

	return config, nil
}

// GetTenantHeartbeatStatus gets the last heartbeat status for a tenant
func (s *TenantVerifyService) GetTenantHeartbeatStatus(ctx context.Context, tenantID string) (string, time.Time, error) {
	key := fmt.Sprintf("tenant:heartbeat:%s", tenantID)
	value, err := s.redisClient.Get(ctx, key)
	if err != nil {
		return "", time.Time{}, err
	}

	// Parse value format: "status:timestamp"
	var status string
	var timestamp int64
	_, err = fmt.Sscanf(value, "%s:%d", &status, &timestamp)
	if err != nil {
		return "", time.Time{}, err
	}

	return status, time.Unix(timestamp, 0), nil
}
