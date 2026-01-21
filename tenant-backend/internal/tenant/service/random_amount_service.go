package service

import (
	"context"
	"errors"
	"hash/fnv"
	"math"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/internal/tenant/repository"
	"live-commerce-tenant/pkg/logger"
)

var (
	// ErrRandomAmountDisabled indicates random amount feature is disabled
	ErrRandomAmountDisabled = errors.New("random amount feature is disabled")
	// ErrInvalidRandomAmountConfig indicates invalid random amount configuration
	ErrInvalidRandomAmountConfig = errors.New("invalid random amount configuration")
	// ErrInvalidOriginalAmount indicates invalid original amount
	ErrInvalidOriginalAmount = errors.New("original amount must be positive")
)

// RandomAmountService handles random amount calculation for payments
// Requirements 7.1, 7.2, 7.6, 7.8: Random amount service for payment risk control
type RandomAmountService struct {
	configRepo *repository.PaymentRouterConfigRepository
	log        *logger.Logger
}

// RandomAmountResult represents the result of random amount calculation
type RandomAmountResult struct {
	OriginalAmount float64 `json:"original_amount"` // 原始金额（元）
	RandomCents    int     `json:"random_cents"`    // 随机分（正数表示加价，负数表示立减）
	ActualAmount   float64 `json:"actual_amount"`   // 实际支付金额（元）
	Mode           string  `json:"mode"`            // 使用的模式
}

// NewRandomAmountService creates a new RandomAmountService
func NewRandomAmountService(
	configRepo *repository.PaymentRouterConfigRepository,
	log *logger.Logger,
) *RandomAmountService {
	return &RandomAmountService{
		configRepo: configRepo,
		log:        log,
	}
}

// CalculateRandomAmount calculates the random amount for a payment
// Requirements 7.1, 7.2, 7.6: Calculate deterministic random amount based on order ID
//
// Parameters:
//   - tenantID: the tenant identifier
//   - orderID: the order identifier (used as seed for deterministic randomness)
//   - originalAmount: the original payment amount in yuan
//
// Returns:
//   - RandomAmountResult containing original amount, random cents, and actual amount
//   - error if calculation fails or feature is disabled
func (s *RandomAmountService) CalculateRandomAmount(ctx context.Context, tenantID string, orderID string, originalAmount float64) (*RandomAmountResult, error) {
	// Validate original amount
	if originalAmount <= 0 {
		return nil, ErrInvalidOriginalAmount
	}

	// Get configuration
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		s.log.Warn("Failed to get router config for random amount", "error", err, "tenant_id", tenantID)
		// Return original amount if config not found
		return &RandomAmountResult{
			OriginalAmount: originalAmount,
			RandomCents:    0,
			ActualAmount:   originalAmount,
			Mode:           "",
		}, nil
	}

	// Check if random amount is enabled
	if !config.RandomAmountEnabled {
		return &RandomAmountResult{
			OriginalAmount: originalAmount,
			RandomCents:    0,
			ActualAmount:   originalAmount,
			Mode:           "",
		}, nil
	}

	// Validate configuration
	if config.RandomAmountMin < 0 || config.RandomAmountMax < 0 {
		return nil, ErrInvalidRandomAmountConfig
	}
	if config.RandomAmountMin > config.RandomAmountMax {
		return nil, ErrInvalidRandomAmountConfig
	}

	// Calculate deterministic random cents based on order ID
	randomCents := s.calculateDeterministicRandom(orderID, config.RandomAmountMin, config.RandomAmountMax, config.RandomAmountMode)

	// Calculate actual amount
	actualAmount := s.calculateActualAmount(originalAmount, randomCents)

	// Ensure actual amount is positive
	if actualAmount <= 0 {
		// If reduction would make amount non-positive, use original amount
		s.log.Warn("Random reduction would make amount non-positive, using original",
			"original_amount", originalAmount, "random_cents", randomCents)
		return &RandomAmountResult{
			OriginalAmount: originalAmount,
			RandomCents:    0,
			ActualAmount:   originalAmount,
			Mode:           string(config.RandomAmountMode),
		}, nil
	}

	s.log.Debug("Calculated random amount",
		"tenant_id", tenantID,
		"order_id", orderID,
		"original_amount", originalAmount,
		"random_cents", randomCents,
		"actual_amount", actualAmount,
		"mode", config.RandomAmountMode,
	)

	return &RandomAmountResult{
		OriginalAmount: originalAmount,
		RandomCents:    randomCents,
		ActualAmount:   actualAmount,
		Mode:           string(config.RandomAmountMode),
	}, nil
}

