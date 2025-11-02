package dto

import "time"

// UserEvent represents an event for user indexing
type UserEvent struct {
	ID        string
	Email     string
	Name      string
	Role      string
	UpdatedAt time.Time
	CreatedAt time.Time
}
