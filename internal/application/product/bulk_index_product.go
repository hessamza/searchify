package product

import (
	"context"
	"fmt"
	"log"
	"searchify/internal/domain/entity"
	"searchify/internal/domain/product"
	"searchify/internal/ports/output/repository"
	"searchify/internal/ports/output/search"
	"time"
)

// BulkIndexProductUseCase handles bulk indexing of products
type BulkIndexProductUseCase struct {
	searchGateway search.Gateway // Use Gateway to access Deleter
	fetcher       repository.ProductRepository
	checkpoint    repository.CheckpointRepository
	writeAlias    string
	jobName       string
}

// NewBulkIndexProductUseCase creates a new BulkIndexProductUseCase
func NewBulkIndexProductUseCase(
	searchGateway search.Gateway, // Changed to Gateway to access Deleter
	fetcher repository.ProductRepository,
	checkpoint repository.CheckpointRepository,
	writeAlias, jobName string,
) *BulkIndexProductUseCase {
	return &BulkIndexProductUseCase{
		searchGateway: searchGateway,
		fetcher:       fetcher,
		checkpoint:    checkpoint,
		writeAlias:    writeAlias,
		jobName:       jobName,
	}
}

// Run processes all products in batches
func (uc *BulkIndexProductUseCase) Run(ctx context.Context) error {
	log.Printf("Starting bulk indexing of all products in batches of 5000")

	// Delete all existing products from the index before reindexing
	log.Printf("Deleting all existing products from index: %s", uc.writeAlias)
	if err := uc.searchGateway.DeleteAll(ctx, uc.writeAlias, "product"); err != nil {
		return fmt.Errorf("delete all products: %w", err)
	}
	log.Printf("Successfully deleted all existing products from index")

	// Reset checkpoint to start from beginning
	log.Printf("Resetting checkpoint to start from beginning")
	initialTime := time.Unix(0, 0).UTC()
	initialID := "0"
	batchSize := 5000
	if err := uc.checkpoint.Save(ctx, uc.jobName, initialTime, initialID, batchSize); err != nil {
		log.Printf("Warning: failed to reset checkpoint: %v", err)
	}

	// Load checkpoint (should now be at the beginning)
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
			log.Printf("No more products to process. Total processed: %d", totalProcessed)
			break
		}

		// Convert rows to domain entities (Product implements entity.Entity)
		// Channel type is entity.Entity so it works with generic search.BulkIndexer
		docs := make(chan entity.Entity, len(rows))
		go func() {
			defer close(docs)
			for _, row := range rows {
				brand := product.Brand{}
				if row.BrandID != nil {
					brand.ID = *row.BrandID
					brand.Code = row.BrandCode
					brand.TitleFa = row.BrandTitleFa
					brand.TitleEn = row.BrandTitleEn
				}

				createdAt := row.CreatedAt
				if createdAt.IsZero() {
					createdAt = row.UpdatedAt // Use UpdatedAt as fallback if CreatedAt not available
				}

				prod := &product.Product{
					ID:          row.ID,
					Name:        row.Name,
					Description: row.Description,
					Brand:       brand,
					UpdatedAt:   row.UpdatedAt,
					CreatedAt:   createdAt,
				}
				docs <- prod // Product implements entity.Entity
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

	log.Printf("Successfully indexed %d products to search engine", totalProcessed)
	return nil
}
