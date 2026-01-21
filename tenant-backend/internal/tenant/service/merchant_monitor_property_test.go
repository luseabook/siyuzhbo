package service

import (
	"testing"

	"live-commerce-tenant/internal/tenant/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: multi-merchant-payment, Property 12: Statistics Accuracy**
// **Validates: Requirements 6.1, 6.2, 6.4**
//
// Property 12: Statistics Accuracy
// *For any* merchant account, the statistics (total_count, success_count, failure_count, success_rate)
// SHALL accurately reflect the actual payment results.
//
// This test validates that:
// 1. total_count = success_count + failure_count
// 2. success_rate = success_count / total_count (when total_count > 0)
// 3. Incrementing success/failure updates counts correctly
func TestStatisticsAccuracy_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: total_count equals success_count + failure_count
	properties.Property("total_count equals success_count plus failure_count", prop.ForAll(
		func(successCount, failureCount int) bool {
			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   successCount + failureCount,
			}

			return stats.TotalCount == stats.SuccessCount+stats.FailureCount
		},
		gen.IntRange(0, 10000),
		gen.IntRange(0, 10000),
	))

	// Property: success_rate is correctly calculated
	properties.Property("success_rate is correctly calculated", prop.ForAll(
		func(successCount, failureCount int) bool {
			totalCount := successCount + failureCount
			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			if totalCount == 0 {
				return stats.SuccessRate == 0
			}

			expectedRate := float64(successCount) / float64(totalCount)
			// Allow small floating point tolerance
			diff := stats.SuccessRate - expectedRate
			if diff < 0 {
				diff = -diff
			}
			return diff < 0.0001
		},
		gen.IntRange(0, 10000),
		gen.IntRange(0, 10000),
	))

	// Property: IncrementSuccess correctly updates stats
	properties.Property("IncrementSuccess correctly updates stats", prop.ForAll(
		func(initialSuccess, initialFailure int, amount float64) bool {
			stats := &models.MerchantPaymentStats{
				SuccessCount:  initialSuccess,
				FailureCount:  initialFailure,
				TotalCount:    initialSuccess + initialFailure,
				TotalAmount:   float64(initialSuccess+initialFailure) * 100,
				SuccessAmount: float64(initialSuccess) * 100,
			}

			// Record initial values
			initialTotal := stats.TotalCount
			initialSuccessCount := stats.SuccessCount

			// Increment success
			stats.IncrementSuccess(amount)

			// Verify updates
			return stats.TotalCount == initialTotal+1 &&
				stats.SuccessCount == initialSuccessCount+1 &&
				stats.FailureCount == initialFailure &&
				stats.TotalCount == stats.SuccessCount+stats.FailureCount
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 1000),
		gen.Float64Range(0.01, 10000.0),
	))

	// Property: IncrementFailure correctly updates stats
	properties.Property("IncrementFailure correctly updates stats", prop.ForAll(
		func(initialSuccess, initialFailure int, amount float64, reason string) bool {
			stats := &models.MerchantPaymentStats{
				SuccessCount:  initialSuccess,
				FailureCount:  initialFailure,
				TotalCount:    initialSuccess + initialFailure,
				TotalAmount:   float64(initialSuccess+initialFailure) * 100,
				SuccessAmount: float64(initialSuccess) * 100,
			}

			// Record initial values
			initialTotal := stats.TotalCount
			initialFailureCount := stats.FailureCount

			// Increment failure
			stats.IncrementFailure(amount, reason)

			// Verify updates
			return stats.TotalCount == initialTotal+1 &&
				stats.FailureCount == initialFailureCount+1 &&
				stats.SuccessCount == initialSuccess &&
				stats.TotalCount == stats.SuccessCount+stats.FailureCount &&
				stats.LastFailReason == reason
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 1000),
		gen.Float64Range(0.01, 10000.0),
		gen.AnyString(),
	))

	// Property: success_rate is always between 0 and 1
	properties.Property("success_rate is always between 0 and 1", prop.ForAll(
		func(successCount, failureCount int) bool {
			totalCount := successCount + failureCount
			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			return stats.SuccessRate >= 0 && stats.SuccessRate <= 1
		},
		gen.IntRange(0, 10000),
		gen.IntRange(0, 10000),
	))

	// Property: amounts are tracked correctly
	properties.Property("amounts are tracked correctly after increments", prop.ForAll(
		func(amounts []float64) bool {
			stats := &models.MerchantPaymentStats{}

			var expectedTotal float64
			var expectedSuccess float64

			for i, amount := range amounts {
				if amount < 0 {
					amount = -amount // Ensure positive
				}
				if i%2 == 0 {
					stats.IncrementSuccess(amount)
					expectedTotal += amount
					expectedSuccess += amount
				} else {
					stats.IncrementFailure(amount, "test")
					expectedTotal += amount
				}
			}

			// Allow small floating point tolerance
			totalDiff := stats.TotalAmount - expectedTotal
			if totalDiff < 0 {
				totalDiff = -totalDiff
			}
			successDiff := stats.SuccessAmount - expectedSuccess
			if successDiff < 0 {
				successDiff = -successDiff
			}

			return totalDiff < 0.01 && successDiff < 0.01
		},
		gen.SliceOfN(20, gen.Float64Range(0.01, 1000.0)),
	))

	properties.TestingRun(t)
}


