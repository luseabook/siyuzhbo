package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/logger"
)

var (
	ErrMerchantStatsNotFound = errors.New("merchant payment stats not found")
	ErrAutoDisableTriggered  = errors.New("merchant auto-disabled due to low success rate")
)

// MerchantMonitorService handles merchant payment monitoring and statistics
// Requirements 6.1, 6.2, 6.4: Track payment success rate and statistics
type MerchantMonitorService struct {
	statsRepo       *repository.MerchantPaymentStatsRepository
	merchantService *MerchantAccountService
	configRepo      *repository.PaymentRouterConfigRepository
	auditService    *MerchantAuditService
	log             *logger.Logger
}

// NewMerchantMonitorService creates a new MerchantMonitorService
func NewMerchantMonitorService(
	statsRepo *repository.MerchantPaymentStatsRepository,
	merchantService *MerchantAccountService,
	configRepo *repository.PaymentRouterConfigRepository,
	auditService *MerchantAuditService,
	log *logger.Logger,
) *MerchantMonitorService {
	return &MerchantMonitorService{
		statsRepo:       statsRepo,
		merchantService: merchantService,
		configRepo:      configRepo,
		auditService:    auditService,
		log:             log,
	}
}

// RecordPaymentResult records a payment result for a merchant
// Requirements 6.1, 6.2: Track payment success rate and failure reasons
func (s *MerchantMonitorService) RecordPaymentResult(ctx context.Context, tenantID, merchantID string, success bool, failReason string, amount float64) error {
	if success {
		if err := s.statsRepo.IncrementSuccess(ctx, tenantID, merchantID, amount); err != nil {
			s.log.Error("Failed to record payment success", "merchant_id", merchantID, "error", err)
			return fmt.Errorf("failed to record payment success: %w", err)
		}
		s.log.Debug("Payment success recorded", "merchant_id", merchantID, "amount", amount)
	} else {
		if err := s.statsRepo.IncrementFailure(ctx, tenantID, merchantID, amount, failReason); err != nil {
			s.log.Error("Failed to record payment failure", "merchant_id", merchantID, "error", err)
			return fmt.Errorf("failed to record payment failure: %w", err)
		}
		s.log.Debug("Payment failure recorded", "merchant_id", merchantID, "amount", amount, "reason", failReason)
	}

	return nil
}

// GetStats retrieves payment statistics for a merchant on a specific date
// Requirements 6.4: Provide statistics including total transactions, success count, failure count, and success rate
func (s *MerchantMonitorService) GetStats(ctx context.Context, tenantID, merchantID, date string) (*models.MerchantPaymentStats, error) {
	stats, err := s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchantID, date)
	if err != nil {
		return nil, ErrMerchantStatsNotFound
	}
	return stats, nil
}

// GetTodayStats retrieves today's payment statistics for a merchant
func (s *MerchantMonitorService) GetTodayStats(ctx context.Context, tenantID, merchantID string) (*models.MerchantPaymentStats, error) {
	today := time.Now().Format("2006-01-02")
	return s.GetStats(ctx, tenantID, merchantID, today)
}


// GetStatsSummary retrieves aggregated statistics for a merchant over a period
// Requirements 6.4: Provide statistics summary
func (s *MerchantMonitorService) GetStatsSummary(ctx context.Context, tenantID, merchantID string, days int) (*models.MerchantStatsSummary, error) {
	summary, err := s.statsRepo.GetStatsSummary(ctx, tenantID, merchantID, days)
	if err != nil {
		s.log.Error("Failed to get stats summary", "merchant_id", merchantID, "days", days, "error", err)
		return nil, fmt.Errorf("failed to get stats summary: %w", err)
	}

	// Get merchant name for the summary
	merchant, err := s.merchantService.GetByID(ctx, tenantID, merchantID)
	if err == nil && merchant != nil {
		summary.MerchantName = merchant.Name
	}

	return summary, nil
}

