package models

import "time"

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"   // Waiting for payment
	OrderStatusPaid      OrderStatus = "paid"      // Paid, waiting for shipment
	OrderStatusShipped   OrderStatus = "shipped"   // Shipped, waiting for receipt
	OrderStatusCompleted OrderStatus = "completed" // Completed
	OrderStatusCancelled OrderStatus = "cancelled" // Cancelled
	OrderStatusRefunding OrderStatus = "refunding" // Refund in progress
	OrderStatusRefunded  OrderStatus = "refunded"  // Refunded
)

// OrderSource represents the source of an order
type OrderSource string

const (
	OrderSourceLive  OrderSource = "live"  // From live room
	OrderSourceShop  OrderSource = "shop"  // From shop
	OrderSourceShare OrderSource = "share" // From share link
)

// Order represents an order in the tenant system
// Requirements 32.1, 32.2, 32.3: Order creation with address and coupon
type Order struct {
	ID               string      `json:"id"`
	OrderNo          string      `json:"order_no"`
	MemberID         string      `json:"member_id"`
	MemberName       string      `json:"member_name,omitempty"`
	MemberPhone      string      `json:"member_phone,omitempty"`
	Status           OrderStatus `json:"status"`
	TotalAmount      float64     `json:"total_amount"`       // Total product amount
	FreightAmount    float64     `json:"freight_amount"`     // Freight fee
	DiscountAmount   float64     `json:"discount_amount"`    // Discount amount
	PaidAmount       float64     `json:"paid_amount"`        // Actual paid amount
	RefundedAmount   float64     `json:"refunded_amount"`    // Refunded amount
	PayMethod        string      `json:"pay_method,omitempty"`
	PayTransactionID string      `json:"pay_transaction_id,omitempty"`
	PaidAt           *time.Time  `json:"paid_at,omitempty"`

	// Receiver info
	ReceiverName    string `json:"receiver_name"`
	ReceiverPhone   string `json:"receiver_phone"`
	ReceiverAddress string `json:"receiver_address"`

	// Shipping info
	ShippedAt      *time.Time `json:"shipped_at,omitempty"`
	ExpressCompany string     `json:"express_company,omitempty"`
	ExpressNo      string     `json:"express_no,omitempty"`

	// Completion
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	// Source tracking
	Source     OrderSource `json:"source"`
	RoomID     string      `json:"room_id,omitempty"`
	PromoterID string      `json:"promoter_id,omitempty"`

	// Remarks
	Remark       string `json:"remark,omitempty"`
	SellerRemark string `json:"seller_remark,omitempty"`

	// Order items
	Items []*OrderItem `json:"items,omitempty"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID          string  `json:"id"`
	OrderID     string  `json:"order_id"`
	ProductID   string  `json:"product_id"`
	SKUID       string  `json:"sku_id,omitempty"`
	ProductName string  `json:"product_name"`
	ProductImg  string  `json:"product_img,omitempty"`
	SKUSpec     string  `json:"sku_spec,omitempty"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	TotalAmount float64 `json:"total_amount"`
	IsVirtual   bool    `json:"is_virtual"`
	CreatedAt   time.Time `json:"created_at"`
}

