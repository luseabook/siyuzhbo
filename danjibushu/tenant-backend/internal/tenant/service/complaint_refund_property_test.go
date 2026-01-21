package service

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-complaint, Property 12: Refund Button State**
// **Validates: Requirements 12.5**
//
// Property: For any order in a complaint detail, if the order's refund_status
// is 'completed' or 'processing', the refund action SHALL be disabled.

// RefundStatus represents possible refund statuses
type RefundStatus string

const (
	RefundStatusEmpty      RefundStatus = ""
	RefundStatusPending    RefundStatus = "pending"
	RefundStatusProcessing RefundStatus = "processing"
	RefundStatusCompleted  RefundStatus = "completed"
	RefundStatusFailed     RefundStatus = "failed"
	RefundStatusCancelled  RefundStatus = "cancelled"
)

// AllRefundStatuses contains all possible refund statuses for testing
var AllRefundStatuses = []RefundStatus{
	RefundStatusEmpty,
	RefundStatusPending,
	RefundStatusProcessing,
	RefundStatusCompleted,
	RefundStatusFailed,
	RefundStatusCancelled,
}

// DisabledRefundStatuses contains statuses that should disable the refund button
var DisabledRefundStatuses = []RefundStatus{
	RefundStatusProcessing,
	RefundStatusCompleted,
}

// EnabledRefundStatuses contains statuses that should enable the refund button
var EnabledRefundStatuses = []RefundStatus{
	RefundStatusEmpty,
	RefundStatusPending,
	RefundStatusFailed,
	RefundStatusCancelled,
}

// MockComplaintOrder represents an order associated with a complaint for testing
type MockComplaintOrder struct {
	ID           string
	ComplaintID  string
	OrderID      string
	RefundStatus RefundStatus
}

// IsRefundButtonDisabled checks if the refund button should be disabled
// This is the function under test that implements Property 12
func IsRefundButtonDisabled(refundStatus RefundStatus) bool {
	return refundStatus == RefundStatusCompleted || refundStatus == RefundStatusProcessing
}

