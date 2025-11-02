package elasticsearch

import (
	esv8 "github.com/elastic/go-elasticsearch/v8"
)

// Client wraps the Elasticsearch client
type Client struct {
	client *esv8.Client
}

// NewClient creates a new Elasticsearch client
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
