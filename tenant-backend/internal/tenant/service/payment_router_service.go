package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/logger"
)

var (
	ErrNoAvailableMerchantForRouting = errors.New("no available merchant account for routing")
	ErrInvalidSelectionStrategy      = errors.New("invalid selection strategy")
	ErrRouterConfigNotFound          = errors.New("router configuration not found")
)

// PaymentRouterService handles merchant selection and routing
// Requirements 2.1-2.4: Payment routing with multiple selection strategies
type PaymentRouterService struct {
	merchantService      *MerchantAccountService
	huifuMerchantService *HuifuMerchantAccountService
	configRepo           *repository.PaymentRouterConfigRepository
	statsRepo            *repository.MerchantPaymentStatsRepository
	log                  *logger.Logger
	rng                  *rand.Rand
	mu                   sync.Mutex // Protects round-robin index
}

// NewPaymentRouterService creates a new PaymentRouterService
func NewPaymentRouterService(
	merchantService *MerchantAccountService,
	huifuMerchantService *HuifuMerchantAccountService,
	configRepo *repository.PaymentRouterConfigRepository,
	statsRepo *repository.MerchantPaymentStatsRepository,
	log *logger.Logger,
) *PaymentRouterService {
	return &PaymentRouterService{
		merchantService:      merchantService,
		huifuMerchantService: huifuMerchantService,
		configRepo:           configRepo,
		statsRepo:            statsRepo,
		log:                  log,
		rng:                  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// SelectMerchant selects a merchant account based on the configured strategy
// Requirements 2.1, 2.4: Select merchant based on configured strategy
func (s *PaymentRouterService) SelectMerchant(ctx context.Context, tenantID string) (*models.WechatMerchantAccount, error) {
	// Get router configuration
	config, err := s.GetConfig(ctx, tenantID)
	if err != nil {
		s.log.Warn("Failed to get router config, using default random strategy", "error", err)
		// Default to random selection if config not found
		return s.selectRandom(ctx, tenantID, nil)
	}

	// Get available merchants
	merchants, err := s.GetAvailableMerchants(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	if len(merchants) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	// Select based on strategy
	switch config.SelectionStrategy {
	case models.SelectionStrategyRandom:
		return s.selectRandom(ctx, tenantID, merchants)
	case models.SelectionStrategyWeighted:
		return s.selectWeighted(ctx, tenantID, merchants)
	case models.SelectionStrategyRoundRobin:
		return s.selectRoundRobin(ctx, tenantID, merchants, config)
	case models.SelectionStrategySmart:
		return s.selectSmart(ctx, tenantID, merchants, 0)
	default:
		// Default to random if strategy is invalid
		s.log.Warn("Invalid selection strategy, defaulting to random", "strategy", config.SelectionStrategy)
		return s.selectRandom(ctx, tenantID, merchants)
	}
}

// SelectHuifuMerchant selects a Huifu merchant account based on the configured strategy
func (s *PaymentRouterService) SelectHuifuMerchant(ctx context.Context, tenantID string) (*models.HuifuMerchantAccount, error) {
	if s.huifuMerchantService == nil {
		return nil, errors.New("huifu merchant service not configured")
	}

	// Get router configuration
	config, err := s.GetConfig(ctx, tenantID)
	if err != nil {
		s.log.Warn("Failed to get router config, using default random strategy", "error", err)
		return s.selectHuifuRandom(ctx, tenantID, nil)
	}

	// Get available huifu merchants
	merchants, err := s.huifuMerchantService.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// Filter enabled ones
	var available []*models.HuifuMerchantAccount
	for _, m := range merchants {
		if m.Enabled && !m.IsDeleted {
			available = append(available, m)
		}
	}

	if len(available) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	// Select based on strategy (Use similar logic as WeChat but for Huifu)
	switch config.SelectionStrategy {
	case models.SelectionStrategyRandom:
		return s.selectHuifuRandom(ctx, tenantID, available)
	default:
		// For now simple random, can be extended to weighted/smart
		return s.selectHuifuRandom(ctx, tenantID, available)
	}
}

// SelectHuifuMerchantExcluding selects a Huifu merchant excluding specified IDs
func (s *PaymentRouterService) SelectHuifuMerchantExcluding(ctx context.Context, tenantID string, excludeIDs []string) (*models.HuifuMerchantAccount, error) {
	if s.huifuMerchantService == nil {
		return nil, errors.New("huifu merchant service not configured")
	}

	merchants, err := s.huifuMerchantService.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	excludeSet := make(map[string]bool)
	for _, id := range excludeIDs {
		excludeSet[id] = true
	}

	var filtered []*models.HuifuMerchantAccount
	for _, m := range merchants {
		if m.Enabled && !m.IsDeleted && !excludeSet[m.ID] {
			filtered = append(filtered, m)
		}
	}

	if len(filtered) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	return s.selectHuifuRandom(ctx, tenantID, filtered)
}

// MerchantInfo represents either a WeChat or Huifu merchant
type MerchantInfo struct {
	Type          string // "wechat" or "huifu"
	WechatAccount *models.WechatMerchantAccount
	HuifuAccount  *models.HuifuMerchantAccount
}

// SelectBestMerchant selects the best merchant account across all channels
// Priority: Huifu (if enabled) > WeChat (if enabled)
func (s *PaymentRouterService) SelectBestMerchant(ctx context.Context, tenantID string, excludedIDs []string) (*MerchantInfo, error) {
	config, err := s.GetConfig(ctx, tenantID)
	if err != nil {
		// If no config, try fallback to wechat
		m, err := s.SelectMerchantExcluding(ctx, tenantID, excludedIDs)
		if err == nil {
			return &MerchantInfo{Type: "wechat", WechatAccount: m}, nil
		}
		return nil, err
	}

	// Priority 1: Huifu Multi-merchant
	if config.HuifuMultiEnabled && s.huifuMerchantService != nil {
		m, err := s.SelectHuifuMerchantExcluding(ctx, tenantID, excludedIDs)
		if err == nil {
			return &MerchantInfo{Type: "huifu", HuifuAccount: m}, nil
		}
		s.log.Warn("Huifu multi-merchant selected but no available merchant", "tenant_id", tenantID, "error", err)
	}

	// Priority 2: WeChat Multi-merchant
	if config.WechatMultiEnabled && s.merchantService != nil {
		m, err := s.SelectMerchantExcluding(ctx, tenantID, excludedIDs)
		if err == nil {
			return &MerchantInfo{Type: "wechat", WechatAccount: m}, nil
		}
		s.log.Warn("WeChat multi-merchant selected but no available merchant", "tenant_id", tenantID, "error", err)
	}

	// Fallback: If no multi-merchant toggles are enabled, default to standard wechat selection
	// This ensures backward compatibility for users who haven't turned on the new switches
	m, err := s.SelectMerchantExcluding(ctx, tenantID, excludedIDs)
	if err == nil {
		return &MerchantInfo{Type: "wechat", WechatAccount: m}, nil
	}

	return nil, ErrNoAvailableMerchantForRouting
}

// selectHuifuRandom implements random selection for Huifu
func (s *PaymentRouterService) selectHuifuRandom(ctx context.Context, tenantID string, merchants []*models.HuifuMerchantAccount) (*models.HuifuMerchantAccount, error) {
	if merchants == nil {
		all, err := s.huifuMerchantService.List(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		for _, m := range all {
			if m.Enabled && !m.IsDeleted {
				merchants = append(merchants, m)
			}
		}
	}

	if len(merchants) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	s.mu.Lock()
	idx := s.rng.Intn(len(merchants))
	s.mu.Unlock()

	return merchants[idx], nil
}

// SelectMerchantExcluding selects a merchant excluding specified IDs (for retry)
// Requirements 3.3: Attempt with another available merchant account on failure
func (s *PaymentRouterService) SelectMerchantExcluding(ctx context.Context, tenantID string, excludeIDs []string) (*models.WechatMerchantAccount, error) {
	merchants, err := s.GetAvailableMerchants(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// Filter out excluded merchants
	excludeSet := make(map[string]bool)
	for _, id := range excludeIDs {
		excludeSet[id] = true
	}

	var filtered []*models.WechatMerchantAccount
	for _, m := range merchants {
		if !excludeSet[m.ID] {
			filtered = append(filtered, m)
		}
	}

	if len(filtered) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	// Use random selection for retry
	return s.selectRandom(ctx, tenantID, filtered)
}

// selectRandom implements random selection strategy
// Requirements 2.1: Support random selection strategy
func (s *PaymentRouterService) selectRandom(ctx context.Context, tenantID string, merchants []*models.WechatMerchantAccount) (*models.WechatMerchantAccount, error) {
	if merchants == nil {
		var err error
		merchants, err = s.GetAvailableMerchants(ctx, tenantID)
		if err != nil {
			return nil, err
		}
	}

	if len(merchants) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	// Random selection
	s.mu.Lock()
	idx := s.rng.Intn(len(merchants))
	s.mu.Unlock()

	selected := merchants[idx]
	s.log.Debug("Random selection", "merchant_id", selected.ID, "mch_id", selected.MchID)
	return selected, nil
}

// selectWeighted implements weighted random selection strategy
// Requirements 2.2: Support weighted random selection strategy
func (s *PaymentRouterService) selectWeighted(ctx context.Context, tenantID string, merchants []*models.WechatMerchantAccount) (*models.WechatMerchantAccount, error) {
	if len(merchants) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	// Calculate total weight
	totalWeight := 0
	for _, m := range merchants {
		weight := m.Weight
		if weight <= 0 {
			weight = 1 // Default weight
		}
		totalWeight += weight
	}

	if totalWeight == 0 {
		// Fallback to random if all weights are 0
		return s.selectRandom(ctx, tenantID, merchants)
	}

	// Generate random number in range [0, totalWeight)
	s.mu.Lock()
	randomWeight := s.rng.Intn(totalWeight)
	s.mu.Unlock()

	// Select merchant based on weight
	cumulative := 0
	for _, m := range merchants {
		weight := m.Weight
		if weight <= 0 {
			weight = 1
		}
		cumulative += weight
		if randomWeight < cumulative {
			s.log.Debug("Weighted selection", "merchant_id", m.ID, "mch_id", m.MchID, "weight", weight)
			return m, nil
		}
	}

	// Should not reach here, but return last merchant as fallback
	return merchants[len(merchants)-1], nil
}

// selectRoundRobin implements round-robin selection strategy
// Requirements 2.3: Support round-robin selection strategy
func (s *PaymentRouterService) selectRoundRobin(ctx context.Context, tenantID string, merchants []*models.WechatMerchantAccount, config *models.PaymentRouterConfig) (*models.WechatMerchantAccount, error) {
	if len(merchants) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Get current index
	idx := config.RoundRobinIndex % len(merchants)

	// Update index for next selection
	newIndex := (config.RoundRobinIndex + 1) % len(merchants)
	if err := s.configRepo.UpdateRoundRobinIndex(ctx, tenantID, newIndex); err != nil {
		s.log.Warn("Failed to update round-robin index", "error", err)
		// Continue with selection even if update fails
	}

	selected := merchants[idx]
	s.log.Debug("Round-robin selection", "merchant_id", selected.ID, "mch_id", selected.MchID, "index", idx)
	return selected, nil
}

// selectSmart implements smart routing strategy
// Requirements 2.1, 2.2, 6.1: Smart routing based on success rate, limit usage, and risk score
func (s *PaymentRouterService) selectSmart(ctx context.Context, tenantID string, merchants []*models.WechatMerchantAccount, amount float64) (*models.WechatMerchantAccount, error) {
	if len(merchants) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	today := time.Now().Format("2006-01-02")
	var bestMerchant *models.WechatMerchantAccount
	var bestScore float64 = -1

	for _, m := range merchants {
		score := s.calculateMerchantScore(ctx, m, today, amount)
		if score > bestScore {
			bestScore = score
			bestMerchant = m
		}
	}

	if bestMerchant == nil {
		// Fallback to random if no merchant scored
		return s.selectRandom(ctx, tenantID, merchants)
	}

	s.log.Debug("Smart selection", "merchant_id", bestMerchant.ID, "mch_id", bestMerchant.MchID, "score", bestScore)
	return bestMerchant, nil
}

// calculateMerchantScore calculates a score for merchant selection
// Higher score = better choice
func (s *PaymentRouterService) calculateMerchantScore(ctx context.Context, merchant *models.WechatMerchantAccount, date string, amount float64) float64 {
	// Weight configuration
	const (
		weightSuccessRate  = 0.35 // 成功率权重
		weightLimitUsage   = 0.25 // 限额使用率权重（越低越好）
		weightRiskScore    = 0.20 // 风险评分权重（越低越好）
		weightConfigWeight = 0.10 // 配置权重
		weightNewProtect   = 0.10 // 新号保护权重
	)

	// Get stats for the merchant
	stats, err := s.statsRepo.GetByMerchantAndDate(ctx, merchant.ID, date)
	if err != nil || stats == nil {
		// No stats available, use default scores
		return 50.0 + float64(merchant.Weight)*weightConfigWeight*10
	}

	// Success rate score (0-100)
	successScore := stats.SuccessRate * 100

	// Limit usage score (lower is better, so invert)
	limitScore := (1 - stats.DailyLimitUsage) * 100

	// Risk score (lower is better, so invert)
	riskScore := float64(100 - stats.RiskScore)

	// Config weight score
	weightScore := float64(merchant.Weight) / 10 * 100
	if weightScore > 100 {
		weightScore = 100
	}

	// New merchant protection score
	newProtectionScore := 100.0
	if s.isNewMerchant(merchant) && amount > 500 {
		newProtectionScore = 0 // New merchants shouldn't handle large amounts
	}

	// Calculate final score
	finalScore := successScore*weightSuccessRate +
		limitScore*weightLimitUsage +
		riskScore*weightRiskScore +
		weightScore*weightConfigWeight +
		newProtectionScore*weightNewProtect

	return finalScore
}

// isNewMerchant checks if a merchant is in the protection period
func (s *PaymentRouterService) isNewMerchant(merchant *models.WechatMerchantAccount) bool {
	// Default protection period is 7 days
	protectionDays := 7
	return time.Since(merchant.CreatedAt).Hours() < float64(protectionDays*24)
}

// GetAvailableMerchants returns all enabled, non-deleted merchant accounts
// Requirements 2.5: Only consider enabled merchant accounts in selection pool
func (s *PaymentRouterService) GetAvailableMerchants(ctx context.Context, tenantID string) ([]*models.WechatMerchantAccount, error) {
	return s.merchantService.ListEnabled(ctx, tenantID)
}

// GetConfig gets the router configuration for a tenant
// Requirements 2.4: Get routing configuration
func (s *PaymentRouterService) GetConfig(ctx context.Context, tenantID string) (*models.PaymentRouterConfig, error) {
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get router config: %w", err)
	}
	return config, nil
}

// UpdateConfig updates the router configuration for a tenant
// Requirements 2.4: Update routing configuration
func (s *PaymentRouterService) UpdateConfig(ctx context.Context, tenantID string, req *models.UpdateRouterConfigRequest) (*models.PaymentRouterConfig, error) {
	// Get existing config or create new one
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		// Create new config if not exists
		config = &models.PaymentRouterConfig{
			SelectionStrategy:   models.SelectionStrategyRandom,
			RandomAmountEnabled: false,
			RandomAmountMin:     1,
			RandomAmountMax:     50,
			RandomAmountMode:    models.RandomAmountModeReduce,
			MaxRetryCount:       3,
		}
	}

	// Apply updates incrementally to prevent overwriting other fields
	if req.SelectionStrategy != nil {
		config.SelectionStrategy = *req.SelectionStrategy
	}
	if req.RandomAmountEnabled != nil {
		config.RandomAmountEnabled = *req.RandomAmountEnabled
	}
	if req.RandomAmountMin != nil {
		config.RandomAmountMin = *req.RandomAmountMin
	}
	if req.RandomAmountMax != nil {
		config.RandomAmountMax = *req.RandomAmountMax
	}
	if req.RandomAmountMode != nil {
		config.RandomAmountMode = *req.RandomAmountMode
	}

	// Risk control updates
	if req.AutoDisableEnabled != nil {
		config.AutoDisableEnabled = *req.AutoDisableEnabled
	}
	if req.AutoDisableThreshold != nil {
		config.AutoDisableThreshold = *req.AutoDisableThreshold
	}
	if req.CooldownEnabled != nil {
		config.CooldownEnabled = *req.CooldownEnabled
	}
	if req.CooldownSeconds != nil {
		config.CooldownSeconds = *req.CooldownSeconds
	}
	if req.DailyLimitPerUser != nil {
		config.DailyLimitPerUser = *req.DailyLimitPerUser
	}

	// New merchant protection updates
	if req.NewMerchantProtection != nil {
		config.NewMerchantProtection = *req.NewMerchantProtection
	}
	if req.NewMerchantDays != nil {
		config.NewMerchantDays = *req.NewMerchantDays
	}
	if req.NewMerchantMaxAmount != nil {
		config.NewMerchantMaxAmount = *req.NewMerchantMaxAmount
	}
	if req.NewMerchantDailyLimit != nil {
		config.NewMerchantDailyLimit = *req.NewMerchantDailyLimit
	}

	// Night mode updates
	if req.NightModeEnabled != nil {
		config.NightModeEnabled = *req.NightModeEnabled
	}
	if req.NightModeStart != nil {
		config.NightModeStart = *req.NightModeStart
	}
	if req.NightModeEnd != nil {
		config.NightModeEnd = *req.NightModeEnd
	}
	if req.NightModeMaxAmount != nil {
		config.NightModeMaxAmount = *req.NightModeMaxAmount
	}

	// Multi-merchant toggles
	if req.HuifuMultiEnabled != nil {
		config.HuifuMultiEnabled = *req.HuifuMultiEnabled
	}
	if req.WechatMultiEnabled != nil {
		config.WechatMultiEnabled = *req.WechatMultiEnabled
	}

	if req.MaxRetryCount != nil {
		config.MaxRetryCount = *req.MaxRetryCount
	}

	// Validate configuration
	if !config.IsValidStrategy() {
		return nil, ErrInvalidSelectionStrategy
	}

	// Ensure min <= max for random amount
	if config.RandomAmountMin > config.RandomAmountMax {
		config.RandomAmountMin, config.RandomAmountMax = config.RandomAmountMax, config.RandomAmountMin
	}

	// Save configuration
	if err := s.configRepo.Upsert(ctx, tenantID, config); err != nil {
		return nil, fmt.Errorf("failed to save router config: %w", err)
	}

	s.log.Info("Router config updated", "tenant_id", tenantID, "strategy", config.SelectionStrategy)
	return config, nil
}

// GetOrCreateConfig gets the router configuration or creates a default one
func (s *PaymentRouterService) GetOrCreateConfig(ctx context.Context, tenantID string) (*models.PaymentRouterConfig, error) {
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		// Create default config
		config = &models.PaymentRouterConfig{
			SelectionStrategy:     models.SelectionStrategyRandom,
			RandomAmountEnabled:   false,
			RandomAmountMin:       1,
			RandomAmountMax:       50,
			RandomAmountMode:      models.RandomAmountModeReduce,
			AutoDisableEnabled:    false,
			AutoDisableThreshold:  0.80,
			CooldownEnabled:       false,
			CooldownSeconds:       60,
			DailyLimitPerUser:     10,
			NewMerchantProtection: true,
			NewMerchantDays:       7,
			NewMerchantMaxAmount:  500,
			NewMerchantDailyLimit: 5000,
			NightModeEnabled:      false,
			NightModeStart:        "01:00",
			NightModeEnd:          "05:00",
			NightModeMaxAmount:    200,
			MaxRetryCount:         3,
			RoundRobinIndex:       0,
		}

		if err := s.configRepo.Upsert(ctx, tenantID, config); err != nil {
			return nil, fmt.Errorf("failed to create default router config: %w", err)
		}
	}
	return config, nil
}

// SmartSelectMerchant selects a merchant using smart routing with amount consideration
// Requirements 2.1, 2.2, 6.1: Smart routing based on multiple factors
func (s *PaymentRouterService) SmartSelectMerchant(ctx context.Context, tenantID string, amount float64) (*models.WechatMerchantAccount, error) {
	merchants, err := s.GetAvailableMerchants(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	if len(merchants) == 0 {
		return nil, ErrNoAvailableMerchantForRouting
	}

	return s.selectSmart(ctx, tenantID, merchants, amount)
}
