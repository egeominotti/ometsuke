package porttest

import (
	"context"
	"fmt"
	"slices"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type entryRepo repos

func (r entryRepo) Add(_ context.Context, e ledger.Entry) (bool, error) {
	if r.readOnly {
		return false, errReadOnly
	}
	if _, ok := r.d.entries[e.ID]; ok {
		return false, nil
	}
	r.d.entries[e.ID] = e
	return true, nil
}

func (r entryRepo) Get(_ context.Context, id ledger.EntryID) (ledger.Entry, error) {
	e, ok := r.d.entries[id]
	if !ok {
		return ledger.Entry{}, fmt.Errorf("entry %q: %w", id, errs.ErrNotFound)
	}
	return e, nil
}

// List expects a normalized query, as the port says, and refuses a limit
// below 1. It applies the domain rules: Query.Matches filters, newest first by
// (At, ID), and Next is set only when more entries follow the page.
func (r entryRepo) List(_ context.Context, q ledger.Query) (ledger.Page, error) {
	if q.Limit <= 0 {
		return ledger.Page{}, fmt.Errorf("list limit %d: %w", q.Limit, errs.ErrInvalid)
	}
	var matched []ledger.Entry
	for _, e := range r.d.entries {
		if q.Matches(e) {
			matched = append(matched, e)
		}
	}
	slices.SortFunc(matched, newestFirst)
	if len(matched) <= q.Limit {
		return ledger.Page{Entries: matched}, nil
	}
	page := matched[:q.Limit]
	next := page[len(page)-1].Cursor()
	return ledger.Page{Entries: page, Next: &next}, nil
}

// Density counts the stored entries inside w with ledger.DensityWindow.Index
// and ledger.Density.Add.
func (r entryRepo) Density(_ context.Context, w ledger.DensityWindow) (ledger.Density, error) {
	if w.Step <= 0 || w.Buckets <= 0 {
		return ledger.Density{}, fmt.Errorf("density window %+v: %w", w, errs.ErrInvalid)
	}
	d := ledger.NewDensity(w)
	for _, e := range r.d.entries {
		d.Add(e.At, e.Severity, 1)
	}
	return d, nil
}

func newestFirst(a, b ledger.Entry) int {
	if c := b.At.Compare(a.At); c != 0 {
		return c
	}
	switch {
	case a.ID < b.ID:
		return 1
	case a.ID > b.ID:
		return -1
	}
	return 0
}
