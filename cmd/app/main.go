package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"searchify/internal/infrastructure/config"
	"syscall"
)

func init() {}

func main() {
	log.Println("Starting Searchify indexing service...")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	app, err := Initialize(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}
	defer func() {
		log.Println("Closing database connection...")
		if err := app.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	// Create a context that cancels on interrupt
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Listen for interrupt signals (SIGINT, SIGTERM)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Run server in a goroutine
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- Run(ctx, app)
	}()

	// Wait for signal or server error
	select {
	case sig := <-sigChan:
		log.Printf("Received signal: %v, initiating graceful shutdown...", sig)
		cancel()
		// Wait for server to finish graceful shutdown
		if err := <-serverErr; err != nil && err != http.ErrServerClosed {
			log.Printf("Server shutdown error: %v", err)
		}
	case err := <-serverErr:
		if err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}

	log.Println("Application shutdown complete")
}
