package models

import "time"

// MerchantType represents the channel type
type MerchantType string

const (
	MerchantTypeWechat MerchantType = "wechat"
	MerchantTypeHuifu  MerchantType = "huifu"
)

// MerchantCommonInfo defines common properties for all merchant accounts
// Used for generalized risk control and monitoring
type MerchantCommonInfo interface {
	GetID() string
	GetName() string
	GetType() MerchantType
	GetCreatedAt() time.Time
	IsEnabled() bool
	GetWeight() int
}

// Ensure WechatMerchantAccount implements MerchantCommonInfo
func (m *WechatMerchantAccount) GetID() string           { return m.ID }
func (m *WechatMerchantAccount) GetName() string         { return m.Name }
func (m *WechatMerchantAccount) GetType() MerchantType   { return MerchantTypeWechat }
func (m *WechatMerchantAccount) GetCreatedAt() time.Time { return m.CreatedAt }
func (m *WechatMerchantAccount) IsEnabled() bool         { return m.Enabled }
func (m *WechatMerchantAccount) GetWeight() int          { return m.Weight }

// Ensure HuifuMerchantAccount implements MerchantCommonInfo
func (m *HuifuMerchantAccount) GetID() string           { return m.ID }
func (m *HuifuMerchantAccount) GetName() string         { return m.Name }
func (m *HuifuMerchantAccount) GetType() MerchantType   { return MerchantTypeHuifu }
func (m *HuifuMerchantAccount) GetCreatedAt() time.Time { return m.CreatedAt }
func (m *HuifuMerchantAccount) IsEnabled() bool         { return m.Enabled }
func (m *HuifuMerchantAccount) GetWeight() int          { return m.Weight }
