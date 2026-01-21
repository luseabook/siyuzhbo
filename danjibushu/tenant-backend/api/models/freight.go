package models

import "time"

// ChargeType represents the freight charge type
type ChargeType string

const (
	ChargeTypeByPiece  ChargeType = "piece"  // Charge by piece/item
	ChargeTypeByWeight ChargeType = "weight" // Charge by weight
)

// FreightTemplate represents a freight template
// Requirements 40.1: Create freight template with name and charge type
type FreightTemplate struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	ChargeType  ChargeType   `json:"charge_type"` // piece or weight
	IsDefault   bool         `json:"is_default"`
	Sort        int          `json:"sort"`
	Regions     []*FreightRegion `json:"regions,omitempty"`
	FreeRules   []*FreightFreeRule `json:"free_rules,omitempty"`
	NoDelivery  []string     `json:"no_delivery,omitempty"` // Province/city codes that don't support delivery
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// FreightRegion represents regional freight configuration
// Requirements 40.2: Support different prices for different regions
type FreightRegion struct {
	ID              string   `json:"id"`
	TemplateID      string   `json:"template_id"`
	Regions         []string `json:"regions"`          // Province/city codes
	FirstUnit       float64  `json:"first_unit"`       // First piece/weight
	FirstPrice      float64  `json:"first_price"`      // First unit price
	ContinueUnit    float64  `json:"continue_unit"`    // Continue piece/weight
	ContinuePrice   float64  `json:"continue_price"`   // Continue unit price
	CreatedAt       time.Time `json:"created_at"`
}

// FreightFreeRule represents free shipping rule
// Requirements 40.3: Support free shipping conditions
type FreightFreeRule struct {
	ID          string   `json:"id"`
	TemplateID  string   `json:"template_id"`
	Regions     []string `json:"regions"`      // Province/city codes
	FreeType    string   `json:"free_type"`    // "amount" or "quantity"
	FreeValue   float64  `json:"free_value"`   // Amount or quantity threshold
	CreatedAt   time.Time `json:"created_at"`
}

// CreateFreightTemplateRequest represents request to create a freight template
// Requirements 40.1: Create template with name and charge type
type CreateFreightTemplateRequest struct {
	Name        string                    `json:"name" validate:"required"`
	ChargeType  ChargeType                `json:"charge_type" validate:"required"`
	IsDefault   bool                      `json:"is_default"`
	Sort        int                       `json:"sort"`
	Regions     []*CreateFreightRegionItem `json:"regions"`
	FreeRules   []*CreateFreightFreeRuleItem `json:"free_rules"`
	NoDelivery  []string                  `json:"no_delivery"`
}

// CreateFreightRegionItem represents a region item in create request
type CreateFreightRegionItem struct {
	Regions       []string `json:"regions" validate:"required"`
	FirstUnit     float64  `json:"first_unit" validate:"required,gt=0"`
	FirstPrice    float64  `json:"first_price" validate:"required,gte=0"`
	ContinueUnit  float64  `json:"continue_unit"`
	ContinuePrice float64  `json:"continue_price"`
}

// CreateFreightFreeRuleItem represents a free rule item in create request
type CreateFreightFreeRuleItem struct {
	Regions   []string `json:"regions" validate:"required"`
	FreeType  string   `json:"free_type" validate:"required"` // "amount" or "quantity"
	FreeValue float64  `json:"free_value" validate:"required,gt=0"`
}

// UpdateFreightTemplateRequest represents request to update a freight template
// Requirements 40.5: Update template configuration
type UpdateFreightTemplateRequest struct {
	Name        *string                   `json:"name"`
	ChargeType  *ChargeType               `json:"charge_type"`
	IsDefault   *bool                     `json:"is_default"`
	Sort        *int                      `json:"sort"`
	Regions     []*CreateFreightRegionItem `json:"regions"`
	FreeRules   []*CreateFreightFreeRuleItem `json:"free_rules"`
	NoDelivery  []string                  `json:"no_delivery"`
}

