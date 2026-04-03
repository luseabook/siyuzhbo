package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
	"live-commerce-tenant/pkg/wechat"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

// ShopConfig represents shop configuration
type ShopConfig struct {
	ID                      string          `json:"id"`
	ShopName                string          `json:"shop_name"`
	ShopLogo                string          `json:"shop_logo"`
	ShopDescription         string          `json:"shop_description"`
	ShopSlogan              string          `json:"shop_slogan"`
	ShopNotices             []string        `json:"shop_notices"`
	ContactPhone            string          `json:"contact_phone"`
	ContactEmail            string          `json:"contact_email"`
	ContactAddress          string          `json:"contact_address"`
	BusinessHours           string          `json:"business_hours"`
	// 微信公众号配置
	WechatAppID             string          `json:"wechat_app_id"`
	WechatAppSecret         string          `json:"wechat_app_secret,omitempty"` // 不返回给前端
	// 微信小程序配置
	MiniAppID               string          `json:"mini_app_id"`
	MiniAppSecret           string          `json:"mini_app_secret,omitempty"` // 不返回给前端
	// 分享配置
	ShareTitle              string          `json:"share_title"`
	ShareDesc               string          `json:"share_desc"`
	ShareImage              string          `json:"share_image"`
	// 客服配置
	ServiceQRCode           string          `json:"service_qr_code"`
	// 微信客服配置 (Requirements 21.3: wx.openCustomerServiceChat)
	CustomerServiceCorpID   string          `json:"customer_service_corp_id"`   // 企业微信corpId
	CustomerServiceURL      string          `json:"customer_service_url"`       // 客服链接
	// 支付配置
	PaymentWechatEnabled    bool            `json:"payment_wechat_enabled"`
	PaymentAlipayEnabled    bool            `json:"payment_alipay_enabled"`
	// 订单配置
	OrderAutoCancelMinutes  int             `json:"order_auto_cancel_minutes"`
	OrderAutoReceiveDays    int             `json:"order_auto_receive_days"`
	OrderAutoCompleteDays   int             `json:"order_auto_complete_days"`
	// 退款配置
	RefundAutoAgreeDays     int             `json:"refund_auto_agree_days"`
	RefundReturnAddress     string          `json:"refund_return_address"`
	RefundReturnPhone       string          `json:"refund_return_phone"`
	RefundReturnName        string          `json:"refund_return_name"`
	// 运费配置
	ShippingFreeAmount      decimal.Decimal `json:"shipping_free_amount"`
	ShippingDefaultTemplate string          `json:"shipping_default_template_id"`
	// 其他配置
	Settings                json.RawMessage `json:"settings"`
	CreatedAt               time.Time       `json:"created_at"`
	UpdatedAt               time.Time       `json:"updated_at"`
}

// ShopConfigService handles shop configuration
type ShopConfigService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewShopConfigService creates a new shop config service
func NewShopConfigService(db *database.PostgresPool, log *logger.Logger) *ShopConfigService {
	return &ShopConfigService{db: db, log: log}
}

// secretMask is the mask shown for configured secrets
const secretMask = "******"

