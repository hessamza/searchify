package dto

import "time"

// ProductEvent represents an event for product indexing
type ProductEvent struct {
	ID   string
	Name string
	UpdatedAt time.Time
	CreatedAt time.Time
}
