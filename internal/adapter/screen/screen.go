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

// acNode is one state of the ASCII Aho-Corasick automaton over normalized phrases.
type acNode struct {
	next [utf8.RuneSelf]uint16
	out  uint32
}

// matcher is the compiled single-pass Aho-Corasick DFA over phrases.
var matcher = buildMatcher(phrases)

func buildMatcher(ps []string) []acNode {
	nodes := []acNode{{}}
	for idx, p := range ps {
		cur := uint16(0)
		for _, r := range normalize(p) {
			if r >= utf8.RuneSelf {
				panic("screen phrase must normalize to ASCII")
			}
			if nodes[cur].next[r] == 0 {
				nodes[cur].next[r] = uint16(len(nodes))
				nodes = append(nodes, acNode{})
			}
			cur = nodes[cur].next[r]
		}
		nodes[cur].out |= 1 << uint(idx)
	}
	fail := make([]uint16, len(nodes))
	queue := make([]uint16, 0, len(nodes))
	for c := range utf8.RuneSelf {
		if nxt := nodes[0].next[c]; nxt != 0 {
			queue = append(queue, nxt)
		}
	}
	for head := 0; head < len(queue); head++ {
		s := queue[head]
		f := fail[s]
		for c := range utf8.RuneSelf {
			if nxt := nodes[s].next[c]; nxt != 0 {
				fail[nxt] = nodes[f].next[c]
				nodes[nxt].out |= nodes[fail[nxt]].out
				queue = append(queue, nxt)
			} else {
				nodes[s].next[c] = nodes[f].next[c]
			}
		}
	}
	return nodes
}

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
// not hide a phrase. It runs in a single linear pass with zero allocations
// when no phrase matches.
func (Screener) Screen(text string) disclosure.Screening {
	state := uint16(0)
	var matched uint32
	for i := 0; i < len(text); {
		b := text[i]
		if b < utf8.RuneSelf {
			i++
			if b == ' ' || ('\t' <= b && b <= '\r') {
				continue
			}
			if 'A' <= b && b <= 'Z' {
				b += 'a' - 'A'
			}
			state = matcher[state].next[b]
			matched |= matcher[state].out
			continue
		}
		r, width := utf8.DecodeRuneInString(text[i:])
		i += width
		if unicode.IsSpace(r) || disclosure.Invisible(r) {
			continue
		}
		if '\uff01' <= r && r <= '\uff5e' {
			r = unicode.ToLower(r - 0xfee0)
		} else {
			r = unicode.ToLower(r)
		}
		if r < utf8.RuneSelf {
			state = matcher[state].next[r]
			matched |= matcher[state].out
		} else {
			state = 0
		}
	}
	if matched == 0 {
		return disclosure.Screening{}
	}
	s := disclosure.Screening{Flagged: true}
	for i, p := range phrases {
		if matched&(1<<uint(i)) != 0 {
			s.Reasons = append(s.Reasons, p)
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
