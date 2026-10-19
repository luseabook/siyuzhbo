package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/sms"
	"live-commerce-tenant/pkg/wechat"

	"github.com/golang-jwt/jwt/v5"
)

// UserAuthService handles user authentication
type UserAuthService struct {
	db             *database.PostgresPool
	log            *logger.Logger
	shopConfigSvc  *ShopConfigService
	jwtSecret      string
	jwtExpireHours int
	jwtConfigSvc   *JWTConfigService // For SaaS multi-tenant JWT support
	codeStore      *VerificationCodeStore
}

// SetCodeStore wires the Redis-backed verification code store used by phone login.
func (s *UserAuthService) SetCodeStore(store *VerificationCodeStore) {
	s.codeStore = store
}

// NewUserAuthService creates a new user auth service
func NewUserAuthService(db *database.PostgresPool, log *logger.Logger, shopConfigSvc *ShopConfigService, jwtSecret string) *UserAuthService {
	return &UserAuthService{
		db:             db,
		log:            log,
		shopConfigSvc:  shopConfigSvc,
		jwtSecret:      jwtSecret,
		jwtExpireHours: 168, // 7 days
	}
}

// NewUserAuthServiceWithJWTProvider creates a new user auth service with dynamic JWT support
func NewUserAuthServiceWithJWTProvider(db *database.PostgresPool, log *logger.Logger, shopConfigSvc *ShopConfigService, jwtConfigSvc *JWTConfigService, defaultSecret string) *UserAuthService {
	return &UserAuthService{
		db:             db,
		log:            log,
		shopConfigSvc:  shopConfigSvc,
		jwtSecret:      defaultSecret,
		jwtExpireHours: 168,
		jwtConfigSvc:   jwtConfigSvc,
	}
}

// getJWTSecret returns the JWT secret for a tenant (SaaS support)
func (s *UserAuthService) getJWTSecret(ctx context.Context, tenantID string) string {
	if s.jwtConfigSvc != nil {
		return s.jwtConfigSvc.GetUserSecret(ctx, tenantID)
	}
	return s.jwtSecret
}

// getJWTExpireHours returns the JWT expire hours for a tenant
func (s *UserAuthService) getJWTExpireHours(ctx context.Context, tenantID string) int {
	if s.jwtConfigSvc != nil {
		return s.jwtConfigSvc.GetUserExpireHours(ctx, tenantID)
	}
	return s.jwtExpireHours
}

// UserInfo represents user information
type UserInfo struct {
	ID        string `json:"id"`
	Phone     string `json:"phone"`
	Nickname  string `json:"nickname"`
	Avatar    string `json:"avatar"`
	OpenID    string `json:"openid,omitempty"`
	UnionID   string `json:"unionid,omitempty"`
	CreatedAt string `json:"created_at"`
}

// UserLoginResponse represents login response
type UserLoginResponse struct {
	Token string    `json:"token"`
	User  *UserInfo `json:"user"`
}

// PhoneLogin handles phone + verification code login
func (s *UserAuthService) PhoneLogin(ctx context.Context, tenantSchema, phone, code string) (*UserLoginResponse, error) {
	if code == "" {
		return nil, errors.New("verification code is required")
	}

	// A code only counts if it was issued for this tenant and phone and has not
	// expired. Any non-empty code must not be accepted.
	tenantID := database.GetTenantIDFromSchema(tenantSchema)
	if s.codeStore == nil {
		return nil, ErrSMSNotReady
	}
	if err := s.codeStore.Verify(ctx, tenantID, phone, code); err != nil {
		return nil, err
	}

	// Find or create user
	user, err := s.findOrCreateUserByPhone(ctx, tenantSchema, phone)
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}

	// Generate JWT token with tenant-specific secret
	token, err := s.generateTokenForTenant(ctx, user.ID, tenantSchema, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &UserLoginResponse{
		Token: token,
		User:  user,
	}, nil
}