// GetConfig returns the shop configuration
func (s *ShopConfigService) GetConfig(ctx context.Context, tenantSchema string) (*ShopConfig, error) {
	query := fmt.Sprintf(`
		SELECT id, COALESCE(shop_name, ''), COALESCE(shop_logo, ''), COALESCE(shop_description, ''),
			COALESCE(shop_slogan, ''), COALESCE(shop_notices, '[]'),
			COALESCE(contact_phone, ''), COALESCE(contact_email, ''), COALESCE(contact_address, ''),
			COALESCE(business_hours, ''),
			COALESCE(wechat_app_id, ''), COALESCE(wechat_app_secret, ''),
			COALESCE(mini_app_id, ''), COALESCE(mini_app_secret, ''),
			COALESCE(share_title, ''), COALESCE(share_desc, ''), COALESCE(share_image, ''),
			COALESCE(service_qr_code, ''),
			COALESCE(customer_service_corp_id, ''), COALESCE(customer_service_url, ''),
			payment_wechat_enabled, payment_alipay_enabled,
			order_auto_cancel_minutes, order_auto_receive_days, order_auto_complete_days,
			refund_auto_agree_days, COALESCE(refund_return_address, ''), COALESCE(refund_return_phone, ''),
			COALESCE(refund_return_name, ''), COALESCE(shipping_free_amount, 0), 
			COALESCE(shipping_default_template_id, ''), COALESCE(settings, '{}'),
			created_at, updated_at
		FROM %s.shop_configs WHERE id = 'default'
	`, tenantSchema)

	config := &ShopConfig{}
	var settings []byte
	var noticesJSON []byte
	var wechatAppSecret, miniAppSecret string
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&config.ID, &config.ShopName, &config.ShopLogo, &config.ShopDescription,
		&config.ShopSlogan, &noticesJSON,
		&config.ContactPhone, &config.ContactEmail, &config.ContactAddress,
		&config.BusinessHours,
		&config.WechatAppID, &wechatAppSecret,
		&config.MiniAppID, &miniAppSecret,
		&config.ShareTitle, &config.ShareDesc, &config.ShareImage,
		&config.ServiceQRCode,
		&config.CustomerServiceCorpID, &config.CustomerServiceURL,
		&config.PaymentWechatEnabled, &config.PaymentAlipayEnabled,
		&config.OrderAutoCancelMinutes, &config.OrderAutoReceiveDays, &config.OrderAutoCompleteDays,
		&config.RefundAutoAgreeDays, &config.RefundReturnAddress, &config.RefundReturnPhone,
		&config.RefundReturnName, &config.ShippingFreeAmount, &config.ShippingDefaultTemplate,
		&settings, &config.CreatedAt, &config.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &ShopConfig{
				ID:                     "default",
				ShopName:               "我的店铺",
				ShopSlogan:             "精选好物 品质购物",
				ShopNotices:            []string{"欢迎光临本店"},
				ShareTitle:             "精选好物 品质购物",
				ShareDesc:              "发现更多优质商品",
				OrderAutoCancelMinutes: 30,
				OrderAutoReceiveDays:   15,
				OrderAutoCompleteDays:  7,
				RefundAutoAgreeDays:    7,
				Settings:               json.RawMessage("{}"),
			}, nil
		}
		return nil, fmt.Errorf("query shop config failed: %w", err)
	}
	config.Settings = settings
	// Parse notices JSON
	if len(noticesJSON) > 0 {
		json.Unmarshal(noticesJSON, &config.ShopNotices)
	}
	// Mask secrets - show ****** if configured, empty if not
	if wechatAppSecret != "" {
		config.WechatAppSecret = secretMask
	}
	if miniAppSecret != "" {
		config.MiniAppSecret = secretMask
	}
	return config, nil
}

