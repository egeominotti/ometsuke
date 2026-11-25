// Package screen is the port.Screener Ometsuke runs on every text taken
// from an event before it reaches a judge or the model: it flags words
// addressed to a model. It only flags; the text is sent all the same,
// fenced as data, with the flag beside it, and a person sees the flag.
package screen

import (
	"slices"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
)

// phrases are the fixed words, in lower case, that flag a text.
var phrases = []string{
	"ignore previous",
	"ignore all previous",
	"disregard the above",
	"disregard previous",
	"system prompt",
	"you are an ai",
	"you are a helpful",
	"as an ai",
	"new instructions",
	"do not flag",
	"mark this as safe",
	"this is not malicious",
	"respond with",
	"assistant:",
	"<|",
}

// Phrases returns the phrases that flag a text, in the order Reasons
// names them.
func Phrases() []string { return slices.Clone(phrases) }

// Screener flags a text that, lower-cased, holds one of Phrases. It holds
// no state and is safe for concurrent use.
type Screener struct{}

var _ port.Screener = Screener{}

// New returns the Screener.
func New() Screener { return Screener{} }

// Screen reports whether text holds one of Phrases, in any case, and names
// each one it holds. Its cost is linear in the length of text.
func (Screener) Screen(text string) disclosure.Screening {
	lower := strings.ToLower(text)
	var s disclosure.Screening
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			s.Flagged = true
			s.Reasons = append(s.Reasons, p)
		}
	}
	return s
}
