package indexing

import "time"

// Checkpoint represents the indexing checkpoint state
type Checkpoint struct {
	JobName       string
	LastUpdatedAt time.Time
	LastID        string
	BatchSize     int
}
