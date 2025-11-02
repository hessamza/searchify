package opensearch

import (
	"context"
	"searchify/internal/domain/entity"
	"searchify/internal/ports/output/search"
)

// GatewayOpenSearch combines Indexer, BulkIndexer, Searcher, StatsProvider, and Deleter
type GatewayOpenSearch struct {
	indexer       search.Indexer
	bulkIndexer   search.BulkIndexer
	searcher      search.Searcher
	statsProvider search.StatsProvider
	deleter       search.Deleter
}

// Index implements search.Indexer
func (g *GatewayOpenSearch) Index(ctx context.Context, alias string, e entity.Entity) error {
	return g.indexer.Index(ctx, alias, e)
}

// BulkStream implements search.BulkIndexer
func (g *GatewayOpenSearch) BulkStream(ctx context.Context, alias string, docs <-chan entity.Entity) error {
	return g.bulkIndexer.BulkStream(ctx, alias, docs)
}

// Search implements search.Searcher
func (g *GatewayOpenSearch) Search(ctx context.Context, alias string, query string, entityType string, from, size int) (*search.SearchResponse, error) {
	return g.searcher.Search(ctx, alias, query, entityType, from, size)
}

// GetIndexStats implements search.StatsProvider
func (g *GatewayOpenSearch) GetIndexStats(ctx context.Context, alias string) (*search.IndexStats, error) {
	return g.statsProvider.GetIndexStats(ctx, alias)
}

// DeleteAll implements search.Deleter
func (g *GatewayOpenSearch) DeleteAll(ctx context.Context, alias string, entityType string) error {
	return g.deleter.DeleteAll(ctx, alias, entityType)
}

// NewGatewayOpenSearch creates a combined gateway
func NewGatewayOpenSearch(client *Client) search.Gateway {
	return &GatewayOpenSearch{
		indexer:       NewIndexerOpenSearch(client),
		bulkIndexer:   NewBulkIndexerOpenSearch(client),
		searcher:      NewSearcherOpenSearch(client),
		statsProvider: NewStatsOpenSearch(client),
		deleter:       NewDeleterOpenSearch(client),
	}
}

// Ensure GatewayOpenSearch implements search.Gateway
var _ search.Gateway = (*GatewayOpenSearch)(nil)
