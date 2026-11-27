package decide

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type afterDecisionCommit struct {
	port.UnitOfWork
	after func()
}

func (s afterDecisionCommit) Do(ctx context.Context, write func(port.Repos) error) error {
	if err := s.UnitOfWork.Do(ctx, write); err != nil {
		return err
	}
	s.after()
	return nil
}

func TestCaseOpeningUsesTheModelConfigurationAtPreparation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		store := porttest.NewStore()
		entry := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "test", Container: "box", At: time.Now()})
		if err := store.Do(ctx, func(r port.Repos) error {
			return porttest.AddEntries(ctx, r.Entries(), entry)
		}); err != nil {
			t.Fatal(err)
		}
		g, err := decision.NewGraph(decision.Fields{
			Name: "review", Revision: 1, Enter: porttest.ExprEnter, Settle: time.Second, Start: "review",
			Steps: []decision.Step{{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview}},
		})
		if err != nil {
			t.Fatal(err)
		}
		prices := spend.DefaultPrices()
		meter := spend.NewMeter(store, 1_000_000, time.Now)
		screen := porttest.NewScreener()
		cs := cases.New(store, time.Now, "test", nil, cases.Options{Screener: screen, Meter: meter, Prices: prices})
		done := make(chan struct{})
		go func() { defer close(done); _ = cs.Run(ctx) }()
		defer func() { cancel(); <-done }()
		synctest.Wait()
		var calls atomic.Int32
		enable := func() {
			cs.SetExplainer(porttest.Explainer{DraftFunc: func(ctx context.Context, b port.Brief) (port.Draft, budget.Usage, error) {
				calls.Add(1)
				return porttest.Explainer{}.Explain(ctx, b)
			}})
		}
		evaluator, err := New([]decision.Graph{g}, porttest.NewExpressions(), nil, screen, meter, prices,
			afterDecisionCommit{store, enable}, time.Now, Options{PrepareCase: cs.PrepareCase, CaseOpened: cs.CaseOpened}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := evaluator.walk(ctx, job{p: evaluator.programs[0], batch: &matched{entry: entry.ID}}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if err := store.Read(ctx, func(r port.Repos) error {
			count, err := r.Cases().WaitingCount(ctx)
			if count != 1 {
				t.Errorf("waiting cases = %d, want one", count)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if state, _ := cs.Explanation(ctx, 1); state != "" || calls.Load() != 0 {
			t.Fatalf("unprepared case has explanation %q, model calls = %d", state, calls.Load())
		}
	})
}
