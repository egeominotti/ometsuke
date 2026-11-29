// Package policies embeds Ometsuke's curated, monitor-first TracingPolicy catalog.
// Every policy starts in monitor mode and is unproven until loaded on a Linux kernel.
package policies

import "embed"

// FS holds the curated TracingPolicy YAML files.
//
//go:embed *.yaml
var FS embed.FS
