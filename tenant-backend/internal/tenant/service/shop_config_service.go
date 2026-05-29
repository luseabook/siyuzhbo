package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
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
	WechatAppID             string          `json:"wechat_app_id"`
	WechatAppSecret         string          `json:"wechat_app_secret,omitempty"`
	MiniAppID               string          `json:"mini_app_id"`
	MiniAppSecret           string          `json:"mini_app_secret,omitempty"`
	ShareTitle              string          `json:"share_title"`
	ShareDesc               string          `json:"share_desc"`
	ShareImage              string          `json:"share_image"`
	ServiceQRCode           string          `json:"service_qr_code"`
	CustomerServiceCorpID   string          `json:"customer_service_corp_id"`
	CustomerServiceURL      string          `json:"customer_service_url"`
	PaymentWechatEnabled    bool            `json:"payment_wechat_enabled"`
	PaymentAlipayEnabled    bool            `json:"payment_alipay_enabled"`
	OrderAutoCancelMinutes  int             `json:"order_auto_cancel_minutes"`
	OrderAutoReceiveDays    int             `json:"order_auto_receive_days"`
	OrderAutoCompleteDays   int             `json:"order_auto_complete_days"`
	RefundAutoAgreeDays     int             `json:"refund_auto_agree_days"`
	RefundReturnAddress     string          `json:"refund_return_address"`
	RefundReturnPhone       string          `json:"refund_return_phone"`
	RefundReturnName        string          `json:"refund_return_name"`
	ShippingFreeAmount      decimal.Decimal `json:"shipping_free_amount"`
	ShippingDefaultTemplate string          `json:"shipping_default_template_id"`
	Settings                json.RawMessage `json:"settings"`
	CreatedAt               time.Time       `json:"created_at"`
	UpdatedAt               time.Time       `json:"updated_at"`
}

type MiniProgramAuditItem struct {
	Address     string `json:"address"`
	Tag         string `json:"tag"`
	FirstClass  string `json:"first_class"`
	SecondClass string `json:"second_class"`
	Title       string `json:"title"`
	Remark      string `json:"remark,omitempty"`
}

type MiniProgramBuildConfig struct {
	TenantID           string `json:"tenant-id"`
	TenantSchema       string `json:"tenant-schema"`
	AppID              string `json:"app-id"`
	APIBaseURL         string `json:"api-base-url"`
	APIPublicURL       string `json:"api-public-url"`
	StaticURL          string `json:"static-url"`
	WSURL              string `json:"ws-url"`
	WSBaseURL          string `json:"ws-base-url"`
	BackendOrigin      string `json:"backend-origin"`
	OutputDir          string `json:"output-dir"`
	Mode               string `json:"mode"`
	CurrentVersion     string `json:"current-version,omitempty"`
	CurrentVersionDesc string `json:"current-version-desc,omitempty"`
	AppName            string `json:"app-name,omitempty"`
	Status             string `json:"status,omitempty"`
}

// ShopConfigService handles shop configuration
type ShopConfigService struct {
	db                *database.PostgresPool
	log               *logger.Logger
	miniProgramAppSvc *MiniProgramAppService
}

// NewShopConfigService creates a new shop config service
func NewShopConfigService(db *database.PostgresPool, log *logger.Logger) *ShopConfigService {
	return &ShopConfigService{
		db:                db,
		log:               log,
		miniProgramAppSvc: NewMiniProgramAppService(db, log),
	}
}

// secretMask is the mask shown for configured secrets
const secretMask = "******"

var ErrInvalidMiniProgramAuditItems = errors.New("INVALID_MINIPROGRAM_AUDIT_ITEMS")

