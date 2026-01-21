package models

import "time"

// Category represents a product category in the tenant system
type Category struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Icon         string    `json:"icon,omitempty"`
	Sort         int       `json:"sort"`
	ProductCount int       `json:"product_count,omitempty"` // Computed field, not stored
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// CreateCategoryRequest represents request to create a category
// Requirements 8.1: Support setting category name, sort order, and icon
type CreateCategoryRequest struct {
	Name string `json:"name" validate:"required"`
	Icon string `json:"icon"`
	Sort int    `json:"sort"`
}

// UpdateCategoryRequest represents request to update a category
// Requirements 8.2: Support updating category information
type UpdateCategoryRequest struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
	Sort int    `json:"sort"`
}

// UpdateCategorySortRequest represents request to update category sort order
// Requirements 8.4: Support adjusting category display order
type UpdateCategorySortRequest struct {
	Categories []CategorySortItem `json:"categories" validate:"required"`
}

// CategorySortItem represents a single category sort update
type CategorySortItem struct {
	ID   string `json:"id" validate:"required"`
	Sort int    `json:"sort"`
}

// CategoryListResponse represents paginated category list
type CategoryListResponse struct {
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
	Data    []*Category `json:"data"`
}

// CategoryFilter represents filter options for listing categories
type CategoryFilter struct {
	Name    string `json:"name"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}
