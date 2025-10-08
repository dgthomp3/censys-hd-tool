// Package api provides HTTP routing and middleware configuration for the Host Diff Tool.
package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// NewRouter creates and configures the HTTP router with middleware and routes
func NewRouter(h *Handler) http.Handler {
	r := chi.NewRouter()

	// Add middleware for logging and panic recovery
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second)) // Add request timeout

	// Configure CORS for frontend communication
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"}, // Support both Vite and CRA
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "Authorization"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Health check endpoint
	r.Get("/healthz", h.Health)

	// API routes
	r.Route("/api", func(r chi.Router) {
		// Snapshot management
		r.Post("/snapshots", h.UploadSnapshot)                    // Upload new snapshot
		r.Get("/hosts", h.ListHosts)                              // List all hosts
		r.Get("/hosts/{host}/snapshots", h.ListSnapshotsByHost)   // List snapshots for a host
		r.Get("/diff", h.Diff)                                    // Compare two snapshots
	})

	// Handle 404 errors
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "route not found", http.StatusNotFound)
	})

	return r
}
