package models

import "time"

// ProductLabel represents a product label in the tenant system
// Requirements 43.1, 43.2, 43.3, 43.4
type ProductLabel struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Color        string    `json:"color,omitempty"`
	Sort         int       `json:"sort"`
	ProductCount int       `json:"product_count,omitempty"` // Computed field, not stored
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// CreateProductLabelRequest represents request to create a product label
// Requirements 43.1: Create label with name, color, and sort order
type CreateProductLabelRequest struct {
	Name  string `json:"name" validate:"required"`
	Color string `json:"color"`
	Sort  int    `json:"sort"`
}

// UpdateProductLabelRequest represents request to update a product label
// Requirements 43.2: Update label information
type UpdateProductLabelRequest struct {
	Name  string `json:"name"`
	Color string `json:"color"`
	Sort  int    `json:"sort"`
}

// ProductLabelListResponse represents paginated product label list
type ProductLabelListResponse struct {
	Total   int64           `json:"total"`
	Page    int             `json:"page"`
	PerPage int             `json:"per_page"`
	Data    []*ProductLabel `json:"data"`
}

// ProductLabelFilter represents filter options for listing product labels
type ProductLabelFilter struct {
	Name    string `json:"name"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}
