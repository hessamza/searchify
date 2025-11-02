package opensearch

import (
	"bytes"
	"context"
	"searchify/internal/domain/entity"
	"searchify/internal/ports/output/search"
	"encoding/json"
	"fmt"
	"net/http"
)

// IndexerOpenSearch implements search.Indexer using OpenSearch
type IndexerOpenSearch struct {
	client *Client
}

// NewIndexerOpenSearch creates a new OpenSearch indexer
func NewIndexerOpenSearch(client *Client) search.Indexer {
	return &IndexerOpenSearch{client: client}
}

// Index indexes a single entity document
func (i *IndexerOpenSearch) Index(ctx context.Context, alias string, e entity.Entity) error {
	// Use entity's ToSearchable() method to convert to document format
	doc := e.ToSearchable()

	b, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal document: %w", err)
	}

	res, err := i.client.client.Index(alias, bytes.NewReader(b), i.client.client.Index.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("opensearch index: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("opensearch index error: status %d", res.StatusCode)
	}

	return nil
}