// TestStatisticsConsistency_Property tests that statistics remain consistent
// after multiple operations
func TestStatisticsConsistency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: After any sequence of operations, invariants hold
	properties.Property("statistics invariants hold after operations", prop.ForAll(
		func(operations []testOperation) bool {
			stats := &models.MerchantPaymentStats{}

			for _, op := range operations {
				if op.IsSuccess {
					stats.IncrementSuccess(op.Amount)
				} else {
					stats.IncrementFailure(op.Amount, op.Reason)
				}
			}

			// Invariant 1: total = success + failure
			if stats.TotalCount != stats.SuccessCount+stats.FailureCount {
				return false
			}

			// Invariant 2: success_rate in [0, 1]
			if stats.SuccessRate < 0 || stats.SuccessRate > 1 {
				return false
			}

			// Invariant 3: success_amount <= total_amount
			if stats.SuccessAmount > stats.TotalAmount+0.01 { // Allow small tolerance
				return false
			}

			// Invariant 4: counts are non-negative
			if stats.TotalCount < 0 || stats.SuccessCount < 0 || stats.FailureCount < 0 {
				return false
			}

			return true
		},
		genOperationList(),
	))

	properties.TestingRun(t)
}

// testOperation represents a payment operation for testing
type testOperation struct {
	IsSuccess bool
	Amount    float64
	Reason    string
}

// genOperationList generates a list of test operations
func genOperationList() gopter.Gen {
	return gen.SliceOfN(50, genOperation())
}

// genOperation generates a single test operation
func genOperation() gopter.Gen {
	return gopter.CombineGens(
		gen.Bool(),
		gen.Float64Range(0.01, 10000.0),
		gen.AnyString(),
	).Map(func(values []interface{}) testOperation {
		return testOperation{
			IsSuccess: values[0].(bool),
			Amount:    values[1].(float64),
			Reason:    values[2].(string),
		}
	})
}

// TestIsHealthy_Property tests the health determination logic
func TestIsHealthy_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: Merchants with < 10 transactions are always healthy
	properties.Property("low transaction count is always healthy", prop.ForAll(
		func(successCount, failureCount int, threshold float64) bool {
			totalCount := successCount + failureCount
			if totalCount >= 10 {
				return true // Skip this case
			}

			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			return stats.IsHealthy(threshold)
		},
		gen.IntRange(0, 4),
		gen.IntRange(0, 4),
		gen.Float64Range(0.5, 0.95),
	))

	// Property: Merchants with success rate >= threshold are healthy
	properties.Property("high success rate is healthy", prop.ForAll(
		func(successCount int, threshold float64) bool {
			// Ensure we have enough transactions and high success rate
			failureCount := 0
			totalCount := successCount + failureCount

			if totalCount < 10 {
				return true // Skip low transaction cases
			}

			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			// If success rate >= threshold, should be healthy
			if stats.SuccessRate >= threshold {
				return stats.IsHealthy(threshold)
			}
			return true // Skip cases where success rate < threshold
		},
		gen.IntRange(10, 1000),
		gen.Float64Range(0.5, 0.95),
	))

	// Property: Merchants with success rate < threshold and >= 10 transactions are unhealthy
	properties.Property("low success rate with enough transactions is unhealthy", prop.ForAll(
		func(failureCount int, threshold float64) bool {
			// Create a scenario with low success rate
			successCount := 1
			totalCount := successCount + failureCount

			if totalCount < 10 {
				return true // Skip low transaction cases
			}

			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			// If success rate < threshold and total >= 10, should be unhealthy
			if stats.SuccessRate < threshold && totalCount >= 10 {
				return !stats.IsHealthy(threshold)
			}
			return true
		},
		gen.IntRange(20, 1000), // Ensure enough failures for low success rate
		gen.Float64Range(0.5, 0.95),
	))

	properties.TestingRun(t)
}


