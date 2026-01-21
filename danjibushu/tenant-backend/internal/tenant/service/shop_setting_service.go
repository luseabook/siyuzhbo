package service

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"
)

// ShopSetting represents shop settings
type ShopSetting struct {
	ID              string    `json:"id" db:"id"`
	Name            string    `json:"name" db:"name"`
	Logo            string    `json:"logo" db:"logo"`
	Description     string    `json:"description" db:"description"`
	ContactPhone    string    `json:"contact_phone" db:"contact_phone"`
	ContactEmail    string    `json:"contact_email" db:"contact_email"`
	Address         string    `json:"address" db:"address"`
	BusinessHours   string    `json:"business_hours" db:"business_hours"`
	ServiceQRCode   string    `json:"service_qr_code" db:"service_qr_code"`
	WechatAppID     string    `json:"wechat_app_id" db:"wechat_app_id"`
	WechatAppSecret string    `json:"wechat_app_secret" db:"wechat_app_secret"`
	MiniAppID       string    `json:"mini_app_id" db:"mini_app_id"`
	MiniAppSecret   string    `json:"mini_app_secret" db:"mini_app_secret"`
	ShareTitle      string    `json:"share_title" db:"share_title"`
	ShareDesc       string    `json:"share_desc" db:"share_desc"`
	ShareImage      string    `json:"share_image" db:"share_image"`
	AutoConfirmDays int       `json:"auto_confirm_days" db:"auto_confirm_days"`
	RefundDays      int       `json:"refund_days" db:"refund_days"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// UpdateShopSettingRequest represents request to update shop settings
type UpdateShopSettingRequest struct {
	Name            string `json:"name"`
	Logo            string `json:"logo"`
	Description     string `json:"description"`
	ContactPhone    string `json:"contact_phone"`
	ContactEmail    string `json:"contact_email"`
	Address         string `json:"address"`
	BusinessHours   string `json:"business_hours"`
	ServiceQRCode   string `json:"service_qr_code"`
	WechatAppID     string `json:"wechat_app_id"`
	WechatAppSecret string `json:"wechat_app_secret"`
	MiniAppID       string `json:"mini_app_id"`
	MiniAppSecret   string `json:"mini_app_secret"`
	ShareTitle      string `json:"share_title"`
	ShareDesc       string `json:"share_desc"`
	ShareImage      string `json:"share_image"`
	AutoConfirmDays int    `json:"auto_confirm_days"`
	RefundDays      int    `json:"refund_days"`
}

// ShopSettingService handles shop setting business logic
type ShopSettingService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

// NewShopSettingService creates a new shop setting service
func NewShopSettingService(db *database.PostgresPool, log *logger.Logger) *ShopSettingService {
	return &ShopSettingService{db: db, log: log}
}

// Get returns shop settings
func (s *ShopSettingService) Get(ctx context.Context, tenantSchema string) (*ShopSetting, error) {
	query := fmt.Sprintf(`
		SELECT id, name, logo, description, contact_phone, contact_email, address,
		       business_hours, service_qr_code, wechat_app_id, wechat_app_secret,
		       mini_app_id, mini_app_secret, share_title, share_desc, share_image,
		       auto_confirm_days, refund_days, updated_at
		FROM %s.shop_settings
		LIMIT 1
	`, tenantSchema)

	var setting ShopSetting
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&setting.ID, &setting.Name, &setting.Logo, &setting.Description,
		&setting.ContactPhone, &setting.ContactEmail, &setting.Address,
		&setting.BusinessHours, &setting.ServiceQRCode, &setting.WechatAppID,
		&setting.WechatAppSecret, &setting.MiniAppID, &setting.MiniAppSecret,
		&setting.ShareTitle, &setting.ShareDesc, &setting.ShareImage,
		&setting.AutoConfirmDays, &setting.RefundDays, &setting.UpdatedAt,
	)
	if err != nil {
		// Return default settings if not found
		return &ShopSetting{
			AutoConfirmDays: 7,
			RefundDays:      7,
		}, nil
	}

	return &setting, nil
}

// Update updates shop settings
func (s *ShopSettingService) Update(ctx context.Context, tenantSchema string, req UpdateShopSettingRequest) error {
	// Check if settings exist
	checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s.shop_settings`, tenantSchema)
	var count int
	err := s.db.Pool().QueryRow(ctx, checkQuery).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check settings: %w", err)
	}

	if count == 0 {
		// Insert new settings
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.shop_settings (
				id, name, logo, description, contact_phone, contact_email, address,
				business_hours, service_qr_code, wechat_app_id, wechat_app_secret,
				mini_app_id, mini_app_secret, share_title, share_desc, share_image,
				auto_confirm_days, refund_days, updated_at
			) VALUES (
				gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, NOW()
			)
		`, tenantSchema)
		_, err = s.db.Pool().Exec(ctx, insertQuery,
			req.Name, req.Logo, req.Description, req.ContactPhone, req.ContactEmail,
			req.Address, req.BusinessHours, req.ServiceQRCode, req.WechatAppID,
			req.WechatAppSecret, req.MiniAppID, req.MiniAppSecret, req.ShareTitle,
			req.ShareDesc, req.ShareImage, req.AutoConfirmDays, req.RefundDays,
		)
	} else {
		// Update existing settings
		updateQuery := fmt.Sprintf(`
			UPDATE %s.shop_settings SET
				name = COALESCE(NULLIF($1, ''), name),
				logo = COALESCE(NULLIF($2, ''), logo),
				description = COALESCE(NULLIF($3, ''), description),
				contact_phone = COALESCE(NULLIF($4, ''), contact_phone),
				contact_email = COALESCE(NULLIF($5, ''), contact_email),
				address = COALESCE(NULLIF($6, ''), address),
				business_hours = COALESCE(NULLIF($7, ''), business_hours),
				service_qr_code = COALESCE(NULLIF($8, ''), service_qr_code),
				wechat_app_id = COALESCE(NULLIF($9, ''), wechat_app_id),
				wechat_app_secret = COALESCE(NULLIF($10, ''), wechat_app_secret),
				mini_app_id = COALESCE(NULLIF($11, ''), mini_app_id),
				mini_app_secret = COALESCE(NULLIF($12, ''), mini_app_secret),
				share_title = COALESCE(NULLIF($13, ''), share_title),
				share_desc = COALESCE(NULLIF($14, ''), share_desc),
				share_image = COALESCE(NULLIF($15, ''), share_image),
				auto_confirm_days = CASE WHEN $16 > 0 THEN $16 ELSE auto_confirm_days END,
				refund_days = CASE WHEN $17 > 0 THEN $17 ELSE refund_days END,
				updated_at = NOW()
		`, tenantSchema)
		_, err = s.db.Pool().Exec(ctx, updateQuery,
			req.Name, req.Logo, req.Description, req.ContactPhone, req.ContactEmail,
			req.Address, req.BusinessHours, req.ServiceQRCode, req.WechatAppID,
			req.WechatAppSecret, req.MiniAppID, req.MiniAppSecret, req.ShareTitle,
			req.ShareDesc, req.ShareImage, req.AutoConfirmDays, req.RefundDays,
		)
	}

	if err != nil {
		return fmt.Errorf("failed to update settings: %w", err)
	}

	return nil
}

// GetPublicInfo returns public shop info (for frontend display)
func (s *ShopSettingService) GetPublicInfo(ctx context.Context, tenantSchema string) (map[string]interface{}, error) {
	query := fmt.Sprintf(`
		SELECT name, logo, description, contact_phone, business_hours, service_qr_code,
		       share_title, share_desc, share_image
		FROM %s.shop_settings
		LIMIT 1
	`, tenantSchema)

	var name, logo, desc, phone, hours, qrCode, shareTitle, shareDesc, shareImage string
	err := s.db.Pool().QueryRow(ctx, query).Scan(
		&name, &logo, &desc, &phone, &hours, &qrCode,
		&shareTitle, &shareDesc, &shareImage,
	)
	if err != nil {
		return map[string]interface{}{
			"name": "店铺名称",
		}, nil
	}

	return map[string]interface{}{
		"name":            name,
		"logo":            logo,
		"description":     desc,
		"contact_phone":   phone,
		"business_hours":  hours,
		"service_qr_code": qrCode,
		"share_title":     shareTitle,
		"share_desc":      shareDesc,
		"share_image":     shareImage,
	}, nil
}
