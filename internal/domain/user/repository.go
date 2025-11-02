package user

import (
	"context"
	"time"
)

// UserRow represents a row fetched from the database
// This is a DTO used for data transfer between repository and application
type UserRow struct {
	ID        string
	Email     string
	Name      string
	Role      string
	UpdatedAt time.Time
}

// Repository defines the interface for user persistence
// This is a PORT (output/outbound) that adapters must implement
type Repository interface {
	// FetchBatch retrieves a batch of users using keyset pagination
	// afterUpdatedAt and afterID are used for cursor-based pagination
	FetchBatch(ctx context.Context, afterUpdatedAt time.Time, afterID string, limit int) ([]UserRow, error)
}