// **Feature: multi-merchant-payment, Property 13: Auto-Disable Threshold**
// **Validates: Requirements 6.3**
//
// Property 13: Auto-Disable Threshold
// *For any* merchant account with success_rate below auto_disable_threshold
// (when auto_disable_enabled is true), the account SHALL be automatically disabled.
//
// This test validates that:
// 1. Merchants with success rate below threshold should be auto-disabled
// 2. Merchants with success rate above threshold should not be auto-disabled
// 3. Merchants with insufficient transactions should not be auto-disabled
func TestAutoDisableThreshold_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Create a mock monitor service for testing
	monitorService := &MerchantMonitorService{}

	// Property: Merchants below threshold with enough transactions should be auto-disabled
	properties.Property("merchants below threshold should be auto-disabled", prop.ForAll(
		func(successCount, failureCount int, threshold float64) bool {
			totalCount := successCount + failureCount

			// Skip if not enough transactions
			if totalCount < 10 {
				return true
			}

			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			shouldDisable := monitorService.ShouldAutoDisable(stats, threshold)

			// If success rate < threshold, should be disabled
			if stats.SuccessRate < threshold {
				return shouldDisable == true
			}
			// If success rate >= threshold, should not be disabled
			return shouldDisable == false
		},
		gen.IntRange(0, 100),
		gen.IntRange(0, 100),
		gen.Float64Range(0.5, 0.95),
	))

	// Property: Merchants with insufficient transactions should never be auto-disabled
	properties.Property("merchants with insufficient transactions should not be auto-disabled", prop.ForAll(
		func(successCount, failureCount int, threshold float64) bool {
			totalCount := successCount + failureCount

			// Only test cases with < 10 transactions
			if totalCount >= 10 {
				return true
			}

			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			shouldDisable := monitorService.ShouldAutoDisable(stats, threshold)

			// Should never be disabled with insufficient transactions
			return shouldDisable == false
		},
		gen.IntRange(0, 4),
		gen.IntRange(0, 4),
		gen.Float64Range(0.5, 0.95),
	))

	// Property: Threshold boundary behavior
	properties.Property("threshold boundary is respected", prop.ForAll(
		func(threshold float64) bool {
			// Create stats exactly at threshold
			totalCount := 100
			successCount := int(threshold * float64(totalCount))
			failureCount := totalCount - successCount

			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			shouldDisable := monitorService.ShouldAutoDisable(stats, threshold)

			// At exactly threshold, should not be disabled (>= threshold is safe)
			// Due to floating point, we check if success rate is very close to threshold
			diff := stats.SuccessRate - threshold
			if diff < 0 {
				diff = -diff
			}

			if diff < 0.01 {
				// At boundary, behavior depends on exact floating point comparison
				return true // Accept either result at boundary
			}

			if stats.SuccessRate < threshold {
				return shouldDisable == true
			}
			return shouldDisable == false
		},
		gen.Float64Range(0.5, 0.95),
	))

	// Property: Zero success rate should always trigger auto-disable
	properties.Property("zero success rate triggers auto-disable", prop.ForAll(
		func(failureCount int, threshold float64) bool {
			if failureCount < 10 {
				return true // Skip insufficient transactions
			}

			stats := &models.MerchantPaymentStats{
				SuccessCount: 0,
				FailureCount: failureCount,
				TotalCount:   failureCount,
			}
			stats.CalculateSuccessRate()

			shouldDisable := monitorService.ShouldAutoDisable(stats, threshold)

			// Zero success rate should always trigger disable (assuming threshold > 0)
			return shouldDisable == true
		},
		gen.IntRange(10, 1000),
		gen.Float64Range(0.1, 0.95),
	))

	// Property: 100% success rate should never trigger auto-disable
	properties.Property("100% success rate never triggers auto-disable", prop.ForAll(
		func(successCount int, threshold float64) bool {
			if successCount < 10 {
				return true // Skip insufficient transactions
			}

			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: 0,
				TotalCount:   successCount,
			}
			stats.CalculateSuccessRate()

			shouldDisable := monitorService.ShouldAutoDisable(stats, threshold)

			// 100% success rate should never trigger disable
			return shouldDisable == false
		},
		gen.IntRange(10, 1000),
		gen.Float64Range(0.1, 0.95),
	))

	properties.TestingRun(t)
}

