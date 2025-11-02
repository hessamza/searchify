package postgres

import (
	"context"
	"errors"
	"searchify/internal/adapters/output/persistence/postgres/models"
	"searchify/internal/domain/product"
	"time"

	"gorm.io/gorm"
)

// ProductRepositoryPostgres implements product.Repository using GORM
type ProductRepositoryPostgres struct {
	db *gorm.DB
}

// NewProductRepositoryPostgres creates a new PostgreSQL product repository
func NewProductRepositoryPostgres(db *gorm.DB) product.Repository {
	return &ProductRepositoryPostgres{db: db}
}

// FetchBatch retrieves a batch of products using keyset pagination with brand join
func (r *ProductRepositoryPostgres) FetchBatch(
	ctx context.Context,
	afterUpdatedAt time.Time,
	afterID string,
	limit int,
) ([]product.ProductRow, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be greater than zero")
	}

	var rows []models.ProductRow
	var tx *gorm.DB

	// Preload brand relationship
	query := r.db.WithContext(ctx).Preload("Brand")

	if afterUpdatedAt.Unix() == 0 && afterID == "0" {
		// First batch - no WHERE clause
		tx = query.
			Order("updated_at ASC, id ASC").
			Limit(limit).
			Find(&rows)
	} else {
		// Subsequent batches - use keyset pagination
		tx = query.
			Where("updated_at > ? OR (updated_at = ? AND id > ?)", afterUpdatedAt, afterUpdatedAt, afterID).
			Order("updated_at ASC, id ASC").
			Limit(limit).
			Find(&rows)
	}

	if tx.Error != nil {
		return nil, tx.Error
	}

	result := make([]product.ProductRow, len(rows))
	for i, row := range rows {
		brandID := (*uint)(nil)
		brandCode := ""
		brandTitleFa := ""
		brandTitleEn := ""
		if row.BrandID != nil {
			brandID = row.BrandID
			brandCode = row.Brand.Code
			brandTitleFa = row.Brand.TitleFa
			brandTitleEn = row.Brand.TitleEn
		}

		result[i] = product.ProductRow{
			ID:           row.ID,
			Name:         row.Name,
			BrandID:      brandID,
			BrandCode:    brandCode,
			BrandTitleFa: brandTitleFa,
			BrandTitleEn: brandTitleEn,
			UpdatedAt:    row.UpdatedAt,
			CreatedAt:    row.CreatedAt,
		}
	}

	return result, nil
}