// GetAllMerchantsStats retrieves statistics for all merchants
func (s *MerchantMonitorService) GetAllMerchantsStats(ctx context.Context, tenantID string, days int) ([]*models.MerchantStatsSummary, error) {
	merchants, err := s.merchantService.List(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list merchants: %w", err)
	}

	var summaries []*models.MerchantStatsSummary
	for _, merchant := range merchants {
		summary, err := s.GetStatsSummary(ctx, tenantID, merchant.ID, days)
		if err != nil {
			s.log.Warn("Failed to get stats for merchant", "merchant_id", merchant.ID, "error", err)
			// Continue with other merchants
			continue
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// CheckAndAutoDisable checks all merchants and auto-disables those below threshold
// Requirements 6.3: Automatically disable merchant when success rate falls below threshold
func (s *MerchantMonitorService) CheckAndAutoDisable(ctx context.Context, tenantID string) error {
	// Get router configuration
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		s.log.Warn("Failed to get router config, skipping auto-disable check", "error", err)
		return nil
	}

	// Skip if auto-disable is not enabled
	if !config.AutoDisableEnabled {
		return nil
	}

	// Get all enabled merchants
	merchants, err := s.merchantService.ListEnabled(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to list enabled merchants: %w", err)
	}

	today := time.Now().Format("2006-01-02")
	threshold := config.AutoDisableThreshold

	for _, merchant := range merchants {
		stats, err := s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchant.ID, today)
		if err != nil {
			// No stats for today, skip
			continue
		}

		// Check if merchant should be auto-disabled
		if s.ShouldAutoDisable(stats, threshold) {
			s.log.Warn("Auto-disabling merchant due to low success rate",
				"merchant_id", merchant.ID,
				"mch_id", merchant.MchID,
				"success_rate", stats.SuccessRate,
				"threshold", threshold,
			)

			// Disable the merchant
			if err := s.merchantService.SetEnabled(ctx, tenantID, merchant.ID, false, "system"); err != nil {
				s.log.Error("Failed to auto-disable merchant", "merchant_id", merchant.ID, "error", err)
				continue
			}

			// Log audit event
			if s.auditService != nil {
				s.auditService.LogAutoDisable(ctx, tenantID, merchant, stats.SuccessRate, threshold)
			}
		}
	}

	return nil
}

// ShouldAutoDisable determines if a merchant should be auto-disabled based on stats
// Requirements 6.3: Auto-disable when success rate falls below configurable threshold
func (s *MerchantMonitorService) ShouldAutoDisable(stats *models.MerchantPaymentStats, threshold float64) bool {
	// Need minimum transactions to make a decision
	minTransactions := 10
	if stats.TotalCount < minTransactions {
		return false
	}

	// Check if success rate is below threshold
	return stats.SuccessRate < threshold
}

// CheckAndAutoDisableMerchant checks a single merchant and auto-disables if below threshold
// Requirements 6.3: Automatically disable merchant when success rate falls below threshold
func (s *MerchantMonitorService) CheckAndAutoDisableMerchant(ctx context.Context, tenantID, merchantID string) (bool, error) {
	// Get router configuration
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		s.log.Warn("Failed to get router config, skipping auto-disable check", "error", err)
		return false, nil
	}

	// Skip if auto-disable is not enabled
	if !config.AutoDisableEnabled {
		return false, nil
	}

	// Get merchant
	merchant, err := s.merchantService.GetByID(ctx, tenantID, merchantID)
	if err != nil {
		return false, fmt.Errorf("failed to get merchant: %w", err)
	}

	// Skip if already disabled
	if !merchant.Enabled {
		return false, nil
	}

	// Get today's stats
	today := time.Now().Format("2006-01-02")
	stats, err := s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchantID, today)
	if err != nil {
		// No stats for today, skip
		return false, nil
	}

	threshold := config.AutoDisableThreshold

	// Check if merchant should be auto-disabled
	if s.ShouldAutoDisable(stats, threshold) {
		s.log.Warn("Auto-disabling merchant due to low success rate",
			"merchant_id", merchant.ID,
			"mch_id", merchant.MchID,
			"success_rate", stats.SuccessRate,
			"threshold", threshold,
		)

		// Disable the merchant
		if err := s.merchantService.SetEnabled(ctx, tenantID, merchant.ID, false, "system"); err != nil {
			s.log.Error("Failed to auto-disable merchant", "merchant_id", merchant.ID, "error", err)
			return false, fmt.Errorf("failed to auto-disable merchant: %w", err)
		}

		// Log audit event
		if s.auditService != nil {
			s.auditService.LogAutoDisable(ctx, tenantID, merchant, stats.SuccessRate, threshold)
		}

		return true, nil
	}

	return false, nil
}

// RecordPaymentResultAndCheckAutoDisable records a payment result and checks for auto-disable
// Requirements 6.1, 6.2, 6.3: Track payment results and auto-disable if needed
func (s *MerchantMonitorService) RecordPaymentResultAndCheckAutoDisable(ctx context.Context, tenantID, merchantID string, success bool, failReason string, amount float64) (bool, error) {
	// Record the payment result
	if err := s.RecordPaymentResult(ctx, tenantID, merchantID, success, failReason, amount); err != nil {
		return false, err
	}

	// Check for auto-disable (only on failure)
	if !success {
		return s.CheckAndAutoDisableMerchant(ctx, tenantID, merchantID)
	}

	return false, nil
}

