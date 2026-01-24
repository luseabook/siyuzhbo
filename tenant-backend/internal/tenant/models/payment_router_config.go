package models

import (
	"time"
)

// SelectionStrategy represents the merchant selection strategy
type SelectionStrategy string

const (
	SelectionStrategyRandom     SelectionStrategy = "random"      // 随机选择
	SelectionStrategyWeighted   SelectionStrategy = "weighted"    // 加权随机
	SelectionStrategyRoundRobin SelectionStrategy = "round_robin" // 轮询
	SelectionStrategySmart      SelectionStrategy = "smart"       // 智能路由
)

// RandomAmountMode represents the random amount mode
type RandomAmountMode string

const (
	RandomAmountModeReduce RandomAmountMode = "reduce" // 立减
	RandomAmountModeAdd    RandomAmountMode = "add"    // 加价
	RandomAmountModeBoth   RandomAmountMode = "both"   // 双向随机
)

// PaymentRouterConfig represents the payment routing configuration
// Requirements 2.1-2.4, 7.1-7.8: Payment routing and random amount configuration
type PaymentRouterConfig struct {
	ID string `json:"id" gorm:"primaryKey;type:varchar(36)"`

	// 商户号选择策略
	SelectionStrategy SelectionStrategy `json:"selection_strategy" gorm:"type:varchar(20);default:'random'"`

	// 随机金额配置
	RandomAmountEnabled bool             `json:"random_amount_enabled" gorm:"default:false"`
	RandomAmountMin     int              `json:"random_amount_min" gorm:"default:1"`  // 最小随机分（1-99）
	RandomAmountMax     int              `json:"random_amount_max" gorm:"default:50"` // 最大随机分（1-99）
	RandomAmountMode    RandomAmountMode `json:"random_amount_mode" gorm:"type:varchar(10);default:'reduce'"`

	// 自动禁用配置
	AutoDisableEnabled   bool    `json:"auto_disable_enabled" gorm:"default:false"`
	AutoDisableThreshold float64 `json:"auto_disable_threshold" gorm:"type:decimal(5,2);default:0.80"` // 成功率阈值

	// 频率控制配置
	CooldownEnabled   bool `json:"cooldown_enabled" gorm:"default:false"`
	CooldownSeconds   int  `json:"cooldown_seconds" gorm:"default:60"`     // 同一用户支付冷却时间
	DailyLimitPerUser int  `json:"daily_limit_per_user" gorm:"default:10"` // 单用户每日支付次数限制

	// 新号养护配置
	NewMerchantProtection bool    `json:"new_merchant_protection" gorm:"default:true"`
	NewMerchantDays       int     `json:"new_merchant_days" gorm:"default:7"`                              // 养护期天数
	NewMerchantMaxAmount  float64 `json:"new_merchant_max_amount" gorm:"type:decimal(12,2);default:500"`   // 养护期单笔限额
	NewMerchantDailyLimit float64 `json:"new_merchant_daily_limit" gorm:"type:decimal(12,2);default:5000"` // 养护期日限额

	// 通道启用开关
	HuifuMultiEnabled  bool `json:"huifu_multi_enabled" gorm:"default:false"`  // 汇付多商户开关
	WechatMultiEnabled bool `json:"wechat_multi_enabled" gorm:"default:false"` // 微信多商户开关

	// 夜间模式配置
	NightModeEnabled   bool    `json:"night_mode_enabled" gorm:"default:false"`
	NightModeStart     string  `json:"night_mode_start" gorm:"type:varchar(5);default:'01:00'"`
	NightModeEnd       string  `json:"night_mode_end" gorm:"type:varchar(5);default:'05:00'"`
	NightModeMaxAmount float64 `json:"night_mode_max_amount" gorm:"type:decimal(12,2);default:200"`

	MaxRetryCount   int `json:"max_retry_count" gorm:"default:3"`   // 最大重试次数
	RoundRobinIndex int `json:"round_robin_index" gorm:"default:0"` // 轮询索引

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for PaymentRouterConfig
func (PaymentRouterConfig) TableName() string {
	return "payment_router_config"
}

// IsValidStrategy checks if the selection strategy is valid
func (c *PaymentRouterConfig) IsValidStrategy() bool {
	switch c.SelectionStrategy {
	case SelectionStrategyRandom, SelectionStrategyWeighted, SelectionStrategyRoundRobin, SelectionStrategySmart:
		return true
	default:
		return false
	}
}

// IsValidRandomAmountMode checks if the random amount mode is valid
func (c *PaymentRouterConfig) IsValidRandomAmountMode() bool {
	switch c.RandomAmountMode {
	case RandomAmountModeReduce, RandomAmountModeAdd, RandomAmountModeBoth:
		return true
	default:
		return false
	}
}

// UpdateRouterConfigRequest represents request to update router configuration
// Requirements 2.4, 7.1-7.8: Configure routing strategy and random amount
type UpdateRouterConfigRequest struct {
	// 商户号选择策略
	SelectionStrategy *SelectionStrategy `json:"selection_strategy,omitempty"`

	// 随机金额配置
	RandomAmountEnabled *bool             `json:"random_amount_enabled,omitempty"`
	RandomAmountMin     *int              `json:"random_amount_min,omitempty" binding:"omitempty,min=1,max=99"`
	RandomAmountMax     *int              `json:"random_amount_max,omitempty" binding:"omitempty,min=1,max=99"`
	RandomAmountMode    *RandomAmountMode `json:"random_amount_mode,omitempty"`

	// 自动禁用配置
	AutoDisableEnabled   *bool    `json:"auto_disable_enabled,omitempty"`
	AutoDisableThreshold *float64 `json:"auto_disable_threshold,omitempty" binding:"omitempty,min=0,max=1"`

	// 频率控制配置
	CooldownEnabled   *bool `json:"cooldown_enabled,omitempty"`
	CooldownSeconds   *int  `json:"cooldown_seconds,omitempty" binding:"omitempty,min=0"`
	DailyLimitPerUser *int  `json:"daily_limit_per_user,omitempty" binding:"omitempty,min=0"`

	// 新号养护配置
	NewMerchantProtection *bool    `json:"new_merchant_protection,omitempty"`
	NewMerchantDays       *int     `json:"new_merchant_days,omitempty" binding:"omitempty,min=0"`
	NewMerchantMaxAmount  *float64 `json:"new_merchant_max_amount,omitempty" binding:"omitempty,min=0"`
	NewMerchantDailyLimit *float64 `json:"new_merchant_daily_limit,omitempty" binding:"omitempty,min=0"`

	// 时间控制配置
	NightModeEnabled   *bool    `json:"night_mode_enabled,omitempty"`
	NightModeStart     *string  `json:"night_mode_start,omitempty"`
	NightModeEnd       *string  `json:"night_mode_end,omitempty"`
	NightModeMaxAmount *float64 `json:"night_mode_max_amount,omitempty" binding:"omitempty,min=0"`

	HuifuMultiEnabled  *bool `json:"huifu_multi_enabled,omitempty"`
	WechatMultiEnabled *bool `json:"wechat_multi_enabled,omitempty"`

	MaxRetryCount *int `json:"max_retry_count,omitempty" binding:"omitempty,min=1,max=10"`
}