// SendVerificationCode issues a code and delivers it through the tenant's SMS
// provider. It fails closed when no provider is configured.
func (s *UserAuthService) SendVerificationCode(ctx context.Context, tenantSchema, phone string) error {
	if s.codeStore == nil {
		return ErrSMSNotReady
	}

	tenantID := database.GetTenantIDFromSchema(tenantSchema)
	code, err := s.codeStore.Issue(ctx, tenantID, phone)
	if err != nil {
		return err
	}
	if err := s.sendSMS(ctx, tenantSchema, phone, code); err != nil {
		s.codeStore.Discard(ctx, tenantID, phone)
		return err
	}
	return nil
}

// sendSMS delivers the code through the tenant's configured provider.
func (s *UserAuthService) sendSMS(ctx context.Context, tenantSchema, phone, code string) error {
	templateCode := strings.TrimSpace(os.Getenv("SMS_VERIFY_TEMPLATE_CODE"))
	if templateCode == "" {
		return ErrSMSNotReady
	}

	conn, err := s.db.WithSchema(ctx, tenantSchema)
	if err != nil {
		return ErrSMSNotReady
	}
	defer conn.Release()

	var provider, accessKeyID, accessKeySecret, signName string
	var enabled bool
	err = conn.QueryRow(ctx, `
		SELECT provider, access_key_id, access_key_secret, sign_name, enabled
		FROM sms_config WHERE enabled = true ORDER BY is_primary DESC LIMIT 1
	`).Scan(&provider, &accessKeyID, &accessKeySecret, &signName, &enabled)
	if err != nil || !enabled || accessKeyID == "" || accessKeySecret == "" || signName == "" {
		return ErrSMSNotReady
	}
	if provider != "" && provider != "aliyun" {
		return fmt.Errorf("unsupported SMS provider: %s", provider)
	}

	client, err := sms.NewClient(sms.Config{
		AccessKeyID:     accessKeyID,
		AccessKeySecret: accessKeySecret,
		SignName:        signName,
	})
	if err != nil {
		return err
	}
	if err := client.SendSMS(ctx, phone, templateCode, map[string]string{"code": code}); err != nil {
		return fmt.Errorf("failed to send verification code: %w", err)
	}
	return nil
}

// WxMiniProgramLogin handles WeChat mini program login
func (s *UserAuthService) WxMiniProgramLogin(ctx context.Context, tenantSchema, code string) (*UserLoginResponse, error) {
	// Get mini program config
	appID, appSecret, err := s.shopConfigSvc.GetMiniProgramConfig(ctx, tenantSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to get mini program config: %w", err)
	}

	if appID == "" || appSecret == "" {
		return nil, errors.New("mini program not configured, please set AppID and AppSecret in admin panel")
	}

	// Call WeChat code2session API
	client := wechat.NewMiniProgramClient(appID, appSecret)
	sessionResp, err := client.Code2Session(code)
	if err != nil {
		s.log.Error("WeChat code2session failed", "error", err)
		return nil, fmt.Errorf("WeChat login failed: %w", err)
	}

	// Find or create user
	user, err := s.findOrCreateUserByOpenID(ctx, tenantSchema, sessionResp.OpenID, sessionResp.UnionID, "miniprogram")
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}

	// Save session_key for later use
	if err := s.saveSessionKey(ctx, tenantSchema, user.ID, sessionResp.SessionKey); err != nil {
		s.log.Warn("failed to save session_key", "error", err)
	}

	// Generate JWT token
	token, err := s.generateToken(user.ID, tenantSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &UserLoginResponse{
		Token: token,
		User:  user,
	}, nil
}

