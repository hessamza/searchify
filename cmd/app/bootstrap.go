package main

import (
	"context"
	"fmt"
	"searchify/internal/adapters/input/http/gin"
	postgresRepo "searchify/internal/adapters/output/persistence/postgres"
	"searchify/internal/adapters/output/persistence/postgres/models"
	"searchify/internal/application/product"
	"searchify/internal/application/user"
	"searchify/internal/infrastructure/config"
	dbFactory "searchify/internal/infrastructure/database/factory"
	searchFactory "searchify/internal/infrastructure/search"

	"gorm.io/gorm"
)

type App struct {
	ProductHandler *gin.ProductHandler
	UserHandler    *gin.UserHandler
	HTTPServer     *gin.Server
	closeDB        func() error // Function to close database connection
}

func Initialize(cfg *config.Config) (*App, error) {
	ctx := context.Background()

	// Initialize database connection
	dbFactoryInstance := dbFactory.NewDatabaseFactory()
	db, closeFn, err := dbFactoryInstance.NewPostgresConnection(
		ctx,
		cfg.PgDatabase.Host,
		cfg.PgDatabase.Port,
		cfg.PgDatabase.User,
		cfg.PgDatabase.Password,
		cfg.PgDatabase.Name,
		cfg.PgDatabase.SSLMode,
	)
	if err != nil {
		return nil, fmt.Errorf("database connection: %w", err)
	}
	// Don't defer closeFn() here - we need to keep the connection open during app lifetime

	// Run migrations if enabled
	if cfg.App.RunMigrations {
		if err := runMigrations(db); err != nil {
			closeFn() // Close DB on migration error
			return nil, fmt.Errorf("migrations: %w", err)
		}
	}

	// Initialize search gateway
	searchFactoryInstance := searchFactory.NewSearchFactory()

	// Use search type from config (default to elasticsearch if not set)
	searchType := searchFactory.SearchType(cfg.SearchEngine.SearchType)
	if searchType == "" {
		searchType = searchFactory.SearchTypeElasticsearch // Default
	}

	searchGateway, err := searchFactoryInstance.NewGateway(
		searchType,
		cfg.SearchEngine.URL,
		cfg.SearchEngine.User,
		cfg.SearchEngine.Password,
	)
	if err != nil {
		return nil, fmt.Errorf("search gateway: %w", err)
	}

	// Create repositories for products
	productRepo := postgresRepo.NewProductRepositoryPostgres(db)

	// Create repositories for users
	userRepo := postgresRepo.NewUserRepositoryPostgres(db)

	// Shared checkpoint repository
	checkpointRepo := postgresRepo.NewCheckpointRepositoryPostgres(db)

	// Determine read alias (use ReadAlias if set, otherwise fallback to WriteAlias)
	readAlias := cfg.SearchEngine.ReadAlias
	if readAlias == "" {
		readAlias = cfg.SearchEngine.WriteAlias
	}

	// Create product use cases
	indexProductUC := product.NewIndexProductUseCase(searchGateway, cfg.SearchEngine.WriteAlias)
	bulkIndexProductUC := product.NewBulkIndexProductUseCase(
		searchGateway,
		productRepo,
		checkpointRepo,
		cfg.SearchEngine.WriteAlias,
		"product-bulk-job",
	)
	searchProductUC := product.NewSearchProductUseCase(searchGateway, readAlias)
	statsProductUC := product.NewStatsProductUseCase(searchGateway, readAlias)

	// Create user use cases
	indexUserUC := user.NewIndexUserUseCase(searchGateway, cfg.SearchEngine.WriteAlias)
	bulkIndexUserUC := user.NewBulkIndexUserUseCase(
		searchGateway,
		userRepo,
		checkpointRepo,
		cfg.SearchEngine.WriteAlias,
		"user-bulk-job",
	)

	// Create HTTP handlers
	productHandler := gin.NewProductHandler(indexProductUC, bulkIndexProductUC, searchProductUC, statsProductUC)
	userHandler := gin.NewUserHandler(indexUserUC, bulkIndexUserUC)

	// Create HTTP server with both handlers
	httpEngine := gin.BuildEngine(productHandler, userHandler)
	httpServer := gin.NewServer(
		fmt.Sprintf("%s:%d", cfg.ClientRest.IP, cfg.ClientRest.Port),
		httpEngine,
	)

	// Type assert to concrete types for App struct
	productHandlerConcrete := productHandler.(*gin.ProductHandler)
	userHandlerConcrete := userHandler.(*gin.UserHandler)

	return &App{
		ProductHandler: productHandlerConcrete,
		UserHandler:    userHandlerConcrete,
		HTTPServer:     httpServer,
		closeDB:        closeFn, // Store close function for graceful shutdown
	}, nil
}

// Close gracefully closes the database connection
func (a *App) Close() error {
	if a.closeDB != nil {
		return a.closeDB()
	}
	return nil
}

func Run(ctx context.Context, app *App) error {
	return app.HTTPServer.Run(ctx)
}

func runMigrations(db *gorm.DB) error {
	// Run migrations
	if err := db.AutoMigrate(
		&models.IndexJobProgress{},
		&models.BrandRow{},   // Migrate brands table first
		&models.ProductRow{}, // Then products (has foreign key to brands)
		&models.UserRow{},
	); err != nil {
		return fmt.Errorf("auto-migrate: %w", err)
	}

	// Create composite indexes for keyset pagination
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_products_updated_id ON products (updated_at, id);
		CREATE INDEX IF NOT EXISTS idx_products_brand_id ON products (brand_id) WHERE brand_id IS NOT NULL;
	`).Error; err != nil {
		return fmt.Errorf("create products index: %w", err)
	}

	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_users_updated_id ON users (updated_at, id);
	`).Error; err != nil {
		return fmt.Errorf("create users index: %w", err)
	}

	return nil
}
