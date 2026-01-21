package models

import (
	"time"
)

// UserPaymentBehavior represents user payment behavior for risk control
// Requirements 3.1, 3.2: Track user payment frequency and behavior
type UserPaymentBehavior struct {
	ID            string     `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID        string     `json:"user_id" gorm:"type:varchar(100);not null;index"` // OpenID 或 会员ID
	Date          string     `json:"date" gorm:"type:date;not null"`                  // 统计日期
	PaymentCount  int        `json:"payment_count" gorm:"default:0"`                  // 支付次数
	TotalAmount   float64    `json:"total_amount" gorm:"type:decimal(12,2);default:0"` // 总支付金额
	LastPaymentAt *time.Time `json:"last_payment_at,omitempty"`                       // 最后支付时间
	LastClientIP  string     `json:"last_client_ip,omitempty" gorm:"type:varchar(50)"` // 最后支付IP
	CreatedAt     time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for UserPaymentBehavior
func (UserPaymentBehavior) TableName() string {
	return "user_payment_behavior"
}

// IncrementPayment increments payment count and updates last payment info
func (u *UserPaymentBehavior) IncrementPayment(amount float64, clientIP string) {
	u.PaymentCount++
	u.TotalAmount += amount
	now := time.Now()
	u.LastPaymentAt = &now
	u.LastClientIP = clientIP
}

// CanPay checks if the user can make a payment based on daily limit
func (u *UserPaymentBehavior) CanPay(dailyLimit int) bool {
	if dailyLimit <= 0 {
		return true // No limit configured
	}
	return u.PaymentCount < dailyLimit
}

// RemainingPayments returns the number of remaining payments allowed today
func (u *UserPaymentBehavior) RemainingPayments(dailyLimit int) int {
	if dailyLimit <= 0 {
		return -1 // Unlimited
	}
	remaining := dailyLimit - u.PaymentCount
	if remaining < 0 {
		return 0
	}
	return remaining
}

// SecondsSinceLastPayment returns seconds since last payment
func (u *UserPaymentBehavior) SecondsSinceLastPayment() int {
	if u.LastPaymentAt == nil {
		return -1 // No previous payment
	}
	return int(time.Since(*u.LastPaymentAt).Seconds())
}

// IsCooldownActive checks if cooldown is still active
func (u *UserPaymentBehavior) IsCooldownActive(cooldownSeconds int) bool {
	if cooldownSeconds <= 0 {
		return false // No cooldown configured
	}
	seconds := u.SecondsSinceLastPayment()
	if seconds < 0 {
		return false // No previous payment
	}
	return seconds < cooldownSeconds
}

// RemainingCooldownSeconds returns remaining cooldown seconds
func (u *UserPaymentBehavior) RemainingCooldownSeconds(cooldownSeconds int) int {
	if cooldownSeconds <= 0 {
		return 0
	}
	seconds := u.SecondsSinceLastPayment()
	if seconds < 0 {
		return 0
	}
	remaining := cooldownSeconds - seconds
	if remaining < 0 {
		return 0
	}
	return remaining
}

// PaymentRiskCheckRequest represents a request for payment risk check
// Requirements 3.1: Pre-payment risk control check
type PaymentRiskCheckRequest struct {
	UserID       string  `json:"user_id"`
	OpenID       string  `json:"open_id"`
	ClientIP     string  `json:"client_ip"`
	Amount       float64 `json:"amount"`
	ProductName  string  `json:"product_name"`
	ProductCount int     `json:"product_count"`
	PageViewTime int     `json:"page_view_time"` // 用户在页面停留时间（秒）
}

// RiskLevel represents the risk level of a transaction
type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"
	RiskLevelMedium RiskLevel = "medium"
	RiskLevelHigh   RiskLevel = "high"
)

// RiskCheckResult represents the result of a risk check
// Requirements 3.1: Risk control check result
type RiskCheckResult struct {
	Allowed       bool      `json:"allowed"`
	RiskLevel     RiskLevel `json:"risk_level"`
	Reasons       []string  `json:"reasons,omitempty"`
	RequireVerify bool      `json:"require_verify"` // 是否需要额外验证
	SuggestDelay  int       `json:"suggest_delay"`  // 建议延迟秒数
}

// NewAllowedRiskCheckResult creates a new allowed risk check result
func NewAllowedRiskCheckResult() *RiskCheckResult {
	return &RiskCheckResult{
		Allowed:   true,
		RiskLevel: RiskLevelLow,
		Reasons:   []string{},
	}
}

// NewDeniedRiskCheckResult creates a new denied risk check result
func NewDeniedRiskCheckResult(level RiskLevel, reasons ...string) *RiskCheckResult {
	return &RiskCheckResult{
		Allowed:   false,
		RiskLevel: level,
		Reasons:   reasons,
	}
}
