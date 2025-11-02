package product

import (
	"context"
	"searchify/internal/ports/output/search"
)

// SearchProductUseCase handles searching products by name
type SearchProductUseCase struct {
	searchGateway search.Searcher
	readAlias     string
}

// NewSearchProductUseCase creates a new SearchProductUseCase
func NewSearchProductUseCase(searchGateway search.Searcher, readAlias string) *SearchProductUseCase {
	return &SearchProductUseCase{
		searchGateway: searchGateway,
		readAlias:     readAlias,
	}
}

// Execute performs a search query for products
func (uc *SearchProductUseCase) Execute(ctx context.Context, query string, from, size int) (*search.SearchResponse, error) {
	// Search for products (entityType = "product")
	return uc.searchGateway.Search(ctx, uc.readAlias, query, "product", from, size)
}
