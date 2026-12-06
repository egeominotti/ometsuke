package ledger

import (
	"fmt"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Page size bounds for a Query.
const (
	DefaultLimit = 100
	MaxLimit     = 500
)

// Cursor marks a position in the newest-first ordering of entries, which sorts
// by At and then by ID, both descending.
type Cursor struct {
	At time.Time
	ID EntryID
}

// Cursor returns the position of e.
func (e Entry) Cursor() Cursor { return Cursor{At: e.At, ID: e.ID} }

// Query selects entries. Zero-valued filters match everything.
type Query struct {
	From, Until  time.Time // inclusive start, exclusive end
	Kinds        []Kind
	MinSeverity  Severity
	Container    ContainerID
	Process      ExecID
	Policy       string
	Node         string
	AllowedNodes []string // when non-nil, restricts matches to entries whose Node is in this set
	Before       *Cursor
	Limit        int
}

// Normalized validates q and applies the limit defaults.
func (q Query) Normalized() (Query, error) {
	if q.Limit < 0 {
		return Query{}, fmt.Errorf("limit %d: %w", q.Limit, errs.ErrInvalid)
	}
	for _, k := range q.Kinds {
		if !k.Valid() {
			return Query{}, fmt.Errorf("kind %q: %w", k, errs.ErrInvalid)
		}
	}
	switch {
	case q.Limit == 0:
		q.Limit = DefaultLimit
	case q.Limit > MaxLimit:
		q.Limit = MaxLimit
	}
	return q, nil
}

// Matches reports whether e passes every filter of q. Limit is not a filter.
func (q Query) Matches(e Entry) bool {
	if !q.From.IsZero() && e.At.Before(q.From) || !q.Until.IsZero() && !e.At.Before(q.Until) {
		return false
	}
	if len(q.Kinds) > 0 && !hasKind(q.Kinds, e.Kind) {
		return false
	}
	if e.Severity < q.MinSeverity {
		return false
	}
	if q.Container != "" && e.Process.Container != q.Container {
		return false
	}
	if q.Process != "" && e.Process.ExecID != q.Process {
		return false
	}
	if q.Policy != "" && e.Policy != q.Policy {
		return false
	}
	if q.Node != "" && e.Node != q.Node {
		return false
	}
	if q.AllowedNodes != nil && !slices.Contains(q.AllowedNodes, e.Node) {
		return false
	}
	if q.Before != nil && !e.strictlyOlder(*q.Before) {
		return false
	}
	return true
}

func (e Entry) strictlyOlder(c Cursor) bool {
	return e.At.Before(c.At) || (e.At.Equal(c.At) && e.ID < c.ID)
}

func hasKind(kinds []Kind, k Kind) bool {
	return slices.Contains(kinds, k)
}

// Page is one slice of query results. Next is nil on the last page.
type Page struct {
	Entries []Entry
	Next    *Cursor
}
