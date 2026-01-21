package models

import "time"

// Brand represents a product brand in the tenant system
// Requirements 42.1, 42.2, 42.3, 42.4
type Brand struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Logo         string    `json:"logo,omitempty"`
	Sort         int       `json:"sort"`
	ProductCount int       `json:"product_count,omitempty"` // Computed field, not stored
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// CreateBrandRequest represents request to create a brand
// Requirements 42.1: Create brand with name, logo, and sort order
type CreateBrandRequest struct {
	Name string `json:"name" validate:"required"`
	Logo string `json:"logo"`
	Sort int    `json:"sort"`
}

// UpdateBrandRequest represents request to update a brand
// Requirements 42.2: Update brand information
type UpdateBrandRequest struct {
	Name string `json:"name"`
	Logo string `json:"logo"`
	Sort int    `json:"sort"`
}

// BrandListResponse represents paginated brand list
type BrandListResponse struct {
	Total   int64    `json:"total"`
	Page    int      `json:"page"`
	PerPage int      `json:"per_page"`
	Data    []*Brand `json:"data"`
}

// BrandFilter represents filter options for listing brands
type BrandFilter struct {
	Name    string `json:"name"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}
