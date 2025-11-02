package user

import (
	"searchify/internal/domain/entity"
	"time"
)

// User represents the user domain entity (aggregate root)
type User struct {
	ID        string
	Email     string
	Name      string
	Role      string
	UpdatedAt time.Time
	CreatedAt time.Time
}

// GetID returns the unique identifier of the user
func (u *User) GetID() string {
	return u.ID
}

// GetType returns the entity type
func (u *User) GetType() string {
	return string(entity.TypeUser)
}

// GetCreatedAt returns the creation timestamp
func (u *User) GetCreatedAt() time.Time {
	return u.CreatedAt
}

// GetUpdatedAt returns the last update timestamp
func (u *User) GetUpdatedAt() time.Time {
	return u.UpdatedAt
}

// ToSearchable converts the user to a search document
func (u *User) ToSearchable() map[string]any {
	return map[string]any{
		"id":        u.ID,
		"email":     u.Email,
		"name":      u.Name,
		"role":      u.Role,
		"type":      "user",
		"updatedAt": u.UpdatedAt,
		"createdAt": u.CreatedAt,
	}
}