// OrderStatusLog represents order status change log
// Requirements 10.32: Record order status change history
type OrderStatusLog struct {
	ID        string      `json:"id"`
	OrderID   string      `json:"order_id"`
	FromStatus OrderStatus `json:"from_status"`
	ToStatus  OrderStatus `json:"to_status"`
	Operator  string      `json:"operator,omitempty"`
	Remark    string      `json:"remark,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
}


// CreateOrderRequest represents request to create an order
// Requirements 32.1, 32.2, 32.3: Create order with items, address, and coupon
type CreateOrderRequest struct {
	Items           []*CreateOrderItemRequest `json:"items" validate:"required,min=1"`
	ReceiverName    string                    `json:"receiver_name" validate:"required"`
	ReceiverPhone   string                    `json:"receiver_phone" validate:"required"`
	ReceiverAddress string                    `json:"receiver_address" validate:"required"`
	CouponID        string                    `json:"coupon_id,omitempty"`
	Remark          string                    `json:"remark,omitempty"`
	Source          OrderSource               `json:"source"`
	RoomID          string                    `json:"room_id,omitempty"`
}

// CreateOrderItemRequest represents an item in create order request
type CreateOrderItemRequest struct {
	ProductID string `json:"product_id" validate:"required"`
	SKUID     string `json:"sku_id,omitempty"`
	Quantity  int    `json:"quantity" validate:"required,min=1"`
}

// CreateOrderResponse represents response after creating an order
type CreateOrderResponse struct {
	Order       *Order  `json:"order"`
	PaymentInfo *PaymentInfo `json:"payment_info,omitempty"`
}

// PaymentInfo represents payment information for an order
type PaymentInfo struct {
	OrderID     string  `json:"order_id"`
	OrderNo     string  `json:"order_no"`
	PayAmount   float64 `json:"pay_amount"`
	ExpireTime  int64   `json:"expire_time"` // Unix timestamp
}

// OrderFilter represents filter options for listing orders
// Requirements 10.1, 10.2: Filter and search orders
type OrderFilter struct {
	Status        OrderStatus `json:"status" query:"status"`
	MemberID      string      `json:"member_id" query:"member_id"`
	OrderNo       string      `json:"order_no" query:"order_no"`
	ReceiverName  string      `json:"receiver_name" query:"receiver_name"`
	ReceiverPhone string      `json:"receiver_phone" query:"receiver_phone"`
	MemberName    string      `json:"member_name" query:"member_name"`
	PromoterID    string      `json:"promoter_id" query:"promoter_id"`
	RoomID        string      `json:"room_id" query:"room_id"`
	Source        OrderSource `json:"source" query:"source"`
	StartDate     string      `json:"start_date" query:"start_date"`
	EndDate       string      `json:"end_date" query:"end_date"`
	MinAmount     *float64    `json:"min_amount" query:"min_amount"`
	MaxAmount     *float64    `json:"max_amount" query:"max_amount"`
	ProductName   string      `json:"product_name" query:"product_name"`   // 商品名称筛选
	ProductID     string      `json:"product_id" query:"product_id"`       // 商品ID筛选
	Page          int         `json:"page" query:"page"`
	PerPage       int         `json:"per_page" query:"per_page"`
}

// OrderListResponse represents paginated order list
type OrderListResponse struct {
	Total   int64    `json:"total"`
	Page    int      `json:"page"`
	PerPage int      `json:"per_page"`
	Data    []*Order `json:"data"`
}

// ShipOrderRequest represents request to ship an order
// Requirements 10.4: Ship order with logistics info
type ShipOrderRequest struct {
	ExpressCompany string     `json:"express_company"`
	ExpressNo      string     `json:"express_no"`
	ShipTime       *time.Time `json:"ship_time,omitempty"`
	NoLogistics    bool       `json:"no_logistics"` // Requirements 10.8: Ship without logistics
}

// AddShipmentRequest represents request to add a shipment to an order
// Supports adding multiple packages to a single order
type AddShipmentRequest struct {
	ExpressCompany string `json:"express_company" validate:"required"`
	ExpressNo      string `json:"express_no" validate:"required"`
}

// BatchShipOrderRequest represents request to batch ship orders
// Requirements 10.5: Batch ship orders
type BatchShipOrderRequest struct {
	Orders []BatchShipOrderItem `json:"orders" validate:"required,min=1"`
}

// BatchShipOrderItem represents an item in batch ship request
type BatchShipOrderItem struct {
	OrderID        string `json:"order_id" validate:"required"`
	ExpressCompany string `json:"express_company"`
	ExpressNo      string `json:"express_no"`
}

// SplitShipRequest represents request to split ship an order
// Requirements 10.6: Split order into multiple packages
type SplitShipRequest struct {
	Packages []SplitShipPackage `json:"packages" validate:"required,min=2"`
}

// SplitShipPackage represents a package in split ship request
type SplitShipPackage struct {
	ItemIDs        []string `json:"item_ids" validate:"required,min=1"`
	ExpressCompany string   `json:"express_company"`
	ExpressNo      string   `json:"express_no"`
}

// MergeShipRequest represents request to merge ship orders
// Requirements 10.7: Merge multiple orders into one package
type MergeShipRequest struct {
	OrderIDs       []string `json:"order_ids" validate:"required,min=2"`
	ExpressCompany string   `json:"express_company" validate:"required"`
	ExpressNo      string   `json:"express_no" validate:"required"`
}

// UpdateReceiverRequest represents request to update receiver info
// Requirements 10.10: Update receiver info before shipping
type UpdateReceiverRequest struct {
	ReceiverName    string `json:"receiver_name"`
	ReceiverPhone   string `json:"receiver_phone"`
	ReceiverAddress string `json:"receiver_address"`
}

// UpdateSellerRemarkRequest represents request to update seller remark
// Requirements 10.22: Add seller remark
type UpdateSellerRemarkRequest struct {
	SellerRemark string `json:"seller_remark"`
}

// OrderStatistics represents order statistics by status
// Requirements 10.29: Order count by status
type OrderStatistics struct {
	Pending   int64 `json:"pending"`
	Paid      int64 `json:"paid"`
	Shipped   int64 `json:"shipped"`
	Completed int64 `json:"completed"`
	Cancelled int64 `json:"cancelled"`
	Refunding int64 `json:"refunding"`
	Refunded  int64 `json:"refunded"`
	Total     int64 `json:"total"`
}

// OrderExportFilter represents filter for exporting orders
// Requirements 10.25: Export orders to Excel
type OrderExportFilter struct {
	Status    OrderStatus `json:"status"`
	StartDate string      `json:"start_date"`
	EndDate   string      `json:"end_date"`
	OrderIDs  []string    `json:"order_ids"`
}

// StockLock represents a stock lock for an order
type StockLock struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"order_id"`
	ProductID string    `json:"product_id"`
	SKUID     string    `json:"sku_id,omitempty"`
	Quantity  int       `json:"quantity"`
	Status    string    `json:"status"` // locked, released, consumed
	CreatedAt time.Time `json:"created_at"`
	ExpireAt  time.Time `json:"expire_at"`
}


