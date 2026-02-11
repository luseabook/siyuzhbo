package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/internal/config"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// WechatPayConfig represents WeChat Pay configuration
type WechatPayConfig struct {
	AppID       string `json:"app_id" db:"app_id"`
	MchID       string `json:"mch_id" db:"mch_id"`
	APIKey      string `json:"api_key" db:"api_key"`
	APIKeyV3    string `json:"api_key_v3" db:"api_key_v3"`
	SerialNo    string `json:"serial_no" db:"serial_no"`
	PrivateKey  string `json:"private_key" db:"private_key"`
	Certificate string `json:"certificate" db:"certificate"`
	NotifyURL   string `json:"notify_url" db:"notify_url"`
	Enabled     bool   `json:"enabled" db:"enabled"`
}

// AlipayConfig represents Alipay configuration
type AlipayConfig struct {
	AppID           string `json:"app_id" db:"app_id"`
	PrivateKey      string `json:"private_key" db:"private_key"`
	PublicKey       string `json:"public_key" db:"public_key"`
	AlipayPublicKey string `json:"alipay_public_key" db:"alipay_public_key"`
	NotifyURL       string `json:"notify_url" db:"notify_url"`
	ReturnURL       string `json:"return_url" db:"return_url"`
	Enabled         bool   `json:"enabled" db:"enabled"`
}

// HuifuPayConfig represents Huifu Pay configuration
type HuifuPayConfig struct {
	SysID      string `json:"sys_id" db:"sys_id"`
	ProductID  string `json:"product_id" db:"product_id"`
	HuifuID    string `json:"huifu_id" db:"huifu_id"`
	PrivateKey string `json:"private_key" db:"private_key"`
	PublicKey  string `json:"public_key" db:"public_key"`
	NotifyURL  string `json:"notify_url" db:"notify_url"`
	SubAppID   string `json:"sub_appid" db:"sub_appid"`
	Enabled    bool   `json:"enabled" db:"enabled"`
}

// PaymentConfig represents all payment configurations
type PaymentConfig struct {
	Wechat *WechatPayConfig `json:"wechat"`
	Alipay *AlipayConfig    `json:"alipay"`
	Huifu  *HuifuPayConfig  `json:"huifu"`
}

// PaymentConfigService handles payment configuration business logic
type PaymentConfigService struct {
	db  *database.PostgresPool
	log *logger.Logger
	cfg *config.Config
}

// NewPaymentConfigService creates a new payment config service
func NewPaymentConfigService(db *database.PostgresPool, log *logger.Logger, cfg *config.Config) *PaymentConfigService {
	return &PaymentConfigService{db: db, log: log, cfg: cfg}
}

// GetConfig returns all payment configurations
// 优化：从多商户表读取配置，移除单商户表依赖
func (s *PaymentConfigService) GetConfig(ctx context.Context, tenantSchema string) (*PaymentConfig, error) {
	config := &PaymentConfig{}
	s.log.Info("GetConfig called", "tenant_schema", tenantSchema)

	// Get WeChat Pay config from multi-merchant table (优先使用第一个启用的商户)
	wechatQuery := fmt.Sprintf(`
		SELECT app_id, mch_id, api_key, api_key_v3, serial_no, private_key, certificate, notify_url, enabled
		FROM %s.wechat_merchant_accounts
		WHERE enabled = true AND is_deleted = false
		ORDER BY weight DESC, created_at ASC
		LIMIT 1
	`, tenantSchema)

	var wechat WechatPayConfig
	err := s.db.Pool().QueryRow(ctx, wechatQuery).Scan(
		&wechat.AppID, &wechat.MchID, &wechat.APIKey, &wechat.APIKeyV3,
		&wechat.SerialNo, &wechat.PrivateKey, &wechat.Certificate,
		&wechat.NotifyURL, &wechat.Enabled,
	)
	if err == nil {
		// 自动生成默认 NotifyURL (使用新的公开接口，支持跨租户查找)
		if wechat.NotifyURL == "" && s.cfg != nil && s.cfg.Server.BaseURL != "" {
			wechat.NotifyURL = fmt.Sprintf("%s/api/v1/payment/wechat/notify", s.cfg.Server.BaseURL)
			s.log.Info("Using generated WeChat NotifyURL", "url", wechat.NotifyURL)
		}

		config.Wechat = &wechat
		s.log.Info("WeChat config loaded from multi-merchant", "enabled", wechat.Enabled, "app_id", wechat.AppID, "mch_id", wechat.MchID)
	} else {
		s.log.Warn("WeChat multi-merchant config not found", "error", err)
	}

	// Get Alipay config
	alipayQuery := fmt.Sprintf(`
		SELECT app_id, private_key, public_key, alipay_public_key, notify_url, return_url, enabled
		FROM %s.alipay_config
		LIMIT 1
	`, tenantSchema)

	var alipay AlipayConfig
	err = s.db.Pool().QueryRow(ctx, alipayQuery).Scan(
		&alipay.AppID, &alipay.PrivateKey, &alipay.PublicKey,
		&alipay.AlipayPublicKey, &alipay.NotifyURL, &alipay.ReturnURL, &alipay.Enabled,
	)
	if err == nil {
		// 自动生成默认 NotifyURL
		if alipay.NotifyURL == "" && s.cfg != nil && s.cfg.Server.BaseURL != "" {
			alipay.NotifyURL = fmt.Sprintf("%s/api/v1/alipay/notify", s.cfg.Server.BaseURL)
		}

		config.Alipay = &alipay
		s.log.Info("Alipay config loaded", "enabled", alipay.Enabled)
	} else {
		s.log.Warn("Alipay config not found", "error", err)
	}

	// Get Huifu Pay config from multi-merchant table (优先使用第一个启用的商户)
	huifuQuery := fmt.Sprintf(`
		SELECT sys_id, product_id, huifu_id, private_key, public_key, notify_url, sub_appid, enabled
		FROM %s.huifu_merchant_accounts
		WHERE enabled = true AND is_deleted = false
		ORDER BY weight DESC, created_at ASC
		LIMIT 1
	`, tenantSchema)
	s.log.Info("Querying Huifu config from multi-merchant", "query", huifuQuery)

	var huifu HuifuPayConfig
	err = s.db.Pool().QueryRow(ctx, huifuQuery).Scan(
		&huifu.SysID, &huifu.ProductID, &huifu.HuifuID, &huifu.PrivateKey,
		&huifu.PublicKey, &huifu.NotifyURL, &huifu.SubAppID, &huifu.Enabled,
	)
	if err == nil {
		// 自动生成默认 NotifyURL
		if huifu.NotifyURL == "" && s.cfg != nil && s.cfg.Server.BaseURL != "" {
			huifu.NotifyURL = fmt.Sprintf("%s/api/v1/huifu/notify", s.cfg.Server.BaseURL)
		}

		config.Huifu = &huifu
		s.log.Info("Huifu config loaded from multi-merchant", "enabled", huifu.Enabled, "sys_id", huifu.SysID, "huifu_id", huifu.HuifuID, "sub_appid", huifu.SubAppID)
	} else {
		s.log.Warn("Huifu multi-merchant config not found or error", "error", err, "tenant_schema", tenantSchema)
	}

	return config, nil
}

