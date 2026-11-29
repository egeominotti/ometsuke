// Package catalog embeds Ometsuke's curated decision graphs for common runtime attacks.
package catalog

import "embed"

// FS holds curated decision graph YAML definitions.
//
//go:embed *.yaml
var FS embed.FS