func (s *ShopConfigService) GetMiniProgramAuditItems(ctx context.Context, tenantSchema string) ([]MiniProgramAuditItem, error) {
	config, err := s.GetConfig(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	settings := map[string]json.RawMessage{}
	if len(config.Settings) > 0 {
		if err := json.Unmarshal(config.Settings, &settings); err != nil {
			return nil, err
		}
	}

	rawItems, ok := settings["miniprogram_audit_items"]
	if !ok || len(rawItems) == 0 {
		return []MiniProgramAuditItem{}, nil
	}

	items := make([]MiniProgramAuditItem, 0)
	if err := json.Unmarshal(rawItems, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *ShopConfigService) UpdateMiniProgramAuditItems(ctx context.Context, tenantSchema string, items []MiniProgramAuditItem) error {
	if err := validateMiniProgramAuditItems(items); err != nil {
		return err
	}

	config, err := s.GetConfig(ctx, tenantSchema)
	if err != nil {
		return err
	}

	settings := map[string]interface{}{}
	if len(config.Settings) > 0 {
		if err := json.Unmarshal(config.Settings, &settings); err != nil {
			return err
		}
	}

	settings["miniprogram_audit_items"] = items
	settingsJSON, err := json.Marshal(settings)
	if err != nil {
		return err
	}

	config.Settings = settingsJSON
	return s.UpdateConfig(ctx, tenantSchema, config)
}

// GetShopBanners fetches the banner list from shop settings for public DIY
// pages. Returns a slice of {image, url} maps, or an empty slice on any
// error/missing data (public endpoint — must not leak internal errors).
//
// Moved here from DIYHandler to restore handler->service->DB layering and
// ensure schema validation happens inside the service instead of a handler.
func (s *ShopConfigService) GetShopBanners(ctx context.Context, tenantSchema string) []map[string]interface{} {
	var shopBanners []map[string]interface{}

	if tenantSchema == "" {
		return shopBanners
	}
	// Normalize: accept either "xxx" or "tenant_xxx"; always end up with prefix.
	if !strings.HasPrefix(tenantSchema, "tenant_") {
		tenantSchema = "tenant_" + tenantSchema
	}
	// SECURITY: validate before interpolating into dynamic SQL.
	if err := database.ValidateSchemaName(tenantSchema); err != nil {
		return shopBanners
	}

	query := fmt.Sprintf(`SELECT COALESCE(settings, '{}') FROM %s.shop_configs WHERE id = 'default'`, tenantSchema)

	var settingsJSON []byte
	if err := s.db.Pool().QueryRow(ctx, query).Scan(&settingsJSON); err != nil {
		return shopBanners
	}

	var settings map[string]interface{}
	if err := json.Unmarshal(settingsJSON, &settings); err != nil {
		return shopBanners
	}

	banners, ok := settings["banners"].([]interface{})
	if !ok {
		return shopBanners
	}
	for _, b := range banners {
		if banner, ok := b.(map[string]interface{}); ok {
			shopBanners = append(shopBanners, map[string]interface{}{
				"image": banner["image"],
				"url":   banner["link"],
			})
		}
	}
	return shopBanners
}

func validateMiniProgramAuditItems(items []MiniProgramAuditItem) error {
	if len(items) > 20 {
		return fmt.Errorf("%w: 提审配置最多支持20条", ErrInvalidMiniProgramAuditItems)
	}

	for i := range items {
		idx := i + 1
		address := strings.TrimSpace(items[i].Address)
		tag := strings.TrimSpace(items[i].Tag)
		firstClass := strings.TrimSpace(items[i].FirstClass)
		secondClass := strings.TrimSpace(items[i].SecondClass)
		title := strings.TrimSpace(items[i].Title)
		remark := strings.TrimSpace(items[i].Remark)

		if address == "" || !strings.Contains(address, "/") {
			return fmt.Errorf("%w: 第%d条页面地址不合法", ErrInvalidMiniProgramAuditItems, idx)
		}
		if len([]rune(address)) > 255 {
			return fmt.Errorf("%w: 第%d条页面地址长度不能超过255", ErrInvalidMiniProgramAuditItems, idx)
		}
		if tag == "" || len([]rune(tag)) > 30 {
			return fmt.Errorf("%w: 第%d条标签不能为空且长度不能超过30", ErrInvalidMiniProgramAuditItems, idx)
		}
		if firstClass == "" || len([]rune(firstClass)) > 30 {
			return fmt.Errorf("%w: 第%d条一级类目不能为空且长度不能超过30", ErrInvalidMiniProgramAuditItems, idx)
		}
		if secondClass == "" || len([]rune(secondClass)) > 30 {
			return fmt.Errorf("%w: 第%d条二级类目不能为空且长度不能超过30", ErrInvalidMiniProgramAuditItems, idx)
		}
		if title == "" || len([]rune(title)) > 30 {
			return fmt.Errorf("%w: 第%d条标题不能为空且长度不能超过30", ErrInvalidMiniProgramAuditItems, idx)
		}
		if len([]rune(remark)) > 100 {
			return fmt.Errorf("%w: 第%d条备注长度不能超过100", ErrInvalidMiniProgramAuditItems, idx)
		}
	}

	return nil
}

func normalizeMiniProgramBuildOrigin(origin string) string {
	origin = strings.TrimSpace(origin)
	origin = strings.TrimRight(origin, "/")
	if origin == "" {
		return ""
	}

	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return origin
	}
	return strings.TrimRight(parsed.String(), "/")
}

func miniProgramBuildWSOrigin(origin string) string {
	origin = normalizeMiniProgramBuildOrigin(origin)
	if origin == "" {
		return ""
	}

	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return ""
	}

	switch strings.ToLower(parsed.Scheme) {
	case "https":
		parsed.Scheme = "wss"
	case "http":
		parsed.Scheme = "ws"
	case "wss", "ws":
	default:
		return ""
	}

	return strings.TrimRight(parsed.String(), "/")
}

