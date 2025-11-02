package dto

// SearchQuery defines search request parameters
type SearchQuery struct {
	Text   string
	From   int
	Size   int
	SortBy string
}

// SearchHit represents a single search result
type SearchHit struct {
	ID     string                 `json:"id"`
	Score  float64                `json:"score"`
	Source map[string]interface{} `json:"source,omitempty"`
}

// SearchResult represents the complete search response
type SearchResult struct {
	Total int64
	Hits  []SearchHit
}
