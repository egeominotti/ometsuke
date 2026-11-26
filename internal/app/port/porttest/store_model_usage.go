package porttest

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func (r budgetRepo) RecordCall(_ context.Context, c budget.Call) error {
	if r.readOnly {
		return errReadOnly
	}
	if i := slices.IndexFunc(r.d.calls, func(old budget.Call) bool { return old.ID == c.ID }); i >= 0 {
		c.StartedAt, c.CallKey = r.d.calls[i].StartedAt, r.d.calls[i].CallKey
		r.d.calls[i] = c
	} else {
		r.d.calls = append(r.d.calls, c)
	}
	return nil
}
func (r budgetRepo) InterruptCalls(_ context.Context) error {
	if r.readOnly {
		return errReadOnly
	}
	for i, c := range r.d.calls {
		if c.Outcome == "in-progress" {
			r.d.calls[i].Outcome = "interrupted"
		}
	}
	return nil
}
func (r budgetRepo) PruneCalls(_ context.Context, before time.Time) error {
	if r.readOnly {
		return errReadOnly
	}
	r.d.calls = slices.DeleteFunc(r.d.calls, func(c budget.Call) bool { return c.StartedAt.Before(before) })
	return nil
}
func (r budgetRepo) Calls(_ context.Context, from, until time.Time, filter budget.CallKey) (budget.UsageReport, error) {
	var report budget.UsageReport
	var selected []budget.Call
	for _, c := range slices.Backward(r.d.calls) {
		if c.StartedAt.Before(from) || !c.StartedAt.Before(until) {
			continue
		}
		if filter.Protocol != "" && c.Protocol != filter.Protocol || filter.Model != "" && c.Model != filter.Model || filter.Operation != "" && c.Operation != filter.Operation {
			continue
		}
		selected = append(selected, c)
	}
	slices.SortStableFunc(selected, func(a, b budget.Call) int { return cmp.Compare(b.StartedAt.UnixNano(), a.StartedAt.UnixNano()) })
	groups := map[budget.CallKey]budget.UsageTotals{}
	for _, c := range selected {
		report.Observe(c, groups)
	}
	report.Summarize(groups)
	return report, nil
}
