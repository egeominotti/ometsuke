// Package words holds the sentence every view model carries: the server
// writes the words, and the console draws them (contract section 3). Each
// use case's own wording lives in that package's words.go and is built
// from these parts.
package words

import (
	"strconv"
	"strings"
	"time"
)

// The kinds of a part.
const (
	KindText   = "text"
	KindStrong = "strong"
	KindCode   = "code"
	KindTone   = "tone"
	KindAt     = "at"
	KindLink   = "link"
	KindRef    = "ref"
)

// The tones a part, a reading or a row may take.
const (
	Danger  = "danger"
	Warning = "warning"
	Info    = "info"
	Live    = "live"
	Success = "success"
)

// Part is one piece of a sentence; Kind says which fields are set. An at
// part's Text holds "{at}" where the console prints At.
type Part struct {
	Kind string
	Text string
	Tone string    // tone, at
	At   time.Time // at
	To   string    // link: a path of the console the server built
	Code bool      // link drawn in the mono face
	Ref  int       // ref: the number of an evidence row
}

// Sentence is a sentence as parts, in order.
type Sentence []Part

// Text is plain words.
func Text(s string) Part { return Part{Kind: KindText, Text: s} }

// Strong is words in the strong face.
func Strong(s string) Part { return Part{Kind: KindStrong, Text: s} }

// Code is words in the mono face.
func Code(s string) Part { return Part{Kind: KindCode, Text: s} }

// Toned is words in the colour of tone.
func Toned(tone, s string) Part { return Part{Kind: KindTone, Text: s, Tone: tone} }

// At is a phrase that names a time: text holds "{at}" where it goes; tone
// may be empty.
func At(at time.Time, text, tone string) Part {
	return Part{Kind: KindAt, Text: text, Tone: tone, At: at.UTC()}
}

// Link is words that go to a path of the console.
func Link(text, to string, code bool) Part {
	return Part{Kind: KindLink, Text: text, To: to, Code: code}
}

// Ref is a reference to the evidence row n.
func Ref(n int) Part { return Part{Kind: KindRef, Ref: n} }

// Plain returns the words of s joined, an at part's as written, for logs
// and tests.
func (s Sentence) Plain() string {
	var b strings.Builder
	for _, p := range s {
		b.WriteString(p.Text)
	}
	return b.String()
}

// Count prints n with thousands separators: 6,180.
func Count(n uint64) string {
	digits := strconv.FormatUint(n, 10)
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(d)
	}
	return b.String()
}
