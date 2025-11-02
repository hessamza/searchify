package opensearch

import (
	"bytes"
	"context"
	"searchify/internal/domain/entity"
	"searchify/internal/ports/output/search"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/elastic/go-elasticsearch/v8/esutil"
)

// BulkIndexerOpenSearch implements search.BulkIndexer using OpenSearch
type BulkIndexerOpenSearch struct {
	client *Client
}

// NewBulkIndexerOpenSearch creates a new OpenSearch bulk indexer
func NewBulkIndexerOpenSearch(client *Client) search.BulkIndexer {
	return &BulkIndexerOpenSearch{client: client}
}

// BulkStream indexes multiple entities from a channel
func (b *BulkIndexerOpenSearch) BulkStream(ctx context.Context, alias string, docs <-chan entity.Entity) error {
	bi, err := esutil.NewBulkIndexer(esutil.BulkIndexerConfig{
		Client:        b.client.client,
		Index:         alias,
		NumWorkers:    8,
		FlushBytes:    5 * 1024 * 1024, // 5MB
		FlushInterval: 2 * time.Second,
	})
	if err != nil {
		return fmt.Errorf("create bulk indexer: %w", err)
	}

	docCount := 0
	for doc := range docs {
		docCount++

		// Use entity's ToSearchable() method
		esDoc := doc.ToSearchable()

		b, err := json.Marshal(esDoc)
		if err != nil {
			return fmt.Errorf("marshal document %d: %w", docCount, err)
		}

		item := esutil.BulkIndexerItem{
			Action: "index",
			Body:   bytes.NewReader(b),
			OnFailure: func(ctx context.Context, it esutil.BulkIndexerItem, res esutil.BulkIndexerResponseItem, err error) {
				if err != nil {
					log.Printf("Bulk item error: %v", err)
					return
				}
				if res.Error.Type != "" {
					log.Printf("Bulk item error: status=%d type=%s reason=%s", res.Status, res.Error.Type, res.Error.Reason)
				}
			},
		}

		if err := bi.Add(ctx, item); err != nil {
			return fmt.Errorf("bulk add document %d: %w", docCount, err)
		}
	}

	if err := bi.Close(ctx); err != nil {
		return fmt.Errorf("close bulk indexer: %w", err)
	}

	stats := bi.Stats()
	if stats.NumFailed > 0 {
		return fmt.Errorf("bulk index failed: %d documents failed", stats.NumFailed)
	}

	log.Printf("Bulk indexed %d documents successfully", stats.NumIndexed)
	return nil
}