// TestRefundButtonState_Property tests Property 12: Refund Button State
// **Feature: wechat-complaint, Property 12: Refund Button State**
// **Validates: Requirements 12.5**
func TestRefundButtonState_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: Refund button is disabled when status is 'completed'
	properties.Property("refund button is disabled when status is completed", prop.ForAll(
		func(_ int) bool {
			return IsRefundButtonDisabled(RefundStatusCompleted) == true
		},
		gen.IntRange(0, 1), // dummy generator
	))

	// Property 2: Refund button is disabled when status is 'processing'
	properties.Property("refund button is disabled when status is processing", prop.ForAll(
		func(_ int) bool {
			return IsRefundButtonDisabled(RefundStatusProcessing) == true
		},
		gen.IntRange(0, 1), // dummy generator
	))

	// Property 3: Refund button is enabled when status is empty
	properties.Property("refund button is enabled when status is empty", prop.ForAll(
		func(_ int) bool {
			return IsRefundButtonDisabled(RefundStatusEmpty) == false
		},
		gen.IntRange(0, 1), // dummy generator
	))

	// Property 4: Refund button is enabled when status is 'pending'
	properties.Property("refund button is enabled when status is pending", prop.ForAll(
		func(_ int) bool {
			return IsRefundButtonDisabled(RefundStatusPending) == false
		},
		gen.IntRange(0, 1), // dummy generator
	))

	// Property 5: Refund button is enabled when status is 'failed'
	properties.Property("refund button is enabled when status is failed", prop.ForAll(
		func(_ int) bool {
			return IsRefundButtonDisabled(RefundStatusFailed) == false
		},
		gen.IntRange(0, 1), // dummy generator
	))

	// Property 6: Refund button is enabled when status is 'cancelled'
	properties.Property("refund button is enabled when status is cancelled", prop.ForAll(
		func(_ int) bool {
			return IsRefundButtonDisabled(RefundStatusCancelled) == false
		},
		gen.IntRange(0, 1), // dummy generator
	))

	// Property 7: For any disabled status, button is always disabled
	properties.Property("for any disabled status, button is always disabled", prop.ForAll(
		func(statusIndex int) bool {
			// Select a disabled status
			idx := statusIndex % len(DisabledRefundStatuses)
			status := DisabledRefundStatuses[idx]
			return IsRefundButtonDisabled(status) == true
		},
		gen.IntRange(0, 100),
	))

	// Property 8: For any enabled status, button is always enabled
	properties.Property("for any enabled status, button is always enabled", prop.ForAll(
		func(statusIndex int) bool {
			// Select an enabled status
			idx := statusIndex % len(EnabledRefundStatuses)
			status := EnabledRefundStatuses[idx]
			return IsRefundButtonDisabled(status) == false
		},
		gen.IntRange(0, 100),
	))

	// Property 9: Disabled and enabled statuses are mutually exclusive and exhaustive
	properties.Property("disabled and enabled statuses cover all statuses", prop.ForAll(
		func(statusIndex int) bool {
			// Select any status
			idx := statusIndex % len(AllRefundStatuses)
			status := AllRefundStatuses[idx]
			
			// Check if it's in disabled list
			isInDisabled := false
			for _, s := range DisabledRefundStatuses {
				if s == status {
					isInDisabled = true
					break
				}
			}
			
			// Check if it's in enabled list
			isInEnabled := false
			for _, s := range EnabledRefundStatuses {
				if s == status {
					isInEnabled = true
					break
				}
			}
			
			// Should be in exactly one list
			return (isInDisabled || isInEnabled) && !(isInDisabled && isInEnabled)
		},
		gen.IntRange(0, 100),
	))

	// Property 10: IsRefundButtonDisabled matches IsRefundDisabled from complaint_service.go
	properties.Property("IsRefundButtonDisabled matches IsRefundDisabled", prop.ForAll(
		func(statusIndex int) bool {
			// Select any status
			idx := statusIndex % len(AllRefundStatuses)
			status := AllRefundStatuses[idx]
			
			// Compare with the actual implementation
			expected := IsRefundButtonDisabled(status)
			actual := IsRefundDisabled(string(status))
			
			return expected == actual
		},
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}

// TestRefundButtonStateWithOrders_Property tests Property 12 with order context
// **Feature: wechat-complaint, Property 12: Refund Button State**
// **Validates: Requirements 12.5**
func TestRefundButtonStateWithOrders_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: For any order with completed refund, button is disabled
	properties.Property("order with completed refund has disabled button", prop.ForAll(
		func(orderID string) bool {
			order := MockComplaintOrder{
				ID:           "order-" + orderID,
				ComplaintID:  "complaint-1",
				OrderID:      orderID,
				RefundStatus: RefundStatusCompleted,
			}
			return IsRefundButtonDisabled(order.RefundStatus) == true
		},
		gen.AlphaString(),
	))

	// Property 2: For any order with processing refund, button is disabled
	properties.Property("order with processing refund has disabled button", prop.ForAll(
		func(orderID string) bool {
			order := MockComplaintOrder{
				ID:           "order-" + orderID,
				ComplaintID:  "complaint-1",
				OrderID:      orderID,
				RefundStatus: RefundStatusProcessing,
			}
			return IsRefundButtonDisabled(order.RefundStatus) == true
		},
		gen.AlphaString(),
	))

	// Property 3: For any order without refund, button is enabled
	properties.Property("order without refund has enabled button", prop.ForAll(
		func(orderID string) bool {
			order := MockComplaintOrder{
				ID:           "order-" + orderID,
				ComplaintID:  "complaint-1",
				OrderID:      orderID,
				RefundStatus: RefundStatusEmpty,
			}
			return IsRefundButtonDisabled(order.RefundStatus) == false
		},
		gen.AlphaString(),
	))

	// Property 4: For any order with failed refund, button is enabled (can retry)
	properties.Property("order with failed refund has enabled button", prop.ForAll(
		func(orderID string) bool {
			order := MockComplaintOrder{
				ID:           "order-" + orderID,
				ComplaintID:  "complaint-1",
				OrderID:      orderID,
				RefundStatus: RefundStatusFailed,
			}
			return IsRefundButtonDisabled(order.RefundStatus) == false
		},
		gen.AlphaString(),
	))

	// Property 5: Multiple orders in same complaint have independent button states
	properties.Property("multiple orders have independent button states", prop.ForAll(
		func(status1Idx, status2Idx int) bool {
			status1 := AllRefundStatuses[status1Idx%len(AllRefundStatuses)]
			status2 := AllRefundStatuses[status2Idx%len(AllRefundStatuses)]
			
			order1 := MockComplaintOrder{
				ID:           "order-1",
				ComplaintID:  "complaint-1",
				OrderID:      "ORD001",
				RefundStatus: status1,
			}
			order2 := MockComplaintOrder{
				ID:           "order-2",
				ComplaintID:  "complaint-1",
				OrderID:      "ORD002",
				RefundStatus: status2,
			}
			
			// Each order's button state should be determined independently
			button1Disabled := IsRefundButtonDisabled(order1.RefundStatus)
			button2Disabled := IsRefundButtonDisabled(order2.RefundStatus)
			
			// Verify each button state matches expected based on its own status
			expected1 := status1 == RefundStatusCompleted || status1 == RefundStatusProcessing
			expected2 := status2 == RefundStatusCompleted || status2 == RefundStatusProcessing
			
			return button1Disabled == expected1 && button2Disabled == expected2
		},
		gen.IntRange(0, 100),
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}
