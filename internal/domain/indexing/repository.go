package indexing

import (
	"context"
	"time"
)

// Repository defines the interface for checkpoint persistence
type Repository interface {
	Load(ctx context.Context, job string) (lastUpdatedAt time.Time, lastID string, batchSize int, err error)
	Save(ctx context.Context, job string, lastUpdatedAt time.Time, lastID string, batchSize int) error
}