// WxOfficialAccountLogin handles WeChat official account OAuth login
func (s *UserAuthService) WxOfficialAccountLogin(ctx context.Context, tenantSchema, code string) (*UserLoginResponse, error) {
	// Get official account config
	appID, appSecret, err := s.shopConfigSvc.GetWechatConfig(ctx, tenantSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to get official account config: %w", err)
	}

	if appID == "" || appSecret == "" {
		return nil, errors.New("official account not configured, please set AppID and AppSecret in admin panel")
	}

	// Call WeChat OAuth API
	client := wechat.NewOfficialAccountClient(appID, appSecret)
	tokenResp, err := client.GetOAuth2AccessToken(code)
	if err != nil {
		s.log.Error("WeChat OAuth failed", "error", err)
		return nil, fmt.Errorf("WeChat login failed: %w", err)
	}

	// Get user info if scope is snsapi_userinfo
	var nickname, avatar string
	if tokenResp.Scope == "snsapi_userinfo" {
		userInfo, err := client.GetUserInfo(tokenResp.AccessToken, tokenResp.OpenID)
		if err == nil {
			nickname = userInfo.Nickname
			avatar = userInfo.HeadImgURL
		}
	}

	// Find or create user
	user, err := s.findOrCreateUserByOpenID(ctx, tenantSchema, tokenResp.OpenID, tokenResp.UnionID, "wechat")
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}

	// Update user info
	if nickname != "" || avatar != "" {
		s.updateUserInfo(ctx, tenantSchema, user.ID, nickname, avatar)
		if nickname != "" {
			user.Nickname = nickname
		}
		if avatar != "" {
			user.Avatar = avatar
		}
	}

	// Generate JWT token
	token, err := s.generateToken(user.ID, tenantSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &UserLoginResponse{
		Token: token,
		User:  user,
	}, nil
}

// WxPhoneLogin handles WeChat phone number quick login (mini program)
func (s *UserAuthService) WxPhoneLogin(ctx context.Context, tenantSchema, code, phoneCode string) (*UserLoginResponse, error) {
	// Get mini program config
	appID, appSecret, err := s.shopConfigSvc.GetMiniProgramConfig(ctx, tenantSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to get mini program config: %w", err)
	}

	if appID == "" || appSecret == "" {
		return nil, errors.New("mini program not configured")
	}

	client := wechat.NewMiniProgramClient(appID, appSecret)

	// Get openid first
	sessionResp, err := client.Code2Session(code)
	if err != nil {
		return nil, fmt.Errorf("WeChat login failed: %w", err)
	}

	// Get access_token
	tokenResp, err := client.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access_token: %w", err)
	}

	// Get phone number
	phoneResp, err := client.GetPhoneNumber(tokenResp.AccessToken, phoneCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get phone number: %w", err)
	}

	phone := phoneResp.PhoneInfo.PurePhoneNumber
	if phone == "" {
		phone = phoneResp.PhoneInfo.PhoneNumber
	}

	// Find or create user with both phone and openid
	user, err := s.findOrCreateUserByPhoneAndOpenID(ctx, tenantSchema, phone, sessionResp.OpenID, sessionResp.UnionID)
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}

	// Generate JWT token
	token, err := s.generateToken(user.ID, tenantSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &UserLoginResponse{
		Token: token,
		User:  user,
	}, nil
}


