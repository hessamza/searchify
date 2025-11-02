package product

import (
	"context"
	"searchify/internal/application/product/dto"
	"searchify/internal/domain/product"
	"searchify/internal/ports/output/search"
)

// IndexProductUseCase handles indexing a single product
type IndexProductUseCase struct {
	searchGateway search.Indexer
	writeAlias    string
}

// NewIndexProductUseCase creates a new IndexProductUseCase
func NewIndexProductUseCase(searchGateway search.Indexer, writeAlias string) *IndexProductUseCase {
	return &IndexProductUseCase{
		searchGateway: searchGateway,
		writeAlias:    writeAlias,
	}
}

// Execute indexes a product based on the event
func (uc *IndexProductUseCase) Execute(ctx context.Context, evt dto.ProductEvent) error {
	// Convert DTO to domain entity
	prod := product.Product{
		ID:        evt.ID,
		Name:      evt.Name,
		UpdatedAt: evt.UpdatedAt,
		CreatedAt: evt.CreatedAt,
	}

	// Product implements entity.Entity, so it works with generic search.Indexer
	// Use the port interface, not infrastructure
	return uc.searchGateway.Index(ctx, uc.writeAlias, &prod)
}