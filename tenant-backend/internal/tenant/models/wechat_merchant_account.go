package models

import (
	"time"
)

// WechatMerchantAccount represents a WeChat payment merchant account
// Requirements 1.1, 9.1: Multi-merchant account management with secure storage
type WechatMerchantAccount struct {
	ID                string     `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Name              string     `json:"name" gorm:"type:varchar(100);not null"`      // 商户号名称（便于识别）
	AppID             string     `json:"app_id" gorm:"type:varchar(100);not null"`    // 微信AppID
	MchID             string     `json:"mch_id" gorm:"type:varchar(50);not null"`     // 商户号
	APIKey            string     `json:"-" gorm:"type:text;not null"`                 // API密钥（加密存储，不输出到JSON）
	APIKeyV3          string     `json:"-" gorm:"type:text"`                          // API V3密钥（加密存储）
	SerialNo          string     `json:"serial_no" gorm:"type:varchar(100)"`          // 商户证书序列号
	PrivateKey        string     `json:"-" gorm:"type:text"`                          // 私钥（加密存储）
	Certificate       string     `json:"-" gorm:"type:text"`                          // 证书（加密存储）
	PlatformPublicKey string     `json:"-" gorm:"type:text"`                          // 微信支付平台证书/公钥（加密存储）
	PlatformSerialNo  string     `json:"platform_serial_no" gorm:"type:varchar(100)"` // 微信支付平台证书序列号
	NotifyURL         string     `json:"notify_url" gorm:"type:varchar(500)"`         // 回调地址
	Weight            int        `json:"weight" gorm:"default:1"`                     // 权重（用于加权随机）
	Enabled           bool       `json:"enabled" gorm:"default:true"`                 // 是否启用
	IsDeleted         bool       `json:"is_deleted" gorm:"default:false"`             // 软删除标记
	CreatedAt         time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt         time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty"`
}

// TableName returns the table name for WechatMerchantAccount
func (WechatMerchantAccount) TableName() string {
	return "wechat_merchant_accounts"
}

// MaskedAPIKey returns a masked version of the API key for display
func (m *WechatMerchantAccount) MaskedAPIKey() string {
	if len(m.APIKey) <= 8 {
		return "********"
	}
	return m.APIKey[:4] + "****" + m.APIKey[len(m.APIKey)-4:]
}

// MaskedAPIKeyV3 returns a masked version of the API V3 key for display
func (m *WechatMerchantAccount) MaskedAPIKeyV3() string {
	if len(m.APIKeyV3) <= 8 {
		return "********"
	}
	return m.APIKeyV3[:4] + "****" + m.APIKeyV3[len(m.APIKeyV3)-4:]
}

// HasCertificate returns true if the merchant has certificate configured
func (m *WechatMerchantAccount) HasCertificate() bool {
	return m.PrivateKey != "" && m.Certificate != "" && m.SerialNo != ""
}

// WechatMerchantAccountResponse represents the API response for merchant account
// Sensitive fields are masked or excluded
type WechatMerchantAccountResponse struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	AppID            string    `json:"app_id"`
	MchID            string    `json:"mch_id"`
	MaskedAPIKey     string    `json:"masked_api_key"`
	MaskedAPIKeyV3   string    `json:"masked_api_key_v3,omitempty"`
	SerialNo         string    `json:"serial_no,omitempty"`
	PlatformSerialNo string    `json:"platform_serial_no,omitempty"`
	HasCertificate   bool      `json:"has_certificate"`
	HasPlatformKey   bool      `json:"has_platform_key"`
	NotifyURL        string    `json:"notify_url,omitempty"`
	Weight           int       `json:"weight"`
	Enabled          bool      `json:"enabled"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ToResponse converts WechatMerchantAccount to WechatMerchantAccountResponse
func (m *WechatMerchantAccount) ToResponse() *WechatMerchantAccountResponse {
	return &WechatMerchantAccountResponse{
		ID:               m.ID,
		Name:             m.Name,
		AppID:            m.AppID,
		MchID:            m.MchID,
		MaskedAPIKey:     m.MaskedAPIKey(),
		MaskedAPIKeyV3:   m.MaskedAPIKeyV3(),
		SerialNo:         m.SerialNo,
		PlatformSerialNo: m.PlatformSerialNo,
		HasCertificate:   m.HasCertificate(),
		HasPlatformKey:   m.PlatformPublicKey != "",
		NotifyURL:        m.NotifyURL,
		Weight:           m.Weight,
		Enabled:          m.Enabled,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}

// CreateMerchantAccountRequest represents request to create a merchant account
// Requirements 1.1, 1.2: Add and validate merchant account
type CreateMerchantAccountRequest struct {
	Name              string `json:"name" binding:"required,max=100"`
	AppID             string `json:"app_id" binding:"required,max=100"`
	MchID             string `json:"mch_id" binding:"required,max=50"`
	APIKey            string `json:"api_key" binding:"required"`
	APIKeyV3          string `json:"api_key_v3,omitempty"`
	SerialNo          string `json:"serial_no,omitempty"`
	PrivateKey        string `json:"private_key,omitempty"`
	Certificate       string `json:"certificate,omitempty"`
	PlatformPublicKey string `json:"platform_public_key,omitempty"`
	PlatformSerialNo  string `json:"platform_serial_no,omitempty"`
	NotifyURL         string `json:"notify_url,omitempty" binding:"omitempty,url"`
	Weight            int    `json:"weight,omitempty" binding:"omitempty,min=1,max=100"`
}

// UpdateMerchantAccountRequest represents request to update a merchant account
// Requirements 1.3: Update merchant account with re-validation
type UpdateMerchantAccountRequest struct {
	Name              string `json:"name,omitempty" binding:"omitempty,max=100"`
	AppID             string `json:"app_id,omitempty" binding:"omitempty,max=100"`
	APIKey            string `json:"api_key,omitempty"`
	APIKeyV3          string `json:"api_key_v3,omitempty"`
	SerialNo          string `json:"serial_no,omitempty"`
	PrivateKey        string `json:"private_key,omitempty"`
	Certificate       string `json:"certificate,omitempty"`
	PlatformPublicKey string `json:"platform_public_key,omitempty"`
	PlatformSerialNo  string `json:"platform_serial_no,omitempty"`
	NotifyURL         string `json:"notify_url,omitempty" binding:"omitempty,url"`
	Weight            int    `json:"weight,omitempty" binding:"omitempty,min=1,max=100"`
}

// SetEnabledRequest represents request to enable/disable a merchant account
// Requirements 1.5: Enable or disable merchant accounts
type SetEnabledRequest struct {
	Enabled bool `json:"enabled"`
}
