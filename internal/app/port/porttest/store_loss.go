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
