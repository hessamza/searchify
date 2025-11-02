package postgres

import (
	"context"
	"errors"
	"searchify/internal/adapters/output/persistence/postgres/models"
	"searchify/internal/domain/user"
	"time"

	"gorm.io/gorm"
)

// UserRepositoryPostgres implements user.Repository using GORM
type UserRepositoryPostgres struct {
	db *gorm.DB
}

// NewUserRepositoryPostgres creates a new PostgreSQL user repository
func NewUserRepositoryPostgres(db *gorm.DB) user.Repository {
	return &UserRepositoryPostgres{db: db}
}

// FetchBatch retrieves a batch of users using keyset pagination
func (r *UserRepositoryPostgres) FetchBatch(
	ctx context.Context,
	afterUpdatedAt time.Time,
	afterID string,
	limit int,
) ([]user.UserRow, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be greater than zero")
	}

	var rows []models.UserRow
	var tx *gorm.DB

	if afterUpdatedAt.Unix() == 0 && afterID == "0" {
		// First batch - no WHERE clause
		tx = r.db.WithContext(ctx).
			Order("updated_at ASC, id ASC").
			Limit(limit).
			Find(&rows)
	} else {
		// Subsequent batches - use keyset pagination
		tx = r.db.WithContext(ctx).
			Where("updated_at > ? OR (updated_at = ? AND id > ?)", afterUpdatedAt, afterUpdatedAt, afterID).
			Order("updated_at ASC, id ASC").
			Limit(limit).
			Find(&rows)
	}

	if tx.Error != nil {
		return nil, tx.Error
	}

	result := make([]user.UserRow, len(rows))
	for i, row := range rows {
		result[i] = user.UserRow{
			ID:        row.ID,
			Email:     row.Email,
			Name:      row.Name,
			Role:      row.Role,
			UpdatedAt: row.UpdatedAt,
		}
	}

	return result, nil
}
