package disclosure

import (
	"regexp"
	"strings"
)

var modelID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9./:_-]{0,255}$`)

// ModelLabel admits provider model identifiers in logs, provenance and usage reports.
func ModelLabel(name string) string {
	redacted, _ := Redact(name)
	if !modelID.MatchString(name) || strings.Contains(name, "://") || redacted != name {
		return "undisclosed"
	}
	return name
}
