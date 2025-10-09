// Package main provides the entry point for the Host Diff Tool backend server.
// It initializes the database, sets up HTTP handlers, and starts the web server.
package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"backend/internal/db"
	api "backend/internal/http"
	"backend/internal/store"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Get configuration from environment variables
	port := getEnv("PORT", "8080")
	dbPath := getEnv("HOSTDIFF_DB", "./hostdiff.db")

	// Initialize SQLite database
	database, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer database.Close()

	// Create database schema if it doesn't exist
	if err := db.InitSchema(database); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	// Initialize store and handlers
	sqliteStore := store.NewSQLiteStore(database)
	handler := api.NewHandler(sqliteStore)
	router := api.NewRouter(handler)

	// Configure HTTP server with timeouts
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Host Diff Tool server listening on port %s", port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

// getEnv retrieves an environment variable or returns a fallback value
func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
