package payment

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: payment-risk-control-optimization, Property 5: 退款金额正确性**
// **Validates: Requirements 1.4**
//
// Property 5: 退款金额正确性
// *For any* 支付记录，退款时使用的金额 SHALL 等于 actual_amount（实际支付金额），而非 original_amount

// CalculateRefundAmount calculates the refund amount based on payment record
// This is a pure function that can be tested independently
// Parameters:
//   - originalAmount: the original order amount
//   - actualAmount: the actual paid amount (with random cents)
//   - requestedRefundAmount: the amount user requested to refund
//
// Returns:
//   - refundAmount: the actual amount to refund
func CalculateRefundAmount(originalAmount, actualAmount, requestedRefundAmount float64) float64 {
	// If actualAmount is not set (legacy records), use requestedRefundAmount
	if actualAmount <= 0 || originalAmount <= 0 {
		return requestedRefundAmount
	}

	// Full refund: if requested amount >= original amount, refund actual amount
	if requestedRefundAmount >= originalAmount {
		return actualAmount
	}

	// Partial refund: calculate proportional amount
	ratio := requestedRefundAmount / originalAmount
	return actualAmount * ratio
}

func TestRefundAmountCorrectness_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property 1: Full refund should return actual amount (with random cents)
	properties.Property("full refund returns actual amount with random cents", prop.ForAll(
		func(originalAmount float64) bool {
			if originalAmount <= 0 {
				originalAmount = 1.0
			}
			// Apply random cents to get actual amount
			actualAmount, randomCents := ApplyRandomCents(originalAmount)

			// Request full refund (equal to original amount)
			refundAmount := CalculateRefundAmount(originalAmount, actualAmount, originalAmount)

			// Refund amount should equal actual amount (with random cents)
			tolerance := 0.0001
			diff := refundAmount - actualAmount
			if diff < 0 {
				diff = -diff
			}

			// Also verify that refund includes the random cents
			expectedDiff := float64(randomCents) / 100.0
			actualDiff := refundAmount - originalAmount
			diffCheck := actualDiff - expectedDiff
			if diffCheck < 0 {
				diffCheck = -diffCheck
			}

			return diff < tolerance && diffCheck < tolerance
		},
		gen.Float64Range(0.01, 10000.00),
	))

	// Property 2: Refund amount should always be greater than or equal to requested amount
	// (because it includes the proportional random cents)
	properties.Property("refund amount includes proportional random cents", prop.ForAll(
		func(originalAmount float64, refundRatio float64) bool {
			if originalAmount <= 0 {
				originalAmount = 1.0
			}
			if refundRatio <= 0 || refundRatio > 1 {
				refundRatio = 0.5
			}

			// Apply random cents to get actual amount
			actualAmount, _ := ApplyRandomCents(originalAmount)

			// Request partial refund
			requestedRefund := originalAmount * refundRatio
			refundAmount := CalculateRefundAmount(originalAmount, actualAmount, requestedRefund)

			// Refund amount should be proportionally larger than requested
			// because it includes the proportional random cents
			expectedRefund := actualAmount * refundRatio

			tolerance := 0.0001
			diff := refundAmount - expectedRefund
			if diff < 0 {
				diff = -diff
			}

			return diff < tolerance
		},
		gen.Float64Range(0.01, 10000.00),
		gen.Float64Range(0.01, 1.0),
	))

	// Property 3: Refund amount should never exceed actual amount
	properties.Property("refund amount never exceeds actual amount", prop.ForAll(
		func(originalAmount float64, requestedRefund float64) bool {
			if originalAmount <= 0 {
				originalAmount = 1.0
			}
			if requestedRefund <= 0 {
				requestedRefund = originalAmount
			}

			// Apply random cents to get actual amount
			actualAmount, _ := ApplyRandomCents(originalAmount)

			refundAmount := CalculateRefundAmount(originalAmount, actualAmount, requestedRefund)

			// Refund should never exceed actual amount
			return refundAmount <= actualAmount+0.0001
		},
		gen.Float64Range(0.01, 10000.00),
		gen.Float64Range(0.01, 20000.00), // Can request more than original
	))

	// Property 4: When requesting more than original, refund equals actual amount
	properties.Property("over-refund request caps at actual amount", prop.ForAll(
		func(originalAmount float64, extraAmount float64) bool {
			if originalAmount <= 0 {
				originalAmount = 1.0
			}
			if extraAmount <= 0 {
				extraAmount = 1.0
			}

			// Apply random cents to get actual amount
			actualAmount, _ := ApplyRandomCents(originalAmount)

			// Request more than original amount
			requestedRefund := originalAmount + extraAmount
			refundAmount := CalculateRefundAmount(originalAmount, actualAmount, requestedRefund)

			// Should cap at actual amount
			tolerance := 0.0001
			diff := refundAmount - actualAmount
			if diff < 0 {
				diff = -diff
			}

			return diff < tolerance
		},
		gen.Float64Range(0.01, 10000.00),
		gen.Float64Range(0.01, 1000.00),
	))

	// Property 5: Legacy records (no actualAmount) should use requested amount
	properties.Property("legacy records use requested refund amount", prop.ForAll(
		func(originalAmount float64, requestedRefund float64) bool {
			if originalAmount <= 0 {
				originalAmount = 1.0
			}
			if requestedRefund <= 0 {
				requestedRefund = originalAmount
			}

			// Legacy record: actualAmount is 0
			refundAmount := CalculateRefundAmount(originalAmount, 0, requestedRefund)

			// Should return requested amount for legacy records
			tolerance := 0.0001
			diff := refundAmount - requestedRefund
			if diff < 0 {
				diff = -diff
			}

			return diff < tolerance
		},
		gen.Float64Range(0.01, 10000.00),
		gen.Float64Range(0.01, 10000.00),
	))

	properties.TestingRun(t)
}
