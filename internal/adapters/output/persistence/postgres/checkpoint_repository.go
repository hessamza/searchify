package postgres

import (
	"context"
	"searchify/internal/adapters/output/persistence/postgres/models"
	"searchify/internal/domain/indexing"
	"errors"
	"time"

	"gorm.io/gorm"
)

// CheckpointRepositoryPostgres implements indexing.Repository using GORM
type CheckpointRepositoryPostgres struct {
	db *gorm.DB
}

// NewCheckpointRepositoryPostgres creates a new PostgreSQL checkpoint repository
func NewCheckpointRepositoryPostgres(db *gorm.DB) indexing.Repository {
	return &CheckpointRepositoryPostgres{db: db}
}

// Load retrieves the checkpoint for a job
func (r *CheckpointRepositoryPostgres) Load(
	ctx context.Context,
	job string,
) (time.Time, string, int, error) {
	var m models.IndexJobProgress
	err := r.db.WithContext(ctx).First(&m, "job_name = ?", job).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Default: start from beginning
		return time.Unix(0, 0).UTC(), "0", 5000, nil
	}
	if err != nil {
		return time.Time{}, "", 0, err
	}
	return m.LastUpdatedAt, m.LastID, m.BatchSize, nil
}

// Save persists the checkpoint for a job
func (r *CheckpointRepositoryPostgres) Save(
	ctx context.Context,
	job string,
	lastUpdatedAt time.Time,
	lastID string,
	batchSize int,
) error {
	m := &models.IndexJobProgress{
		JobName:       job,
		LastUpdatedAt: lastUpdatedAt,
		LastID:        lastID,
		BatchSize:     batchSize,
	}
	return r.db.WithContext(ctx).Save(m).Error
}
