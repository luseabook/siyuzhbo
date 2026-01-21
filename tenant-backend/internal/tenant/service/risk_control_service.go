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
	// ErrCooldownActive indicates payment cooldown is still active
	ErrCooldownActive = errors.New("payment cooldown active, please wait")
	// ErrDailyLimitExceeded indicates daily payment limit has been exceeded
	ErrDailyLimitExceeded = errors.New("daily payment limit exceeded")
	// ErrNightModeRestricted indicates large amount payment is restricted during night hours
	ErrNightModeRestricted = errors.New("large amount payment restricted during night hours")
	// ErrNewMerchantLimitExceeded indicates new merchant account limit has been exceeded
	ErrNewMerchantLimitExceeded = errors.New("new merchant account limit exceeded")
	// ErrHighRiskTransaction indicates a high risk transaction was detected
	ErrHighRiskTransaction = errors.New("high risk transaction detected")
)

// RiskControlService handles payment risk control
// Requirements 3.1, 3.2, 6.3: Payment risk control including frequency control, time control, and new merchant protection
type RiskControlService struct {
	behaviorRepo *repository.UserPaymentBehaviorRepository
	configRepo   *repository.PaymentRouterConfigRepository
	statsRepo    *repository.MerchantPaymentStatsRepository
	log          *logger.Logger
}

// NewRiskControlService creates a new RiskControlService
func NewRiskControlService(
	behaviorRepo *repository.UserPaymentBehaviorRepository,
	configRepo *repository.PaymentRouterConfigRepository,
	statsRepo *repository.MerchantPaymentStatsRepository,
	log *logger.Logger,
) *RiskControlService {
	return &RiskControlService{
		behaviorRepo: behaviorRepo,
		configRepo:   configRepo,
		statsRepo:    statsRepo,
		log:          log,
	}
}

// CheckCooldown checks if the user is in cooldown period
// Requirements 3.1: Implement cooldown time check
// Returns: (canPay bool, remainingSeconds int, error)
func (s *RiskControlService) CheckCooldown(ctx context.Context, tenantID, userID string) (bool, int, error) {
	// Get router configuration
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		// If config not found, allow payment (no cooldown configured)
		s.log.Debug("Router config not found, skipping cooldown check", "tenant_id", tenantID)
		return true, 0, nil
	}

	// If cooldown is not enabled, allow payment
	if !config.CooldownEnabled || config.CooldownSeconds <= 0 {
		return true, 0, nil
	}

	// Get user's today behavior
	behavior, err := s.behaviorRepo.GetTodayBehavior(ctx, tenantID, userID)
	if err != nil {
		// If no behavior record, user hasn't paid today, allow payment
		s.log.Debug("No payment behavior found, allowing payment", "user_id", userID)
		return true, 0, nil
	}

	// Check if cooldown is active
	if behavior.IsCooldownActive(config.CooldownSeconds) {
		remaining := behavior.RemainingCooldownSeconds(config.CooldownSeconds)
		s.log.Info("Cooldown active for user", "user_id", userID, "remaining_seconds", remaining)
		return false, remaining, nil
	}

	return true, 0, nil
}

// CheckDailyLimit checks if the user has exceeded daily payment limit
// Requirements 3.1: Implement daily limit check
// Returns: (canPay bool, remainingCount int, error)
func (s *RiskControlService) CheckDailyLimit(ctx context.Context, tenantID, userID string) (bool, int, error) {
	// Get router configuration
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		// If config not found, allow payment (no limit configured)
		s.log.Debug("Router config not found, skipping daily limit check", "tenant_id", tenantID)
		return true, -1, nil
	}

	// If daily limit is not configured (0 or negative), allow unlimited payments
	if config.DailyLimitPerUser <= 0 {
		return true, -1, nil
	}

	// Get user's today behavior
	behavior, err := s.behaviorRepo.GetTodayBehavior(ctx, tenantID, userID)
	if err != nil {
		// If no behavior record, user hasn't paid today, allow payment
		return true, config.DailyLimitPerUser, nil
	}

	// Check if user can pay
	if behavior.CanPay(config.DailyLimitPerUser) {
		remaining := behavior.RemainingPayments(config.DailyLimitPerUser)
		return true, remaining, nil
	}

	s.log.Info("Daily limit exceeded for user", "user_id", userID, "limit", config.DailyLimitPerUser, "count", behavior.PaymentCount)
	return false, 0, nil
}


