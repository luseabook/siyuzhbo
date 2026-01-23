package models

import (
	"time"
)

// HuifuMerchantAccount represents a Huifu Pay merchant account
// Requirements: Multi-merchant account management for Huifu Pay
type HuifuMerchantAccount struct {
	ID         string     `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Name       string     `json:"name" gorm:"type:varchar(100);not null"`       // 商户别名
	SysID      string     `json:"sys_id" gorm:"type:varchar(100);not null"`     // 系统号
	ProductID  string     `json:"product_id" gorm:"type:varchar(100);not null"` // 产品号
	HuifuID    string     `json:"huifu_id" gorm:"type:varchar(100);not null"`   // 商户号
	SubAppID   string     `json:"sub_appid" gorm:"type:varchar(100);not null"`  // 小程序AppID
	PrivateKey string     `json:"-" gorm:"type:text;not null"`                  // 商户私钥（加密存储）
	PublicKey  string     `json:"-" gorm:"type:text;not null"`                  // 汇付公钥（加密存储）
	NotifyURL  string     `json:"notify_url" gorm:"type:varchar(500)"`          // 回调地址
	Weight     int        `json:"weight" gorm:"default:1"`                      // 权重
	Enabled    bool       `json:"enabled" gorm:"default:true"`                  // 是否启用
	IsDeleted  bool       `json:"is_deleted" gorm:"default:false"`              // 软删除标记
	CreatedAt  time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty"`
}

// TableName returns the table name for HuifuMerchantAccount
func (HuifuMerchantAccount) TableName() string {
	return "huifu_merchant_accounts"
}

// MaskedPrivateKey returns a masked version of the Private Key for display
func (m *HuifuMerchantAccount) MaskedPrivateKey() string {
	if len(m.PrivateKey) <= 8 {
		return "********"
	}
	return m.PrivateKey[:4] + "****" + m.PrivateKey[len(m.PrivateKey)-4:]
}

// MaskedPublicKey returns a masked version of the Public Key for display
func (m *HuifuMerchantAccount) MaskedPublicKey() string {
	if len(m.PublicKey) <= 8 {
		return "********"
	}
	return m.PublicKey[:4] + "****" + m.PublicKey[len(m.PublicKey)-4:]
}

// HuifuMerchantAccountResponse represents the API response for merchant account
type HuifuMerchantAccountResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SysID     string `json:"sys_id"`
	ProductID string `json:"product_id"`
	HuifuID   string `json:"huifu_id"`
	SubAppID  string `json:"sub_appid"`
	// Keys are not returned, only existence status or masked if needed
	HasPrivateKey bool `json:"has_private_key"`
	HasPublicKey  bool `json:"has_public_key"`
	// Expose sensitive data for editing
	PrivateKey string    `json:"private_key"`
	PublicKey  string    `json:"public_key"`
	NotifyURL  string    `json:"notify_url"`
	Weight     int       `json:"weight"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ToResponse converts HuifuMerchantAccount to HuifuMerchantAccountResponse
func (m *HuifuMerchantAccount) ToResponse() *HuifuMerchantAccountResponse {
	return &HuifuMerchantAccountResponse{
		ID:            m.ID,
		Name:          m.Name,
		SysID:         m.SysID,
		ProductID:     m.ProductID,
		HuifuID:       m.HuifuID,
		SubAppID:      m.SubAppID,
		HasPrivateKey: m.PrivateKey != "",
		HasPublicKey:  m.PublicKey != "",
		PrivateKey:    m.PrivateKey,
		PublicKey:     m.PublicKey,
		NotifyURL:     m.NotifyURL,
		Weight:        m.Weight,
		Enabled:       m.Enabled,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}

// CreateHuifuMerchantRequest represents request to create a merchant account
type CreateHuifuMerchantRequest struct {
	Name       string `json:"name" binding:"required,max=100"`
	SysID      string `json:"sys_id" binding:"required,max=100"`
	ProductID  string `json:"product_id" binding:"required,max=100"`
	HuifuID    string `json:"huifu_id" binding:"required,max=100"`
	SubAppID   string `json:"sub_appid" binding:"required,max=100"`
	PrivateKey string `json:"private_key" binding:"required"`
	PublicKey  string `json:"public_key" binding:"required"`
	NotifyURL  string `json:"notify_url,omitempty" binding:"omitempty,url"`
	Weight     int    `json:"weight,omitempty" binding:"omitempty,min=1,max=100"`
	Enabled    bool   `json:"enabled"`
}

// UpdateHuifuMerchantRequest represents request to update a merchant account
type UpdateHuifuMerchantRequest struct {
	Name       string `json:"name,omitempty" binding:"omitempty,max=100"`
	SysID      string `json:"sys_id,omitempty" binding:"omitempty,max=100"`
	ProductID  string `json:"product_id,omitempty" binding:"omitempty,max=100"`
	HuifuID    string `json:"huifu_id,omitempty" binding:"omitempty,max=100"`
	SubAppID   string `json:"sub_appid,omitempty" binding:"omitempty,max=100"`
	PrivateKey string `json:"private_key,omitempty"`
	PublicKey  string `json:"public_key,omitempty"`
	NotifyURL  string `json:"notify_url,omitempty" binding:"omitempty,url"`
	Weight     int    `json:"weight,omitempty" binding:"omitempty,min=1,max=100"`
}
