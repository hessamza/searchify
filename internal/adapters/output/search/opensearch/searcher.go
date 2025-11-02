package opensearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"searchify/internal/ports/output/search"
)

// SearcherOpenSearch implements search.Searcher for OpenSearch
type SearcherOpenSearch struct {
	client *Client
}

// NewSearcherOpenSearch creates a new OpenSearch searcher
func NewSearcherOpenSearch(client *Client) search.Searcher {
	return &SearcherOpenSearch{client: client}
}

// Search performs a search query
func (s *SearcherOpenSearch) Search(
	ctx context.Context,
	alias string,
	query string,
	entityType string,
	from, size int,
) (*search.SearchResponse, error) {
	// Build OpenSearch query (same as Elasticsearch API)
	esQuery := s.buildQuery(query, entityType)

	// Build request body
	reqBody := map[string]interface{}{
		"from":  from,
		"size":  size,
		"query": esQuery,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal query: %w", err)
	}

	// Perform search request using OpenSearch client (uses Elasticsearch client library)
	res, err := s.client.client.Search(
		s.client.client.Search.WithContext(ctx),
		s.client.client.Search.WithIndex(alias),
		s.client.client.Search.WithBody(bytes.NewReader(bodyBytes)),
		s.client.client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, fmt.Errorf("perform search: %w", err)
	}
	defer func() {
		_ = res.Body.Close()
	}()

	if res.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("search failed with status %d: %s", res.StatusCode, string(bodyBytes))
	}

	// Parse response
	var esResponse struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID     string                 `json:"_id"`
				Score  float64                `json:"_score"`
				Source map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esResponse); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	// Convert to SearchResponse
	results := make([]search.SearchResult, 0, len(esResponse.Hits.Hits))
	for _, hit := range esResponse.Hits.Hits {
		entityTypeFromSource := "product"
		if typeVal, ok := hit.Source["type"].(string); ok {
			entityTypeFromSource = typeVal
		}

		results = append(results, search.SearchResult{
			ID:     hit.ID,
			Type:   entityTypeFromSource,
			Score:  hit.Score,
			Source: hit.Source,
		})
	}

	return &search.SearchResponse{
		Total:   esResponse.Hits.Total.Value,
		Results: results,
	}, nil
}

// buildQuery constructs an OpenSearch query (same as Elasticsearch)
func (s *SearcherOpenSearch) buildQuery(query string, entityType string) map[string]interface{} {
	// Base bool query with must clauses
	boolQuery := map[string]interface{}{
		"must": []map[string]interface{}{},
	}

	// Add entity type filter if specified
	if entityType != "" {
		boolQuery["filter"] = []map[string]interface{}{
			{
				"term": map[string]interface{}{
					"type": entityType,
				},
			},
		}
	}

	// Add name search query
	if query != "" {
		nameQuery := map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":     query,
				"fields":    []string{"name^2", "description"}, // Boost name field
				"type":      "best_fields",
				"fuzziness": "AUTO",
			},
		}
		boolQuery["must"] = append(boolQuery["must"].([]map[string]interface{}), nameQuery)
	} else {
		// If no query, match all
		boolQuery["must"] = append(boolQuery["must"].([]map[string]interface{}), map[string]interface{}{
			"match_all": map[string]interface{}{},
		})
	}

	return map[string]interface{}{
		"bool": boolQuery,
	}
}
