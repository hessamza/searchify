package models

import "time"

// ProductRow represents the database model for products
type ProductRow struct {
	ID        string    `gorm:"primary_key;type:uuid;default:uuid_generate_v4()"`
	Name      string    `gorm:"type:varchar(255);not null"`
	BrandID   *uint     `gorm:"type:bigint;index"`                // Foreign key to brands table
	Brand     BrandRow  `gorm:"foreignKey:BrandID;references:ID"` // GORM relationship
	UpdatedAt time.Time `gorm:"type:timestamp;not null"`
	CreatedAt time.Time `gorm:"type:timestamp;not null"`
}

func (ProductRow) TableName() string {
	return "products"
}

// BrandRow represents the database model for brands
type BrandRow struct {
	ID      uint   `gorm:"primaryKey;type:bigint"`
	Code    string `gorm:"type:varchar(255);not null"`
	TitleFa string `gorm:"type:varchar(255);not null"`
	TitleEn string `gorm:"type:varchar(255);not null"`
}

func (BrandRow) TableName() string {
	return "brands"
}
