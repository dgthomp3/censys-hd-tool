// Package diff provides snapshot comparison functionality for the Host Diff Tool.
// It analyzes changes in ports, services, vulnerabilities, and software between snapshots.
package diff

import (
	"fmt"

	"backend/internal/types"
)

// Generate compares two snapshots and returns structured differences.
// It analyzes changes in ports, services, vulnerabilities, and software versions.
// The input snapshots should be parsed JSON maps from the raw snapshot data.
func Generate(snapshotA, snapshotB map[string]interface{}) types.DiffResult {
	return types.DiffResult{
		Ports:           comparePorts(snapshotA, snapshotB),
		Services:        compareServices(snapshotA, snapshotB),
		Vulnerabilities: compareVulnerabilities(snapshotA, snapshotB),
		Software:        compareSoftware(snapshotA, snapshotB),
	}
}

func comparePorts(a, b map[string]interface{}) types.PortDiff {
	portsA := extractPorts(a)
	portsB := extractPorts(b)

	var added, removed []int

	// Find added ports (in B but not in A)
	for port := range portsB {
		if !portsA[port] {
			added = append(added, port)
		}
	}

	// Find removed ports (in A but not in B)
	for port := range portsA {
		if !portsB[port] {
			removed = append(removed, port)
		}
	}

	return types.PortDiff{Added: added, Removed: removed}
}

func extractPorts(snapshot map[string]interface{}) map[int]bool {
	ports := make(map[int]bool)

	// Look for ports in services array
	if services, ok := snapshot["services"].([]interface{}); ok {
		for _, service := range services {
			if svc, ok := service.(map[string]interface{}); ok {
				if port, ok := svc["port"].(float64); ok {
					ports[int(port)] = true
				}
			}
		}
	}

	return ports
}

func compareServices(a, b map[string]interface{}) types.ServiceDiff {
	servicesA := extractServices(a)
	servicesB := extractServices(b)

	var added, removed, changed []string

	// Find added services
	for name, serviceB := range servicesB {
		if _, exists := servicesA[name]; !exists {
			added = append(added, name)
		} else if servicesA[name] != serviceB {
			changed = append(changed, name)
		}
	}

	// Find removed services
	for name := range servicesA {
		if _, exists := servicesB[name]; !exists {
			removed = append(removed, name)
		}
	}

	return types.ServiceDiff{Added: added, Removed: removed, Changed: changed}
}

func extractServices(snapshot map[string]interface{}) map[string]string {
	services := make(map[string]string)

	if servicesArray, ok := snapshot["services"].([]interface{}); ok {
		for _, service := range servicesArray {
			if svc, ok := service.(map[string]interface{}); ok {
				if name, ok := svc["service_name"].(string); ok {
					version := ""
					if v, ok := svc["version"].(string); ok {
						version = v
					}
					services[name] = version
				}
			}
		}
	}

	return services
}

func compareVulnerabilities(a, b map[string]interface{}) types.VulnDiff {
	vulnsA := extractVulnerabilities(a)
	vulnsB := extractVulnerabilities(b)

	var added, removed []string

	// Find added vulnerabilities
	for vuln := range vulnsB {
		if !vulnsA[vuln] {
			added = append(added, vuln)
		}
	}

	// Find removed vulnerabilities
	for vuln := range vulnsA {
		if !vulnsB[vuln] {
			removed = append(removed, vuln)
		}
	}

	return types.VulnDiff{Added: added, Removed: removed}
}

func extractVulnerabilities(snapshot map[string]interface{}) map[string]bool {
	vulns := make(map[string]bool)

	if vulnArray, ok := snapshot["vulnerabilities"].([]interface{}); ok {
		for _, vuln := range vulnArray {
			if v, ok := vuln.(map[string]interface{}); ok {
				if cve, ok := v["cve"].(string); ok {
					vulns[cve] = true
				}
			}
		}
	}

	return vulns
}

func compareSoftware(a, b map[string]interface{}) types.SoftwareDiff {
	softwareA := extractSoftware(a)
	softwareB := extractSoftware(b)

	var added, removed, changed []string

	// Find added/changed software
	for name, versionB := range softwareB {
		if versionA, exists := softwareA[name]; !exists {
			added = append(added, fmt.Sprintf("%s:%s", name, versionB))
		} else if versionA != versionB {
			changed = append(changed, fmt.Sprintf("%s:%s->%s", name, versionA, versionB))
		}
	}

	// Find removed software
	for name, version := range softwareA {
		if _, exists := softwareB[name]; !exists {
			removed = append(removed, fmt.Sprintf("%s:%s", name, version))
		}
	}

	return types.SoftwareDiff{Added: added, Removed: removed, Changed: changed}
}

func extractSoftware(snapshot map[string]interface{}) map[string]string {
	software := make(map[string]string)

	if softwareArray, ok := snapshot["software"].([]interface{}); ok {
		for _, sw := range softwareArray {
			if s, ok := sw.(map[string]interface{}); ok {
				if name, ok := s["name"].(string); ok {
					version := ""
					if v, ok := s["version"].(string); ok {
						version = v
					}
					software[name] = version
				}
			}
		}
	}

	return software
}