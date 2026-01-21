package models

import "time"

// RefundStatus represents the status of a refund
type RefundStatus string

const (
	RefundStatusPending   RefundStatus = "pending"   // Waiting for review
	RefundStatusApproved  RefundStatus = "approved"  // Approved, processing refund
	RefundStatusRejected  RefundStatus = "rejected"  // Rejected
	RefundStatusCompleted RefundStatus = "completed" // Refund completed
	RefundStatusCancelled RefundStatus = "cancelled" // Cancelled by user
	RefundStatusFailed    RefundStatus = "failed"    // Refund failed
)

// RefundType represents the type of refund
type RefundType string

const (
	RefundTypeRefundOnly RefundType = "refund_only" // Refund without return
	RefundTypeReturn     RefundType = "return"      // Return and refund
)

// Refund represents a refund request
// Requirements 10.11, 10.12, 10.13, 10.14: Refund processing
type Refund struct {
	ID              string       `json:"id"`
	RefundNo        string       `json:"refund_no"`
	OrderID         string       `json:"order_id"`
	OrderNo         string       `json:"order_no,omitempty"`
	MemberID        string       `json:"member_id"`
	MemberName      string       `json:"member_name,omitempty"`
	Type            RefundType   `json:"type"`
	Status          RefundStatus `json:"status"`
	Amount          float64      `json:"amount"`           // Refund amount
	Reason          string       `json:"reason"`           // Refund reason
	Description     string       `json:"description"`      // Detailed description
	Images          []string     `json:"images,omitempty"` // Evidence images
	
	// Review info
	ReviewedBy      string     `json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	RejectReason    string     `json:"reject_reason,omitempty"`
	
	// Return info (for return type)
	ReturnAddress   string     `json:"return_address,omitempty"`
	ReturnExpressNo string     `json:"return_express_no,omitempty"`
	ReturnReceivedAt *time.Time `json:"return_received_at,omitempty"`
	
	// Refund execution info
	RefundTransactionID string     `json:"refund_transaction_id,omitempty"`
	RefundedAt          *time.Time `json:"refunded_at,omitempty"`
	
	// Commission rollback info
	// Requirements 23.7: Rollback commission on refund
	CommissionRolledBack bool `json:"commission_rolled_back"`
	
	// Items being refunded
	Items []*RefundItem `json:"items,omitempty"`
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RefundItem represents an item in a refund request
type RefundItem struct {
	ID          string  `json:"id"`
	RefundID    string  `json:"refund_id"`
	OrderItemID string  `json:"order_item_id"`
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	SKUSpec     string  `json:"sku_spec,omitempty"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	RefundAmount float64 `json:"refund_amount"`
}

// CreateRefundRequest represents request to create a refund
// Requirements 10.11: Apply for refund
type CreateRefundRequest struct {
	OrderID     string     `json:"order_id" validate:"required"`
	Type        RefundType `json:"type" validate:"required"`
	Amount      float64    `json:"amount" validate:"required,gt=0"`
	Reason      string     `json:"reason" validate:"required"`
	Description string     `json:"description"`
	Images      []string   `json:"images"`
	Items       []CreateRefundItemRequest `json:"items"` // Optional: specific items to refund
}

// CreateRefundItemRequest represents an item in create refund request
type CreateRefundItemRequest struct {
	OrderItemID string `json:"order_item_id" validate:"required"`
	Quantity    int    `json:"quantity" validate:"required,min=1"`
}

// ReviewRefundRequest represents request to review a refund
// Requirements 10.11, 10.12: Process refund
type ReviewRefundRequest struct {
	Approved       bool    `json:"approved"`
	RejectReason   string  `json:"reject_reason,omitempty"`
	ReturnAddress  string  `json:"return_address,omitempty"` // For return type
	AdjustedAmount float64 `json:"adjusted_amount,omitempty"` // Adjusted refund amount (0 means no adjustment)
}

// SubmitReturnRequest represents request to submit return tracking
type SubmitReturnRequest struct {
	ExpressCompany string `json:"express_company" validate:"required"`
	ExpressNo      string `json:"express_no" validate:"required"`
}

// ConfirmReturnRequest represents request to confirm return received
type ConfirmReturnRequest struct {
	Received bool   `json:"received"`
	Remark   string `json:"remark,omitempty"`
}

// RefundFilter represents filter options for listing refunds
type RefundFilter struct {
	Status    RefundStatus `json:"status"`
	Type      RefundType   `json:"type"`
	OrderID   string       `json:"order_id"`
	OrderNo   string       `json:"order_no"`
	MemberID  string       `json:"member_id"`
	RefundNo  string       `json:"refund_no"`
	StartDate string       `json:"start_date"`
	EndDate   string       `json:"end_date"`
	Page      int          `json:"page"`
	PerPage   int          `json:"per_page"`
}

// RefundListResponse represents paginated refund list
type RefundListResponse struct {
	Total   int64     `json:"total"`
	Page    int       `json:"page"`
	PerPage int       `json:"per_page"`
	Data    []*Refund `json:"data"`
}

// RefundStatistics represents refund statistics
// Requirements 10.15, 10.16: View refund records and export statistics
type RefundStatistics struct {
	TotalCount     int64   `json:"total_count"`
	TotalAmount    float64 `json:"total_amount"`
	PendingCount   int64   `json:"pending_count"`
	ApprovedCount  int64   `json:"approved_count"`
	CompletedCount int64   `json:"completed_count"`
	RejectedCount  int64   `json:"rejected_count"`
}

// RefundStatusTransitions defines valid status transitions
var RefundStatusTransitions = map[RefundStatus][]RefundStatus{
	RefundStatusPending:   {RefundStatusApproved, RefundStatusRejected, RefundStatusCancelled},
	RefundStatusApproved:  {RefundStatusCompleted, RefundStatusCancelled},
	RefundStatusRejected:  {},
	RefundStatusCompleted: {},
	RefundStatusCancelled: {},
}

// CanTransitionTo checks if the refund can transition to the target status
func (s RefundStatus) CanTransitionTo(target RefundStatus) bool {
	validTargets, ok := RefundStatusTransitions[s]
	if !ok {
		return false
	}
	for _, t := range validTargets {
		if t == target {
			return true
		}
	}
	return false
}

// GetStatusDisplayName returns the display name for a status
func (s RefundStatus) GetStatusDisplayName() string {
	switch s {
	case RefundStatusPending:
		return "待审核"
	case RefundStatusApproved:
		return "已通过"
	case RefundStatusRejected:
		return "已拒绝"
	case RefundStatusCompleted:
		return "已完成"
	case RefundStatusCancelled:
		return "已取消"
	default:
		return string(s)
	}
}
