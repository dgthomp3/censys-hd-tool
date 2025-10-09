// Package db handles database initialization and schema management
package db

import "database/sql"

// InitSchema creates the database schema if it doesn't exist
func InitSchema(db *sql.DB) error {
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