// findOrCreateUserByPhone finds or creates user by phone
func (s *UserAuthService) findOrCreateUserByPhone(ctx context.Context, tenantSchema, phone string) (*UserInfo, error) {
	// Find user first (数据库没有 deleted_at 字段)
	query := fmt.Sprintf(`
		SELECT id, phone, COALESCE(nickname, ''), COALESCE(avatar, ''), created_at
		FROM %s.members WHERE phone = $1
	`, tenantSchema)

	var user UserInfo
	var createdAt time.Time
	err := s.db.Pool().QueryRow(ctx, query, phone).Scan(
		&user.ID, &user.Phone, &user.Nickname, &user.Avatar, &createdAt,
	)
	if err == nil {
		user.CreatedAt = createdAt.Format(time.RFC3339)
		return &user, nil
	}

	// User not found, create new user
	userID := generateUserID()
	nickname := "User" + phone[7:] // Use last 4 digits as default nickname

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.members (id, phone, nickname, status, created_at, updated_at)
		VALUES ($1, $2, $3, 'active', NOW(), NOW())
		RETURNING id, phone, nickname, COALESCE(avatar, ''), created_at
	`, tenantSchema)

	err = s.db.Pool().QueryRow(ctx, insertQuery, userID, phone, nickname).Scan(
		&user.ID, &user.Phone, &user.Nickname, &user.Avatar, &createdAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	user.CreatedAt = createdAt.Format(time.RFC3339)
	return &user, nil
}

// findOrCreateUserByOpenID finds or creates user by OpenID
func (s *UserAuthService) findOrCreateUserByOpenID(ctx context.Context, tenantSchema, openID, unionID, source string) (*UserInfo, error) {
	// Find user by openid (数据库字段是 openid, 不是 wx_openid)
	query := fmt.Sprintf(`
		SELECT id, COALESCE(phone, ''), COALESCE(nickname, ''), COALESCE(avatar, ''), 
			COALESCE(openid, ''), COALESCE(unionid, ''), created_at
		FROM %s.members WHERE openid = $1
	`, tenantSchema)

	var user UserInfo
	var createdAt time.Time
	err := s.db.Pool().QueryRow(ctx, query, openID).Scan(
		&user.ID, &user.Phone, &user.Nickname, &user.Avatar,
		&user.OpenID, &user.UnionID, &createdAt,
	)
	if err == nil {
		user.CreatedAt = createdAt.Format(time.RFC3339)
		return &user, nil
	}

	// Try to find by unionid if available
	if unionID != "" {
		query = fmt.Sprintf(`
			SELECT id, COALESCE(phone, ''), COALESCE(nickname, ''), COALESCE(avatar, ''),
				COALESCE(openid, ''), COALESCE(unionid, ''), created_at
			FROM %s.members WHERE unionid = $1
		`, tenantSchema)

		err = s.db.Pool().QueryRow(ctx, query, unionID).Scan(
			&user.ID, &user.Phone, &user.Nickname, &user.Avatar,
			&user.OpenID, &user.UnionID, &createdAt,
		)
		if err == nil {
			// Update openid
			updateQuery := fmt.Sprintf(`UPDATE %s.members SET openid = $1 WHERE id = $2`, tenantSchema)
			s.db.Pool().Exec(ctx, updateQuery, openID, user.ID)
			user.OpenID = openID
			user.CreatedAt = createdAt.Format(time.RFC3339)
			return &user, nil
		}
	}

	// User not found, create new user
	userID := generateUserID()
	nickname := "WechatUser"

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.members (id, nickname, openid, unionid, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 'active', NOW(), NOW())
		RETURNING id, COALESCE(phone, ''), nickname, COALESCE(avatar, ''), openid, COALESCE(unionid, ''), created_at
	`, tenantSchema)

	err = s.db.Pool().QueryRow(ctx, insertQuery, userID, nickname, openID, unionID).Scan(
		&user.ID, &user.Phone, &user.Nickname, &user.Avatar,
		&user.OpenID, &user.UnionID, &createdAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	user.CreatedAt = createdAt.Format(time.RFC3339)
	return &user, nil
}

