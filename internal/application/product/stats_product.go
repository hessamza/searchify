package product

import (
	"context"
	"searchify/internal/ports/output/search"
)

// StatsProductUseCase handles getting product index statistics
type StatsProductUseCase struct {
	searchGateway search.StatsProvider
	readAlias     string
}

// NewStatsProductUseCase creates a new StatsProductUseCase
func NewStatsProductUseCase(searchGateway search.StatsProvider, readAlias string) *StatsProductUseCase {
	return &StatsProductUseCase{
		searchGateway: searchGateway,
		readAlias:     readAlias,
	}
}

// Execute gets statistics for the product index
func (uc *StatsProductUseCase) Execute(ctx context.Context) (*search.IndexStats, error) {
	return uc.searchGateway.GetIndexStats(ctx, uc.readAlias)
}