// CheckNightMode checks if the payment is restricted during night hours
// Requirements 3.1: Implement night mode time control
// Returns: (allowed bool, reason string, error)
func (s *RiskControlService) CheckNightMode(ctx context.Context, tenantID string, amount float64) (bool, string, error) {
	// Get router configuration
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		// If config not found, allow payment (no night mode configured)
		s.log.Debug("Router config not found, skipping night mode check", "tenant_id", tenantID)
		return true, "", nil
	}

	// If night mode is not enabled, allow payment
	if !config.NightModeEnabled {
		return true, "", nil
	}

	// Check if current time is in night mode period
	if !s.isNightTime(config.NightModeStart, config.NightModeEnd) {
		return true, "", nil
	}

	// Check if amount exceeds night mode limit
	if amount > config.NightModeMaxAmount {
		reason := fmt.Sprintf("夜间时段（%s-%s）单笔支付限额为 %.2f 元", 
			config.NightModeStart, config.NightModeEnd, config.NightModeMaxAmount)
		s.log.Info("Night mode restriction", "amount", amount, "max_amount", config.NightModeMaxAmount)
		return false, reason, nil
	}

	return true, "", nil
}

// isNightTime checks if current time is within night mode period
func (s *RiskControlService) isNightTime(startTime, endTime string) bool {
	now := time.Now()
	currentMinutes := now.Hour()*60 + now.Minute()

	startMinutes := s.parseTimeToMinutes(startTime)
	endMinutes := s.parseTimeToMinutes(endTime)

	// Handle overnight period (e.g., 23:00 - 06:00)
	if startMinutes > endMinutes {
		// Night period spans midnight
		return currentMinutes >= startMinutes || currentMinutes < endMinutes
	}

	// Normal period (e.g., 01:00 - 05:00)
	return currentMinutes >= startMinutes && currentMinutes < endMinutes
}

// parseTimeToMinutes parses time string "HH:MM" to minutes since midnight
func (s *RiskControlService) parseTimeToMinutes(timeStr string) int {
	var hour, minute int
	fmt.Sscanf(timeStr, "%d:%d", &hour, &minute)
	return hour*60 + minute
}

// CheckNewMerchantProtection checks if the merchant is in protection period and amount is within limits
// Requirements 6.3: Implement new merchant protection
// Returns: (allowed bool, reason string, error)
func (s *RiskControlService) CheckNewMerchantProtection(ctx context.Context, tenantID string, merchant *models.WechatMerchantAccount, amount float64) (bool, string, error) {
	// Get router configuration
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		// If config not found, allow payment (no protection configured)
		s.log.Debug("Router config not found, skipping new merchant protection check", "tenant_id", tenantID)
		return true, "", nil
	}

	// If new merchant protection is not enabled, allow payment
	if !config.NewMerchantProtection {
		return true, "", nil
	}

	// Check if merchant is in protection period
	if !s.isNewMerchant(merchant, config.NewMerchantDays) {
		return true, "", nil
	}

	// Check single transaction limit
	if amount > config.NewMerchantMaxAmount {
		reason := fmt.Sprintf("新商户号养护期（%d天）内单笔限额为 %.2f 元", 
			config.NewMerchantDays, config.NewMerchantMaxAmount)
		s.log.Info("New merchant single amount limit exceeded", 
			"merchant_id", merchant.ID, "amount", amount, "max_amount", config.NewMerchantMaxAmount)
		return false, reason, nil
	}

	// Check daily limit for new merchant
	today := time.Now().Format("2006-01-02")
	stats, err := s.statsRepo.GetByMerchantAndDate(ctx, merchant.ID, today)
	if err == nil && stats != nil {
		if stats.SuccessAmount+amount > config.NewMerchantDailyLimit {
			reason := fmt.Sprintf("新商户号养护期（%d天）内日限额为 %.2f 元，今日已使用 %.2f 元", 
				config.NewMerchantDays, config.NewMerchantDailyLimit, stats.SuccessAmount)
			s.log.Info("New merchant daily limit exceeded", 
				"merchant_id", merchant.ID, "daily_amount", stats.SuccessAmount, "daily_limit", config.NewMerchantDailyLimit)
			return false, reason, nil
		}
	}

	return true, "", nil
}

// isNewMerchant checks if a merchant is in the protection period
func (s *RiskControlService) isNewMerchant(merchant *models.WechatMerchantAccount, protectionDays int) bool {
	if protectionDays <= 0 {
		return false
	}
	return time.Since(merchant.CreatedAt).Hours() < float64(protectionDays*24)
}

