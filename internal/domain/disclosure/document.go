package disclosure

import (
	"encoding/json"
	"fmt"
	"slices"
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

// cutMark ends a value that was cut to FieldChars.
const cutMark = "…[cut]"

// flaggedMark follows a line whose text the screen flagged.
const flaggedMark = " (this entry contains text that addresses a model)"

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
// 1, oldest first. Node, Container and Image are redacted and cut like a
// line's text. Redactions counts the secrets replaced in what it holds;
// Dropped counts the entries left out to stay within the limits.
type Document struct {
	Node, Container, Image string
	Lines                  []Line
	Redactions, Dropped    int
}

// NewDocument builds the document of es, the entries of container c on
// node. It keeps the newest l.Entries entries, oldest first, and drops the
// oldest of those while Text is longer than l.TotalChars. Each value is
// redacted, then cut to l.FieldChars; screen, which may be nil, runs on
// each line's redacted text. The container is named by its name, or by its
// ID when it has none.
func NewDocument(node string, c ledger.Container, es []ledger.Entry, l Limits, screen func(string) Screening) Document {
	l = l.normalized()
	name := c.Name
	if name == "" {
		name = string(c.ID)
	}
	var d Document
	var n [3]int
	d.Node, n[0] = clean(node, l.FieldChars)
	d.Container, n[1] = clean(name, l.FieldChars)
	d.Image, n[2] = clean(c.Image, l.FieldChars)
	d.Redactions = n[0] + n[1] + n[2]

	es = slices.SortedFunc(slices.Values(es), cmpEntries)
	if over := len(es) - l.Entries; over > 0 {
		d.Dropped, es = over, es[over:]
	}
	lines := make([]Line, len(es))
	redactions := make([]int, len(es))
	for i, e := range es {
		redacted, n := Redact(lineText(e))
		redactions[i] = n
		lines[i] = Line{ID: e.ID, At: e.At, Kind: e.Kind, PID: e.Process.PID, Severity: e.Severity, Text: cut(redacted, l.FieldChars)}
		if screen != nil {
			lines[i].Flagged = screen(redacted).Flagged
		}
	}

	size := utf8.RuneCountInString(d.header()) + 1 + utf8.RuneCountInString(closing)
	sizes := make([]int, len(lines))
	for i := range lines {
		lines[i].N = i + 1
		sizes[i] = utf8.RuneCountInString(lines[i].render()) + 1
		size += sizes[i]
	}
	first := 0
	for first < len(lines) && size > l.TotalChars {
		size -= sizes[first]
		first++
	}
	d.Dropped += first
	d.Lines = lines[first:]
	for i := range d.Lines {
		d.Lines[i].N = i + 1
		d.Redactions += redactions[first+i]
	}
	return d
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
func lineText(e ledger.Entry) string {
	head, tail := e.Hook, strings.Join(e.Args, ", ")
	if e.Kind == ledger.KindExec || e.Kind == ledger.KindExit {
		head, tail = e.Process.Binary, e.Process.Args
	}
	if tail == "" {
		return head
	}
	return head + " " + tail
}

// clean redacts s, cuts it to chars characters, and says how many secrets
// it replaced.
func clean(s string, chars int) (string, int) {
	s, n := Redact(s)
	return cut(s, chars), n
}

// cut shortens s to chars characters, the last of them cutMark.
func cut(s string, chars int) string {
	if utf8.RuneCountInString(s) <= chars {
		return s
	}
	runes := []rune(s)
	keep := chars - utf8.RuneCountInString(cutMark)
	if keep <= 0 {
		return string(runes[:chars])
	}
	return string(runes[:keep]) + cutMark
}

// quote writes s as a JSON string: an event's text then holds no raw <, >,
// quote or line break that could close the fence.
func quote(s string) string {
	b, err := json.Marshal(s)
	if err != nil { // a string always marshals
		panic(err)
	}
	return string(b)
}

func (d Document) header() string {
	return fmt.Sprintf("<ledger_entries host=%s container=%s image=%s>", quote(d.Node), quote(d.Container), quote(d.Image))
}

func (l Line) render() string {
	s := fmt.Sprintf("[%d] %s %s pid %d %s", l.N, l.At.UTC().Format("15:04:05.000Z"), l.Kind, l.PID, quote(l.Text))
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
