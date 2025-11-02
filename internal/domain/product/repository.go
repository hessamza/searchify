package product

import (
	"context"
	"time"
)

// ProductRow represents a row fetched from the database
// This is a DTO used for data transfer between repository and application
type ProductRow struct {
	ID           string
	Name         string
	Description  string
	BrandID      *uint  // Brand ID (nullable)
	BrandCode    string // Brand code
	BrandTitleFa string // Brand title in Persian
	BrandTitleEn string // Brand title in English
	UpdatedAt    time.Time
	CreatedAt    time.Time
}

// Repository defines the interface for product persistence
// This is a PORT (output/outbound) that adapters must implement
type Repository interface {
	// FetchBatch retrieves a batch of products using keyset pagination
	// afterUpdatedAt and afterID are used for cursor-based pagination
	FetchBatch(ctx context.Context, afterUpdatedAt time.Time, afterID string, limit int) ([]ProductRow, error)
}
