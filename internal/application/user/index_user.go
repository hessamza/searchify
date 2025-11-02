package user

import (
	"context"
	"searchify/internal/application/user/dto"
	"searchify/internal/domain/user"
	"searchify/internal/ports/output/search"
)

// IndexUserUseCase handles indexing a single user
type IndexUserUseCase struct {
	searchGateway search.Indexer
	writeAlias    string
}

// NewIndexUserUseCase creates a new IndexUserUseCase
func NewIndexUserUseCase(searchGateway search.Indexer, writeAlias string) *IndexUserUseCase {
	return &IndexUserUseCase{
		searchGateway: searchGateway,
		writeAlias:    writeAlias,
	}
}

// Execute indexes a user based on the event
func (uc *IndexUserUseCase) Execute(ctx context.Context, evt dto.UserEvent) error {
	// Convert DTO to domain entity
	usr := user.User{
		ID:        evt.ID,
		Email:     evt.Email,
		Name:      evt.Name,
		Role:      evt.Role,
		UpdatedAt: evt.UpdatedAt,
		CreatedAt: evt.CreatedAt,
	}

	// User implements entity.Entity, so it works with generic search.Indexer
	return uc.searchGateway.Index(ctx, uc.writeAlias, &usr)
}