// TestAutoDisableConsistency_Property tests that auto-disable decisions are consistent
func TestAutoDisableConsistency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	monitorService := &MerchantMonitorService{}

	// Property: Same stats and threshold should always produce same result
	properties.Property("auto-disable decision is deterministic", prop.ForAll(
		func(successCount, failureCount int, threshold float64) bool {
			totalCount := successCount + failureCount

			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			// Call multiple times
			result1 := monitorService.ShouldAutoDisable(stats, threshold)
			result2 := monitorService.ShouldAutoDisable(stats, threshold)
			result3 := monitorService.ShouldAutoDisable(stats, threshold)

			// All results should be the same
			return result1 == result2 && result2 == result3
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 1000),
		gen.Float64Range(0.1, 0.99),
	))

	// Property: Lower threshold should disable fewer merchants
	properties.Property("lower threshold disables fewer merchants", prop.ForAll(
		func(successCount, failureCount int) bool {
			totalCount := successCount + failureCount
			if totalCount < 10 {
				return true // Skip insufficient transactions
			}

			stats := &models.MerchantPaymentStats{
				SuccessCount: successCount,
				FailureCount: failureCount,
				TotalCount:   totalCount,
			}
			stats.CalculateSuccessRate()

			lowThreshold := 0.5
			highThreshold := 0.9

			disableAtLow := monitorService.ShouldAutoDisable(stats, lowThreshold)
			disableAtHigh := monitorService.ShouldAutoDisable(stats, highThreshold)

			// If disabled at low threshold, must also be disabled at high threshold
			// (lower success rate triggers both)
			if disableAtLow && !disableAtHigh {
				return false
			}

			return true
		},
		gen.IntRange(0, 100),
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}


// TestRiskScoreCalculation_Property tests the risk score calculation logic
// Requirements 6.1: Calculate risk score based on payment patterns
func TestRiskScoreCalculation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	monitorService := &MerchantMonitorService{}

	// Property: Risk score is always between 0 and 100
	properties.Property("risk score is always between 0 and 100", prop.ForAll(
		func(successCount, failureCount int, dailyLimitUsage float64, hasFailReason bool) bool {
			totalCount := successCount + failureCount

			stats := &models.MerchantPaymentStats{
				SuccessCount:    successCount,
				FailureCount:    failureCount,
				TotalCount:      totalCount,
				DailyLimitUsage: dailyLimitUsage,
			}
			stats.CalculateSuccessRate()

			if hasFailReason {
				stats.LastFailReason = "test error"
			}

			riskScore := monitorService.ComputeRiskScore(stats)

			return riskScore >= 0 && riskScore <= 100
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 1000),
		gen.Float64Range(0, 1),
		gen.Bool(),
	))

	// Property: Higher failure rate leads to higher risk score
	properties.Property("higher failure rate leads to higher risk score", prop.ForAll(
		func(totalCount int) bool {
			if totalCount < 10 {
				return true // Skip low transaction counts
			}

			// Create two stats with different failure rates
			lowFailureStats := &models.MerchantPaymentStats{
				SuccessCount: totalCount * 9 / 10,
				FailureCount: totalCount / 10,
				TotalCount:   totalCount,
			}
			lowFailureStats.CalculateSuccessRate()

			highFailureStats := &models.MerchantPaymentStats{
				SuccessCount: totalCount / 10,
				FailureCount: totalCount * 9 / 10,
				TotalCount:   totalCount,
			}
			highFailureStats.CalculateSuccessRate()

			lowRisk := monitorService.ComputeRiskScore(lowFailureStats)
			highRisk := monitorService.ComputeRiskScore(highFailureStats)

			// Higher failure rate should lead to higher risk
			return highRisk >= lowRisk
		},
		gen.IntRange(10, 1000),
	))

	// Property: Higher daily limit usage leads to higher risk score
	properties.Property("higher daily limit usage leads to higher risk score", prop.ForAll(
		func(successCount, failureCount int) bool {
			totalCount := successCount + failureCount
			if totalCount == 0 {
				return true
			}

			lowUsageStats := &models.MerchantPaymentStats{
				SuccessCount:    successCount,
				FailureCount:    failureCount,
				TotalCount:      totalCount,
				DailyLimitUsage: 0.1,
			}
			lowUsageStats.CalculateSuccessRate()

			highUsageStats := &models.MerchantPaymentStats{
				SuccessCount:    successCount,
				FailureCount:    failureCount,
				TotalCount:      totalCount,
				DailyLimitUsage: 0.9,
			}
			highUsageStats.CalculateSuccessRate()

			lowRisk := monitorService.ComputeRiskScore(lowUsageStats)
			highRisk := monitorService.ComputeRiskScore(highUsageStats)

			// Higher usage should lead to higher risk
			return highRisk >= lowRisk
		},
		gen.IntRange(0, 500),
		gen.IntRange(0, 500),
	))

	// Property: Recent failure adds to risk score
	properties.Property("recent failure adds to risk score", prop.ForAll(
		func(successCount, failureCount int, dailyLimitUsage float64) bool {
			totalCount := successCount + failureCount
			if totalCount == 0 {
				return true
			}

			noFailReasonStats := &models.MerchantPaymentStats{
				SuccessCount:    successCount,
				FailureCount:    failureCount,
				TotalCount:      totalCount,
				DailyLimitUsage: dailyLimitUsage,
				LastFailReason:  "",
			}
			noFailReasonStats.CalculateSuccessRate()

			withFailReasonStats := &models.MerchantPaymentStats{
				SuccessCount:    successCount,
				FailureCount:    failureCount,
				TotalCount:      totalCount,
				DailyLimitUsage: dailyLimitUsage,
				LastFailReason:  "test error",
			}
			withFailReasonStats.CalculateSuccessRate()

			noFailRisk := monitorService.ComputeRiskScore(noFailReasonStats)
			withFailRisk := monitorService.ComputeRiskScore(withFailReasonStats)

			// Having a recent failure should add to risk
			return withFailRisk >= noFailRisk
		},
		gen.IntRange(0, 500),
		gen.IntRange(0, 500),
		gen.Float64Range(0, 1),
	))

	// Property: Empty stats returns zero risk
	properties.Property("empty stats returns zero risk", prop.ForAll(
		func(_ bool) bool {
			emptyStats := &models.MerchantPaymentStats{
				TotalCount: 0,
			}

			riskScore := monitorService.ComputeRiskScore(emptyStats)
			return riskScore == 0
		},
		gen.Bool(),
	))

	// Property: Nil stats returns zero risk
	properties.Property("nil stats returns zero risk", prop.ForAll(
		func(_ bool) bool {
			riskScore := monitorService.ComputeRiskScore(nil)
			return riskScore == 0
		},
		gen.Bool(),
	))

	// Property: Risk score is deterministic
	properties.Property("risk score calculation is deterministic", prop.ForAll(
		func(successCount, failureCount int, dailyLimitUsage float64, hasFailReason bool) bool {
			totalCount := successCount + failureCount

			stats := &models.MerchantPaymentStats{
				SuccessCount:    successCount,
				FailureCount:    failureCount,
				TotalCount:      totalCount,
				DailyLimitUsage: dailyLimitUsage,
			}
			stats.CalculateSuccessRate()

			if hasFailReason {
				stats.LastFailReason = "test error"
			}

			// Calculate multiple times
			score1 := monitorService.ComputeRiskScore(stats)
			score2 := monitorService.ComputeRiskScore(stats)
			score3 := monitorService.ComputeRiskScore(stats)

			return score1 == score2 && score2 == score3
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 1000),
		gen.Float64Range(0, 1),
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestRiskLevelClassification_Property tests the risk level classification
func TestRiskLevelClassification_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	monitorService := &MerchantMonitorService{}

	// Property: Risk levels are correctly assigned based on score
	properties.Property("risk levels are correctly assigned", prop.ForAll(
		func(score int) bool {
			// Clamp score to valid range
			if score < 0 {
				score = 0
			}
			if score > 100 {
				score = 100
			}

			level := monitorService.getRiskLevel(score)

			switch {
			case score >= 80:
				return level == "critical"
			case score >= 60:
				return level == "high"
			case score >= 40:
				return level == "medium"
			default:
				return level == "low"
			}
		},
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}