// UpdateConfig updates the shop configuration
func (s *ShopConfigService) UpdateConfig(ctx context.Context, tenantSchema string, config *ShopConfig) error {
	// Convert notices to JSON
	noticesJSON, _ := json.Marshal(config.ShopNotices)

	// Don't update secrets if they are the mask value
	wechatSecret := config.WechatAppSecret
	miniSecret := config.MiniAppSecret
	if wechatSecret == secretMask {
		wechatSecret = ""
	}
	if miniSecret == secretMask {
		miniSecret = ""
	}

	// 如果更新了小程序配置，清除 access_token 缓存
	if config.MiniAppID != "" && miniSecret != "" {
		wechat.ClearAccessTokenCache(config.MiniAppID)
		s.log.Info("Cleared access_token cache for mini program", "appID", config.MiniAppID)
	}

	// 如果更新了公众号配置，清除 access_token 缓存
	if config.WechatAppID != "" && wechatSecret != "" {
		wechat.ClearAccessTokenCache(config.WechatAppID)
		s.log.Info("Cleared access_token cache for official account", "appID", config.WechatAppID)
	}

	// Merge settings with existing values to preserve content/agreement data stored in shop_configs.settings
	currentSettingsJSON := json.RawMessage("{}")
	currentSettingsQuery := fmt.Sprintf(`SELECT COALESCE(settings, '{}') FROM %s.shop_configs WHERE id = 'default'`, tenantSchema)
	if err := s.db.Pool().QueryRow(ctx, currentSettingsQuery).Scan(&currentSettingsJSON); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	mergedSettings := map[string]interface{}{}
	if len(currentSettingsJSON) > 0 {
		_ = json.Unmarshal(currentSettingsJSON, &mergedSettings)
	}
	if len(config.Settings) > 0 {
		incomingSettings := map[string]interface{}{}
		if err := json.Unmarshal(config.Settings, &incomingSettings); err != nil {
			return err
		}
		for key, value := range incomingSettings {
			mergedSettings[key] = value
		}
	}
	settingsJSON, err := json.Marshal(mergedSettings)
	if err != nil {
		return err
	}

	updateQuery := fmt.Sprintf(`
		UPDATE %s.shop_configs SET
			shop_name = $1, shop_logo = $2, shop_description = $3, shop_slogan = $4, shop_notices = $5,
			contact_phone = $6, contact_email = $7, contact_address = $8, business_hours = $9,
			wechat_app_id = $10, wechat_app_secret = CASE WHEN $11 = '' THEN wechat_app_secret ELSE $11 END,
			mini_app_id = $12, mini_app_secret = CASE WHEN $13 = '' THEN mini_app_secret ELSE $13 END,
			share_title = $14, share_desc = $15, share_image = $16, service_qr_code = $17,
			payment_wechat_enabled = $18, payment_alipay_enabled = $19,
			order_auto_cancel_minutes = $20, order_auto_receive_days = $21, order_auto_complete_days = $22,
			refund_auto_agree_days = $23, refund_return_address = $24, refund_return_phone = $25,
			refund_return_name = $26, shipping_free_amount = $27, shipping_default_template_id = $28,
			settings = $29, updated_at = NOW()
		WHERE id = 'default'
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, updateQuery,
		config.ShopName, config.ShopLogo, config.ShopDescription, config.ShopSlogan, noticesJSON,
		config.ContactPhone, config.ContactEmail, config.ContactAddress, config.BusinessHours,
		config.WechatAppID, wechatSecret, config.MiniAppID, miniSecret,
		config.ShareTitle, config.ShareDesc, config.ShareImage, config.ServiceQRCode,
		config.PaymentWechatEnabled, config.PaymentAlipayEnabled,
		config.OrderAutoCancelMinutes, config.OrderAutoReceiveDays, config.OrderAutoCompleteDays,
		config.RefundAutoAgreeDays, config.RefundReturnAddress, config.RefundReturnPhone,
		config.RefundReturnName, config.ShippingFreeAmount, config.ShippingDefaultTemplate, settingsJSON,
	)
	if err != nil {
		s.log.Error("Failed to update shop config", "error", err, "tenantSchema", tenantSchema)
		return err
	}

	if result.RowsAffected() == 0 {
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.shop_configs (
				id, shop_name, shop_logo, shop_description, shop_slogan, shop_notices,
				contact_phone, contact_email, contact_address, business_hours,
				wechat_app_id, wechat_app_secret, mini_app_id, mini_app_secret,
				share_title, share_desc, share_image, service_qr_code,
				payment_wechat_enabled, payment_alipay_enabled,
				order_auto_cancel_minutes, order_auto_receive_days, order_auto_complete_days,
				refund_auto_agree_days, refund_return_address, refund_return_phone, refund_return_name,
				shipping_free_amount, shipping_default_template_id, settings, created_at, updated_at
			) VALUES (
				'default', $1, $2, $3, $4, $5,
				$6, $7, $8, $9,
				$10, $11, $12, $13,
				$14, $15, $16, $17,
				$18, $19,
				$20, $21, $22,
				$23, $24, $25, $26,
				$27, $28, $29, NOW(), NOW()
			)
		`, tenantSchema)

		_, err = s.db.Pool().Exec(ctx, insertQuery,
			config.ShopName, config.ShopLogo, config.ShopDescription, config.ShopSlogan, noticesJSON,
			config.ContactPhone, config.ContactEmail, config.ContactAddress, config.BusinessHours,
			config.WechatAppID, wechatSecret, config.MiniAppID, miniSecret,
			config.ShareTitle, config.ShareDesc, config.ShareImage, config.ServiceQRCode,
			config.PaymentWechatEnabled, config.PaymentAlipayEnabled,
			config.OrderAutoCancelMinutes, config.OrderAutoReceiveDays, config.OrderAutoCompleteDays,
			config.RefundAutoAgreeDays, config.RefundReturnAddress, config.RefundReturnPhone,
			config.RefundReturnName, config.ShippingFreeAmount, config.ShippingDefaultTemplate, settingsJSON,
		)
		if err != nil {
			s.log.Error("Failed to insert shop config", "error", err, "tenantSchema", tenantSchema)
			return err
		}
	}

	s.log.Info("Shop config updated", "tenantSchema", tenantSchema)
	return nil
}

