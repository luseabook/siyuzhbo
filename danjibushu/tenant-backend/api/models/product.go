package models

import "time"

// ProductStatus represents the status of a product
type ProductStatus string

const (
	ProductStatusDraft   ProductStatus = "draft"   // Draft, not visible
	ProductStatusOnline  ProductStatus = "online"  // Online, visible and purchasable
	ProductStatusOffline ProductStatus = "offline" // Offline, not purchasable
	ProductStatusDeleted ProductStatus = "deleted" // Soft deleted
)

// Product represents a product in the tenant system
// Requirements 9.1: Support name, price, stock, images, description, category
type Product struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Description   string        `json:"description,omitempty"`
	MainImage     string        `json:"main_image,omitempty"`
	Images        []string      `json:"images,omitempty"`
	Video         string        `json:"video,omitempty"`
	Price         float64       `json:"price"`
	OriginalPrice float64       `json:"original_price,omitempty"`
	Stock         int           `json:"stock"`
	Sales         int           `json:"sales"`
	VirtualSales  int           `json:"virtual_sales,omitempty"`
	Status        ProductStatus `json:"status"`
	CategoryID    string        `json:"category_id,omitempty"`
	CategoryName  string        `json:"category_name,omitempty"`
	BrandID       string        `json:"brand_id,omitempty"`
	BrandName     string        `json:"brand_name,omitempty"`
	IsVirtual     bool          `json:"is_virtual"`
	VirtualFields []string      `json:"virtual_fields,omitempty"`
	LimitBuy      int           `json:"limit_buy"`
	MinBuy        int           `json:"min_buy"`
	Sort          int           `json:"sort"`
	IsHot         bool          `json:"is_hot"`
	IsNew         bool          `json:"is_new"`
	IsBest        bool          `json:"is_best"`
	IsRecommend   bool          `json:"is_recommend"`
	ShowStock      bool          `json:"show_stock"`
	FreightType    string        `json:"freight_type"`              // "unified" 统一运费, "template" 运费模板
	UnifiedFreight float64       `json:"unified_freight,omitempty"` // 统一运费金额
	FreightTplID   string        `json:"freight_tpl_id,omitempty"`  // 运费模板ID
	SKUs           []*ProductSKU `json:"skus,omitempty"`
	Labels        []string      `json:"labels,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

// ProductSKU represents a product SKU (Stock Keeping Unit)
// Requirements 9.7: Support spec combinations with independent stock and price
type ProductSKU struct {
	ID         string            `json:"id"`
	ProductID  string            `json:"product_id"`
	SKUCode    string            `json:"sku_code,omitempty"`
	SpecValues map[string]string `json:"spec_values,omitempty"`
	Price      float64           `json:"price"`
	Stock      int               `json:"stock"`
	CreatedAt  time.Time         `json:"created_at"`
}

// CreateProductRequest represents request to create a product
// Requirements 9.1: Create product with name, price, stock, images, description, category
type CreateProductRequest struct {
	Name          string                  `json:"name" validate:"required"`
	Description   string                  `json:"description"`
	MainImage     string                  `json:"main_image"`
	Images        []string                `json:"images"`
	Video         string                  `json:"video"`
	Price         float64                 `json:"price" validate:"required,gt=0"`
	OriginalPrice float64                 `json:"original_price"`
	Stock         int                     `json:"stock"`
	CategoryID    string                  `json:"category_id"`
	BrandID       string                  `json:"brand_id"`
	IsVirtual     bool                    `json:"is_virtual"`
	VirtualFields []string                `json:"virtual_fields"`
	LimitBuy      int                     `json:"limit_buy"`
	MinBuy        int                     `json:"min_buy"`
	Sort          int                     `json:"sort"`
	IsHot         bool                    `json:"is_hot"`
	IsNew         bool                    `json:"is_new"`
	IsBest        bool                    `json:"is_best"`
	IsRecommend   bool                    `json:"is_recommend"`
	ShowStock      bool                    `json:"show_stock"`
	FreightType    string                  `json:"freight_type"`    // "unified" 或 "template"
	UnifiedFreight float64                 `json:"unified_freight"` // 统一运费金额
	FreightTplID   string                  `json:"freight_tpl_id"`  // 运费模板ID
	SKUs           []*CreateProductSKUItem `json:"skus"`
	Labels        []string                `json:"labels"`
}

// CreateProductSKUItem represents a SKU item in create product request
type CreateProductSKUItem struct {
	SKUCode    string            `json:"sku_code"`
	SpecValues map[string]string `json:"spec_values"`
	Price      float64           `json:"price" validate:"required,gt=0"`
	Stock      int               `json:"stock"`
}

// UpdateProductRequest represents request to update a product
// Requirements 9.2: Update product information
type UpdateProductRequest struct {
	Name          *string                 `json:"name"`
	Description   *string                 `json:"description"`
	MainImage     *string                 `json:"main_image"`
	Images        []string                `json:"images"`
	Video         *string                 `json:"video"`
	Price         *float64                `json:"price"`
	OriginalPrice *float64                `json:"original_price"`
	Stock         *int                    `json:"stock"`
	CategoryID    *string                 `json:"category_id"`
	BrandID       *string                 `json:"brand_id"`
	IsVirtual     *bool                   `json:"is_virtual"`
	VirtualFields []string                `json:"virtual_fields"`
	LimitBuy      *int                    `json:"limit_buy"`
	MinBuy        *int                    `json:"min_buy"`
	Sort          *int                    `json:"sort"`
	IsHot         *bool                   `json:"is_hot"`
	IsNew         *bool                   `json:"is_new"`
	IsBest        *bool                   `json:"is_best"`
	IsRecommend   *bool                   `json:"is_recommend"`
	ShowStock      *bool                   `json:"show_stock"`
	FreightType    *string                 `json:"freight_type"`    // "unified" 或 "template"
	UnifiedFreight *float64                `json:"unified_freight"` // 统一运费金额
	FreightTplID   *string                 `json:"freight_tpl_id"`  // 运费模板ID
	SKUs           []*UpdateProductSKUItem `json:"skus"`
	Labels        []string                `json:"labels"`
}

// UpdateProductSKUItem represents a SKU item in update product request
type UpdateProductSKUItem struct {
	ID         string            `json:"id"`
	SKUCode    string            `json:"sku_code"`
	SpecValues map[string]string `json:"spec_values"`
	Price      float64           `json:"price"`
	Stock      int               `json:"stock"`
}

// ProductFilter represents filter options for listing products
type ProductFilter struct {
	Name       string        `json:"name"`
	CategoryID string        `json:"category_id"`
	BrandID    string        `json:"brand_id"`
	Status     ProductStatus `json:"status"`
	IsVirtual  *bool         `json:"is_virtual"`
	IsHot      *bool         `json:"is_hot"`
	IsNew      *bool         `json:"is_new"`
	IsBest     *bool         `json:"is_best"`
	MinPrice   *float64      `json:"min_price"`
	MaxPrice   *float64      `json:"max_price"`
	Page       int           `json:"page"`
	PerPage    int           `json:"per_page"`
}

// ProductListResponse represents paginated product list
type ProductListResponse struct {
	Total   int64      `json:"total"`
	Page    int        `json:"page"`
	PerPage int        `json:"per_page"`
	Data    []*Product `json:"data"`
}


// BatchProductStatusRequest represents request to batch update product status
// Requirements 9.14, 9.15, 9.16: Batch online/offline/delete operations
type BatchProductStatusRequest struct {
	ProductIDs []string      `json:"product_ids" validate:"required"`
	Status     ProductStatus `json:"status" validate:"required"`
}

// BatchProductLabelRequest represents request to batch set product labels
// Requirements 9.17: Batch set product labels
type BatchProductLabelRequest struct {
	ProductIDs []string `json:"product_ids" validate:"required"`
	Labels     []string `json:"labels" validate:"required"`
}

// UpdateProductStockRequest represents request to update product stock
// Requirements 9.6, 9.18: Quick stock modification
type UpdateProductStockRequest struct {
	SKUID  string `json:"sku_id"`
	Delta  int    `json:"delta"`  // Positive for increase, negative for decrease
	SetTo  *int   `json:"set_to"` // If provided, set stock to this value
}

// ProductStockResponse represents stock update response
type ProductStockResponse struct {
	ProductID string `json:"product_id"`
	SKUID     string `json:"sku_id,omitempty"`
	Stock     int    `json:"stock"`
}

// GenerateSKUsRequest represents request to generate SKUs from specs
// Requirements 9.7: Generate SKU combinations from specs
type GenerateSKUsRequest struct {
	Specs []ProductSpec `json:"specs" validate:"required"`
	Price float64       `json:"price"`
	Stock int           `json:"stock"`
}

// ProductSpec represents a product specification
type ProductSpec struct {
	Name   string   `json:"name" validate:"required"`
	Values []string `json:"values" validate:"required"`
}

// GenerateSKUsResponse represents generated SKUs
type GenerateSKUsResponse struct {
	SKUs []*ProductSKU `json:"skus"`
}

// ProductRecommendRequest represents request to set product recommendation flags
// Requirements 9.20: Set product as hot/best/new/recommend
type ProductRecommendRequest struct {
	IsHot       *bool `json:"is_hot"`
	IsNew       *bool `json:"is_new"`
	IsBest      *bool `json:"is_best"`
	IsRecommend *bool `json:"is_recommend"`
}

// ProductLimitRequest represents request to set product purchase limits
// Requirements 9.8, 9.22: Set limit buy and min buy quantities
type ProductLimitRequest struct {
	LimitBuy int `json:"limit_buy"` // 0 means no limit
	MinBuy   int `json:"min_buy"`   // Minimum 1
}

// VirtualProductConfig represents virtual product configuration
// Requirements 9.10: Virtual product field configuration
type VirtualProductConfig struct {
	IsVirtual     bool     `json:"is_virtual"`
	VirtualFields []string `json:"virtual_fields"` // Fields user needs to fill
}


// ProductCommissionPolicy represents product-specific commission policy
// Requirements 2.1, 2.2, 2.3: Product independent commission settings
type ProductCommissionPolicy struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	ProductID  string    `json:"product_id"`
	Enabled    bool      `json:"enabled"`
	FirstRate  float64   `json:"first_rate"`  // 一级分佣比例 0-100
	SecondRate float64   `json:"second_rate"` // 二级分佣比例 0-100
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// UpdateCommissionPolicyRequest represents request to update product commission policy
type UpdateCommissionPolicyRequest struct {
	Enabled    bool    `json:"enabled"`
	FirstRate  float64 `json:"first_rate" validate:"min=0,max=100"`
	SecondRate float64 `json:"second_rate" validate:"min=0,max=100"`
}

// CommissionPolicyResponse represents commission policy response
type CommissionPolicyResponse struct {
	ProductID  string  `json:"product_id"`
	Enabled    bool    `json:"enabled"`
	FirstRate  float64 `json:"first_rate"`
	SecondRate float64 `json:"second_rate"`
}

// CopyProductResponse represents response for product copy operation
// Requirements 1.1: Product copy functionality
type CopyProductResponse struct {
	Product *Product `json:"product"`
	Message string   `json:"message"`
}