// findOrCreateUserByPhoneAndOpenID finds or creates user by phone and OpenID
// This method handles account merging when user has both phone and openid
func (s *UserAuthService) findOrCreateUserByPhoneAndOpenID(ctx context.Context, tenantSchema, phone, openID, unionID string) (*UserInfo, error) {
	var phoneUser, openidUser *UserInfo
	var phoneCreatedAt, openidCreatedAt time.Time

	// Find by phone first
	phoneQuery := fmt.Sprintf(`
		SELECT id, phone, COALESCE(nickname, ''), COALESCE(avatar, ''),
			COALESCE(openid, ''), COALESCE(unionid, ''), created_at
		FROM %s.members WHERE phone = $1
	`, tenantSchema)

	var pu UserInfo
	err := s.db.Pool().QueryRow(ctx, phoneQuery, phone).Scan(
		&pu.ID, &pu.Phone, &pu.Nickname, &pu.Avatar,
		&pu.OpenID, &pu.UnionID, &phoneCreatedAt,
	)
	if err == nil {
		phoneUser = &pu
	}

	// Find by openid
	openidQuery := fmt.Sprintf(`
		SELECT id, COALESCE(phone, ''), COALESCE(nickname, ''), COALESCE(avatar, ''),
			COALESCE(openid, ''), COALESCE(unionid, ''), created_at
		FROM %s.members WHERE openid = $1
	`, tenantSchema)

	var ou UserInfo
	err = s.db.Pool().QueryRow(ctx, openidQuery, openID).Scan(
		&ou.ID, &ou.Phone, &ou.Nickname, &ou.Avatar,
		&ou.OpenID, &ou.UnionID, &openidCreatedAt,
	)
	if err == nil {
		openidUser = &ou
	}

	// Case 1: Both users exist and are different - need to merge
	if phoneUser != nil && openidUser != nil && phoneUser.ID != openidUser.ID {
		s.log.Info("Merging accounts", "phone_user_id", phoneUser.ID, "openid_user_id", openidUser.ID)

		// Keep the phone user (usually has more data), update with openid
		updateQuery := fmt.Sprintf(`
			UPDATE %s.members SET 
				openid = $1, 
				unionid = COALESCE(NULLIF($2, ''), unionid),
				nickname = COALESCE(NULLIF(nickname, ''), $3),
				avatar = COALESCE(NULLIF(avatar, ''), $4),
				updated_at = NOW()
			WHERE id = $5
		`, tenantSchema)
		s.db.Pool().Exec(ctx, updateQuery, openID, unionID, openidUser.Nickname, openidUser.Avatar, phoneUser.ID)

		// Transfer data from openid user to phone user (orders, collections, etc.)
		s.transferUserData(ctx, tenantSchema, openidUser.ID, phoneUser.ID)

		// Delete the openid-only user
		deleteQuery := fmt.Sprintf(`DELETE FROM %s.members WHERE id = $1`, tenantSchema)
		s.db.Pool().Exec(ctx, deleteQuery, openidUser.ID)

		phoneUser.OpenID = openID
		if unionID != "" {
			phoneUser.UnionID = unionID
		}
		if phoneUser.Nickname == "" && openidUser.Nickname != "" {
			phoneUser.Nickname = openidUser.Nickname
		}
		if phoneUser.Avatar == "" && openidUser.Avatar != "" {
			phoneUser.Avatar = openidUser.Avatar
		}
		phoneUser.CreatedAt = phoneCreatedAt.Format(time.RFC3339)
		return phoneUser, nil
	}

	// Case 2: Only phone user exists
	if phoneUser != nil {
		// Update openid if needed
		if phoneUser.OpenID == "" && openID != "" {
			updateQuery := fmt.Sprintf(`UPDATE %s.members SET openid = $1, unionid = COALESCE(NULLIF($2, ''), unionid) WHERE id = $3`, tenantSchema)
			s.db.Pool().Exec(ctx, updateQuery, openID, unionID, phoneUser.ID)
			phoneUser.OpenID = openID
			if unionID != "" {
				phoneUser.UnionID = unionID
			}
		}
		phoneUser.CreatedAt = phoneCreatedAt.Format(time.RFC3339)
		return phoneUser, nil
	}

	// Case 3: Only openid user exists
	if openidUser != nil {
		// Update phone
		updateQuery := fmt.Sprintf(`UPDATE %s.members SET phone = $1 WHERE id = $2`, tenantSchema)
		s.db.Pool().Exec(ctx, updateQuery, phone, openidUser.ID)
		openidUser.Phone = phone
		openidUser.CreatedAt = openidCreatedAt.Format(time.RFC3339)
		return openidUser, nil
	}

	// Case 4: No user exists, create new
	userID := generateUserID()
	nickname := "User" + phone[7:]

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.members (id, phone, nickname, openid, unionid, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'active', NOW(), NOW())
		RETURNING id, phone, nickname, COALESCE(avatar, ''), openid, COALESCE(unionid, ''), created_at
	`, tenantSchema)

	var user UserInfo
	var createdAt time.Time
	err = s.db.Pool().QueryRow(ctx, insertQuery, userID, phone, nickname, openID, unionID).Scan(
		&user.ID, &user.Phone, &user.Nickname, &user.Avatar,
		&user.OpenID, &user.UnionID, &createdAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	user.CreatedAt = createdAt.Format(time.RFC3339)
	return &user, nil
}

// transferUserData transfers user data from old user to new user during account merge
func (s *UserAuthService) transferUserData(ctx context.Context, tenantSchema, fromUserID, toUserID string) {
	// Transfer orders
	s.db.Pool().Exec(ctx, fmt.Sprintf(`UPDATE %s.orders SET user_id = $1, member_id = $1 WHERE user_id = $2 OR member_id = $2`, tenantSchema), toUserID, fromUserID)

	// Transfer collections
	s.db.Pool().Exec(ctx, fmt.Sprintf(`UPDATE %s.user_collections SET user_id = $1 WHERE user_id = $2`, tenantSchema), toUserID, fromUserID)

	// Transfer cart items
	s.db.Pool().Exec(ctx, fmt.Sprintf(`UPDATE %s.user_carts SET user_id = $1 WHERE user_id = $2`, tenantSchema), toUserID, fromUserID)

	// Transfer addresses
	s.db.Pool().Exec(ctx, fmt.Sprintf(`UPDATE %s.user_addresses SET user_id = $1 WHERE user_id = $2`, tenantSchema), toUserID, fromUserID)

	// Transfer coupons
	s.db.Pool().Exec(ctx, fmt.Sprintf(`UPDATE %s.user_coupons SET user_id = $1 WHERE user_id = $2`, tenantSchema), toUserID, fromUserID)

	// Transfer promoter data (spread_uid)
	s.db.Pool().Exec(ctx, fmt.Sprintf(`UPDATE %s.members SET spread_uid = $1 WHERE spread_uid = $2`, tenantSchema), toUserID, fromUserID)

	s.log.Info("User data transferred", "from", fromUserID, "to", toUserID)
}

// saveSessionKey saves WeChat session_key (暂时跳过，因为表中没有此字段)
func (s *UserAuthService) saveSessionKey(ctx context.Context, tenantSchema, userID, sessionKey string) error {
	// 表中没有 session_key 字段，暂时跳过保存
	// 如需保存，请先添加字段: ALTER TABLE members ADD COLUMN session_key VARCHAR(200);
	return nil
}

// updateUserInfo updates user info
func (s *UserAuthService) updateUserInfo(ctx context.Context, tenantSchema, userID, nickname, avatar string) error {
	query := fmt.Sprintf(`
		UPDATE %s.members SET 
			nickname = COALESCE(NULLIF($1, ''), nickname),
			avatar = COALESCE(NULLIF($2, ''), avatar),
			updated_at = NOW()
		WHERE id = $3
	`, tenantSchema)
	_, err := s.db.Pool().Exec(ctx, query, nickname, avatar, userID)
	return err
}

// generateToken generates JWT token (backward compatible)
func (s *UserAuthService) generateToken(userID, tenantSchema string) (string, error) {
	tenantID := database.GetTenantIDFromSchema(tenantSchema)
	return s.generateTokenForTenant(context.Background(), userID, tenantSchema, tenantID)
}

// generateTokenForTenant generates JWT token with tenant-specific secret
func (s *UserAuthService) generateTokenForTenant(ctx context.Context, userID, tenantSchema, tenantID string) (string, error) {
	expireHours := s.getJWTExpireHours(ctx, tenantID)
	
	claims := jwt.MapClaims{
		"user_id":   userID,
		"schema":    tenantSchema,
		"tenant_id": tenantID,
		"exp":       time.Now().Add(time.Duration(expireHours) * time.Hour).Unix(),
		"iat":       time.Now().Unix(),
	}

	secret := s.getJWTSecret(ctx, tenantID)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// RefreshToken refreshes the JWT token
func (s *UserAuthService) RefreshToken(ctx context.Context, oldToken string) (*UserLoginResponse, error) {
	// Parse the old token
	token, err := jwt.Parse(oldToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	userID, ok := claims["user_id"].(string)
	if !ok || userID == "" {
		return nil, errors.New("invalid user_id in token")
	}

	tenantSchema, ok := claims["schema"].(string)
	if !ok || tenantSchema == "" {
		return nil, errors.New("invalid schema in token")
	}
	// SECURITY: validate schema before interpolating into dynamic SQL below.
	if err := database.ValidateSchemaName(tenantSchema); err != nil {
		return nil, errors.New("invalid schema in token")
	}

	// Get user info (数据库字段是 openid, 不是 wx_openid)
	query := fmt.Sprintf(`
		SELECT id, COALESCE(phone, ''), COALESCE(nickname, ''), COALESCE(avatar, ''), created_at
		FROM %s.members WHERE id = $1 AND status = 'active'
	`, tenantSchema)

	var user UserInfo
	var createdAt time.Time
	err = s.db.Pool().QueryRow(ctx, query, userID).Scan(
		&user.ID, &user.Phone, &user.Nickname, &user.Avatar, &createdAt,
	)
	if err != nil {
		return nil, errors.New("user not found or disabled")
	}
	user.CreatedAt = createdAt.Format(time.RFC3339)

	// Generate new token
	newToken, err := s.generateToken(userID, tenantSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &UserLoginResponse{
		Token: newToken,
		User:  &user,
	}, nil
}

// generateUserID generates a random user ID
func generateUserID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// BindPhoneNumber binds phone number to existing user
func (s *UserAuthService) BindPhoneNumber(ctx context.Context, tenantSchema, userID, phoneCode string) (string, error) {
	// Get mini program config
	appID, appSecret, err := s.shopConfigSvc.GetMiniProgramConfig(ctx, tenantSchema)
	if err != nil {
		return "", fmt.Errorf("failed to get mini program config: %w", err)
	}

	if appID == "" || appSecret == "" {
		return "", errors.New("mini program not configured")
	}

	client := wechat.NewMiniProgramClient(appID, appSecret)

	// Get access_token
	tokenResp, err := client.GetAccessToken()
	if err != nil {
		return "", fmt.Errorf("failed to get access_token: %w", err)
	}

	// Get phone number
	phoneResp, err := client.GetPhoneNumber(tokenResp.AccessToken, phoneCode)
	if err != nil {
		return "", fmt.Errorf("failed to get phone number: %w", err)
	}

	phone := phoneResp.PhoneInfo.PurePhoneNumber
	if phone == "" {
		phone = phoneResp.PhoneInfo.PhoneNumber
	}

	if phone == "" {
		return "", errors.New("failed to get phone number from WeChat")
	}

	// Check if phone is already used by another user
	checkQuery := fmt.Sprintf(`SELECT id FROM %s.members WHERE phone = $1 AND id != $2`, tenantSchema)
	var existingUserID string
	err = s.db.Pool().QueryRow(ctx, checkQuery, phone, userID).Scan(&existingUserID)
	if err == nil && existingUserID != "" {
		// Phone is used by another user, need to merge accounts
		s.log.Info("Phone already used by another user, merging accounts", 
			"phone", phone, "current_user", userID, "existing_user", existingUserID)
		
		// Transfer data from current user to existing user
		s.transferUserData(ctx, tenantSchema, userID, existingUserID)
		
		// Delete current user
		deleteQuery := fmt.Sprintf(`DELETE FROM %s.members WHERE id = $1`, tenantSchema)
		s.db.Pool().Exec(ctx, deleteQuery, userID)
		
		return phone, nil
	}

	// Update phone for current user
	updateQuery := fmt.Sprintf(`UPDATE %s.members SET phone = $1, updated_at = NOW() WHERE id = $2`, tenantSchema)
	_, err = s.db.Pool().Exec(ctx, updateQuery, phone, userID)
	if err != nil {
		return "", fmt.Errorf("failed to update phone: %w", err)
	}

	s.log.Info("Phone bound successfully", "user_id", userID, "phone", phone)
	return phone, nil
}
