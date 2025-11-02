package repository

import "searchify/internal/domain/product"

// ProductRepository is an alias/re-export for clarity in adapters
// It points to the domain's repository interface
type ProductRepository = product.Repository
