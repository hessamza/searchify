package search

import "context"

// StatsProvider defines the interface for getting search engine statistics
type StatsProvider interface {
	// GetIndexStats returns statistics about an index (document count, etc.)
	GetIndexStats(ctx context.Context, alias string) (*IndexStats, error)
}

// IndexStats represents statistics about a search index
type IndexStats struct {
	DocumentCount int64  `json:"documentCount"`
	IndexName     string `json:"indexName"`
	Alias         string `json:"alias"`
}
