package payment

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: payment-risk-control-optimization, Property 1: 随机零头范围正确性**
// **Validates: Requirements 1.1, 5.1**
//
// Property 1: 随机零头范围正确性
// *For any* 调用 GenerateRandomCents()，返回值 SHALL 在 [MinRandomCents, MaxRandomCents] 范围内（即 1-99 分）
func TestRandomCentsRange_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: GenerateRandomCents always returns value in [1, 99]
	properties.Property("random cents is always in valid range [1, 99]", prop.ForAll(
		func(_ int) bool {
			cents := GenerateRandomCents()
			return cents >= MinRandomCents && cents <= MaxRandomCents
		},
		gen.IntRange(0, 100), // dummy generator to run 100 times
	))

	// Property: Multiple calls should produce values within range
	properties.Property("multiple calls all produce valid range values", prop.ForAll(
		func(iterations int) bool {
			if iterations <= 0 {
				iterations = 1
			}
			if iterations > 100 {
				iterations = 100
			}
			for i := 0; i < iterations; i++ {
				cents := GenerateRandomCents()
				if cents < MinRandomCents || cents > MaxRandomCents {
					return false
				}
			}
			return true
		},
		gen.IntRange(1, 50),
	))

	properties.TestingRun(t)
}

// **Feature: payment-risk-control-optimization, Property 2: 金额计算正确性**
// **Validates: Requirements 1.1**
//
// Property 2: 金额计算正确性
// *For any* 原始金额 originalAmount，调用 ApplyRandomCents(originalAmount) 后：
// - actualAmount = originalAmount + randomCents/100
// - randomCents 在 [1, 99] 范围内
// - actualAmount > originalAmount
func TestAmountCalculation_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: actualAmount equals originalAmount + randomCents/100
	properties.Property("actual amount equals original plus random cents", prop.ForAll(
		func(originalAmount float64) bool {
			if originalAmount < 0 {
				originalAmount = -originalAmount
			}
			actualAmount, randomCents := ApplyRandomCents(originalAmount)

			// Calculate expected amount
			expectedAmount := originalAmount + float64(randomCents)/100.0

			// Use tolerance for floating point comparison
			tolerance := 0.0001
			diff := actualAmount - expectedAmount
			if diff < 0 {
				diff = -diff
			}

			return diff < tolerance
		},
		gen.Float64Range(0.01, 100000.00),
	))

	// Property: randomCents is always in valid range [1, 99]
	properties.Property("random cents from ApplyRandomCents is in valid range", prop.ForAll(
		func(originalAmount float64) bool {
			if originalAmount < 0 {
				originalAmount = -originalAmount
			}
			_, randomCents := ApplyRandomCents(originalAmount)
			return randomCents >= MinRandomCents && randomCents <= MaxRandomCents
		},
		gen.Float64Range(0.01, 100000.00),
	))

	// Property: actualAmount is always greater than originalAmount
	properties.Property("actual amount is always greater than original amount", prop.ForAll(
		func(originalAmount float64) bool {
			if originalAmount < 0 {
				originalAmount = -originalAmount
			}
			actualAmount, _ := ApplyRandomCents(originalAmount)
			return actualAmount > originalAmount
		},
		gen.Float64Range(0.01, 100000.00),
	))

	// Property: the difference between actual and original is between 0.01 and 0.99
	properties.Property("difference is between 0.01 and 0.99 yuan", prop.ForAll(
		func(originalAmount float64) bool {
			if originalAmount < 0 {
				originalAmount = -originalAmount
			}
			actualAmount, _ := ApplyRandomCents(originalAmount)
			diff := actualAmount - originalAmount

			// Difference should be between 0.01 (1 cent) and 0.99 (99 cents)
			return diff >= 0.01-0.0001 && diff <= 0.99+0.0001
		},
		gen.Float64Range(0.01, 100000.00),
	))

	properties.TestingRun(t)
}
