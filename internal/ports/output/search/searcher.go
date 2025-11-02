package search

import (
	"context"
)

// SearchResult represents a single search result
type SearchResult struct {
	ID     string         `json:"id"`
	Type   string         `json:"type"`
	Score  float64        `json:"score"`
	Source map[string]any `json:"source"`
}

// SearchResponse represents the response from a search operation
type SearchResponse struct {
	Total   int64          `json:"total"`
	Results []SearchResult `json:"results"`
}

// Searcher defines the interface for search engine query operations
type Searcher interface {
	// Search performs a search query on the specified alias
	Search(ctx context.Context, alias string, query string, entityType string, from, size int) (*SearchResponse, error)
}
