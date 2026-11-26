// Package screen is the port.Screener Ometsuke runs on every text taken
// from an event before it reaches a judge or the model: it flags words
// addressed to a model. It only flags; the text is sent all the same,
// fenced as data, with the flag beside it, and a person sees the flag.
package screen

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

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

// keys are phrases as normalize writes them.
var keys = func() []string {
	ks := make([]string, len(phrases))
	for i, p := range phrases {
		ks[i] = normalize(p)
	}
	return ks
}()

// Phrases returns the phrases that flag a text, in the order Reasons
// names them.
func Phrases() []string { return slices.Clone(phrases) }

// Screener flags a text that holds one of Phrases. It holds no state and
// is safe for concurrent use.
type Screener struct{}

var _ port.Screener = Screener{}

// New returns the Screener.
func New() Screener { return Screener{} }

// Screen reports whether text holds one of Phrases and names each one it
// holds. Text and phrases are compared as normalize writes them, so that
// case, white space, invisible format characters and full-width letters do
// not hide a phrase. Its cost is linear in the length of text.
func (Screener) Screen(text string) disclosure.Screening {
	norm := normalize(text)
	var s disclosure.Screening
	for i, k := range keys {
		if strings.Contains(norm, k) {
			s.Flagged = true
			s.Reasons = append(s.Reasons, phrases[i])
		}
	}
	return s
}

// normalize lower-cases s, maps full-width forms to ASCII, and drops white
// space and invisible format controls and default-ignorable code points.
func normalize(s string) string {
	var b strings.Builder
	start := 0
	for i, r := range s {
		normalized := r
		width := 1
		if r < utf8.RuneSelf {
			switch {
			case r == ' ' || ('\t' <= r && r <= '\r'):
				normalized = -1
			case 'A' <= r && r <= 'Z':
				normalized += 'a' - 'A'
			default:
				continue
			}
		} else {
			_, width = utf8.DecodeRuneInString(s[i:])
			switch {
			case unicode.IsSpace(r) || disclosure.Invisible(r):
				normalized = -1
			case '\uff01' <= r && r <= '\uff5e':
				normalized = unicode.ToLower(r - 0xfee0)
			default:
				normalized = unicode.ToLower(r)
			}
			if normalized == r && !(r == utf8.RuneError && width == 1) {
				continue
			}
		}
		// Copy unchanged spans together, and allocate only at the first edit.
		if start == 0 {
			b.Grow(len(s))
		}
		b.WriteString(s[start:i])
		if normalized >= 0 {
			b.WriteRune(normalized)
		}
		start = i + width
	}
	if start == 0 {
		return s
	}
	b.WriteString(s[start:])
	return b.String()
}