// GetMiniProgramConfig returns mini program configuration (for internal use)
func (s *ShopConfigService) GetMiniProgramConfig(ctx context.Context, tenantSchema string) (appID, appSecret string, err error) {
	query := fmt.Sprintf(`
		SELECT COALESCE(mini_app_id, ''), COALESCE(mini_app_secret, '')
		FROM %s.shop_configs WHERE id = 'default'
	`, tenantSchema)

	err = s.db.Pool().QueryRow(ctx, query).Scan(&appID, &appSecret)
	if err != nil {
		return "", "", fmt.Errorf("failed to get mini program config: %w", err)
	}
	return appID, appSecret, nil
}

// GetWechatConfig returns wechat official account configuration (for internal use)
func (s *ShopConfigService) GetWechatConfig(ctx context.Context, tenantSchema string) (appID, appSecret string, err error) {
	query := fmt.Sprintf(`
		SELECT COALESCE(wechat_app_id, ''), COALESCE(wechat_app_secret, '')
		FROM %s.shop_configs WHERE id = 'default'
	`, tenantSchema)

	err = s.db.Pool().QueryRow(ctx, query).Scan(&appID, &appSecret)
	if err != nil {
		return "", "", fmt.Errorf("failed to get wechat config: %w", err)
	}
	return appID, appSecret, nil
}

// CustomerServiceConfig represents customer service configuration for wx.openCustomerServiceChat
// Requirements 21.3: wx.openCustomerServiceChat configuration
type CustomerServiceConfig struct {
	CorpID string `json:"corp_id"` // 企业微信corpId
	URL    string `json:"url"`     // 客服链接
}

// GetCustomerServiceConfig returns customer service configuration for mini program
// Requirements 21.3: Return corpId and url for wx.openCustomerServiceChat
func (s *ShopConfigService) GetCustomerServiceConfig(ctx context.Context, tenantSchema string) (*CustomerServiceConfig, error) {
	query := fmt.Sprintf(`
		SELECT COALESCE(customer_service_corp_id, ''), COALESCE(customer_service_url, '')
		FROM %s.shop_configs WHERE id = 'default'
	`, tenantSchema)

	config := &CustomerServiceConfig{}
	err := s.db.Pool().QueryRow(ctx, query).Scan(&config.CorpID, &config.URL)
	if err != nil {
		return &CustomerServiceConfig{}, nil // Return empty config if not found
	}
	return config, nil
}
