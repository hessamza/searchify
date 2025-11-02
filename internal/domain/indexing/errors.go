package indexing

import "errors"

var (
	ErrCheckpointNotFound = errors.New("checkpoint not found")
	ErrInvalidCheckpoint  = errors.New("invalid checkpoint")
)
