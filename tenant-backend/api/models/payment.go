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
	ID             string        `json:"id"`
	OrderID        string        `json:"order_id"`
	OrderNo        string        `json:"order_no"`
	Amount         float64       `json:"amount"`
	OriginalAmount float64       `json:"original_amount,omitempty"` // 原始订单金额
	ActualAmount   float64       `json:"actual_amount,omitempty"`   // 实际支付金额（含随机零头）
	RandomCents    int           `json:"random_cents,omitempty"`    // 随机零头（单位：分）
	PaymentMethod  PaymentMethod `json:"payment_method"`
	Status         PaymentStatus `json:"status"`
	TransactionID  string        `json:"transaction_id,omitempty"` // WeChat transaction ID
	OpenID         string        `json:"open_id,omitempty"`
	PrepayID       string        `json:"prepay_id,omitempty"`
	ErrorMsg       string        `json:"error_msg,omitempty"`
	PaidAt         *time.Time    `json:"paid_at,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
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
// Requirements 4.1, 4.2: Support multi-merchant callback identification
type WechatPaymentNotify struct {
	TransactionID string `json:"transaction_id" xml:"transaction_id"`
	OutTradeNo    string `json:"out_trade_no" xml:"out_trade_no"` // Our order number
	TotalFee      int    `json:"total_fee" xml:"total_fee"`       // Amount in cents
	OpenID        string `json:"openid" xml:"openid"`
	ResultCode    string `json:"result_code" xml:"result_code"`
	ReturnCode    string `json:"return_code" xml:"return_code"`
	TimeEnd       string `json:"time_end" xml:"time_end"`
	MchID         string `json:"mch_id" xml:"mch_id"`       // Merchant ID for multi-merchant identification
	AppID         string `json:"appid" xml:"appid"`         // App ID
	Sign          string `json:"sign" xml:"sign"`           // Signature for verification
	SignType      string `json:"sign_type" xml:"sign_type"` // Signature type (MD5 or HMAC-SHA256)
	NonceStr      string `json:"nonce_str" xml:"nonce_str"` // Random string
}

// WechatPaymentNotifyV3 represents WeChat payment API v3 callback notification
type WechatPaymentNotifyV3 struct {
	ID           string     `json:"id"`
	CreateTime   string     `json:"create_time"`
	ResourceType string     `json:"resource_type"`
	EventType    string     `json:"event_type"`
	Summary      string     `json:"summary"`
	Resource     V3Resource `json:"resource"`
}

// V3Resource represents the encrypted resource in API v3 callback
type V3Resource struct {
	OriginalType   string `json:"original_type"`
	Algorithm      string `json:"algorithm"`
	Ciphertext     string `json:"ciphertext"`
	AssociatedData string `json:"associated_data"`
	Nonce          string `json:"nonce"`
}

// WechatPaymentV3DecryptedResource represents the decrypted payment data
type WechatPaymentV3DecryptedResource struct {
	AppID          string `json:"appid"`
	MchID          string `json:"mchid"`
	OutTradeNo     string `json:"out_trade_no"`
	TransactionID  string `json:"transaction_id"`
	TradeType      string `json:"trade_type"`
	TradeState     string `json:"trade_state"`
	TradeStateDesc string `json:"trade_state_desc"`
	BankType       string `json:"bank_type"`
	Attach         string `json:"attach"`
	SuccessTime    string `json:"success_time"`
	Payer          struct {
		OpenID string `json:"openid"`
	} `json:"payer"`
	Amount struct {
		Total         int    `json:"total"`
		PayerTotal    int    `json:"payer_total"`
		Currency      string `json:"currency"`
		PayerCurrency string `json:"payer_currency"`
	} `json:"amount"`
}

// PaymentCallbackResponse represents response to payment callback
type PaymentCallbackResponse struct {
	ReturnCode string `xml:"return_code"`
	ReturnMsg  string `xml:"return_msg"`
}

// RefundRequest represents a refund request
// Requirements 10.11, 10.12: Process refund
type RefundRequest struct {
	OrderID   string  `json:"order_id" validate:"required"`
	Amount    float64 `json:"amount" validate:"required,gt=0"`
	Reason    string  `json:"reason"`
	IsPartial bool    `json:"is_partial"` // Partial refund
}

// RefundRecord represents a refund record
type RefundRecord struct {
	ID         string        `json:"id"`
	OrderID    string        `json:"order_id"`
	PaymentID  string        `json:"payment_id"`
	Amount     float64       `json:"amount"`
	Reason     string        `json:"reason"`
	Status     PaymentStatus `json:"status"`
	RefundID   string        `json:"refund_id,omitempty"` // WeChat refund ID
	ErrorMsg   string        `json:"error_msg,omitempty"`
	Operator   string        `json:"operator"`
	RefundedAt *time.Time    `json:"refunded_at,omitempty"`
	CreatedAt  time.Time     `json:"created_at"`
}
