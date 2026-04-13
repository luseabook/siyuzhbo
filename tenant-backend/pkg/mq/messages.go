package mq

import "time"

// OrderPaidMessage 订单支付成功消息
type OrderPaidMessage struct {
	TenantID    string    `json:"tenant_id,omitempty"`
	OrderID     string    `json:"order_id"`
	OrderNo     string    `json:"order_no"`
	MemberID    string    `json:"member_id"`
	TotalAmount float64   `json:"total_amount"`
	PayAmount   float64   `json:"pay_amount"`
	PayChannel  string    `json:"pay_channel"`
	RoomID      string    `json:"room_id,omitempty"`     // 来源直播间
	PromoterID  string    `json:"promoter_id,omitempty"` // 推广员ID
	PaidAt      time.Time `json:"paid_at"`
}

// OrderRefundMessage 订单退款消息
type OrderRefundMessage struct {
	TenantID     string    `json:"tenant_id,omitempty"`
	OrderID      string    `json:"order_id"`
	OrderNo      string    `json:"order_no"`
	RefundID     string    `json:"refund_id"`
	RefundAmount float64   `json:"refund_amount"`
	Reason       string    `json:"reason"`
	RefundAt     time.Time `json:"refund_at"`
}

// CommissionCalcMessage 佣金计算消息
type CommissionCalcMessage struct {
	TenantID    string  `json:"tenant_id,omitempty"`
	OrderID     string  `json:"order_id"`
	OrderNo     string  `json:"order_no"`
	MemberID    string  `json:"member_id"`
	PromoterID  string  `json:"promoter_id"`
	OrderAmount float64 `json:"order_amount"`
}

// CommissionSettleMessage 佣金结算消息
type CommissionSettleMessage struct {
	CommissionID string    `json:"commission_id"`
	PromoterID   string    `json:"promoter_id"`
	Amount       float64   `json:"amount"`
	SettleAt     time.Time `json:"settle_at"`
}

// StockDeductMessage 库存扣减消息
type StockDeductMessage struct {
	TenantID  string `json:"tenant_id,omitempty"`
	ProductID string `json:"product_id"`
	SkuID     string `json:"sku_id,omitempty"`
	Quantity  int    `json:"quantity"`
	OrderID   string `json:"order_id"`
	Type      string `json:"type"` // lock(锁定), confirm(确认扣减)
}

// StockReleaseMessage 库存释放消息
type StockReleaseMessage struct {
	TenantID  string `json:"tenant_id,omitempty"`
	ProductID string `json:"product_id"`
	SkuID     string `json:"sku_id,omitempty"`
	Quantity  int    `json:"quantity"`
	OrderID   string `json:"order_id"`
	Reason    string `json:"reason"` // timeout(超时), cancel(取消), refund(退款)
}

// LiveTrafficMessage 直播流量统计消息
type LiveTrafficMessage struct {
	TenantID     string    `json:"tenant_id,omitempty"`
	RoomID       string    `json:"room_id"`
	GroupID      string    `json:"group_id"`
	TrafficBytes int64     `json:"traffic_bytes"`
	Duration     int       `json:"duration"`
	ViewerCount  int       `json:"viewer_count"`
	RecordedAt   time.Time `json:"recorded_at"`
}

// NotificationMessage 通知消息
type NotificationMessage struct {
	Type      string                 `json:"type"`      // sms, wechat, push
	TargetID  string                 `json:"target_id"` // 用户ID或手机号
	Template  string                 `json:"template"`
	Params    map[string]interface{} `json:"params"`
	CreatedAt time.Time              `json:"created_at"`
}

// PublishOrderPaid 发布订单支付成功消息
func PublishOrderPaid(msg *OrderPaidMessage) error {
	return Publish(ExchangeOrder, "order.paid", msg)
}

// PublishOrderRefund 发布订单退款消息
func PublishOrderRefund(msg *OrderRefundMessage) error {
	return Publish(ExchangeOrder, "order.refund", msg)
}

// PublishCommissionCalc 发布佣金计算消息
func PublishCommissionCalc(msg *CommissionCalcMessage) error {
	return Publish(ExchangeCommission, "commission.calc", msg)
}

// PublishStockDeduct 发布库存扣减消息
func PublishStockDeduct(msg *StockDeductMessage) error {
	return Publish(ExchangeStock, "stock.deduct", msg)
}

// PublishStockRelease 发布库存释放消息
func PublishStockRelease(msg *StockReleaseMessage) error {
	return Publish(ExchangeStock, "stock.release", msg)
}

// PublishLiveTraffic 发布直播流量统计消息
func PublishLiveTraffic(msg *LiveTrafficMessage) error {
	return Publish(ExchangeLive, "live.traffic", msg)
}
