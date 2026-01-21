package service

import (
	"context"
	"fmt"
	"strconv"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/oss"
)

// SystemConfigService reads system configurations from admin.system_configs table
type SystemConfigService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewSystemConfigService creates a new SystemConfigService
func NewSystemConfigService(db *database.PostgresPool, log *logger.Logger) *SystemConfigService {
	return &SystemConfigService{
		db:  db,
		log: log,
	}
}

// JWTConfig represents JWT configuration
type JWTConfig struct {
	OperatorSecret     string // 运营端JWT密钥
	UserSecret         string // 用户端JWT密钥
	OperatorExpireHours int   // 运营端JWT过期时间(小时)
	UserExpireHours     int   // 用户端JWT过期时间(小时)
}

// GetTenantJWTConfig reads JWT configuration from tenant's shop_configs table
// This is the SaaS multi-tenant approach - each tenant can have their own JWT secrets
// Returns nil if no tenant-specific JWT config found (will fall back to global config)
func (s *SystemConfigService) GetTenantJWTConfig(ctx context.Context, tenantSchema string) (*JWTConfig, error) {
	query := fmt.Sprintf(`
		SELECT COALESCE(jwt_operator_secret, ''), COALESCE(jwt_user_secret, ''),
		       COALESCE(jwt_operator_expire_hours, 168), COALESCE(jwt_user_expire_hours, 168)
		FROM %s.shop_configs WHERE id = 'default'
	`, tenantSchema)

	var operatorSecret, userSecret string
	var operatorExpire, userExpire int

	err := s.db.Pool().QueryRow(ctx, query).Scan(&operatorSecret, &userSecret, &operatorExpire, &userExpire)
	if err != nil {
		s.log.Debug("No tenant JWT config found", "schema", tenantSchema, "error", err)
		return nil, nil
	}

	// If both secrets are empty, return nil to fall back to global config
	if operatorSecret == "" && userSecret == "" {
		s.log.Debug("Tenant JWT secrets are empty, will use global config", "schema", tenantSchema)
		return nil, nil
	}

	jwtCfg := &JWTConfig{
		OperatorSecret:      operatorSecret,
		UserSecret:          userSecret,
		OperatorExpireHours: operatorExpire,
		UserExpireHours:     userExpire,
	}

	s.log.Info("Loaded tenant JWT config from database",
		"schema", tenantSchema,
		"has_operator_secret", jwtCfg.OperatorSecret != "",
		"has_user_secret", jwtCfg.UserSecret != "",
		"operator_expire_hours", jwtCfg.OperatorExpireHours,
		"user_expire_hours", jwtCfg.UserExpireHours)

	return jwtCfg, nil
}

// GetGlobalJWTConfig reads JWT configuration from admin.system_configs table (global/platform level)
// Returns nil if no JWT configs found in database (will fall back to config file)
func (s *SystemConfigService) GetGlobalJWTConfig(ctx context.Context) (*JWTConfig, error) {
	configs, err := s.getConfigsByCategory(ctx, "JWT")
	if err != nil {
		return nil, fmt.Errorf("failed to get JWT configs: %w", err)
	}

	// If no JWT configs in database, return nil (will fall back to config file)
	if len(configs) == 0 {
		s.log.Info("No global JWT configs found in database, will use config file")
		return nil, nil
	}

	jwtCfg := &JWTConfig{
		OperatorSecret:      configs["tenant_operator_jwt_secret"],
		UserSecret:          configs["tenant_user_jwt_secret"],
		OperatorExpireHours: 168,
		UserExpireHours:     168,
	}

	// Parse expire times
	if v, ok := configs["access_token_expire"]; ok && v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			// Convert seconds to hours
			jwtCfg.OperatorExpireHours = parsed / 3600
			if jwtCfg.OperatorExpireHours < 1 {
				jwtCfg.OperatorExpireHours = 1
			}
		}
	}

	s.log.Info("Loaded global JWT config from database",
		"has_operator_secret", jwtCfg.OperatorSecret != "",
		"has_user_secret", jwtCfg.UserSecret != "")

	return jwtCfg, nil
}