// CalculateRiskScore calculates the risk score for a merchant
// Requirements 6.1: Track and calculate risk score
func (s *MerchantMonitorService) CalculateRiskScore(ctx context.Context, tenantID, merchantID string) (int, error) {
	today := time.Now().Format("2006-01-02")
	stats, err := s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchantID, today)
	if err != nil {
		// No stats, return default low risk
		return 0, nil
	}

	riskScore := s.ComputeRiskScore(stats)

	// Update the risk score in the database
	if err := s.statsRepo.UpdateRiskScore(ctx, tenantID, merchantID, today, riskScore); err != nil {
		s.log.Warn("Failed to update risk score", "merchant_id", merchantID, "error", err)
	}

	return riskScore, nil
}


// ComputeRiskScore computes the risk score based on payment statistics
// Risk score ranges from 0 (low risk) to 100 (high risk)
// Requirements 6.1: Calculate risk score based on payment patterns
func (s *MerchantMonitorService) ComputeRiskScore(stats *models.MerchantPaymentStats) int {
	if stats == nil || stats.TotalCount == 0 {
		return 0
	}

	// Risk factors and their weights
	var riskScore float64

	// Factor 1: Failure rate (0-40 points)
	// Higher failure rate = higher risk
	failureRate := 1.0 - stats.SuccessRate
	riskScore += failureRate * 40

	// Factor 2: Daily limit usage (0-30 points)
	// Higher usage = higher risk (approaching limits)
	riskScore += stats.DailyLimitUsage * 30

	// Factor 3: Transaction volume risk (0-20 points)
	// Very high or very low volume can indicate risk
	volumeRisk := s.calculateVolumeRisk(stats.TotalCount)
	riskScore += volumeRisk * 20

	// Factor 4: Recent failure pattern (0-10 points)
	// If last transaction failed, add extra risk
	if stats.LastFailReason != "" {
		riskScore += 10
	}

	// Ensure score is within bounds
	if riskScore < 0 {
		riskScore = 0
	}
	if riskScore > 100 {
		riskScore = 100
	}

	return int(riskScore)
}

// ComputeRiskScoreDetailed computes the risk score with detailed breakdown
// Returns the total score and individual factor scores
func (s *MerchantMonitorService) ComputeRiskScoreDetailed(stats *models.MerchantPaymentStats) *RiskScoreBreakdown {
	breakdown := &RiskScoreBreakdown{
		TotalScore: 0,
	}

	if stats == nil || stats.TotalCount == 0 {
		return breakdown
	}

	// Factor 1: Failure rate (0-40 points)
	failureRate := 1.0 - stats.SuccessRate
	breakdown.FailureRateScore = int(failureRate * 40)

	// Factor 2: Daily limit usage (0-30 points)
	breakdown.LimitUsageScore = int(stats.DailyLimitUsage * 30)

	// Factor 3: Transaction volume risk (0-20 points)
	volumeRisk := s.calculateVolumeRisk(stats.TotalCount)
	breakdown.VolumeRiskScore = int(volumeRisk * 20)

	// Factor 4: Recent failure pattern (0-10 points)
	if stats.LastFailReason != "" {
		breakdown.RecentFailureScore = 10
	}

	// Calculate total
	breakdown.TotalScore = breakdown.FailureRateScore +
		breakdown.LimitUsageScore +
		breakdown.VolumeRiskScore +
		breakdown.RecentFailureScore

	// Ensure score is within bounds
	if breakdown.TotalScore < 0 {
		breakdown.TotalScore = 0
	}
	if breakdown.TotalScore > 100 {
		breakdown.TotalScore = 100
	}

	// Determine risk level
	breakdown.RiskLevel = s.getRiskLevel(breakdown.TotalScore)

	return breakdown
}

// RiskScoreBreakdown provides detailed breakdown of risk score calculation
type RiskScoreBreakdown struct {
	TotalScore         int    `json:"total_score"`
	FailureRateScore   int    `json:"failure_rate_score"`
	LimitUsageScore    int    `json:"limit_usage_score"`
	VolumeRiskScore    int    `json:"volume_risk_score"`
	RecentFailureScore int    `json:"recent_failure_score"`
	RiskLevel          string `json:"risk_level"` // low, medium, high, critical
}

// getRiskLevel returns the risk level based on score
func (s *MerchantMonitorService) getRiskLevel(score int) string {
	switch {
	case score >= 80:
		return "critical"
	case score >= 60:
		return "high"
	case score >= 40:
		return "medium"
	default:
		return "low"
	}
}

