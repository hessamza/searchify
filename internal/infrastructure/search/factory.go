package factory

import (
	"fmt"
	"searchify/internal/adapters/output/search/elasticsearch"
	"searchify/internal/adapters/output/search/opensearch"
	"searchify/internal/ports/output/search"
)

// SearchType represents the type of search engine
type SearchType string

const (
	SearchTypeElasticsearch SearchType = "elasticsearch"
	SearchTypeOpenSearch    SearchType = "opensearch"
)

// SearchFactory creates search engine clients
type SearchFactory struct{}

// NewSearchFactory creates a new search factory
func NewSearchFactory() *SearchFactory {
	return &SearchFactory{}
}

// NewGateway creates a new search gateway based on the search type
func (f *SearchFactory) NewGateway(
	searchType SearchType,
	searchURL, searchUser, searchPass string,
) (search.Gateway, error) {
	switch searchType {
	case SearchTypeElasticsearch:
		return f.NewElasticsearchGateway(searchURL, searchUser, searchPass)
	case SearchTypeOpenSearch:
		return f.NewOpenSearchGateway(searchURL, searchUser, searchPass)
	default:
		return nil, fmt.Errorf("unsupported search engine type: %s (supported types: elasticsearch, opensearch)", searchType)
	}
}

// NewElasticsearchGateway creates a new Elasticsearch gateway
func (f *SearchFactory) NewElasticsearchGateway(
	searchURL, searchUser, searchPass string,
) (search.Gateway, error) {
	client, err := elasticsearch.NewClient(searchURL, searchUser, searchPass)
	if err != nil {
		return nil, fmt.Errorf("create elasticsearch client: %w", err)
	}

	return elasticsearch.NewGatewayElasticsearch(client), nil
}

// NewOpenSearchGateway creates a new OpenSearch gateway
func (f *SearchFactory) NewOpenSearchGateway(
	searchURL, searchUser, searchPass string,
) (search.Gateway, error) {
	client, err := opensearch.NewClient(searchURL, searchUser, searchPass)
	if err != nil {
		return nil, fmt.Errorf("create opensearch client: %w", err)
	}

	return opensearch.NewGatewayOpenSearch(client), nil
}