// calculateDeterministicRandom generates a deterministic random value based on order ID
// Requirements 7.6: Ensure the random amount is deterministic for the same order
func (s *RandomAmountService) calculateDeterministicRandom(orderID string, min, max int, mode models.RandomAmountMode) int {
	// Use FNV hash for deterministic randomness
	h := fnv.New64a()
	h.Write([]byte(orderID))
	hash := h.Sum64()

	// Calculate range
	rangeSize := max - min + 1
	if rangeSize <= 0 {
		rangeSize = 1
	}

	// Generate random value in range [min, max]
	randomValue := min + int(hash%uint64(rangeSize))

	// Apply mode
	switch mode {
	case models.RandomAmountModeReduce:
		// 立减模式：返回负数
		return -randomValue
	case models.RandomAmountModeAdd:
		// 加价模式：返回正数
		return randomValue
	case models.RandomAmountModeBoth:
		// 双向模式：根据hash的另一位决定正负
		if (hash>>32)%2 == 0 {
			return -randomValue
		}
		return randomValue
	default:
		// 默认立减
		return -randomValue
	}
}

// calculateActualAmount calculates the actual payment amount
// Requirements 7.9: actual_amount = original_amount + random_cents/100
func (s *RandomAmountService) calculateActualAmount(originalAmount float64, randomCents int) float64 {
	// Convert cents to yuan and add to original amount
	adjustment := float64(randomCents) / 100.0
	actualAmount := originalAmount + adjustment

	// Round to 2 decimal places to avoid floating point precision issues
	actualAmount = math.Round(actualAmount*100) / 100

	return actualAmount
}

// IsEnabled checks if random amount feature is enabled for a tenant
// Requirements 7.8: Support enabling or disabling the feature per tenant
func (s *RandomAmountService) IsEnabled(ctx context.Context, tenantID string) (bool, error) {
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		return false, nil // Default to disabled if config not found
	}
	return config.RandomAmountEnabled, nil
}

// GetConfig returns the random amount configuration for a tenant
// Requirements 7.2: Support configurable random range
func (s *RandomAmountService) GetConfig(ctx context.Context, tenantID string) (min int, max int, mode string, err error) {
	config, err := s.configRepo.Get(ctx, tenantID)
	if err != nil {
		return 1, 50, string(models.RandomAmountModeReduce), nil // Return defaults
	}
	return config.RandomAmountMin, config.RandomAmountMax, string(config.RandomAmountMode), nil
}

// CalculateRandomAmountDirect calculates random amount without database lookup
// This is useful for testing and when config is already available
func (s *RandomAmountService) CalculateRandomAmountDirect(
	orderID string,
	originalAmount float64,
	enabled bool,
	min, max int,
	mode models.RandomAmountMode,
) (*RandomAmountResult, error) {
	// Validate original amount
	if originalAmount <= 0 {
		return nil, ErrInvalidOriginalAmount
	}

	// If not enabled, return original amount
	if !enabled {
		return &RandomAmountResult{
			OriginalAmount: originalAmount,
			RandomCents:    0,
			ActualAmount:   originalAmount,
			Mode:           "",
		}, nil
	}

	// Validate configuration
	if min < 0 || max < 0 || min > max {
		return nil, ErrInvalidRandomAmountConfig
	}

	// Calculate deterministic random cents
	randomCents := s.calculateDeterministicRandom(orderID, min, max, mode)

	// Calculate actual amount
	actualAmount := s.calculateActualAmount(originalAmount, randomCents)

	// Ensure actual amount is positive
	if actualAmount <= 0 {
		return &RandomAmountResult{
			OriginalAmount: originalAmount,
			RandomCents:    0,
			ActualAmount:   originalAmount,
			Mode:           string(mode),
		}, nil
	}

	return &RandomAmountResult{
		OriginalAmount: originalAmount,
		RandomCents:    randomCents,
		ActualAmount:   actualAmount,
		Mode:           string(mode),
	}, nil
}
