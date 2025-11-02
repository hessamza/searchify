package elasticsearch

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"searchify/internal/ports/output/search"
)

// StatsElasticsearch implements search.StatsProvider for Elasticsearch
type StatsElasticsearch struct {
	client *Client
}

// NewStatsElasticsearch creates a new Elasticsearch stats provider
func NewStatsElasticsearch(client *Client) search.StatsProvider {
	return &StatsElasticsearch{client: client}
}

// GetIndexStats returns statistics about an index
func (s *StatsElasticsearch) GetIndexStats(ctx context.Context, alias string) (*search.IndexStats, error) {
	// Get index stats using Elasticsearch client
	res, err := s.client.client.Count(
		s.client.client.Count.WithContext(ctx),
		s.client.client.Count.WithIndex(alias),
	)
	if err != nil {
		return nil, fmt.Errorf("get index stats: %w", err)
	}
	defer func() {
		_ = res.Body.Close()
	}()

	if res.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(res.Body)
		// If index doesn't exist, return 0 count instead of error
		if res.StatusCode == http.StatusNotFound {
			return &search.IndexStats{
				DocumentCount: 0,
				Alias:         alias,
			}, nil
		}
		return nil, fmt.Errorf("get stats failed with status %d: %s", res.StatusCode, string(bodyBytes))
	}

	// Parse response
	var countResponse struct {
		Count int64 `json:"count"`
	}

	if err := json.NewDecoder(res.Body).Decode(&countResponse); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &search.IndexStats{
		DocumentCount: countResponse.Count,
		Alias:         alias,
	}, nil
}
