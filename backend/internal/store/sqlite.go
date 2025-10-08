// Package store provides database storage implementations for the Host Diff Tool.
// It includes optimized SQLite operations with prepared statements for performance.
package store

import (
	"database/sql"
	"errors"
	"strings"

	"backend/internal/types"
)

// Public errors that handlers can check for specific error conditions
var (
	ErrConflict = errors.New("duplicate snapshot")
	ErrNotFound = errors.New("not found")
)

// SQLiteStore implements the Store interface using SQLite with prepared statements
// for optimal performance. All SQL queries are prepared once at initialization.
type SQLiteStore struct {
	db               *sql.DB     // Database connection
	insertStmt       *sql.Stmt   // Prepared statement for inserting snapshots
	listHostsStmt    *sql.Stmt   // Prepared statement for listing hosts
	listSnapshotStmt *sql.Stmt   // Prepared statement for listing snapshots by host
	listRawStmt      *sql.Stmt   // Prepared statement for retrieving raw snapshot data
}

// NewSQLiteStore creates a new SQLiteStore with prepared statements for optimal performance.
// All SQL queries are prepared once to avoid parsing overhead on each request.
func NewSQLiteStore(db *sql.DB) *SQLiteStore {
	// Prepare all SQL statements once for reuse
	insertStmt, _ := db.Prepare(`INSERT INTO snapshots (host, timestamp, os, raw_json) VALUES (?, ?, ?, ?)`)
	listHostsStmt, _ := db.Prepare(`SELECT host, COUNT(*), MAX(timestamp) FROM snapshots GROUP BY host ORDER BY host ASC`)
	listSnapshotStmt, _ := db.Prepare(`SELECT id, host, timestamp, COALESCE(os, '') FROM snapshots WHERE host = ? ORDER BY timestamp ASC`)
	listRawStmt, _ := db.Prepare(`SELECT raw_json FROM snapshots WHERE id = ?`)

	return &SQLiteStore{
		db:               db,
		insertStmt:       insertStmt,
		listHostsStmt:    listHostsStmt,
		listSnapshotStmt: listSnapshotStmt,
		listRawStmt:      listRawStmt,
	}
}

// Ping verifies database connectivity for health checks
func (s *SQLiteStore) Ping() error {
	return s.db.Ping()
}

// InsertSnapshotJSON stores a new snapshot in the database.
// It extracts the OS field efficiently without full JSON parsing and normalizes the host.
func (s *SQLiteStore) InsertSnapshotJSON(host, ts string, raw []byte) (int64, error) {
	// Extract OS field using fast string search instead of JSON parsing
	var osValue string
	if start := strings.Index(string(raw), `"os":"`); start != -1 {
		start += 6 // Skip `"os":"`
		if end := strings.Index(string(raw[start:]), `"`); end != -1 {
			osValue = strings.TrimSpace(string(raw[start : start+end]))
		}
	}

	// Normalize host to lowercase for consistent storage and querying
	host = strings.ToLower(strings.TrimSpace(host))

	res, err := s.insertStmt.Exec(host, ts, osValue, raw)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return 0, ErrConflict
		}
		return 0, err
	}

	return res.LastInsertId()
}

// ListHosts returns a summary of all hosts with their snapshot counts and last seen timestamps.
// Results are ordered alphabetically by host for consistent UI display.
func (s *SQLiteStore) ListHosts() ([]types.HostSummary, error) {
	rows, err := s.listHostsStmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]types.HostSummary, 0, 16) // Pre-allocate for typical host count
	for rows.Next() {
		var h types.HostSummary
		if err := rows.Scan(&h.Host, &h.Count, &h.LastSeenRFC3); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// ListSnapshots returns all snapshots for a specific host ordered by timestamp.
// The host parameter is normalized to match storage format.
func (s *SQLiteStore) ListSnapshots(host string) ([]types.SnapshotMeta, error) {
	host = strings.TrimSpace(strings.ToLower(host))

	rows, err := s.listSnapshotStmt.Query(host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []types.SnapshotMeta
	for rows.Next() {
		var m types.SnapshotMeta
		if err := rows.Scan(&m.ID, &m.Host, &m.Timestamp, &m.OS); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

// GetRawSnapshot retrieves the complete raw JSON data for a snapshot by its ID.
// This is used for diff operations that need the full snapshot data.
func (s *SQLiteStore) GetRawSnapshot(id int64) ([]byte, error) {
	var raw string
	err := s.listRawStmt.QueryRow(id).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return []byte(raw), nil
}
