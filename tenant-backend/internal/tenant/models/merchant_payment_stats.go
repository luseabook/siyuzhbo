package models

import (
	"time"
)

// MerchantPaymentStats represents payment statistics for a merchant account
// Requirements 6.1, 6.2, 6.4: Track payment success rate and statistics
type MerchantPaymentStats struct {
	ID              string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	MerchantID      string    `json:"merchant_id" gorm:"type:varchar(36);not null;index"`
	Date            string    `json:"date" gorm:"type:date;not null"`                      // 统计日期 YYYY-MM-DD
	TotalCount      int       `json:"total_count" gorm:"default:0"`                        // 总交易次数
	SuccessCount    int       `json:"success_count" gorm:"default:0"`                      // 成功次数
	FailureCount    int       `json:"failure_count" gorm:"default:0"`                      // 失败次数
	TotalAmount     float64   `json:"total_amount" gorm:"type:decimal(12,2);default:0"`    // 总交易金额
	SuccessAmount   float64   `json:"success_amount" gorm:"type:decimal(12,2);default:0"`  // 成功交易金额
	SuccessRate     float64   `json:"success_rate" gorm:"type:decimal(5,4);default:0"`     // 成功率
	DailyLimitUsage float64   `json:"daily_limit_usage" gorm:"type:decimal(5,4);default:0"` // 日限额使用率
	LastFailReason  string    `json:"last_fail_reason,omitempty" gorm:"type:text"`         // 最后失败原因
	RiskScore       int       `json:"risk_score" gorm:"default:0"`                         // 风险评分 0-100
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for MerchantPaymentStats
func (MerchantPaymentStats) TableName() string {
	return "merchant_payment_stats"
}

// CalculateSuccessRate calculates and updates the success rate
func (s *MerchantPaymentStats) CalculateSuccessRate() {
	if s.TotalCount > 0 {
		s.SuccessRate = float64(s.SuccessCount) / float64(s.TotalCount)
	} else {
		s.SuccessRate = 0
	}
}

// IncrementSuccess increments success count and amount
func (s *MerchantPaymentStats) IncrementSuccess(amount float64) {
	s.TotalCount++
	s.SuccessCount++
	s.TotalAmount += amount
	s.SuccessAmount += amount
	s.CalculateSuccessRate()
}

// IncrementFailure increments failure count and records reason
func (s *MerchantPaymentStats) IncrementFailure(amount float64, reason string) {
	s.TotalCount++
	s.FailureCount++
	s.TotalAmount += amount
	s.LastFailReason = reason
	s.CalculateSuccessRate()
}

// IsHealthy returns true if the merchant is considered healthy
// A merchant is healthy if success rate is above 80% or has less than 10 transactions
func (s *MerchantPaymentStats) IsHealthy(threshold float64) bool {
	if s.TotalCount < 10 {
		return true // Not enough data to determine health
	}
	return s.SuccessRate >= threshold
}

// MerchantStatsSummary represents aggregated statistics for a merchant
// Requirements 6.4: Provide statistics summary
type MerchantStatsSummary struct {
	MerchantID     string  `json:"merchant_id"`
	MerchantName   string  `json:"merchant_name,omitempty"`
	TotalDays      int     `json:"total_days"`
	TotalCount     int     `json:"total_count"`
	SuccessCount   int     `json:"success_count"`
	FailureCount   int     `json:"failure_count"`
	TotalAmount    float64 `json:"total_amount"`
	AvgSuccessRate float64 `json:"avg_success_rate"`
	AvgRiskScore   int     `json:"avg_risk_score"`
	IsHealthy      bool    `json:"is_healthy"`
}

// MerchantStatsResponse represents the API response for merchant statistics
type MerchantStatsResponse struct {
	Stats   *MerchantPaymentStats `json:"stats"`
	Summary *MerchantStatsSummary `json:"summary,omitempty"`
}

// MerchantAuditLog represents an audit log entry for merchant account changes
// Requirements 9.2: Maintain audit trail for all merchant account changes
type MerchantAuditLog struct {
	ID         string                 `json:"id" gorm:"primaryKey;type:varchar(36)"`
	MerchantID string                 `json:"merchant_id" gorm:"type:varchar(36);not null;index"`
	Action     string                 `json:"action" gorm:"type:varchar(50);not null"` // create, update, delete, enable, disable
	OperatorID string                 `json:"operator_id,omitempty" gorm:"type:varchar(36)"`
	OldValue   map[string]interface{} `json:"old_value,omitempty" gorm:"type:jsonb"`
	NewValue   map[string]interface{} `json:"new_value,omitempty" gorm:"type:jsonb"`
	CreatedAt  time.Time              `json:"created_at" gorm:"autoCreateTime"`
}

// TableName returns the table name for MerchantAuditLog
func (MerchantAuditLog) TableName() string {
	return "merchant_audit_logs"
}

// AuditAction constants
const (
	AuditActionCreate      = "create"
	AuditActionUpdate      = "update"
	AuditActionDelete      = "delete"
	AuditActionEnable      = "enable"
	AuditActionDisable     = "disable"
	AuditActionAutoDisable = "auto_disable"
)
