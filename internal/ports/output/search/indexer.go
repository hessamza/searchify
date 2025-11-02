package search

import (
	"context"
	"searchify/internal/domain/entity"
)

// Indexer defines the interface for search engine indexing operations
type Indexer interface {
	// Index indexes a single product document
	Index(ctx context.Context, alias string, p entity.Entity) error
}

// BulkIndexer defines the interface for bulk indexing operations
type BulkIndexer interface {
	// BulkStream indexes multiple products from a channel
	BulkStream(ctx context.Context, alias string, docs <-chan entity.Entity) error
}

// Gateway combines Indexer, BulkIndexer, Searcher, StatsProvider, and Deleter for implementations that support all operations
type Gateway interface {
	Indexer
	BulkIndexer
	Searcher
	StatsProvider
	Deleter
}