// OrderShipment represents a shipment for an order (for split shipping)
// Requirements 10.6: Support split shipping
type OrderShipment struct {
	ID             string       `json:"id"`
	OrderID        string       `json:"order_id"`
	ExpressCompany string       `json:"express_company"`
	ExpressNo      string       `json:"express_no"`
	ShippedAt      time.Time    `json:"shipped_at"`
	Items          []string     `json:"items,omitempty"` // Order item IDs
	CreatedAt      time.Time    `json:"created_at"`
}

// ShipmentItem represents an item in a shipment
type ShipmentItem struct {
	ID          string `json:"id"`
	ShipmentID  string `json:"shipment_id"`
	OrderItemID string `json:"order_item_id"`
}


// OrderStatusTransition defines valid status transitions
var OrderStatusTransitions = map[OrderStatus][]OrderStatus{
	OrderStatusPending:   {OrderStatusPaid, OrderStatusCancelled},
	OrderStatusPaid:      {OrderStatusShipped, OrderStatusRefunding, OrderStatusCancelled},
	OrderStatusShipped:   {OrderStatusCompleted, OrderStatusRefunding},
	OrderStatusCompleted: {OrderStatusRefunding},
	OrderStatusRefunding: {OrderStatusRefunded, OrderStatusPaid, OrderStatusShipped, OrderStatusCompleted},
	OrderStatusRefunded:  {},
	OrderStatusCancelled: {},
}