func buildMiniProgramBuildConfig(tenantID, tenantSchema, backendOrigin, appID string, app *MiniProgramApp) *MiniProgramBuildConfig {
	backendOrigin = normalizeMiniProgramBuildOrigin(backendOrigin)
	if tenantSchema == "" && tenantID != "" {
		tenantSchema = database.GetSchemaName(tenantID)
	}

	config := &MiniProgramBuildConfig{
		TenantID:      strings.TrimSpace(tenantID),
		TenantSchema:  strings.TrimSpace(tenantSchema),
		AppID:         strings.TrimSpace(appID),
		APIBaseURL:    backendOrigin + "/api/v1/user",
		APIPublicURL:  backendOrigin + "/api/v1/public",
		StaticURL:     backendOrigin,
		WSURL:         miniProgramBuildWSOrigin(backendOrigin),
		WSBaseURL:     miniProgramBuildWSOrigin(backendOrigin),
		BackendOrigin: backendOrigin,
		OutputDir:     "dist/tenant-builds",
		Mode:          "tenant-build",
		Status:        "unconfigured",
	}
	if app != nil {
		config.CurrentVersion = strings.TrimSpace(app.CurrentVersion)
		config.CurrentVersionDesc = strings.TrimSpace(app.CurrentVersionDesc)
		config.AppName = strings.TrimSpace(app.AppName)
		if strings.TrimSpace(app.Status) != "" {
			config.Status = strings.TrimSpace(app.Status)
		}
	}
	if config.AppID != "" && config.Status == "unconfigured" {
		config.Status = "configured"
	}
	return config
}

func resolveMiniProgramTestConfig(storedAppID, storedSecret, inputAppID, inputSecret string) (string, string) {
	appID := strings.TrimSpace(storedAppID)
	appSecret := strings.TrimSpace(storedSecret)

	if trimmedAppID := strings.TrimSpace(inputAppID); trimmedAppID != "" {
		appID = trimmedAppID
	}
	if trimmedSecret := strings.TrimSpace(inputSecret); trimmedSecret != "" {
		appSecret = trimmedSecret
	}

	return appID, appSecret
}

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
	var wechatAppSecret string
	var miniAppSecret string
	var err error

	err = s.db.Pool().QueryRow(ctx, query).Scan(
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
			config = &ShopConfig{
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
			}
		} else {
			return nil, fmt.Errorf("query shop config failed: %w", err)
		}
	} else {
		config.Settings = settings
		if len(noticesJSON) > 0 {
			_ = json.Unmarshal(noticesJSON, &config.ShopNotices)
		}
		if wechatAppSecret != "" {
			config.WechatAppSecret = secretMask
		}
		if miniAppSecret != "" {
			config.MiniAppSecret = secretMask
		}
	}

	if config.Settings == nil {
		config.Settings = json.RawMessage("{}")
	}

	if err := s.applyMiniProgramApp(ctx, tenantSchema, config); err != nil {
		return nil, err
	}

	return config, nil
}

