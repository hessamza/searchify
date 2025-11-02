package repository

import "searchify/internal/domain/user"

// UserRepository is an alias/re-export for clarity in adapters
// It points to the domain's repository interface
type UserRepository = user.Repository
