package search

import "context"

// Deleter defines the interface for deleting documents from search engine
type Deleter interface {
	// DeleteAll deletes all documents matching the entity type from the specified alias
	DeleteAll(ctx context.Context, alias string, entityType string) error
}
