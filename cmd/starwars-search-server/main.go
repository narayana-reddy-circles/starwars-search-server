package main

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	_ "modernc.org/sqlite"

	"github.com/narayan/starwars-search-server/internal/api/graphql"
	"github.com/narayan/starwars-search-server/internal/config"
	"github.com/narayan/starwars-search-server/internal/core"
	"github.com/narayan/starwars-search-server/internal/store"
	"github.com/narayan/starwars-search-server/internal/swapi"
	"github.com/narayan/starwars-search-server/pkg/logger"
)

func main() {
	// Load configuration
	cfg := config.Load()
	logger.Info("Starting Star Wars Search Server")
	logger.Info("Server port: %s", cfg.ServerPort)
	logger.Info("Database path: %s", cfg.DBPath)

	// Initialize database
	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		logger.Fatal("Failed to open database: %v", err)
	}
	defer db.Close()

	// Run migrations
	logger.Info("Running database migrations...")
	if err := store.RunMigrations(db, "migrations"); err != nil {
		logger.Fatal("Failed to run migrations: %v", err)
	}
	logger.Info("Migrations completed successfully")

	// Initialize dependencies
	swapiClient := swapi.NewClient()
	repository := store.NewSQLiteRepository(db)
	service := core.NewService(swapiClient, repository)

	// Initialize GraphQL resolver and server
	resolver := graphql.NewResolver(service)
	srv := handler.NewDefaultServer(graphql.NewExecutableSchema(graphql.Config{Resolvers: resolver}))

	// Set up HTTP handlers
	http.Handle("/", playground.Handler("GraphQL Playground", "/graphql"))
	http.Handle("/graphql", srv)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	logger.Info("Server is running at http://localhost%s", addr)
	logger.Info("GraphQL Playground available at http://localhost%s/", addr)
	logger.Info("GraphQL endpoint at http://localhost%s/graphql", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		logger.Fatal("Failed to start server: %v", err)
	}
}

