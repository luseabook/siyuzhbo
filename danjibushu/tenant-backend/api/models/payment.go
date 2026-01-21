package models

import "time"

// PaymentMethod represents payment method types
type PaymentMethod string

const (
	PaymentMethodWechat PaymentMethod = "wechat" // WeChat JSAPI payment
)

// PaymentStatus represents payment status
type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "pending"  // Waiting for payment
	PaymentStatusSuccess  PaymentStatus = "success"  // Payment successful
	PaymentStatusFailed   PaymentStatus = "failed"   // Payment failed
	PaymentStatusRefunded PaymentStatus = "refunded" // Refunded
)

// PaymentRecord represents a payment record
type PaymentRecord struct {
	ID            string        `json:"id"`
	OrderID       string        `json:"order_id"`
	OrderNo       string        `json:"order_no"`
	Amount        float64       `json:"amount"`
	PaymentMethod PaymentMethod `json:"payment_method"`
	Status        PaymentStatus `json:"status"`
	TransactionID string        `json:"transaction_id,omitempty"` // WeChat transaction ID
	OpenID        string        `json:"open_id,omitempty"`
	PrepayID      string        `json:"prepay_id,omitempty"`
	ErrorMsg      string        `json:"error_msg,omitempty"`
	PaidAt        *time.Time    `json:"paid_at,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

// CreatePaymentRequest represents request to create a payment
// Requirements 32.4: Initiate WeChat JSAPI payment
type CreatePaymentRequest struct {
	OrderID string `json:"order_id" validate:"required"`
	OpenID  string `json:"open_id" validate:"required"` // User's WeChat OpenID
}

// WechatJSAPIPaymentResponse represents WeChat JSAPI payment parameters
// Requirements 32.4: Return JSAPI payment parameters
type WechatJSAPIPaymentResponse struct {
	AppID     string `json:"appId"`
	TimeStamp string `json:"timeStamp"`
	NonceStr  string `json:"nonceStr"`
	Package   string `json:"package"`
	SignType  string `json:"signType"`
	PaySign   string `json:"paySign"`
}

// WechatPaymentNotify represents WeChat payment callback notification
// Requirements 32.5: Handle payment callback
type WechatPaymentNotify struct {
	TransactionID string  `json:"transaction_id"`
	OutTradeNo    string  `json:"out_trade_no"` // Our order number
	TotalFee      int     `json:"total_fee"`    // Amount in cents
	OpenID        string  `json:"openid"`
	ResultCode    string  `json:"result_code"`
	ReturnCode    string  `json:"return_code"`
	TimeEnd       string  `json:"time_end"`
}

// PaymentCallbackResponse represents response to payment callback
type PaymentCallbackResponse struct {
	ReturnCode string `xml:"return_code"`
	ReturnMsg  string `xml:"return_msg"`
}

// RefundRequest represents a refund request
// Requirements 10.11, 10.12: Process refund
type RefundRequest struct {
	OrderID     string  `json:"order_id" validate:"required"`
	Amount      float64 `json:"amount" validate:"required,gt=0"`
	Reason      string  `json:"reason"`
	IsPartial   bool    `json:"is_partial"` // Partial refund
}

// RefundRecord represents a refund record
type RefundRecord struct {
	ID            string        `json:"id"`
	OrderID       string        `json:"order_id"`
	PaymentID     string        `json:"payment_id"`
	Amount        float64       `json:"amount"`
	Reason        string        `json:"reason"`
	Status        PaymentStatus `json:"status"`
	RefundID      string        `json:"refund_id,omitempty"` // WeChat refund ID
	ErrorMsg      string        `json:"error_msg,omitempty"`
	Operator      string        `json:"operator"`
	RefundedAt    *time.Time    `json:"refunded_at,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
}
