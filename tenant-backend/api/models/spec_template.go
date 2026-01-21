package models

import "time"

// SpecTemplate represents a product specification template in the tenant system
// Requirements 44.1, 44.2, 44.3, 44.4
type SpecTemplate struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	SpecValues []SpecValue  `json:"spec_values"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// SpecValue represents a specification name and its possible values
type SpecValue struct {
	Name   string   `json:"name"`   // e.g., "Color", "Size"
	Values []string `json:"values"` // e.g., ["Red", "Blue", "Green"]
}

// CreateSpecTemplateRequest represents request to create a spec template
// Requirements 44.1: Create template with spec name and value list
type CreateSpecTemplateRequest struct {
	Name       string      `json:"name" validate:"required"`
	SpecValues []SpecValue `json:"spec_values" validate:"required"`
}

// UpdateSpecTemplateRequest represents request to update a spec template
// Requirements 44.2: Update template information
type UpdateSpecTemplateRequest struct {
	Name       string      `json:"name"`
	SpecValues []SpecValue `json:"spec_values"`
}

// SpecTemplateListResponse represents paginated spec template list
type SpecTemplateListResponse struct {
	Total   int64           `json:"total"`
	Page    int             `json:"page"`
	PerPage int             `json:"per_page"`
	Data    []*SpecTemplate `json:"data"`
}

// SpecTemplateFilter represents filter options for listing spec templates
type SpecTemplateFilter struct {
	Name    string `json:"name"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}
