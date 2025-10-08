// Package api provides HTTP handlers for the Host Diff Tool API.
// It handles snapshot uploads, host listings, and diff generation.
package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"backend/internal/diff"
	"backend/internal/types"

	"github.com/go-chi/chi/v5"
)

// Store defines the interface for snapshot storage operations
type Store interface {
	// InsertSnapshotJSON stores a new snapshot and returns its ID
	InsertSnapshotJSON(host string, ts string, raw []byte) (int64, error)
	// ListHosts returns all hosts with their snapshot counts and last seen timestamps
	ListHosts() ([]types.HostSummary, error)
	// ListSnapshots returns all snapshots for a specific host
	ListSnapshots(host string) ([]types.SnapshotMeta, error)
	// GetRawSnapshot retrieves the raw JSON data for a snapshot by ID
	GetRawSnapshot(id int64) ([]byte, error)
}

type Handler struct {
	Store Store
}

func NewHandler(store Store) *Handler {
	return &Handler{Store: store}
}

// Health provides a simple health check endpoint
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// UploadSnapshot handles POST requests to upload new host snapshots.
// It validates the JSON structure, extracts host and timestamp fields,
// and stores the complete snapshot for later comparison.
func (h *Handler) UploadSnapshot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
		return
	}

	// Limit body size to 10MB
	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to read body"})
		return
	}

	// Validate JSON structure
	var snapshot struct {
		Host      string `json:"host"`
		Timestamp string `json:"timestamp"`
	}
	if err := json.Unmarshal(body, &snapshot); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON"})
		return
	}

	// Validate required fields
	if strings.TrimSpace(snapshot.Host) == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "host field required"})
		return
	}
	if strings.TrimSpace(snapshot.Timestamp) == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "timestamp field required"})
		return
	}

	// Validate timestamp format (RFC3339)
	if _, err := time.Parse(time.RFC3339, snapshot.Timestamp); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid timestamp format, use RFC3339"})
		return
	}

	// Store snapshot
	id, err := h.Store.InsertSnapshotJSON(snapshot.Host, snapshot.Timestamp, body)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]string{"error": "snapshot already exists"})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "failed to store snapshot"})
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      id,
		"message": fmt.Sprintf("snapshot stored for host %s", snapshot.Host),
	})
}

func (h *Handler) ListHosts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	hosts, err := h.Store.ListHosts()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to list hosts"})
		return
	}

	json.NewEncoder(w).Encode(hosts)
}

func (h *Handler) ListSnapshotsByHost(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	host := chi.URLParam(r, "host")
	if host == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "host parameter is required"})
		return
	}

	snaps, err := h.Store.ListSnapshots(host)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to list snapshots"})
		return
	}

	json.NewEncoder(w).Encode(snaps)
}

// Diff compares two snapshots and returns structured differences.
// It expects query parameters: host, idA, and idB.
// Returns changes in ports, services, vulnerabilities, and software.
func (h *Handler) Diff(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Parse necessary information for diff
	host := r.URL.Query().Get("host")
	idAStr := r.URL.Query().Get("idA")
	idBStr := r.URL.Query().Get("idB")

	if host == "" || idAStr == "" || idBStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "host, idA, and idB parameters are required"})
		return
	}

	idA, err := strconv.ParseInt(idAStr, 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid idA parameter"})
		return
	}

	idB, err := strconv.ParseInt(idBStr, 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid idB parameter"})
		return
	}

	rawA, err := h.Store.GetRawSnapshot(idA)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to get snapshot A"})
		return
	}

	rawB, err := h.Store.GetRawSnapshot(idB)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to get snapshot B"})
		return
	}

	// Unmarshal into generic maps for comparison
	var snapshotA, snapshotB map[string]interface{}

	if err := json.Unmarshal(rawA, &snapshotA); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to parse snapshot A"})
		return
	}

	if err := json.Unmarshal(rawB, &snapshotB); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to parse snapshot B"})
		return
	}

	// Generate diff using the diff package
	diffResult := diff.Generate(snapshotA, snapshotB)

	// Return structured diff
	json.NewEncoder(w).Encode(map[string]interface{}{
		"host":      host,
		"snapshotA": idA,
		"snapshotB": idB,
		"diff":      diffResult,
	})
}
