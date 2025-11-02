package factory

import (
	"context"
	"searchify/internal/infrastructure/database/postgres"
	"fmt"

	"gorm.io/gorm"
)

// DatabaseFactory creates database connections
type DatabaseFactory struct{}

// NewDatabaseFactory creates a new database factory
func NewDatabaseFactory() *DatabaseFactory {
	return &DatabaseFactory{}
}

// NewPostgresConnection creates a new PostgreSQL connection
func (f *DatabaseFactory) NewPostgresConnection(
	ctx context.Context,
	host string,
	port int,
	user string,
	password string,
	dbname string,
	sslMode string,
) (*gorm.DB, func() error, error) {
	conn, err := postgres.NewConnection(ctx, host, port, user, password, dbname, sslMode)
	if err != nil {
		return nil, nil, fmt.Errorf("create postgres connection: %w", err)
	}

	return conn.DB(), conn.Close, nil
}
