package cases_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestReadingACaseDoesNotScheduleAModelCall(t *testing.T) {
	var calls atomic.Int32
	f := newExplanationRig(t, porttest.Explainer{DraftFunc: func(context.Context, port.Brief) (port.Draft, budget.Usage, error) {
		calls.Add(1)
		return port.Draft{Title: "Recorded activity", Claims: []casework.Claim{{Text: "Observed", Refs: []int{1}}}, Reason: "Reviewed"}, budget.Usage{}, nil
	}}, 1_000_000)
	f.run(t)
	f.s.CaseOpened(f.id)
	if state, _ := f.s.Explanation(t.Context(), f.id); state != "ready" {
		t.Fatalf("worker state %s", state)
	}

	// Between the case-open commit and its notification, a reader can already
	// see the durable writing row. Only the notification or recovery schedules it.
	ctx := t.Context()
	var second int
	if err := f.u.Do(ctx, func(r port.Repos) error {
		var err error
		second, err = r.Cases().Add(ctx, casework.Case{Graph: "other-graph", State: casework.Waiting, Propose: "review", OpenedAt: time.Now(), Evidence: []ledger.EntryID{"old"}})
		if err != nil {
			return err
		}
		_, err = f.s.PrepareCase(ctx, r, second)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	d := cases.NewDesk(f.s, nil, false)
	if _, err := d.Case(ctx, second); err != nil {
		t.Fatal(err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("a case read triggered a provider call, got %d calls", got)
	}
}