// UpdateConfig updates the shop configuration
func (s *ShopConfigService) UpdateConfig(ctx context.Context, tenantSchema string, config *ShopConfig) error {
	noticesJSON, _ := json.Marshal(config.ShopNotices)

	wechatSecret := config.WechatAppSecret
	miniSecret := config.MiniAppSecret
	if wechatSecret == secretMask {
		wechatSecret = ""
	}
	if miniSecret == secretMask {
		miniSecret = ""
	}

	if config.MiniAppID != "" && miniSecret != "" {
		wechat.ClearAccessTokenCache(config.MiniAppID)
		s.log.Info("Cleared access_token cache for mini program", "appID", config.MiniAppID)
	}

	if config.WechatAppID != "" && wechatSecret != "" {
		wechat.ClearAccessTokenCache(config.WechatAppID)
		s.log.Info("Cleared access_token cache for official account", "appID", config.WechatAppID)
	}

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

	if err := s.syncMiniProgramApp(ctx, tenantSchema, config); err != nil {
		return err
	}

	s.log.Info("Shop config updated", "tenantSchema", tenantSchema)
	return nil
}

func (s *ShopConfigService) applyMiniProgramApp(ctx context.Context, tenantSchema string, config *ShopConfig) error {
	if s.miniProgramAppSvc == nil {
		return nil
	}

	app, err := s.miniProgramAppSvc.GetApp(ctx, tenantSchema)
	if err != nil {
		return err
	}
	if app == nil {
		return nil
	}

	if app.AppID != "" {
		config.MiniAppID = app.AppID
	}
	if app.AppSecret != "" {
		config.MiniAppSecret = app.AppSecret
	}
	return nil
}

func (s *ShopConfigService) syncMiniProgramApp(ctx context.Context, tenantSchema string, config *ShopConfig) error {
	if s.miniProgramAppSvc == nil {
		return nil
	}

	current, err := s.miniProgramAppSvc.GetApp(ctx, tenantSchema)
	if err != nil {
		return err
	}

	app := &MiniProgramApp{
		ID:                 "default",
		AppID:              config.MiniAppID,
		AppSecret:          config.MiniAppSecret,
		AppName:            "",
		OriginalID:         "",
		PrincipalName:      "",
		Status:             current.Status,
		CurrentVersion:     current.CurrentVersion,
		CurrentVersionDesc: current.CurrentVersionDesc,
		LastAuditStatus:    current.LastAuditStatus,
		LastAuditReason:    current.LastAuditReason,
		LastAuditID:        current.LastAuditID,
		LastUploadedAt:     current.LastUploadedAt,
		LastReleasedAt:     current.LastReleasedAt,
	}
	if app.Status == "" || app.Status == "legacy" {
		if app.AppID == "" {
			app.Status = "unconfigured"
		} else {
			app.Status = "configured"
		}
	}
	return s.miniProgramAppSvc.SaveApp(ctx, tenantSchema, app)
}

func (s *ShopConfigService) GetMiniProgramApp(ctx context.Context, tenantSchema string) (*MiniProgramApp, error) {
	if s.miniProgramAppSvc == nil {
		return &MiniProgramApp{ID: "default", Status: "unconfigured"}, nil
	}

	app, err := s.miniProgramAppSvc.GetApp(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return &MiniProgramApp{ID: "default", Status: "unconfigured"}, nil
	}
	return app, nil
}

