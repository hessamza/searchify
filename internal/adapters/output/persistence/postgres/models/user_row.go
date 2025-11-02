package models

import "time"

// UserRow represents the database model for users
type UserRow struct {
	ID        string    `gorm:"primary_key;type:uuid;default:uuid_generate_v4()"`
	Email     string    `gorm:"type:varchar(255);not null;unique"`
	Name      string    `gorm:"type:varchar(255);not null"`
	Role      string    `gorm:"type:varchar(100);not null"`
	UpdatedAt time.Time `gorm:"type:timestamp;not null"`
}

func (UserRow) TableName() string {
	return "users"
}
