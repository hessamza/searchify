package product

import (
	"searchify/internal/domain/entity"
	"time"
)

// Product represents the product domain entity (aggregate root)
type Product struct {
	ID          string
	Name        string
	Description string
	Brand       Brand
	UpdatedAt   time.Time
	CreatedAt   time.Time
}

// Brand represents a brand value object
type Brand struct {
	ID      uint
	Code    string
	TitleFa string
	TitleEn string
}

// GetID returns the unique identifier of the product
func (p *Product) GetID() string {
	return p.ID
}

// GetType returns the type of the product
func (p *Product) GetType() string {
	return string(entity.TypeProduct)
}

// GetCreatedAt returns the creation time of the product
func (p *Product) GetCreatedAt() time.Time {
	return p.CreatedAt
}

// GetUpdatedAt returns the last update time of the product
func (p *Product) GetUpdatedAt() time.Time {
	return p.UpdatedAt
}

// ToSearchable converts the product to a map[string]any for indexing in the search engine
func (p *Product) ToSearchable() map[string]any {
	return map[string]any{
		"id":          p.ID,
		"name":        p.Name,
		"description": p.Description,
		"type":        p.GetType(), // Include type field for filtering
		"brand": map[string]any{
			"id":      p.Brand.ID,
			"code":    p.Brand.Code,
			"titleFa": p.Brand.TitleFa,
			"titleEn": p.Brand.TitleEn,
		},
		"updatedAt": p.UpdatedAt,
		"createdAt": p.CreatedAt,
	}
}
