package models

import "time"

// AfterSaleStatus represents the status of an after-sale request
type AfterSaleStatus string

const (
	AfterSaleStatusPending    AfterSaleStatus = "pending"     // Waiting for processing
	AfterSaleStatusProcessing AfterSaleStatus = "processing"  // Being processed
	AfterSaleStatusWaitReturn AfterSaleStatus = "wait_return" // Waiting for return shipment
	AfterSaleStatusReturned   AfterSaleStatus = "returned"    // Return received
	AfterSaleStatusCompleted  AfterSaleStatus = "completed"   // Completed
	AfterSaleStatusRejected   AfterSaleStatus = "rejected"    // Rejected
	AfterSaleStatusCancelled  AfterSaleStatus = "cancelled"   // Cancelled
)

// AfterSaleType represents the type of after-sale request
type AfterSaleType string

const (
	AfterSaleTypeRefund   AfterSaleType = "refund"   // Refund only
	AfterSaleTypeReturn   AfterSaleType = "return"   // Return and refund
	AfterSaleTypeExchange AfterSaleType = "exchange" // Exchange
)

// AfterSale represents an after-sale service request
// Requirements 45.1-45.9: After-sale management
type AfterSale struct {
	ID              string          `json:"id"`
	AfterSaleNo     string          `json:"after_sale_no"`
	OrderID         string          `json:"order_id"`
	OrderNo         string          `json:"order_no,omitempty"`
	OrderItemID     string          `json:"order_item_id,omitempty"` // Specific item
	MemberID        string          `json:"member_id"`
	MemberName      string          `json:"member_name,omitempty"`
	Type            AfterSaleType   `json:"type"`
	Status          AfterSaleStatus `json:"status"`
	
	// Request info
	Reason          string   `json:"reason"`
	Description     string   `json:"description"`
	Images          []string `json:"images,omitempty"`
	RefundAmount    float64  `json:"refund_amount"`
	
	// Product info
	ProductID       string  `json:"product_id"`
	ProductName     string  `json:"product_name"`
	ProductImg      string  `json:"product_img,omitempty"`
	SKUSpec         string  `json:"sku_spec,omitempty"`
	Price           float64 `json:"price"`
	Quantity        int     `json:"quantity"`
	
	// Processing info
	ProcessedBy     string     `json:"processed_by,omitempty"`
	ProcessedAt     *time.Time `json:"processed_at,omitempty"`
	ProcessRemark   string     `json:"process_remark,omitempty"`
	RejectReason    string     `json:"reject_reason,omitempty"`
	
	// Return info (for return/exchange type)
	// Requirements 45.5: Generate return address
	ReturnAddress   string     `json:"return_address,omitempty"`
	ReturnContact   string     `json:"return_contact,omitempty"`
	ReturnPhone     string     `json:"return_phone,omitempty"`
	ReturnExpressCompany string `json:"return_express_company,omitempty"`
	ReturnExpressNo string     `json:"return_express_no,omitempty"`
	ReturnShippedAt *time.Time `json:"return_shipped_at,omitempty"`
	ReturnReceivedAt *time.Time `json:"return_received_at,omitempty"`
	
	// Exchange info (for exchange type)
	// Requirements 45.7: Handle exchange
	ExchangeProductID string `json:"exchange_product_id,omitempty"`
	ExchangeSKUID     string `json:"exchange_sku_id,omitempty"`
	ExchangeExpressCompany string `json:"exchange_express_company,omitempty"`
	ExchangeExpressNo string `json:"exchange_express_no,omitempty"`
	ExchangeShippedAt *time.Time `json:"exchange_shipped_at,omitempty"`
	
	// Refund info
	RefundID        string     `json:"refund_id,omitempty"`
	RefundedAt      *time.Time `json:"refunded_at,omitempty"`
	
	// Timeout handling
	// Requirements 45.8: Auto approve on timeout
	TimeoutAt       *time.Time `json:"timeout_at,omitempty"`
	AutoApproved    bool       `json:"auto_approved"`
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AfterSaleLog represents a log entry for after-sale processing
type AfterSaleLog struct {
	ID          string    `json:"id"`
	AfterSaleID string    `json:"after_sale_id"`
	Action      string    `json:"action"`
	Operator    string    `json:"operator"`
	Remark      string    `json:"remark,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateAfterSaleRequest represents request to create an after-sale
// Requirements 45.1: View after-sale list
type CreateAfterSaleRequest struct {
	OrderID      string        `json:"order_id" validate:"required"`
	OrderItemID  string        `json:"order_item_id,omitempty"`
	Type         AfterSaleType `json:"type" validate:"required"`
	Reason       string        `json:"reason" validate:"required"`
	Description  string        `json:"description"`
	Images       []string      `json:"images"`
	RefundAmount float64       `json:"refund_amount"`
	Quantity     int           `json:"quantity" validate:"min=1"`
}

// ProcessAfterSaleRequest represents request to process an after-sale
// Requirements 45.3, 45.4, 45.5: Process after-sale
type ProcessAfterSaleRequest struct {
	Action        string `json:"action" validate:"required"` // approve, reject
	Remark        string `json:"remark,omitempty"`
	RejectReason  string `json:"reject_reason,omitempty"`
	ReturnAddress string `json:"return_address,omitempty"`
	ReturnContact string `json:"return_contact,omitempty"`
	ReturnPhone   string `json:"return_phone,omitempty"`
}

// SubmitReturnShipmentRequest represents request to submit return shipment info
type SubmitReturnShipmentRequest struct {
	ExpressCompany string `json:"express_company" validate:"required"`
	ExpressNo      string `json:"express_no" validate:"required"`
}

// ConfirmReturnReceivedRequest represents request to confirm return received
// Requirements 45.6: Confirm return received and execute refund
type ConfirmReturnReceivedRequest struct {
	Received bool   `json:"received"`
	Remark   string `json:"remark,omitempty"`
}

// ShipExchangeRequest represents request to ship exchange product
// Requirements 45.7: Handle exchange
type ShipExchangeRequest struct {
	ExpressCompany string `json:"express_company" validate:"required"`
	ExpressNo      string `json:"express_no" validate:"required"`
}

// AfterSaleFilter represents filter options for listing after-sales
type AfterSaleFilter struct {
	Status    AfterSaleStatus `json:"status"`
	Type      AfterSaleType   `json:"type"`
	OrderID   string          `json:"order_id"`
	OrderNo   string          `json:"order_no"`
	MemberID  string          `json:"member_id"`
	AfterSaleNo string        `json:"after_sale_no"`
	StartDate string          `json:"start_date"`
	EndDate   string          `json:"end_date"`
	Page      int             `json:"page"`
	PerPage   int             `json:"per_page"`
}

// AfterSaleListResponse represents paginated after-sale list
type AfterSaleListResponse struct {
	Total   int64        `json:"total"`
	Page    int          `json:"page"`
	PerPage int          `json:"per_page"`
	Data    []*AfterSale `json:"data"`
}

// AfterSaleStatistics represents after-sale statistics
// Requirements 45.9: View after-sale statistics
type AfterSaleStatistics struct {
	TotalCount      int64   `json:"total_count"`
	TotalAmount     float64 `json:"total_amount"`
	PendingCount    int64   `json:"pending_count"`
	ProcessingCount int64   `json:"processing_count"`
	CompletedCount  int64   `json:"completed_count"`
	RejectedCount   int64   `json:"rejected_count"`
}

// AfterSaleStatusTransitions defines valid status transitions
var AfterSaleStatusTransitions = map[AfterSaleStatus][]AfterSaleStatus{
	AfterSaleStatusPending:    {AfterSaleStatusProcessing, AfterSaleStatusRejected, AfterSaleStatusCancelled, AfterSaleStatusCompleted},
	AfterSaleStatusProcessing: {AfterSaleStatusWaitReturn, AfterSaleStatusCompleted, AfterSaleStatusRejected},
	AfterSaleStatusWaitReturn: {AfterSaleStatusReturned, AfterSaleStatusCancelled},
	AfterSaleStatusReturned:   {AfterSaleStatusCompleted},
	AfterSaleStatusCompleted:  {},
	AfterSaleStatusRejected:   {},
	AfterSaleStatusCancelled:  {},
}

// CanTransitionTo checks if the after-sale can transition to the target status
func (s AfterSaleStatus) CanTransitionTo(target AfterSaleStatus) bool {
	validTargets, ok := AfterSaleStatusTransitions[s]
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
func (s AfterSaleStatus) GetStatusDisplayName() string {
	switch s {
	case AfterSaleStatusPending:
		return "待处理"
	case AfterSaleStatusProcessing:
		return "处理中"
	case AfterSaleStatusWaitReturn:
		return "待退货"
	case AfterSaleStatusReturned:
		return "已退货"
	case AfterSaleStatusCompleted:
		return "已完成"
	case AfterSaleStatusRejected:
		return "已拒绝"
	case AfterSaleStatusCancelled:
		return "已取消"
	default:
		return string(s)
	}
}

// GetTypeDisplayName returns the display name for a type
func (t AfterSaleType) GetTypeDisplayName() string {
	switch t {
	case AfterSaleTypeRefund:
		return "仅退款"
	case AfterSaleTypeReturn:
		return "退货退款"
	case AfterSaleTypeExchange:
		return "换货"
	default:
		return string(t)
	}
}
