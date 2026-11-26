package disclosure

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Limits bound what a Document holds: the characters of one value, the
// entries, and the characters of the whole Text. A field of 0 or less
// takes Default's value.
type Limits struct{ FieldChars, Entries, TotalChars int }

// Default is the limits a judge and the model receive.
var Default = Limits{FieldChars: 512, Entries: 40, TotalChars: 24_000}

// flaggedMark follows a line whose text the screen flagged.
const flaggedMark = " (this entry contains text that addresses a model)"

// headerNote is the note of a header whose host, container or image the
// screen flagged.
const headerNote = "the host, container or image contains text that addresses a model"

// closing is the last line of Text.
const closing = "</ledger_entries>"

// Screening is what a screen found in one text: whether it holds words
// addressed to a model, and which. It only flags; the text is sent as is.
type Screening struct {
	Flagged bool
	Reasons []string
}

// Line is one entry of a Document, numbered from 1. Text is redacted and cut.
type Line struct {
	N        int
	ID       ledger.EntryID
	At       time.Time
	Kind     ledger.Kind
	PID      uint32
	Severity ledger.Severity
	Text     string
	Flagged  bool
}

// Document is what may leave the host about a set of entries: numbered from
// 1, oldest first. Node, Container and Image are redacted, cut and screened
// like a line's text, and HeaderFlagged reports that the screen flagged one
// of them. Redactions counts the secrets replaced in what it holds; Dropped
// counts the entries left out to stay within the limits.
type Document struct {
	Node, Container, Image string
	HeaderFlagged          bool
	Lines                  []Line
	Redactions, Dropped    int
}

// NewDocument builds the document of es, the entries of container c on
// node. It keeps the newest l.Entries entries, oldest first, and drops the
// oldest of those while Text is longer than l.TotalChars. Each value is
// capped, redacted, then cut to l.FieldChars; screen, which may be nil,
// runs on each value's redacted text. The container is named by its name,
// or by its ID when it has none.
func NewDocument(node string, c ledger.Container, es []ledger.Entry, l Limits, screen func(string) Screening) Document {
	l = l.normalized()
	if screen == nil {
		screen = func(string) Screening { return Screening{} }
	}
	name := c.Name
	if name == "" {
		name = string(c.ID)
	}
	var d Document
	for _, f := range []struct {
		dst *string
		src string
	}{{&d.Node, node}, {&d.Container, name}, {&d.Image, c.Image}} {
		v := clean(f.src, l.FieldChars)
		*f.dst = v.text
		d.Redactions += v.redactions
		d.HeaderFlagged = d.HeaderFlagged || screen(v.redacted).Flagged
	}

	es = slices.SortedFunc(slices.Values(es), cmpEntries)
	if over := len(es) - l.Entries; over > 0 {
		d.Dropped, es = over, es[over:]
	}
	lines := make([]Line, len(es))
	redactions := make([]int, len(es))
	for i, e := range es {
		v := clean(EntryText(e), l.FieldChars)
		redactions[i] = v.redactions
		lines[i] = Line{ID: e.ID, At: e.At, Kind: e.Kind, PID: e.Process.PID, Severity: e.Severity, Text: v.text,
			Flagged: screen(v.redacted).Flagged}
	}

	first := fit(d.header(), lines, l.TotalChars)
	d.Dropped += first
	d.Lines = lines[first:]
	for i := range d.Lines {
		d.Lines[i].N = i + 1
		d.Redactions += redactions[first+i]
	}
	return d
}

// fit returns how many of the oldest lines to drop for the text of header
// and the rest, numbered from 1, to hold at most total characters. A
// line's size depends on its number only through the number's digits, so
// each count of dropped lines is measured as it would be numbered.
func fit(header string, lines []Line, total int) int {
	n := len(lines)
	base := make([]int, n+1) // base[i]: the lines from i on, without their numbers
	for i := n - 1; i >= 0; i-- {
		// Numbered 1, a line has one digit, as many characters as its
		// newline: its size without the digit, newline included.
		lines[i].N = 1
		base[i] = base[i+1] + utf8.RuneCountInString(lines[i].render())
	}
	digits := make([]int, n+1) // digits[k]: the digits of the numbers 1 to k
	for k := 1; k <= n; k++ {
		digits[k] = digits[k-1] + len(strconv.Itoa(k))
	}
	fixed := utf8.RuneCountInString(header) + 1 + utf8.RuneCountInString(closing)
	first := 0
	for first < n && fixed+base[first]+digits[n-first] > total {
		first++
	}
	return first
}

func (l Limits) normalized() Limits {
	if l.FieldChars <= 0 {
		l.FieldChars = Default.FieldChars
	}
	if l.Entries <= 0 {
		l.Entries = Default.Entries
	}
	if l.TotalChars <= 0 {
		l.TotalChars = Default.TotalChars
	}
	return l
}

// cmpEntries orders entries oldest first by (At, ID).
func cmpEntries(a, b ledger.Entry) int {
	if c := a.At.Compare(b.At); c != 0 {
		return c
	}
	return strings.Compare(string(a.ID), string(b.ID))
}

// lineText is what a line says of e: the command line for an exec or an
// exit, the hook and its arguments for the others.
// EntryText returns the entry's original display text before disclosure screening.
func EntryText(e ledger.Entry) string {
	head, tail := e.Hook, strings.Join(e.Args, ", ")
	if e.Kind == ledger.KindExec || e.Kind == ledger.KindExit {
		head, tail = e.Process.Binary, e.Process.Args
	}
	if tail == "" {
		return head
	}
	return head + " " + tail
}

func (d Document) header() string {
	h := "<ledger_entries host=" + quote(d.Node) + " container=" + quote(d.Container) + " image=" + quote(d.Image)
	if d.HeaderFlagged {
		h += " note=" + quote(headerNote)
	}
	return h + ">"
}

func (l Line) render() string {
	kind := string(l.Kind)
	if !l.Kind.Valid() {
		kind = quote(kind)
	}
	s := "[" + strconv.Itoa(l.N) + "] " + l.At.UTC().Format("15:04:05.000Z") + " " + kind +
		" pid " + strconv.FormatUint(uint64(l.PID), 10) + " " + quote(l.Text)
	if l.Flagged {
		s += flaggedMark
	}
	return s
}

// Text is the fenced text a judge or the model receives: the opening line,
// one line per entry, and the closing line. Every value that came from an
// event is a JSON string.
func (d Document) Text() string {
	var b strings.Builder
	b.WriteString(d.header())
	b.WriteByte('\n')
	for _, l := range d.Lines {
		b.WriteString(l.render())
		b.WriteByte('\n')
	}
	b.WriteString(closing)
	return b.String()
}
