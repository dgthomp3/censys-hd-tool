// Package types defines shared data structures used across the Host Diff Tool.
// It includes API response types and diff result structures.
package types

// HostSummary represents a host with snapshot count and last seen timestamp
type HostSummary struct {
	Host         string `json:"host"`
	Count        int    `json:"count"`
	LastSeenRFC3 string `json:"lastSeen"`
}

// SnapshotMeta represents snapshot metadata
type SnapshotMeta struct {
	ID        int64  `json:"id"`
	Host      string `json:"host"`
	Timestamp string `json:"timestamp"`
	OS        string `json:"os,omitempty"`
}

// DiffResult represents the complete difference between two snapshots
type DiffResult struct {
	Ports           PortDiff     `json:"ports"`
	Services        ServiceDiff  `json:"services"`
	Vulnerabilities VulnDiff     `json:"vulnerabilities"`
	Software        SoftwareDiff `json:"software"`
}

// PortDiff represents changes in open ports
type PortDiff struct {
	Added   []int `json:"added"`
	Removed []int `json:"removed"`
}

// ServiceDiff represents changes in services
type ServiceDiff struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
	Changed []string `json:"changed"`
}

// VulnDiff represents changes in vulnerabilities
type VulnDiff struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
}

// SoftwareDiff represents changes in software versions
type SoftwareDiff struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
	Changed []string `json:"changed"`
}