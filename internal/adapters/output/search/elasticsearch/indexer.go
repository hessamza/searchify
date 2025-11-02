package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"searchify/internal/domain/entity"
	"searchify/internal/ports/output/search"
)

// IndexerElasticsearch implements search.Indexer using Elasticsearch
type IndexerElasticsearch struct {
	client *Client
}

// NewIndexerElasticsearch creates a new Elasticsearch indexer
func NewIndexerElasticsearch(client *Client) search.Indexer {
	return &IndexerElasticsearch{client: client}
}

// Index indexes a single entity document
func (i *IndexerElasticsearch) Index(ctx context.Context, alias string, e entity.Entity) error {
	// Use entity's ToSearchable() method to convert to document format
	doc := e.ToSearchable()

	b, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal document: %w", err)
	}

	res, err := i.client.client.Index(alias, bytes.NewReader(b), i.client.client.Index.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("elasticsearch index: %w", err)
	}
	defer func() {
		_ = res.Body.Close()
	}()

	if res.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("elasticsearch index error: %s", res.String())
	}

	return nil
}
