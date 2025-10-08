// Package main provides the entry point for the Host Diff Tool backend server.
// It initializes the database, sets up HTTP handlers, and starts the web server.
package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	api "backend/internal/http"
	"backend/internal/store"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Get configuration from environment variables
	port := getEnv("PORT", "8080")
	dbPath := getEnv("HOSTDIFF_DB", "./hostdiff.db")

	// Initialize SQLite database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Create database schema if it doesn't exist
	if err := initDB(db); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	// Initialize store and handlers
	sqliteStore := store.NewSQLiteStore(db)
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

// initDB creates the database schema if it doesn't exist
func initDB(db *sql.DB) error {
	schema := `
		CREATE TABLE IF NOT EXISTS snapshots (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			host TEXT NOT NULL,
			timestamp TEXT NOT NULL,
			os TEXT,
			raw_json TEXT NOT NULL,
			UNIQUE(host, timestamp)
		);
		CREATE INDEX IF NOT EXISTS idx_snapshots_host ON snapshots(host);
		CREATE INDEX IF NOT EXISTS idx_snapshots_timestamp ON snapshots(timestamp);
	`
	_, err := db.Exec(schema)
	return err
}


