// Package graphs holds the decision graphs built into the binary, one YAML
// file per graph. A file of the same graph in the operator's graphs
// directory replaces the built-in one (see internal/adapter/graphfile).
package graphs

import "embed"

// FS holds the built-in graph files.
//
//go:embed *.yaml
var FS embed.FS