// CalculateAllRiskScores calculates risk scores for all merchants
// Requirements 6.1: Track and calculate risk scores for all merchants
func (s *MerchantMonitorService) CalculateAllRiskScores(ctx context.Context, tenantID string) (map[string]int, error) {
	merchants, err := s.merchantService.List(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list merchants: %w", err)
	}

	scores := make(map[string]int)
	today := time.Now().Format("2006-01-02")

	for _, merchant := range merchants {
		stats, err := s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchant.ID, today)
		if err != nil {
			// No stats, default to 0
			scores[merchant.ID] = 0
			continue
		}

		riskScore := s.ComputeRiskScore(stats)
		scores[merchant.ID] = riskScore

		// Update the risk score in the database
		if err := s.statsRepo.UpdateRiskScore(ctx, tenantID, merchant.ID, today, riskScore); err != nil {
			s.log.Warn("Failed to update risk score", "merchant_id", merchant.ID, "error", err)
		}
	}

	return scores, nil
}

// GetHighRiskMerchants returns merchants with risk score above threshold
func (s *MerchantMonitorService) GetHighRiskMerchants(ctx context.Context, tenantID string, threshold int) ([]*MerchantRiskInfo, error) {
	merchants, err := s.merchantService.List(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list merchants: %w", err)
	}

	var highRiskMerchants []*MerchantRiskInfo
	today := time.Now().Format("2006-01-02")

	for _, merchant := range merchants {
		stats, err := s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchant.ID, today)
		if err != nil {
			continue
		}

		riskScore := s.ComputeRiskScore(stats)
		if riskScore >= threshold {
			highRiskMerchants = append(highRiskMerchants, &MerchantRiskInfo{
				MerchantID:   merchant.ID,
				MerchantName: merchant.Name,
				MchID:        merchant.MchID,
				RiskScore:    riskScore,
				RiskLevel:    s.getRiskLevel(riskScore),
				SuccessRate:  stats.SuccessRate,
				TotalCount:   stats.TotalCount,
			})
		}
	}

	return highRiskMerchants, nil
}

// MerchantRiskInfo contains risk information for a merchant
type MerchantRiskInfo struct {
	MerchantID   string  `json:"merchant_id"`
	MerchantName string  `json:"merchant_name"`
	MchID        string  `json:"mch_id"`
	RiskScore    int     `json:"risk_score"`
	RiskLevel    string  `json:"risk_level"`
	SuccessRate  float64 `json:"success_rate"`
	TotalCount   int     `json:"total_count"`
}

// calculateVolumeRisk calculates risk based on transaction volume
// Returns a value between 0 and 1
func (s *MerchantMonitorService) calculateVolumeRisk(totalCount int) float64 {
	// Normal range: 10-500 transactions per day
	// Below 10: might be new or problematic
	// Above 500: might be under heavy load
	if totalCount < 10 {
		return 0.3 // Slight risk for low volume
	}
	if totalCount > 500 {
		return float64(totalCount-500) / 1000 // Increasing risk for high volume
	}
	return 0 // Normal volume, no additional risk
}

// GetDailyLimitUsage retrieves the daily limit usage for a merchant
// Requirements 6.1: Track daily limit usage
func (s *MerchantMonitorService) GetDailyLimitUsage(ctx context.Context, tenantID, merchantID string) (float64, error) {
	today := time.Now().Format("2006-01-02")
	stats, err := s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchantID, today)
	if err != nil {
		return 0, nil // No stats means no usage
	}
	return stats.DailyLimitUsage, nil
}

// UpdateDailyLimitUsage updates the daily limit usage for a merchant
func (s *MerchantMonitorService) UpdateDailyLimitUsage(ctx context.Context, tenantID, merchantID string, usage float64) error {
	today := time.Now().Format("2006-01-02")
	return s.statsRepo.UpdateDailyLimitUsage(ctx, tenantID, merchantID, today, usage)
}

// IsHealthy checks if a merchant is considered healthy
// Requirements 6.4: Provide health status
func (s *MerchantMonitorService) IsHealthy(ctx context.Context, tenantID, merchantID string, threshold float64) (bool, error) {
	today := time.Now().Format("2006-01-02")
	stats, err := s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchantID, today)
	if err != nil {
		// No stats means we can't determine health, assume healthy
		return true, nil
	}
	return stats.IsHealthy(threshold), nil
}

