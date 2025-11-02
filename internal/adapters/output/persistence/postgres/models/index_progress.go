package models

import "time"

// IndexJobProgress represents the database model for index checkpoints
type IndexJobProgress struct {
	JobName       string    `gorm:"primaryKey;type:varchar(64)"`
	LastUpdatedAt time.Time `gorm:"not null"`
	LastID        string    `gorm:"type:varchar(64);not null"`
	BatchSize     int       `gorm:"not null;default:5000"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`
}

func (IndexJobProgress) TableName() string {
	return "index_job_progress"
}
