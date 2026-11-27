package cases_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type interruptedRecovery struct {
	port.UnitOfWork
	attempts atomic.Int32
}

func (u *interruptedRecovery) Read(ctx context.Context, fn func(port.Repos) error) error {
	if u.attempts.Add(1) <= 2 {
		return errors.New("temporary read failure")
	}
	return u.UnitOfWork.Read(ctx, fn)
}

func TestDurableDraftRecoversAfterStoreBecomesAvailable(t *testing.T) {
	for _, initial := range []bool{true, false} {
		name := "on enable"
		if initial {
			name = "at startup"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newExplanationRig(t, nil, 1_000_000)
				ctx := t.Context()
				if err := f.u.Do(ctx, func(r port.Repos) error {
					return r.Explanations().PutCase(ctx, f.id, "writing", casework.Explanation{})
				}); err != nil {
					t.Fatal(err)
				}
				store := &interruptedRecovery{UnitOfWork: f.u}
				options := cases.Options{Screener: porttest.NewScreener(), Meter: spend.NewMeter(f.u, 1_000_000, time.Now), Prices: spend.DefaultPrices()}
				if initial {
					options.Explainer = porttest.Explainer{}
				}
				f.s = cases.New(store, time.Now, "Ada", nil, options)
				stop := f.run(t)
				defer stop()
				synctest.Wait()
				if !initial {
					f.s.SetExplainer(porttest.Explainer{})
					synctest.Wait()
				}
				if got := store.attempts.Load(); got != 1 {
					t.Fatalf("recovery made %d reads before time advanced, want one", got)
				}
				time.Sleep(10 * time.Second)
				synctest.Wait()
				if err := f.u.Read(ctx, func(r port.Repos) error {
					state, _, err := r.Explanations().Case(ctx, f.id)
					if state != "ready" {
						t.Errorf("draft still %q after the store recovered (%d read attempts)", state, store.attempts.Load())
					}
					return err
				}); err != nil {
					t.Fatal(err)
				}
			})
		})
	}
}

type failedDraftWrites struct {
	port.UnitOfWork
	rejectReady func(int) bool
}

func (s failedDraftWrites) Do(ctx context.Context, fn func(port.Repos) error) error {
	return s.UnitOfWork.Do(ctx, func(r port.Repos) error { return fn(failedDraftRepos{r, s.rejectReady}) })
}

type failedDraftRepos struct {
	port.Repos
	rejectReady func(int) bool
}

func (r failedDraftRepos) Explanations() port.ExplanationRepository {
	return failedDrafts{r.Repos.Explanations(), r.rejectReady}
}

type failedDrafts struct {
	port.ExplanationRepository
	rejectReady func(int) bool
}

func (r failedDrafts) PutCase(ctx context.Context, id int, state string, x casework.Explanation) error {
	if state == "ready" && r.rejectReady(id) {
		return errors.New("could not update this draft")
	}
	return r.ExplanationRepository.PutCase(ctx, id, state, x)
}

func TestRecoveryAdvancesPastUnwritableDraftsWithoutRepeatingModelCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newExplanationRig(t, nil, 1_000_000)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		const total = 130
		if err := f.u.Do(ctx, func(r port.Repos) error {
			for i := range total {
				id := f.id
				if i != 0 {
					var err error
					id, err = r.Cases().Add(ctx, casework.Case{Graph: fmt.Sprint(i), State: casework.Waiting, Evidence: []ledger.EntryID{"old"}})
					if err != nil {
						return err
					}
				}
				if err := r.Explanations().PutCase(ctx, id, "writing", casework.Explanation{}); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}

		var calls atomic.Int32
		model := porttest.Explainer{DraftFunc: func(ctx context.Context, b port.Brief) (port.Draft, budget.Usage, error) {
			if calls.Add(1) > total {
				cancel()
			}
			return porttest.Explainer{}.Explain(ctx, b)
		}}
		store := failedDraftWrites{f.u, func(id int) bool { return id <= 128 }}
		f.s = cases.New(store, time.Now, "Ada", slog.New(slog.DiscardHandler), cases.Options{
			Explainer: model, Screener: porttest.NewScreener(), Meter: spend.NewMeter(f.u, 1_000_000, time.Now), Prices: spend.DefaultPrices(),
		})
		done := make(chan struct{})
		go func() { defer close(done); _ = f.s.Run(ctx) }()
		defer func() { cancel(); <-done }()
		end := time.Now().Add(time.Minute)
		for {
			var state string
			if err := f.u.Read(t.Context(), func(r port.Repos) (err error) {
				state, _, err = r.Explanations().Case(t.Context(), total)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if got := calls.Load(); got > total {
				t.Fatalf("%d model calls for %d drafts, last draft = %s", got, total, state)
			}
			if state == "ready" {
				break
			}
			if time.Now().After(end) {
				t.Fatalf("last draft still %s", state)
			}
			time.Sleep(100 * time.Millisecond)
		}
	})
}

func TestRecoveryDoesNotRebillAFinishedLiveDraftAfterAWriteFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newExplanationRig(t, nil, 1_000_000)
		var calls atomic.Int32
		model := porttest.Explainer{DraftFunc: func(ctx context.Context, b port.Brief) (port.Draft, budget.Usage, error) {
			calls.Add(1)
			return porttest.Explainer{}.Explain(ctx, b)
		}}
		store := failedDraftWrites{f.u, func(id int) bool { return id <= 128 }}
		f.s = cases.New(store, time.Now, "Ada", slog.New(slog.DiscardHandler), cases.Options{
			Explainer: model, Screener: porttest.NewScreener(), Meter: spend.NewMeter(f.u, 1_000_000, time.Now), Prices: spend.DefaultPrices(),
		})
		stop := f.run(t)
		defer stop()
		synctest.Wait()
		if err := f.u.Do(t.Context(), func(r port.Repos) error { _, err := f.s.PrepareCase(t.Context(), r, f.id); return err }); err != nil {
			t.Fatal(err)
		}
		f.s.CaseOpened(f.id)
		time.Sleep(time.Second) // Let the final local write retry finish.
		synctest.Wait()
		if got := calls.Load(); got != 1 {
			t.Fatalf("live draft made %d calls", got)
		}
		f.s.SetExplainer(nil)
		f.s.SetExplainer(model)
		synctest.Wait()
		if got := calls.Load(); got != 1 {
			t.Fatalf("same live draft billed %d model calls after re-enabling", got)
		}
	})
}

func TestFinishedDraftSurvivesATransientWriteFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newExplanationRig(t, nil, 1_000_000)
		var writes atomic.Int32
		store := failedDraftWrites{f.u, func(int) bool { return writes.Add(1) == 1 }}
		var calls atomic.Int32
		model := porttest.Explainer{DraftFunc: func(ctx context.Context, b port.Brief) (port.Draft, budget.Usage, error) {
			calls.Add(1)
			return porttest.Explainer{}.Explain(ctx, b)
		}}
		f.s = cases.New(store, time.Now, "Ada", nil, cases.Options{
			Explainer: model, Screener: porttest.NewScreener(), Meter: spend.NewMeter(f.u, 1_000_000, time.Now), Prices: spend.DefaultPrices(),
		})
		stop := f.run(t)
		defer stop()
		synctest.Wait()
		f.s.CaseOpened(f.id)
		state, result := f.s.Explanation(t.Context(), f.id)
		if state != "ready" || result.Title == "" || calls.Load() != 1 {
			t.Fatalf("finished draft = %s %q, provider calls = %d", state, result.Title, calls.Load())
		}
	})
}