// UpdateWechatConfig updates WeChat Pay configuration
// 优化：更新多商户表，移除单商户表操作
func (s *PaymentConfigService) UpdateWechatConfig(ctx context.Context, tenantSchema string, cfg WechatPayConfig) error {
	s.log.Info("UpdateWechatConfig called - updating multi-merchant table", "tenant_schema", tenantSchema, "enabled", cfg.Enabled)

	// 更新所有微信商户账号的启用状态
	updateQuery := fmt.Sprintf(`
		UPDATE %s.wechat_merchant_accounts 
		SET enabled = $1, updated_at = NOW()
		WHERE is_deleted = false
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, updateQuery, cfg.Enabled)
	if err != nil {
		return fmt.Errorf("failed to update WeChat merchant accounts: %w", err)
	}

	rowsAffected := result.RowsAffected()
	s.log.Info("WeChat merchant accounts updated", "rows_affected", rowsAffected, "enabled", cfg.Enabled)

	if rowsAffected == 0 {
		s.log.Warn("No WeChat merchant accounts found to update")
	}

	return nil
}

// UpdateAlipayConfig updates Alipay configuration
func (s *PaymentConfigService) UpdateAlipayConfig(ctx context.Context, tenantSchema string, cfg AlipayConfig) error {
	// Check if config exists
	checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.alipay_config`, tenantSchema)
	var count int
	err := s.db.Pool().QueryRow(ctx, checkQuery).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check config: %w", err)
	}

	if count == 0 {
		// Insert new config
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.alipay_config (
				id, app_id, private_key, public_key, alipay_public_key,
				notify_url, return_url, enabled
			) VALUES (
				gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7
			)
		`, tenantSchema)
		_, err = s.db.Pool().Exec(ctx, insertQuery,
			cfg.AppID, cfg.PrivateKey, cfg.PublicKey, cfg.AlipayPublicKey,
			cfg.NotifyURL, cfg.ReturnURL, cfg.Enabled,
		)
	} else {
		// Update existing config
		updateQuery := fmt.Sprintf(`
			UPDATE %s.alipay_config SET
				app_id = $1, private_key = $2, public_key = $3,
				alipay_public_key = $4, notify_url = $5, return_url = $6, enabled = $7
		`, tenantSchema)
		_, err = s.db.Pool().Exec(ctx, updateQuery,
			cfg.AppID, cfg.PrivateKey, cfg.PublicKey, cfg.AlipayPublicKey,
			cfg.NotifyURL, cfg.ReturnURL, cfg.Enabled,
		)
	}

	if err != nil {
		return fmt.Errorf("failed to update Alipay config: %w", err)
	}

	return nil
}

// UpdateHuifuConfig updates Huifu Pay configuration
// 优化：更新多商户表，移除单商户表操作
func (s *PaymentConfigService) UpdateHuifuConfig(ctx context.Context, tenantSchema string, cfg HuifuPayConfig) error {
	s.log.Info("UpdateHuifuConfig called - updating multi-merchant table", "tenant_schema", tenantSchema, "enabled", cfg.Enabled)

	// 更新所有汇付商户账号的启用状态
	updateQuery := fmt.Sprintf(`
		UPDATE %s.huifu_merchant_accounts 
		SET enabled = $1, updated_at = NOW()
		WHERE is_deleted = false
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, updateQuery, cfg.Enabled)
	if err != nil {
		return fmt.Errorf("failed to update Huifu merchant accounts: %w", err)
	}

	rowsAffected := result.RowsAffected()
	s.log.Info("Huifu merchant accounts updated", "rows_affected", rowsAffected, "enabled", cfg.Enabled)

	if rowsAffected == 0 {
		s.log.Warn("No Huifu merchant accounts found to update")
	}

	return nil
}
