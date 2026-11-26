// Package recordings holds the synthetic example bundled with the demo command.
package recordings

import "embed"

// Demo contains only the synthetic checkout fixture and its container labels.
//
//go:embed checkout-attack.jsonl checkout-attack.jsonl.containers.json
var Demo embed.FS
