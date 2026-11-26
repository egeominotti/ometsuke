package porttest

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

type lossRepo repos

func (r lossRepo) Add(_ context.Context, e health.LossEvent) error {
	if r.readOnly {
		return errReadOnly
	}
	// Each Do works on a clone, so appending never reaches a state a Read
	// holds.
	r.d.loss = append(r.d.loss, e)
	return nil
}

func (r lossRepo) Since(_ context.Context, from time.Time) ([]health.LossEvent, error) {
	var out []health.LossEvent
	for _, e := range r.d.loss {
		if !e.At.Before(from) {
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(a, b health.LossEvent) int { return cmp.Compare(a.At.UnixNano(), b.At.UnixNano()) })
	return out, nil
}

func (r lossRepo) Totals(_ context.Context, from, until time.Time) ([]health.LossTotal, error) {
	by := map[health.Stage]health.LossTotal{}
	for _, e := range r.d.loss {
		if e.At.Before(from) || (!until.IsZero() && !e.At.Before(until)) {
			continue
		}
		t := by[e.Stage]
		t.Stage = e.Stage
		t.Lost = health.AddLossCounts(t.Lost, e.Lost)
		if e.At.After(t.Last) {
			t.Last = e.At
		}
		by[e.Stage] = t
	}
	out := make([]health.LossTotal, 0, len(by))
	for _, t := range by {
		out = append(out, t)
	}
	return out, nil
}

func (r lossRepo) Prune(_ context.Context, before time.Time) (int, error) {
	if r.readOnly {
		return 0, errReadOnly
	}
	kept := r.d.loss[:0:0]
	for _, e := range r.d.loss {
		if !e.At.Before(before) {
			kept = append(kept, e)
		}
	}
	n := len(r.d.loss) - len(kept)
	r.d.loss = kept
	return n, nil
}
