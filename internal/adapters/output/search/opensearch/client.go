package opensearch

import (
	esv8 "github.com/elastic/go-elasticsearch/v8"
)

// Client wraps the OpenSearch client
// Note: Using Elasticsearch client as OpenSearch is API-compatible
// For native OpenSearch client, use: github.com/opensearch-project/opensearch-go/v3
type Client struct {
	client *esv8.Client
}

// NewClient creates a new OpenSearch client
// Uses Elasticsearch client library since OpenSearch is API-compatible
func NewClient(searchURL, searchUser, searchPass string) (*Client, error) {
	c, err := esv8.NewClient(esv8.Config{
		Addresses: []string{searchURL},
		Username:  searchUser,
		Password:  searchPass,
	})
	if err != nil {
		return nil, err
	}

	// Optional: ping to verify connection
	if res, err := c.Info(); err == nil {
		_ = res.Body.Close()
	}

	return &Client{client: c}, nil
}