// FreightTemplateFilter represents filter options for listing templates
type FreightTemplateFilter struct {
	Name    string `json:"name"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

// FreightTemplateListResponse represents paginated template list
type FreightTemplateListResponse struct {
	Total   int64              `json:"total"`
	Page    int                `json:"page"`
	PerPage int                `json:"per_page"`
	Data    []*FreightTemplate `json:"data"`
}

// CalculateFreightRequest represents request to calculate freight
// Requirements 40.7: Calculate order freight based on template rules
type CalculateFreightRequest struct {
	TemplateID string  `json:"template_id" validate:"required"`
	Province   string  `json:"province" validate:"required"`
	City       string  `json:"city"`
	Quantity   int     `json:"quantity" validate:"required,gt=0"`
	Weight     float64 `json:"weight"` // Total weight in kg
	Amount     float64 `json:"amount"` // Total amount for free shipping check
}

// CalculateFreightResponse represents freight calculation result
type CalculateFreightResponse struct {
	Freight     float64 `json:"freight"`
	IsFree      bool    `json:"is_free"`
	FreeReason  string  `json:"free_reason,omitempty"`
	CanDeliver  bool    `json:"can_deliver"`
	NoDeliverMsg string `json:"no_deliver_msg,omitempty"`
}

// ExpressCompany represents an express/courier company
// Requirements 41.1: Express company management
type ExpressCompany struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`      // Express company code for tracking API
	Logo      string    `json:"logo,omitempty"`
	IsEnabled bool      `json:"is_enabled"`
	IsDefault bool      `json:"is_default"`
	Sort      int       `json:"sort"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateExpressCompanyRequest represents request to create an express company
type CreateExpressCompanyRequest struct {
	Name      string `json:"name" validate:"required"`
	Code      string `json:"code" validate:"required"`
	Logo      string `json:"logo"`
	IsEnabled bool   `json:"is_enabled"`
	IsDefault bool   `json:"is_default"`
	Sort      int    `json:"sort"`
}

// UpdateExpressCompanyRequest represents request to update an express company
type UpdateExpressCompanyRequest struct {
	Name      *string `json:"name"`
	Code      *string `json:"code"`
	Logo      *string `json:"logo"`
	IsEnabled *bool   `json:"is_enabled"`
	IsDefault *bool   `json:"is_default"`
	Sort      *int    `json:"sort"`
}

// ExpressCompanyFilter represents filter options for listing express companies
type ExpressCompanyFilter struct {
	Name      string `json:"name"`
	IsEnabled *bool  `json:"is_enabled"`
	Page      int    `json:"page"`
	PerPage   int    `json:"per_page"`
}

// ExpressCompanyListResponse represents paginated express company list
type ExpressCompanyListResponse struct {
	Total   int64             `json:"total"`
	Page    int               `json:"page"`
	PerPage int               `json:"per_page"`
	Data    []*ExpressCompany `json:"data"`
}

// UserCalculateFreightRequest represents user-side freight calculation request
// This is used by the miniprogram/h5 to calculate freight based on address and items
type UserCalculateFreightRequest struct {
	AddressID string                       `json:"address_id"` // User address ID (optional, can use province/city directly)
	Province  string                       `json:"province"`   // Province name (used if address_id not provided)
	City      string                       `json:"city"`       // City name (used if address_id not provided)
	Items     []*UserCalculateFreightItem  `json:"items" validate:"required"`
}

// UserCalculateFreightItem represents an item in user freight calculation
type UserCalculateFreightItem struct {
	ProductID string `json:"product_id" validate:"required"`
	Quantity  int    `json:"quantity" validate:"required,gt=0"`
}

// UserCalculateFreightResponse represents user-side freight calculation response
type UserCalculateFreightResponse struct {
	Freight      float64                      `json:"freight"`       // Total freight
	CanDeliver   bool                         `json:"can_deliver"`   // Whether can deliver to this address
	NoDeliverMsg string                       `json:"no_deliver_msg,omitempty"` // Message if cannot deliver
	Details      []*FreightCalculationDetail  `json:"details,omitempty"` // Breakdown by product
}

// FreightCalculationDetail represents freight calculation detail for a product
type FreightCalculationDetail struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Freight     float64 `json:"freight"`
	IsFree      bool    `json:"is_free"`
	FreeReason  string  `json:"free_reason,omitempty"`
}
