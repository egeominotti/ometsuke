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
// space and invisible format characters (Unicode Cf: zero-width spaces,
// soft hyphens, joiners, direction marks).
func normalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < utf8.RuneSelf {
			switch {
			case r == ' ' || ('\t' <= r && r <= '\r'):
			case 'A' <= r && r <= 'Z':
				b.WriteByte(byte(r) + 'a' - 'A')
			default:
				b.WriteByte(byte(r))
			}
			continue
		}
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		if '\uff01' <= r && r <= '\uff5e' {
			r -= 0xfee0
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