// GetJWTConfig is a convenience method that tries tenant config first, then global config
// Priority: Tenant Config > Global Config > Config File
func (s *SystemConfigService) GetJWTConfig(ctx context.Context) (*JWTConfig, error) {
	// This method is kept for backward compatibility
	// For SaaS mode, use GetTenantJWTConfig with tenant schema
	return s.GetGlobalJWTConfig(ctx)
}

// GetOSSConfig reads OSS configuration from admin.system_configs table
func (s *SystemConfigService) GetOSSConfig(ctx context.Context) (*oss.Config, error) {
	configs, err := s.getConfigsByCategory(ctx, "OSS")
	if err != nil {
		return nil, fmt.Errorf("failed to get OSS configs: %w", err)
	}

	// If no OSS configs in database, return nil (will fall back to config file)
	if len(configs) == 0 {
		s.log.Info("No OSS configs found in database, will use config file")
		return nil, nil
	}

	ossCfg := &oss.Config{
		Endpoint:        configs["endpoint"],
		AccessKeyID:     configs["access_key_id"],
		AccessKeySecret: configs["access_key_secret"],
		BucketName:      configs["bucket"],
	}

	// Validate required fields
	if ossCfg.Endpoint == "" || ossCfg.AccessKeyID == "" || ossCfg.AccessKeySecret == "" || ossCfg.BucketName == "" {
		s.log.Warn("Incomplete OSS config in database", 
			"endpoint", ossCfg.Endpoint != "",
			"access_key_id", ossCfg.AccessKeyID != "",
			"access_key_secret", ossCfg.AccessKeySecret != "",
			"bucket", ossCfg.BucketName != "")
		return nil, nil
	}

	s.log.Info("Loaded OSS config from database", "endpoint", ossCfg.Endpoint, "bucket", ossCfg.BucketName)
	return ossCfg, nil
}

// LiveConfig represents live streaming configuration
type LiveConfig struct {
	AccessKeyID     string
	AccessKeySecret string
	RegionID        string
	PushDomain      string
	PullDomain      string
	PushAuthKey     string
	PullAuthKey     string
	AppName         string
	AuthExpireTime  int
}

// GetLiveConfig reads Live configuration from admin.system_configs table
func (s *SystemConfigService) GetLiveConfig(ctx context.Context) (*LiveConfig, error) {
	configs, err := s.getConfigsByCategory(ctx, "LIVE")
	if err != nil {
		return nil, fmt.Errorf("failed to get LIVE configs: %w", err)
	}

	// If no LIVE configs in database, return nil
	if len(configs) == 0 {
		s.log.Info("No LIVE configs found in database")
		return nil, nil
	}

	authExpire := 3600
	if v, ok := configs["auth_expire_time"]; ok && v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			authExpire = parsed
		}
	}

	liveCfg := &LiveConfig{
		AccessKeyID:     configs["access_key_id"],
		AccessKeySecret: configs["access_key_secret"],
		RegionID:        configs["region_id"],
		PushDomain:      configs["push_domain"],
		PullDomain:      configs["pull_domain"],
		PushAuthKey:     configs["push_auth_key"],
		PullAuthKey:     configs["pull_auth_key"],
		AppName:         configs["app_name"],
		AuthExpireTime:  authExpire,
	}

	// Set defaults
	if liveCfg.RegionID == "" {
		liveCfg.RegionID = "cn-shanghai"
	}
	if liveCfg.AppName == "" {
		liveCfg.AppName = "live"
	}

	s.log.Info("Loaded LIVE config from database", 
		"push_domain", liveCfg.PushDomain, 
		"pull_domain", liveCfg.PullDomain,
		"app_name", liveCfg.AppName)
	return liveCfg, nil
}

// getConfigsByCategory retrieves all configs for a category as a map
func (s *SystemConfigService) getConfigsByCategory(ctx context.Context, category string) (map[string]string, error) {
	query := `SELECT key, value FROM admin.system_configs WHERE category = $1`
	
	rows, err := s.db.Pool().Query(ctx, query, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	configs := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		configs[key] = value
	}

	return configs, rows.Err()
}
