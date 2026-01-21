package models

import "time"

// TrafficPool represents the platform's total traffic pool
type TrafficPool struct {
	ID            string    `json:"id"`
	TotalTraffic  float64   `json:"total_traffic"`   // GB
	UsedTraffic   float64   `json:"used_traffic"`    // GB
	AllocatedTraffic float64 `json:"allocated_traffic"` // GB
	UpdatedAt     time.Time `json:"updated_at"`
}

// TrafficAllocation represents traffic allocated to a tenant
type TrafficAllocation struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	Amount     float64   `json:"amount"`     // GB
	Used       float64   `json:"used"`       // GB
	AllocatedAt time.Time `json:"allocated_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// TrafficConsumption represents traffic consumption record
type TrafficConsumption struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	RoomID    string    `json:"room_id"`
	Amount    float64   `json:"amount"`    // GB
	Duration  int       `json:"duration"`  // seconds
	CreatedAt time.Time `json:"created_at"`
}

// TrafficOverview represents traffic overview for admin
type TrafficOverview struct {
	TotalTraffic     float64 `json:"total_traffic"`     // GB
	AllocatedTraffic float64 `json:"allocated_traffic"` // GB
	UnallocatedTraffic float64 `json:"unallocated_traffic"` // GB
	UsedTraffic      float64 `json:"used_traffic"`      // GB
}

// PurchaseTrafficRequest represents request to purchase traffic
type PurchaseTrafficRequest struct {
	Amount float64 `json:"amount" validate:"required,gt=0"` // GB
	Note   string  `json:"note"`
}

// AllocateTrafficRequest represents request to allocate traffic to tenant
type AllocateTrafficRequest struct {
	TenantID string  `json:"tenant_id" validate:"required"`
	Amount   float64 `json:"amount" validate:"required,gt=0"` // GB
}

// AdjustTrafficRequest represents request to adjust tenant traffic
type AdjustTrafficRequest struct {
	TenantID string  `json:"tenant_id" validate:"required"`
	Delta    float64 `json:"delta" validate:"required"` // GB, can be negative
	Reason   string  `json:"reason" validate:"required"`
}

// ConsumeTrafficRequest represents request to record traffic consumption
type ConsumeTrafficRequest struct {
	TenantID string  `json:"tenant_id" validate:"required"`
	RoomID   string  `json:"room_id" validate:"required"`
	Amount   float64 `json:"amount" validate:"required,gt=0"` // GB
	Duration int     `json:"duration" validate:"required,gt=0"` // seconds
}

// ConsumeTrafficResponse represents response after consuming traffic
type ConsumeTrafficResponse struct {
	RemainingTraffic float64 `json:"remaining_traffic"` // GB
	AlertLevel       string  `json:"alert_level,omitempty"` // warning, critical
}

// TrafficAlert represents traffic alert
type TrafficAlert struct {
	TenantID   string  `json:"tenant_id"`
	Level      string  `json:"level"` // warning, critical
	Remaining  float64 `json:"remaining"` // GB
	Threshold  float64 `json:"threshold"` // GB
	Message    string  `json:"message"`
}


// PrepaidBalance represents a tenant's prepaid balance
type PrepaidBalance struct {
	TenantID  string    `json:"tenant_id"`
	Balance   float64   `json:"balance"`    // CNY
	UpdatedAt time.Time `json:"updated_at"`
}

// PrepaidRechargeRequest represents request to recharge or adjust prepaid balance
// Positive amount for recharge, negative amount for deduction
type PrepaidRechargeRequest struct {
	TenantID string  `json:"tenant_id" validate:"required"`
	Amount   float64 `json:"amount" validate:"required,ne=0"` // CNY, positive for recharge, negative for deduction
	Note     string  `json:"note"`
}

// PrepaidRechargeLog represents a prepaid recharge log
type PrepaidRechargeLog struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Amount    float64   `json:"amount"`    // CNY
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// PrepaidBalanceResponse represents prepaid balance response
type PrepaidBalanceResponse struct {
	TenantID   string  `json:"tenant_id"`
	Balance    float64 `json:"balance"`     // CNY
	AlertLevel string  `json:"alert_level,omitempty"` // warning, critical
}

// PrepaidAlert represents prepaid balance alert
type PrepaidAlert struct {
	TenantID  string  `json:"tenant_id"`
	Level     string  `json:"level"` // warning, critical
	Balance   float64 `json:"balance"` // CNY
	Threshold float64 `json:"threshold"` // CNY
	Message   string  `json:"message"`
}

// TrafficPurchaseLog represents a traffic purchase log
type TrafficPurchaseLog struct {
	ID        string    `json:"id"`
	Amount    float64   `json:"amount"` // GB
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// TrafficPurchaseLogListResponse represents paginated traffic purchase logs
type TrafficPurchaseLogListResponse struct {
	Total   int                   `json:"total"`
	Page    int                   `json:"page"`
	PerPage int                   `json:"per_page"`
	Data    []*TrafficPurchaseLog `json:"data"`
}