// CanTransitionTo checks if the order can transition to the target status
func (s OrderStatus) CanTransitionTo(target OrderStatus) bool {
	validTargets, ok := OrderStatusTransitions[s]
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
func (s OrderStatus) GetStatusDisplayName() string {
	switch s {
	case OrderStatusPending:
		return "待支付"
	case OrderStatusPaid:
		return "已支付"
	case OrderStatusShipped:
		return "已发货"
	case OrderStatusCompleted:
		return "已完成"
	case OrderStatusCancelled:
		return "已取消"
	case OrderStatusRefunding:
		return "退款中"
	case OrderStatusRefunded:
		return "已退款"
	default:
		return string(s)
	}
}


// OrderExportRow represents a row in the export Excel
// Requirements 10.25: Export orders to Excel
// Requirements 5.1, 5.2, 5.3: Include commission information
type OrderExportRow struct {
	OrderNo         string  `json:"order_no"`
	Status          string  `json:"status"`
	MemberName      string  `json:"member_name"`
	MemberPhone     string  `json:"member_phone"`
	ReceiverName    string  `json:"receiver_name"`
	ReceiverPhone   string  `json:"receiver_phone"`
	ReceiverAddress string  `json:"receiver_address"`
	ProductInfo     string  `json:"product_info"`
	TotalAmount     float64 `json:"total_amount"`
	FreightAmount   float64 `json:"freight_amount"`
	DiscountAmount  float64 `json:"discount_amount"`
	PaidAmount      float64 `json:"paid_amount"`
	PayMethod       string  `json:"pay_method"`
	PaidAt          string  `json:"paid_at"`
	ShippedAt       string  `json:"shipped_at"`
	ExpressCompany  string  `json:"express_company"`
	ExpressNo       string  `json:"express_no"`
	Remark          string  `json:"remark"`
	SellerRemark    string  `json:"seller_remark"`
	CreatedAt       string  `json:"created_at"`
	// Commission fields - Requirements 5.1, 5.2, 5.3
	CommissionType   string  `json:"commission_type"`    // 分佣类型: 系统默认/商品独立
	FirstRate        float64 `json:"first_rate"`         // 一级分佣比例
	SecondRate       float64 `json:"second_rate"`        // 二级分佣比例
	FirstCommission  float64 `json:"first_commission"`   // 一级分佣金额
	SecondCommission float64 `json:"second_commission"`  // 二级分佣金额
}

// OrderPrintData represents data for printing order receipt
// Requirements 10.23, 10.24: Print order receipt and shipping label
type OrderPrintData struct {
	OrderNo         string            `json:"order_no"`
	Status          string            `json:"status"`
	ReceiverName    string            `json:"receiver_name"`
	ReceiverPhone   string            `json:"receiver_phone"`
	ReceiverAddress string            `json:"receiver_address"`
	Items           []*OrderPrintItem `json:"items"`
	TotalAmount     float64           `json:"total_amount"`
	FreightAmount   float64           `json:"freight_amount"`
	DiscountAmount  float64           `json:"discount_amount"`
	PaidAmount      float64           `json:"paid_amount"`
	Remark          string            `json:"remark"`
	CreatedAt       string            `json:"created_at"`
	PrintType       string            `json:"print_type"` // receipt, shipping_label
}

// OrderPrintItem represents an item in print data
type OrderPrintItem struct {
	ProductName string  `json:"product_name"`
	SKUSpec     string  `json:"sku_spec"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	TotalAmount float64 `json:"total_amount"`
}

// BatchPrintRequest represents request to batch print orders
// Requirements 10.33: Batch print orders
type BatchPrintRequest struct {
	OrderIDs  []string `json:"order_ids" validate:"required,min=1"`
	PrintType string   `json:"print_type"` // receipt, shipping_label
}

// PendingShipmentOrder represents an order ready for shipment
// Requirements 10.5: Get orders ready for batch shipment
type PendingShipmentOrder struct {
	ID              string    `json:"id"`
	OrderNo         string    `json:"order_no"`
	ReceiverName    string    `json:"receiver_name"`
	ReceiverPhone   string    `json:"receiver_phone"`
	ReceiverAddress string    `json:"receiver_address"`
	MemberName      string    `json:"member_name"`
	CreatedAt       time.Time `json:"created_at"`
}
