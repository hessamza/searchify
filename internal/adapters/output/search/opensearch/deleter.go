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

// DeleterOpenSearch implements search.Deleter for OpenSearch
type DeleterOpenSearch struct {
	client *Client
}

// NewDeleterOpenSearch creates a new OpenSearch deleter
func NewDeleterOpenSearch(client *Client) search.Deleter {
	return &DeleterOpenSearch{client: client}
}

// DeleteAll deletes all documents matching the entity type from the index
func (d *DeleterOpenSearch) DeleteAll(ctx context.Context, alias string, entityType string) error {
	// Build delete by query request (same as Elasticsearch API)
	deleteQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"match_all": map[string]interface{}{},
		},
	}

	// If entityType is specified, add filter
	if entityType != "" {
		deleteQuery["query"] = map[string]interface{}{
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
	}

	bodyBytes, err := json.Marshal(deleteQuery)
	if err != nil {
		return fmt.Errorf("marshal delete query: %w", err)
	}

	// Perform delete by query (uses Elasticsearch client library)
	res, err := d.client.client.DeleteByQuery(
		[]string{alias},
		bytes.NewReader(bodyBytes),
		d.client.client.DeleteByQuery.WithContext(ctx),
		d.client.client.DeleteByQuery.WithRefresh(true),
	)
	if err != nil {
		return fmt.Errorf("delete by query: %w", err)
	}
	defer func() {
		_ = res.Body.Close()
	}()

	if res.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(res.Body)
		return fmt.Errorf("delete failed with status %d: %s", res.StatusCode, string(bodyBytes))
	}

	// Parse response to check if deletion was successful
	var deleteResponse struct {
		Deleted int64 `json:"deleted"`
	}
	if err := json.NewDecoder(res.Body).Decode(&deleteResponse); err != nil {
		// Ignore decode error, deletion might have succeeded
		return nil
	}

	return nil
}