// RecordUserBehavior records user payment behavior
// Requirements 3.2: Record user payment behavior
func (s *RiskControlService) RecordUserBehavior(ctx context.Context, tenantID, userID, clientIP string, amount float64) error {
	err := s.behaviorRepo.IncrementPayment(ctx, tenantID, userID, amount, clientIP)
	if err != nil {
		s.log.Error("Failed to record user payment behavior", "error", err, "user_id", userID)
		return err
	}
	s.log.Debug("User payment behavior recorded", "user_id", userID, "amount", amount)
	return nil
}

// GetUserDailyStats gets user's daily payment statistics
// Requirements 3.2: Get user payment statistics
func (s *RiskControlService) GetUserDailyStats(ctx context.Context, tenantID, userID string) (*models.UserPaymentBehavior, error) {
	behavior, err := s.behaviorRepo.GetTodayBehavior(ctx, tenantID, userID)
	if err != nil {
		// Return empty behavior if not found
		return &models.UserPaymentBehavior{
			UserID:       userID,
			Date:         time.Now().Format("2006-01-02"),
			PaymentCount: 0,
			TotalAmount:  0,
		}, nil
	}
	return behavior, nil
}

// PrePaymentCheck performs comprehensive pre-payment risk check
// Requirements 3.1: Pre-payment risk control check
func (s *RiskControlService) PrePaymentCheck(ctx context.Context, tenantID string, req *models.PaymentRiskCheckRequest) (*models.RiskCheckResult, error) {
	result := models.NewAllowedRiskCheckResult()
	var reasons []string

	// 1. Check cooldown
	canPay, remainingSeconds, err := s.CheckCooldown(ctx, tenantID, req.UserID)
	if err != nil {
		s.log.Warn("Cooldown check failed", "error", err)
	} else if !canPay {
		reasons = append(reasons, fmt.Sprintf("支付冷却中，请等待 %d 秒", remainingSeconds))
		result.SuggestDelay = remainingSeconds
	}

	// 2. Check daily limit
	canPay, remaining, err := s.CheckDailyLimit(ctx, tenantID, req.UserID)
	if err != nil {
		s.log.Warn("Daily limit check failed", "error", err)
	} else if !canPay {
		reasons = append(reasons, fmt.Sprintf("今日支付次数已达上限（剩余 %d 次）", remaining))
	}

	// 3. Check night mode
	allowed, reason, err := s.CheckNightMode(ctx, tenantID, req.Amount)
	if err != nil {
		s.log.Warn("Night mode check failed", "error", err)
	} else if !allowed {
		reasons = append(reasons, reason)
	}

	// 4. Determine risk level based on reasons
	if len(reasons) > 0 {
		result.Allowed = false
		result.Reasons = reasons
		if len(reasons) >= 2 {
			result.RiskLevel = models.RiskLevelHigh
		} else {
			result.RiskLevel = models.RiskLevelMedium
		}
	}

	// 5. Additional risk factors (page view time, etc.)
	if req.PageViewTime < 3 {
		// User spent very little time on page, might be automated
		result.RiskLevel = models.RiskLevelMedium
		if result.Allowed {
			result.RequireVerify = true
		}
	}

	return result, nil
}

// IsHighRiskTransaction checks if a transaction is high risk
// Requirements 3.1: Identify high risk transactions
func (s *RiskControlService) IsHighRiskTransaction(ctx context.Context, tenantID string, req *models.PaymentRiskCheckRequest) (bool, []string, error) {
	var riskFactors []string

	// Get user's daily stats
	behavior, _ := s.GetUserDailyStats(ctx, tenantID, req.UserID)

	// Check for rapid successive payments
	if behavior.PaymentCount > 5 {
		riskFactors = append(riskFactors, "今日支付次数过多")
	}

	// Check for large total amount
	if behavior.TotalAmount > 10000 {
		riskFactors = append(riskFactors, "今日累计支付金额过大")
	}

	// Check for very short page view time
	if req.PageViewTime < 2 {
		riskFactors = append(riskFactors, "页面停留时间过短")
	}

	// Check for large single transaction
	if req.Amount > 5000 {
		riskFactors = append(riskFactors, "单笔金额较大")
	}

	isHighRisk := len(riskFactors) >= 2
	return isHighRisk, riskFactors, nil
}

// GetConfig gets the router configuration for risk control
func (s *RiskControlService) GetConfig(ctx context.Context, tenantID string) (*models.PaymentRouterConfig, error) {
	return s.configRepo.Get(ctx, tenantID)
}
