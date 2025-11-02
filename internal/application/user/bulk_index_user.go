package user

import (
	"context"
	"fmt"
	"log"
	"searchify/internal/domain/entity"
	"searchify/internal/domain/user"
	"searchify/internal/ports/output/repository"
	"searchify/internal/ports/output/search"
)

// BulkIndexUserUseCase handles bulk indexing of users
type BulkIndexUserUseCase struct {
	searchGateway search.BulkIndexer
	fetcher       repository.UserRepository
	checkpoint    repository.CheckpointRepository
	writeAlias    string
	jobName       string
}

// NewBulkIndexUserUseCase creates a new BulkIndexUserUseCase
func NewBulkIndexUserUseCase(
	searchGateway search.BulkIndexer,
	fetcher repository.UserRepository,
	checkpoint repository.CheckpointRepository,
	writeAlias, jobName string,
) *BulkIndexUserUseCase {
	return &BulkIndexUserUseCase{
		searchGateway: searchGateway,
		fetcher:       fetcher,
		checkpoint:    checkpoint,
		writeAlias:    writeAlias,
		jobName:       jobName,
	}
}

// Run processes all users in batches
func (uc *BulkIndexUserUseCase) Run(ctx context.Context) error {
	log.Printf("Starting bulk indexing of all users in batches of 5000")

	// Load checkpoint
	lastTime, lastID, batchSize, err := uc.checkpoint.Load(ctx, uc.jobName)
	if err != nil {
		return fmt.Errorf("load checkpoint: %w", err)
	}

	// Use checkpoint batch size or default
	if batchSize <= 0 {
		batchSize = 5000
	}

	totalProcessed := 0

	for {
		// Fetch batch using domain repository interface
		rows, err := uc.fetcher.FetchBatch(ctx, lastTime, lastID, batchSize)
		if err != nil {
			return fmt.Errorf("fetch batch: %w", err)
		}

		if len(rows) == 0 {
			log.Printf("No more users to process. Total processed: %d", totalProcessed)
			break
		}

		// Convert rows to domain entities (User implements entity.Entity)
		docs := make(chan entity.Entity, len(rows))
		go func() {
			defer close(docs)
			for _, row := range rows {
				usr := &user.User{
					ID:        row.ID,
					Email:     row.Email,
					Name:      row.Name,
					Role:      row.Role,
					UpdatedAt: row.UpdatedAt,
					CreatedAt: row.UpdatedAt, // Use UpdatedAt as fallback if CreatedAt not available
				}
				docs <- usr // User implements entity.Entity
			}
		}()

		// Use the port interface for bulk indexing
		if err := uc.searchGateway.BulkStream(ctx, uc.writeAlias, docs); err != nil {
			return fmt.Errorf("bulk stream: %w", err)
		}

		totalProcessed += len(rows)

		// Update checkpoint
		if len(rows) > 0 {
			lastRow := rows[len(rows)-1]
			lastTime = lastRow.UpdatedAt
			lastID = lastRow.ID

			if err := uc.checkpoint.Save(ctx, uc.jobName, lastTime, lastID, batchSize); err != nil {
				log.Printf("Warning: failed to save checkpoint: %v", err)
			}
		}

		// If we got less than batchSize, we've reached the end
		if len(rows) < batchSize {
			break
		}
	}

	log.Printf("Successfully indexed %d users to search engine", totalProcessed)
	return nil
}
