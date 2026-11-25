package ledger

import (
	"fmt"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Severity ranks how serious an entry is.
type Severity int

// Severity levels, lowest first.
const (
	SeverityLow Severity = iota + 1
	SeverityMedium
	SeverityHigh
	SeverityCritical
)

const severityTagPrefix = "severity:"

var severityNames = map[Severity]string{
	SeverityLow:      "low",
	SeverityMedium:   "medium",
	SeverityHigh:     "high",
	SeverityCritical: "critical",
}

// AllSeverities returns every severity, lowest first.
func AllSeverities() []Severity {
	return []Severity{SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical}
}

// String returns the lowercase name of s.
func (s Severity) String() string {
	if n, ok := severityNames[s]; ok {
		return n
	}
	return fmt.Sprintf("severity(%d)", int(s))
}

// ParseSeverity converts a lowercase name back into a Severity.
func ParseSeverity(name string) (Severity, error) {
	for s, n := range severityNames {
		if n == name {
			return s, nil
		}
	}
	return 0, fmt.Errorf("severity %q: %w", name, errs.ErrInvalid)
}

// Classify returns the severity for an event. The highest severity:<name> tag
// wins; without one, kernel actions that stop or alter the process give High
// and everything else gives Low.
func Classify(tags []string, a Action) Severity {
	var best Severity
	for _, tag := range tags {
		name, ok := strings.CutPrefix(tag, severityTagPrefix)
		if !ok {
			continue
		}
		if s, err := ParseSeverity(name); err == nil && s > best {
			best = s
		}
	}
	if best != 0 {
		return best
	}
	switch a {
	case ActionSigkill, ActionSignal, ActionOverride:
		return SeverityHigh
	}
	return SeverityLow
}
