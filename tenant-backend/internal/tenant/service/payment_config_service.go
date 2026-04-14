package service

import (
	"context"
	"fmt"

	"live-commerce-tenant/internal/config"
	tenantcrypto "live-commerce-tenant/pkg/crypto"
	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

type paymentConfigDB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// PaymentConfigService handles payment configuration business logic
type PaymentConfigService struct {
	db  paymentConfigDB
	log *logger.Logger
	cfg *config.Config
}

const maskedSecretPlaceholder = "****"

// NewPaymentConfigService creates a new payment config service
func NewPaymentConfigService(db *database.PostgresPool, log *logger.Logger, cfg *config.Config) *PaymentConfigService {
	return newPaymentConfigServiceWithDB(db.Pool(), log, cfg)
}

func newPaymentConfigServiceWithDB(db paymentConfigDB, log *logger.Logger, cfg *config.Config) *PaymentConfigService {
	return &PaymentConfigService{db: db, log: log, cfg: cfg}
}

func (s *PaymentConfigService) encryptor() (*tenantcrypto.Encryptor, error) {
	if s.cfg == nil || s.cfg.EncryptionKey == "" {
		return nil, fmt.Errorf("encryption key not configured")
	}
	return tenantcrypto.NewEncryptor(s.cfg.EncryptionKey)
}

func (s *PaymentConfigService) decryptWechatConfig(cfg *WechatPayConfig) error {
	encryptor, err := s.encryptor()
	if err != nil {
		return err
	}
	if cfg.APIKey, err = encryptor.Decrypt(cfg.APIKey); err != nil {
		return err
	}
	if cfg.APIKeyV3, err = encryptor.Decrypt(cfg.APIKeyV3); err != nil {
		return err
	}
	if cfg.PrivateKey, err = encryptor.Decrypt(cfg.PrivateKey); err != nil {
		return err
	}
	if cfg.Certificate, err = encryptor.Decrypt(cfg.Certificate); err != nil {
		return err
	}
	return nil
}

func (s *PaymentConfigService) decryptHuifuConfig(cfg *HuifuPayConfig) error {
	encryptor, err := s.encryptor()
	if err != nil {
		return err
	}
	if cfg.PrivateKey, err = encryptor.Decrypt(cfg.PrivateKey); err != nil {
		return err
	}
	if cfg.PublicKey, err = encryptor.Decrypt(cfg.PublicKey); err != nil {
		return err
	}
	return nil
}

func (s *PaymentConfigService) decryptAlipayField(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	encryptor, err := s.encryptor()
	if err != nil {
		return "", err
	}
	decrypted, err := encryptor.Decrypt(value)
	if err == nil {
		return decrypted, nil
	}
	return value, nil
}

func (s *PaymentConfigService) decryptAlipayConfig(cfg *AlipayConfig) error {
	var err error
	if cfg.PrivateKey, err = s.decryptAlipayField(cfg.PrivateKey); err != nil {
		return err
	}
	if cfg.PublicKey, err = s.decryptAlipayField(cfg.PublicKey); err != nil {
		return err
	}
	if cfg.AlipayPublicKey, err = s.decryptAlipayField(cfg.AlipayPublicKey); err != nil {
		return err
	}
	return nil
}

func (s *PaymentConfigService) encryptWechatConfig(cfg WechatPayConfig) (WechatPayConfig, error) {
	encryptor, err := s.encryptor()
	if err != nil {
		return WechatPayConfig{}, err
	}
	encoded := cfg
	if encoded.APIKey, err = encryptor.Encrypt(cfg.APIKey); err != nil {
		return WechatPayConfig{}, err
	}
	if encoded.APIKeyV3, err = encryptor.Encrypt(cfg.APIKeyV3); err != nil {
		return WechatPayConfig{}, err
	}
	if encoded.PrivateKey, err = encryptor.Encrypt(cfg.PrivateKey); err != nil {
		return WechatPayConfig{}, err
	}
	if encoded.Certificate, err = encryptor.Encrypt(cfg.Certificate); err != nil {
		return WechatPayConfig{}, err
	}
	return encoded, nil
}

func (s *PaymentConfigService) encryptHuifuConfig(cfg HuifuPayConfig) (HuifuPayConfig, error) {
	encryptor, err := s.encryptor()
	if err != nil {
		return HuifuPayConfig{}, err
	}
	encoded := cfg
	if encoded.PrivateKey, err = encryptor.Encrypt(cfg.PrivateKey); err != nil {
		return HuifuPayConfig{}, err
	}
	if encoded.PublicKey, err = encryptor.Encrypt(cfg.PublicKey); err != nil {
		return HuifuPayConfig{}, err
	}
	return encoded, nil
}

func (s *PaymentConfigService) encryptAlipayConfig(cfg AlipayConfig) (AlipayConfig, error) {
	encryptor, err := s.encryptor()
	if err != nil {
		return AlipayConfig{}, err
	}
	encoded := cfg
	if encoded.PrivateKey, err = encryptor.Encrypt(cfg.PrivateKey); err != nil {
		return AlipayConfig{}, err
	}
	if encoded.PublicKey, err = encryptor.Encrypt(cfg.PublicKey); err != nil {
		return AlipayConfig{}, err
	}
	if encoded.AlipayPublicKey, err = encryptor.Encrypt(cfg.AlipayPublicKey); err != nil {
		return AlipayConfig{}, err
	}
	return encoded, nil
}

func maskSecretValue(value string) string {
	if value == "" {
		return ""
	}
	return maskedSecretPlaceholder
}

func (s *PaymentConfigService) maskPaymentConfig(config *PaymentConfig) *PaymentConfig {
	if config == nil {
		return nil
	}

	masked := &PaymentConfig{}
	if config.Wechat != nil {
		wechat := *config.Wechat
		wechat.APIKey = maskSecretValue(wechat.APIKey)
		wechat.APIKeyV3 = maskSecretValue(wechat.APIKeyV3)
		wechat.PrivateKey = maskSecretValue(wechat.PrivateKey)
		wechat.Certificate = maskSecretValue(wechat.Certificate)
		masked.Wechat = &wechat
	}
	if config.Alipay != nil {
		alipay := *config.Alipay
		alipay.PrivateKey = maskSecretValue(alipay.PrivateKey)
		alipay.PublicKey = maskSecretValue(alipay.PublicKey)
		alipay.AlipayPublicKey = maskSecretValue(alipay.AlipayPublicKey)
		masked.Alipay = &alipay
	}
	if config.Huifu != nil {
		huifu := *config.Huifu
		huifu.PrivateKey = maskSecretValue(huifu.PrivateKey)
		huifu.PublicKey = maskSecretValue(huifu.PublicKey)
		masked.Huifu = &huifu
	}
	return masked
}

// GetConfig returns payment configurations with secrets masked for API responses.
func (s *PaymentConfigService) GetConfig(ctx context.Context, tenantSchema string) (*PaymentConfig, error) {
	config, err := s.GetConfigWithSecrets(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	return s.maskPaymentConfig(config), nil
}

// GetConfigWithSecrets returns payment configurations with decrypted secrets for internal use only.
// 优化：从多商户表读取配置，移除单商户表依赖
func (s *PaymentConfigService) GetConfigWithSecrets(ctx context.Context, tenantSchema string) (*PaymentConfig, error) {
	config := &PaymentConfig{}
	s.log.Info("GetConfig called", "tenant_schema", tenantSchema)

	// Get WeChat Pay config from multi-merchant table (优先使用第一个启用的商户)
	wechatQuery := fmt.Sprintf(`
		SELECT app_id, mch_id, api_key, api_key_v3, serial_no, private_key, certificate, notify_url, enabled
		FROM %s.wechat_merchant_accounts
		WHERE is_deleted = false
		ORDER BY enabled DESC, weight DESC, created_at ASC
		LIMIT 1
	`, tenantSchema)

	var wechat WechatPayConfig
	err := s.db.QueryRow(ctx, wechatQuery).Scan(
		&wechat.AppID, &wechat.MchID, &wechat.APIKey, &wechat.APIKeyV3,
		&wechat.SerialNo, &wechat.PrivateKey, &wechat.Certificate,
		&wechat.NotifyURL, &wechat.Enabled,
	)
	if err == nil {
		if decryptErr := s.decryptWechatConfig(&wechat); decryptErr != nil {
			return nil, fmt.Errorf("failed to decrypt wechat config: %w", decryptErr)
		}
		// 自动生成默认 NotifyURL (使用新的公开接口，支持跨租户查找)
		if wechat.NotifyURL == "" && s.cfg != nil && s.cfg.Server.BaseURL != "" {
			wechat.NotifyURL = fmt.Sprintf("%s/api/v1/payment/wechat/notify", s.cfg.Server.BaseURL)
			s.log.Info("Using generated WeChat NotifyURL", "url", wechat.NotifyURL)
		}

		config.Wechat = &wechat
		s.log.Info("WeChat config loaded from multi-merchant", "enabled", wechat.Enabled, "app_id", wechat.AppID, "mch_id", wechat.MchID)
	} else if err != pgx.ErrNoRows {
		s.log.Warn("WeChat multi-merchant config not found", "error", err)
	}

	// Get Alipay config
	alipayQuery := fmt.Sprintf(`
		SELECT app_id, private_key, public_key, alipay_public_key, notify_url, return_url, enabled
		FROM %s.alipay_config
		ORDER BY created_at ASC
		LIMIT 1
	`, tenantSchema)

	var alipay AlipayConfig
	err = s.db.QueryRow(ctx, alipayQuery).Scan(
		&alipay.AppID, &alipay.PrivateKey, &alipay.PublicKey,
		&alipay.AlipayPublicKey, &alipay.NotifyURL, &alipay.ReturnURL, &alipay.Enabled,
	)
	if err == nil {
		if decryptErr := s.decryptAlipayConfig(&alipay); decryptErr != nil {
			return nil, fmt.Errorf("failed to decrypt alipay config: %w", decryptErr)
		}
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
		WHERE is_deleted = false
		ORDER BY enabled DESC, weight DESC, created_at ASC
		LIMIT 1
	`, tenantSchema)
	s.log.Info("Querying Huifu config from multi-merchant", "query", huifuQuery)

	var huifu HuifuPayConfig
	err = s.db.QueryRow(ctx, huifuQuery).Scan(
		&huifu.SysID, &huifu.ProductID, &huifu.HuifuID, &huifu.PrivateKey,
		&huifu.PublicKey, &huifu.NotifyURL, &huifu.SubAppID, &huifu.Enabled,
	)
	if err == nil {
		if decryptErr := s.decryptHuifuConfig(&huifu); decryptErr != nil {
			return nil, fmt.Errorf("failed to decrypt huifu config: %w", decryptErr)
		}
		// 自动生成默认 NotifyURL
		if huifu.NotifyURL == "" && s.cfg != nil && s.cfg.Server.BaseURL != "" {
			huifu.NotifyURL = fmt.Sprintf("%s/api/v1/huifu/notify", s.cfg.Server.BaseURL)
		}

		config.Huifu = &huifu
		s.log.Info("Huifu config loaded from multi-merchant", "enabled", huifu.Enabled, "sys_id", huifu.SysID, "huifu_id", huifu.HuifuID, "sub_appid", huifu.SubAppID)
	} else if err != pgx.ErrNoRows {
		s.log.Warn("Huifu multi-merchant config not found or error", "error", err, "tenant_schema", tenantSchema)
	}

	return config, nil
}

// UpdateWechatConfig updates WeChat Pay configuration
// 优化：更新首个多商户记录，如不存在则创建默认记录
func (s *PaymentConfigService) UpdateWechatConfig(ctx context.Context, tenantSchema string, cfg WechatPayConfig) error {
	s.log.Info("UpdateWechatConfig called - syncing multi-merchant table", "tenant_schema", tenantSchema, "enabled", cfg.Enabled)

	encoded, err := s.encryptWechatConfig(cfg)
	if err != nil {
		return fmt.Errorf("failed to encrypt WeChat config: %w", err)
	}

	var existingID string
	checkQuery := fmt.Sprintf(`
		SELECT id
		FROM %s.wechat_merchant_accounts
		WHERE is_deleted = false
		ORDER BY enabled DESC, weight DESC, created_at ASC
		LIMIT 1
	`, tenantSchema)
	err = s.db.QueryRow(ctx, checkQuery).Scan(&existingID)
	if err != nil && err != pgx.ErrNoRows {
		return fmt.Errorf("failed to query WeChat merchant account: %w", err)
	}

	if err == pgx.ErrNoRows {
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.wechat_merchant_accounts (
				id, name, app_id, mch_id, api_key, api_key_v3, serial_no,
				private_key, certificate, notify_url, weight, enabled, is_deleted,
				created_at, updated_at
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7,
				$8, $9, $10, $11, $12, false,
				NOW(), NOW()
			)
		`, tenantSchema)
		defaultName := cfg.MchID
		if defaultName == "" {
			defaultName = "默认微信商户"
		}
		_, err = s.db.Exec(ctx, insertQuery,
			uuid.NewString(), defaultName, cfg.AppID, cfg.MchID, encoded.APIKey, encoded.APIKeyV3, cfg.SerialNo,
			encoded.PrivateKey, encoded.Certificate, cfg.NotifyURL, 1, cfg.Enabled,
		)
		if err != nil {
			return fmt.Errorf("failed to insert WeChat merchant account: %w", err)
		}
		return nil
	}

	updateQuery := fmt.Sprintf(`
		UPDATE %s.wechat_merchant_accounts
		SET app_id = $1, mch_id = $2, api_key = $3, api_key_v3 = $4, serial_no = $5,
			private_key = $6, certificate = $7, notify_url = $8, enabled = $9, updated_at = NOW()
		WHERE id = $10
	`, tenantSchema)
	_, err = s.db.Exec(ctx, updateQuery,
		cfg.AppID, cfg.MchID, encoded.APIKey, encoded.APIKeyV3, cfg.SerialNo,
		encoded.PrivateKey, encoded.Certificate, cfg.NotifyURL, cfg.Enabled, existingID,
	)
	if err != nil {
		return fmt.Errorf("failed to update WeChat merchant account: %w", err)
	}

	return nil
}

// UpdateAlipayConfig updates Alipay configuration
func (s *PaymentConfigService) UpdateAlipayConfig(ctx context.Context, tenantSchema string, cfg AlipayConfig) error {
	encoded, err := s.encryptAlipayConfig(cfg)
	if err != nil {
		return fmt.Errorf("failed to encrypt Alipay config: %w", err)
	}

	var existingID string
	checkQuery := fmt.Sprintf(`
		SELECT id
		FROM %s.alipay_config
		ORDER BY created_at ASC
		LIMIT 1
	`, tenantSchema)
	err = s.db.QueryRow(ctx, checkQuery).Scan(&existingID)
	if err != nil && err != pgx.ErrNoRows {
		return fmt.Errorf("failed to query Alipay config: %w", err)
	}

	if err == pgx.ErrNoRows {
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.alipay_config (
				id, app_id, private_key, public_key, alipay_public_key,
				notify_url, return_url, enabled
			) VALUES (
				gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7
			)
		`, tenantSchema)
		_, err = s.db.Exec(ctx, insertQuery,
			cfg.AppID, encoded.PrivateKey, encoded.PublicKey, encoded.AlipayPublicKey,
			cfg.NotifyURL, cfg.ReturnURL, cfg.Enabled,
		)
	} else {
		updateQuery := fmt.Sprintf(`
			UPDATE %s.alipay_config
			SET app_id = $1, private_key = $2, public_key = $3,
				alipay_public_key = $4, notify_url = $5, return_url = $6, enabled = $7, updated_at = NOW()
			WHERE id = $8
		`, tenantSchema)
		_, err = s.db.Exec(ctx, updateQuery,
			cfg.AppID, encoded.PrivateKey, encoded.PublicKey, encoded.AlipayPublicKey,
			cfg.NotifyURL, cfg.ReturnURL, cfg.Enabled, existingID,
		)
	}

	if err != nil {
		return fmt.Errorf("failed to update Alipay config: %w", err)
	}

	return nil
}

// UpdateHuifuConfig updates Huifu Pay configuration
// 优化：更新首个多商户记录，如不存在则创建默认记录
func (s *PaymentConfigService) UpdateHuifuConfig(ctx context.Context, tenantSchema string, cfg HuifuPayConfig) error {
	s.log.Info("UpdateHuifuConfig called - syncing multi-merchant table", "tenant_schema", tenantSchema, "enabled", cfg.Enabled)

	encoded, err := s.encryptHuifuConfig(cfg)
	if err != nil {
		return fmt.Errorf("failed to encrypt Huifu config: %w", err)
	}

	var existingID string
	checkQuery := fmt.Sprintf(`
		SELECT id
		FROM %s.huifu_merchant_accounts
		WHERE is_deleted = false
		ORDER BY enabled DESC, weight DESC, created_at ASC
		LIMIT 1
	`, tenantSchema)
	err = s.db.QueryRow(ctx, checkQuery).Scan(&existingID)
	if err != nil && err != pgx.ErrNoRows {
		return fmt.Errorf("failed to query Huifu merchant account: %w", err)
	}

	if err == pgx.ErrNoRows {
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.huifu_merchant_accounts (
				id, name, sys_id, product_id, huifu_id, sub_appid,
				private_key, public_key, notify_url, weight, enabled, is_deleted,
				created_at, updated_at
			) VALUES (
				$1, $2, $3, $4, $5, $6,
				$7, $8, $9, $10, $11, false,
				NOW(), NOW()
			)
		`, tenantSchema)
		defaultName := cfg.HuifuID
		if defaultName == "" {
			defaultName = "默认汇付商户"
		}
		_, err = s.db.Exec(ctx, insertQuery,
			uuid.NewString(), defaultName, cfg.SysID, cfg.ProductID, cfg.HuifuID, cfg.SubAppID,
			encoded.PrivateKey, encoded.PublicKey, cfg.NotifyURL, 1, cfg.Enabled,
		)
		if err != nil {
			return fmt.Errorf("failed to insert Huifu merchant account: %w", err)
		}
		return nil
	}

	updateQuery := fmt.Sprintf(`
		UPDATE %s.huifu_merchant_accounts
		SET sys_id = $1, product_id = $2, huifu_id = $3, sub_appid = $4,
			private_key = $5, public_key = $6, notify_url = $7, enabled = $8, updated_at = NOW()
		WHERE id = $9
	`, tenantSchema)
	_, err = s.db.Exec(ctx, updateQuery,
		cfg.SysID, cfg.ProductID, cfg.HuifuID, cfg.SubAppID,
		encoded.PrivateKey, encoded.PublicKey, cfg.NotifyURL, cfg.Enabled, existingID,
	)
	if err != nil {
		return fmt.Errorf("failed to update Huifu merchant account: %w", err)
	}

	return nil
}