// GetRecentStats retrieves recent statistics for a merchant
func (s *MerchantMonitorService) GetRecentStats(ctx context.Context, tenantID, merchantID string, limit int) ([]*models.MerchantPaymentStats, error) {
	return s.statsRepo.ListByMerchant(ctx, tenantID, merchantID, limit)
}

// RecordPaymentResultWithStats records a payment result and returns updated stats
func (s *MerchantMonitorService) RecordPaymentResultWithStats(ctx context.Context, tenantID, merchantID string, success bool, failReason string, amount float64) (*models.MerchantPaymentStats, error) {
	// Record the result
	if err := s.RecordPaymentResult(ctx, tenantID, merchantID, success, failReason, amount); err != nil {
		return nil, err
	}

	// Get updated stats
	today := time.Now().Format("2006-01-02")
	return s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchantID, today)
}

// CheckMerchantHealth performs a health check on a specific merchant
// Returns health status and any issues found
func (s *MerchantMonitorService) CheckMerchantHealth(ctx context.Context, tenantID, merchantID string) (*MerchantHealthReport, error) {
	report := &MerchantHealthReport{
		MerchantID: merchantID,
		CheckedAt:  time.Now(),
		Issues:     []string{},
	}

	// Get merchant info
	merchant, err := s.merchantService.GetByID(ctx, tenantID, merchantID)
	if err != nil {
		return nil, fmt.Errorf("merchant not found: %w", err)
	}
	report.MerchantName = merchant.Name
	report.IsEnabled = merchant.Enabled

	// Get today's stats
	today := time.Now().Format("2006-01-02")
	stats, err := s.statsRepo.GetByMerchantAndDateWithTenant(ctx, tenantID, merchantID, today)
	if err != nil {
		// No stats for today
		report.IsHealthy = true
		report.SuccessRate = 1.0
		report.RiskScore = 0
		return report, nil
	}

	report.TotalCount = stats.TotalCount
	report.SuccessCount = stats.SuccessCount
	report.FailureCount = stats.FailureCount
	report.SuccessRate = stats.SuccessRate
	report.RiskScore = stats.RiskScore
	report.DailyLimitUsage = stats.DailyLimitUsage

	// Determine health status
	report.IsHealthy = true

	// Check success rate
	if stats.TotalCount >= 10 && stats.SuccessRate < 0.8 {
		report.IsHealthy = false
		report.Issues = append(report.Issues, fmt.Sprintf("Low success rate: %.2f%%", stats.SuccessRate*100))
	}

	// Check risk score
	if stats.RiskScore > 70 {
		report.IsHealthy = false
		report.Issues = append(report.Issues, fmt.Sprintf("High risk score: %d", stats.RiskScore))
	}

	// Check daily limit usage
	if stats.DailyLimitUsage > 0.9 {
		report.Issues = append(report.Issues, fmt.Sprintf("High daily limit usage: %.2f%%", stats.DailyLimitUsage*100))
	}

	// Check last failure
	if stats.LastFailReason != "" {
		report.LastFailReason = stats.LastFailReason
	}

	return report, nil
}

// MerchantHealthReport represents a health check report for a merchant
type MerchantHealthReport struct {
	MerchantID      string    `json:"merchant_id"`
	MerchantName    string    `json:"merchant_name"`
	IsEnabled       bool      `json:"is_enabled"`
	IsHealthy       bool      `json:"is_healthy"`
	TotalCount      int       `json:"total_count"`
	SuccessCount    int       `json:"success_count"`
	FailureCount    int       `json:"failure_count"`
	SuccessRate     float64   `json:"success_rate"`
	RiskScore       int       `json:"risk_score"`
	DailyLimitUsage float64   `json:"daily_limit_usage"`
	LastFailReason  string    `json:"last_fail_reason,omitempty"`
	Issues          []string  `json:"issues,omitempty"`
	CheckedAt       time.Time `json:"checked_at"`
}

// GetStatsRange retrieves payment statistics for a merchant within a date range
// Requirements 6.4: Provide statistics for a date range
func (s *MerchantMonitorService) GetStatsRange(ctx context.Context, merchantID, startDate, endDate string) ([]*models.MerchantPaymentStats, error) {
	// Extract tenant ID from context
	tenantID := ""
	if tid, ok := ctx.Value("tenant_id").(string); ok {
		tenantID = tid
	}
	
	stats, err := s.statsRepo.GetByMerchantAndDateRange(ctx, tenantID, merchantID, startDate, endDate)
	if err != nil {
		s.log.Error("Failed to get stats range", "merchant_id", merchantID, "start", startDate, "end", endDate, "error", err)
		return nil, fmt.Errorf("failed to get stats range: %w", err)
	}
	return stats, nil
}