func (s *ShopConfigService) UpdateMiniProgramApp(ctx context.Context, tenantSchema string, app *MiniProgramApp) error {
	if s.miniProgramAppSvc == nil {
		return errors.New("mini program app service is not available")
	}

	current, err := s.miniProgramAppSvc.GetApp(ctx, tenantSchema)
	if err != nil {
		return err
	}
	if current == nil {
		current = &MiniProgramApp{ID: "default", Status: "unconfigured"}
	}
	if app == nil {
		app = &MiniProgramApp{}
	}
	if app.ID == "" {
		app.ID = "default"
	}
	if app.AppName == "" {
		app.AppName = current.AppName
	}
	if app.OriginalID == "" {
		app.OriginalID = current.OriginalID
	}
	if app.PrincipalName == "" {
		app.PrincipalName = current.PrincipalName
	}
	if app.CurrentVersion == "" {
		app.CurrentVersion = current.CurrentVersion
	}
	if app.CurrentVersionDesc == "" {
		app.CurrentVersionDesc = current.CurrentVersionDesc
	}
	if app.LastAuditStatus == "" {
		app.LastAuditStatus = current.LastAuditStatus
	}
	if app.LastAuditReason == "" {
		app.LastAuditReason = current.LastAuditReason
	}
	if app.LastAuditID == "" {
		app.LastAuditID = current.LastAuditID
	}
	if app.LastUploadedAt == nil {
		app.LastUploadedAt = current.LastUploadedAt
	}
	if app.LastReleasedAt == nil {
		app.LastReleasedAt = current.LastReleasedAt
	}
	if app.Status == "" || app.Status == "legacy" {
		if app.AppID == "" {
			app.Status = "unconfigured"
		} else {
			app.Status = "configured"
		}
	}

	return s.miniProgramAppSvc.SaveApp(ctx, tenantSchema, app)
}

// GetMiniProgramConfig returns mini program configuration (for internal use)
func (s *ShopConfigService) GetMiniProgramConfig(ctx context.Context, tenantSchema string) (appID, appSecret string, err error) {
	if s.miniProgramAppSvc != nil {
		appID, appSecret, err = s.miniProgramAppSvc.GetEffectiveConfig(ctx, tenantSchema)
		if err != nil {
			return "", "", fmt.Errorf("failed to get mini program config: %w", err)
		}
		if appID != "" || appSecret != "" {
			return appID, appSecret, nil
		}
	}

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

func (s *ShopConfigService) ResolveMiniProgramTestConfig(ctx context.Context, tenantSchema, inputAppID, inputSecret string) (string, string, error) {
	storedAppID, storedSecret, err := s.GetMiniProgramConfig(ctx, tenantSchema)
	if err != nil {
		return "", "", err
	}

	appID, appSecret := resolveMiniProgramTestConfig(storedAppID, storedSecret, inputAppID, inputSecret)
	return appID, appSecret, nil
}

func (s *ShopConfigService) GetMiniProgramBuildConfig(ctx context.Context, tenantID, tenantSchema, backendOrigin string) (*MiniProgramBuildConfig, error) {
	config, err := s.GetConfig(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	app, err := s.GetMiniProgramApp(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	appID := strings.TrimSpace(config.MiniAppID)
	if app != nil && strings.TrimSpace(app.AppID) != "" {
		appID = strings.TrimSpace(app.AppID)
	}

	return buildMiniProgramBuildConfig(tenantID, tenantSchema, backendOrigin, appID, app), nil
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
	CorpID string `json:"corp_id"`
	URL    string `json:"url"`
}

func (c CustomerServiceConfig) MarshalJSON() ([]byte, error) {
	type customerServiceConfigJSON struct {
		CorpID      string `json:"corp_id"`
		CorpIDCamel string `json:"corpId"`
		URL         string `json:"url"`
	}

	return json.Marshal(customerServiceConfigJSON{
		CorpID:      c.CorpID,
		CorpIDCamel: c.CorpID,
		URL:         c.URL,
	})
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
		return &CustomerServiceConfig{}, nil
	}
	return config, nil
}
