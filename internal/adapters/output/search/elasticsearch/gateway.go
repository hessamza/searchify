package elasticsearch

import (
	"context"
	"searchify/internal/domain/entity"
	"searchify/internal/ports/output/search"
)

// GatewayElasticsearch combines Indexer, BulkIndexer, Searcher, StatsProvider, and Deleter
type GatewayElasticsearch struct {
	indexer       search.Indexer
	bulkIndexer   search.BulkIndexer
	searcher      search.Searcher
	statsProvider search.StatsProvider
	deleter       search.Deleter
}

// Index implements search.Indexer
func (g *GatewayElasticsearch) Index(ctx context.Context, alias string, e entity.Entity) error {
	return g.indexer.Index(ctx, alias, e)
}

// BulkStream implements search.BulkIndexer
func (g *GatewayElasticsearch) BulkStream(ctx context.Context, alias string, docs <-chan entity.Entity) error {
	return g.bulkIndexer.BulkStream(ctx, alias, docs)
}

// Search implements search.Searcher
func (g *GatewayElasticsearch) Search(ctx context.Context, alias string, query string, entityType string, from, size int) (*search.SearchResponse, error) {
	return g.searcher.Search(ctx, alias, query, entityType, from, size)
}

// GetIndexStats implements search.StatsProvider
func (g *GatewayElasticsearch) GetIndexStats(ctx context.Context, alias string) (*search.IndexStats, error) {
	return g.statsProvider.GetIndexStats(ctx, alias)
}

// DeleteAll implements search.Deleter
func (g *GatewayElasticsearch) DeleteAll(ctx context.Context, alias string, entityType string) error {
	return g.deleter.DeleteAll(ctx, alias, entityType)
}

// NewGatewayElasticsearch creates a combined gateway
func NewGatewayElasticsearch(client *Client) search.Gateway {
	return &GatewayElasticsearch{
		indexer:       NewIndexerElasticsearch(client),
		bulkIndexer:   NewBulkIndexerElasticsearch(client),
		searcher:      NewSearcherElasticsearch(client),
		statsProvider: NewStatsElasticsearch(client),
		deleter:       NewDeleterElasticsearch(client),
	}
}

// Ensure GatewayElasticsearch implements search.Gateway
var _ search.Gateway = (*GatewayElasticsearch)(nil)
