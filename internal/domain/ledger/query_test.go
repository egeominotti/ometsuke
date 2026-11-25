package ledger_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestQueryNormalized(t *testing.T) {
	for _, tc := range []struct {
		limit, want int
	}{{0, ledger.DefaultLimit}, {600, ledger.MaxLimit}, {7, 7}} {
		q, err := ledger.Query{Limit: tc.limit}.Normalized()
		if err != nil || q.Limit != tc.want {
			t.Errorf("Limit %d: got %d, %v; want %d", tc.limit, q.Limit, err, tc.want)
		}
	}
	if ledger.DefaultLimit != 100 || ledger.MaxLimit != 500 {
		t.Errorf("limits = %d, %d", ledger.DefaultLimit, ledger.MaxLimit)
	}
	if _, err := (ledger.Query{Limit: -1}).Normalized(); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("negative limit: %v", err)
	}
	if _, err := (ledger.Query{Kinds: []ledger.Kind{"fork"}}).Normalized(); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("unknown kind: %v", err)
	}
}

func TestQueryMatches(t *testing.T) {
	at := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	f := validFields()
	f.At = at
	f.Kind = ledger.KindKprobe
	f.Process.Container = "c1"
	f.Policy = "pol"
	f.Tags = []string{"severity:high"}
	e, err := ledger.NewEntry(f)
	if err != nil {
		t.Fatal(err)
	}
	older := func(id ledger.EntryID) *ledger.Cursor { return &ledger.Cursor{At: at, ID: id} }
	for _, tc := range []struct {
		name string
		q    ledger.Query
		want bool
	}{
		{"empty", ledger.Query{}, true},
		{"kind hit", ledger.Query{Kinds: []ledger.Kind{ledger.KindExec, ledger.KindKprobe}}, true},
		{"kind miss", ledger.Query{Kinds: []ledger.Kind{ledger.KindExec}}, false},
		{"severity equal", ledger.Query{MinSeverity: ledger.SeverityHigh}, true},
		{"severity above", ledger.Query{MinSeverity: ledger.SeverityCritical}, false},
		{"container hit", ledger.Query{Container: "c1"}, true},
		{"container miss", ledger.Query{Container: "c2"}, false},
		{"policy hit", ledger.Query{Policy: "pol"}, true},
		{"policy miss", ledger.Query{Policy: "other"}, false},
		{"before later At", ledger.Query{Before: &ledger.Cursor{At: at.Add(time.Second)}}, true},
		{"before earlier At", ledger.Query{Before: &ledger.Cursor{At: at.Add(-time.Second)}}, false},
		{"before same At larger ID", ledger.Query{Before: older(e.ID + "z")}, true},
		{"before same At same ID", ledger.Query{Before: older(e.ID)}, false},
		{"before same At smaller ID", ledger.Query{Before: older("")}, false},
	} {
		if got := tc.q.Matches(e); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
	if c := e.Cursor(); c.At != at || c.ID != e.ID {
		t.Errorf("Cursor = %+v", c)
	}
}
