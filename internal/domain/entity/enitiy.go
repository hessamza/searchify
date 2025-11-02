package entity

import "time"

type Type string

const (
	TypeProduct Type = "product"
	TypeUser    Type = "user"
)


type Entity interface {
	//GetID returns the unique identifier of the entity
	GetID() string

	//GetType returns the type of the entity
	GetType() string
	
	//GetCreatedAt returns the creation time of the entity

	GetCreatedAt() time.Time

	//GetUpdatedAt returns the last update time of the entity
	GetUpdatedAt() time.Time

	//ToSearchable converts the entity to a map[string]interface{} for indexing in the search engine
	ToSearchable() map[string]any
}
