package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"searchify/internal/ports/output/search"
)

// SearcherElasticsearch implements search.Searcher for Elasticsearch
type SearcherElasticsearch struct {
	client *Client
}

// NewSearcherElasticsearch creates a new Elasticsearch searcher
func NewSearcherElasticsearch(client *Client) search.Searcher {
	return &SearcherElasticsearch{client: client}
}

// Search performs a search query
func (s *SearcherElasticsearch) Search(
	ctx context.Context,
	alias string,
	query string,
	entityType string,
	from, size int,
) (*search.SearchResponse, error) {
	// Build Elasticsearch query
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

	// Perform search request using Elasticsearch client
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

	// Log search query for debugging
	fmt.Printf("[DEBUG] Search query: %s, entityType: %s, from: %d, size: %d\n", query, entityType, from, size)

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

// buildQuery constructs an Elasticsearch query
func (s *SearcherElasticsearch) buildQuery(query string, entityType string) map[string]interface{} {
	// Base bool query with must clauses
	boolQuery := map[string]interface{}{
		"must": []map[string]interface{}{},
	}

	// Add entity type filter if specified
	// Use should clause so it works even if type field doesn't exist (backward compatibility)
	if entityType != "" {
		// Use bool should to make type filter optional - matches docs with type OR docs without type field
		typeFilter := map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					{
						"term": map[string]interface{}{
							"type": entityType,
						},
					},
					{
						"bool": map[string]interface{}{
							"must_not": []map[string]interface{}{
								{
									"exists": map[string]interface{}{
										"field": "type",
									},
								},
							},
						},
					},
				},
				"minimum_should_match": 1,
			},
		}
		boolQuery["filter"] = []map[string]interface{}{typeFilter}
	}

	// Add name search query
	if query != "" {
		// Use multiple strategies for better Persian/Farsi support
		// Wildcard works well for Persian text when analyzer doesn't handle it properly
		nameQuery := map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					// 1. Wildcard query - works best for Persian text (no analysis)
					{
						"wildcard": map[string]interface{}{
							"name": map[string]interface{}{
								"value": "*" + query + "*",
								"boost": 3.0, // Highest boost for wildcard
							},
						},
					},
					// 2. Wildcard on description too
					{
						"wildcard": map[string]interface{}{
							"description": map[string]interface{}{
								"value": "*" + query + "*",
								"boost": 1.0,
							},
						},
					},
					// 3. Query string for flexible matching
					{
						"query_string": map[string]interface{}{
							"query":            "*" + query + "*",
							"fields":           []string{"name^2", "description"},
							"default_operator": "OR",
							"boost":            2.0,
						},
					},
					// 4. Match query with analyzer - fallback
					{
						"match": map[string]interface{}{
							"name": map[string]interface{}{
								"query":     query,
								"boost":     1.5,
								"fuzziness": "AUTO",
								"operator":  "or",
							},
						},
					},
				},
				"minimum_should_match": 1, // At least one should clause must match
			},
		}
		boolQuery["must"] = append(boolQuery["must"].([]map[string]interface{}), nameQuery)
	} else {
		// If no query, match all
		boolQuery["must"] = append(boolQuery["must"].([]map[string]interface{}), map[string]interface{}{
			"match_all": map[string]interface{}{},
		})
	}

	return map[string]any{
		"bool": boolQuery,
	}
}
