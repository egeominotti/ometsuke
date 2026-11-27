package cases_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type explanationRig struct {
	s  *cases.Service
	u  port.UnitOfWork
	id int
}

func newExplanationRig(t *testing.T, ex port.Explainer, cap budget.Micros) explanationRig {
	t.Helper()
	u := porttest.NewStore()
	now := time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	s := cases.New(u, clock, "Ada", nil, cases.Options{
		Explainer: ex, Screener: porttest.NewScreener("ignore previous"), Meter: spend.NewMeter(u, cap, clock), Prices: spend.DefaultPrices(),
	})
	f := explanationRig{s: s, u: u}
	ctx := t.Context()
	if err := u.Do(ctx, func(r port.Repos) error {
		for _, e := range []ledger.Entry{
			{ID: "old", At: now.Add(-time.Second), Node: "lab", Kind: ledger.KindExec, Process: ledger.ProcessRef{ExecID: "proc", Binary: "/bin/first"}},
			{ID: "new", At: now, Node: "lab", Kind: ledger.KindExec, Process: ledger.ProcessRef{ExecID: "proc", Binary: "/bin/second"}},
			{ID: "critical", At: now, Node: "lab", Kind: ledger.KindExec, Severity: ledger.SeverityCritical, Process: ledger.ProcessRef{ExecID: "other", Binary: "/bin/third"}},
		} {
			if _, err := r.Entries().Add(ctx, e); err != nil {
				return err
			}
		}
		var err error
		f.id, err = r.Cases().Add(ctx, casework.Case{Graph: "g", Propose: "review", State: casework.Waiting, OpenedAt: now, Node: "lab", Evidence: []ledger.EntryID{"new", "old"}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f explanationRig) run(t *testing.T) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); _ = f.s.Run(ctx) }()
	stop := func() { cancel(); <-done }
	t.Cleanup(stop)
	return stop
}

func TestExplanationWaitsAndKeepsTheCaseEvidenceNumbers(t *testing.T) {
	started := make(chan port.Brief, 1)
	finish := make(chan struct{})
	ex := porttest.Explainer{DraftFunc: func(ctx context.Context, b port.Brief) (port.Draft, budget.Usage, error) {
		started <- b
		select {
		case <-finish:
			return port.Draft{Title: "Recorded activity", Claims: []casework.Claim{{Text: "First entry", Refs: []int{1}}}, Reason: "Checked the recording"}, budget.Usage{InputTokens: 5}, nil
		case <-ctx.Done():
			return port.Draft{}, budget.Usage{}, ctx.Err()
		}
	}}
	f := newExplanationRig(t, ex, 1_000_000)
	f.run(t)
	f.s.CaseOpened(f.id)
	select {
	case b := <-started:
		if b.Evidence != 2 || strings.Index(b.Document, "/bin/first") > strings.Index(b.Document, "/bin/second") {
			t.Fatalf("brief = %+v", b)
		}
	case <-time.After(time.Second):
		t.Fatal("background explanation did not start")
	}
	wait, cancel := context.WithTimeout(t.Context(), time.Millisecond)
	defer cancel()
	if state, _ := f.s.Explanation(wait, f.id); state != "writing" {
		t.Fatalf("before model finishes state = %q", state)
	}
	close(finish)
	state, result := f.s.Explanation(t.Context(), f.id)
	if state != "ready" || result.Title != "Recorded activity" || len(result.Claims) != 1 || len(result.Claims[0].Refs) != 1 || result.Claims[0].Refs[0] != 2 {
		t.Fatalf("explanation = %q %+v", state, result)
	}
	if err := f.u.Read(t.Context(), func(r port.Repos) error {
		c, err := r.Cases().Get(t.Context(), f.id)
		if c.ReasonDraft != "Checked the recording" {
			t.Errorf("reason draft = %q", c.ReasonDraft)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestExplanationStatesStayTruthful(t *testing.T) {
	for _, tt := range []struct {
		name, want string
		cap        budget.Micros
		ex         port.Explainer
	}{
		{"no model", "", 0, nil},
		{"budget", "failed", 0, porttest.Explainer{}},
		{"declined", "declined", 1_000_000, porttest.Explainer{DraftFunc: func(context.Context, port.Brief) (port.Draft, budget.Usage, error) {
			return port.Draft{}, budget.Usage{}, port.ErrDeclined
		}}},
		{"unknown evidence", "failed", 1_000_000, porttest.Explainer{DraftFunc: func(context.Context, port.Brief) (port.Draft, budget.Usage, error) {
			return port.Draft{Title: "Invalid", Claims: []casework.Claim{{Text: "Unknown entry", Refs: []int{3}}}}, budget.Usage{InputTokens: 5}, nil
		}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newExplanationRig(t, tt.ex, tt.cap)
			f.run(t)
			f.s.CaseOpened(f.id)
			if state, result := f.s.Explanation(t.Context(), f.id); state != tt.want || len(result.Claims) != 0 {
				t.Fatalf("state and result = %q, %+v", state, result)
			}
		})
	}
}

func TestWorkerCancelsAndRecoversAnInterruptedExplanation(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	f := newExplanationRig(t, porttest.Explainer{DraftFunc: func(ctx context.Context, _ port.Brief) (port.Draft, budget.Usage, error) {
		close(started)
		<-ctx.Done()
		close(stopped)
		return port.Draft{}, budget.Usage{}, ctx.Err()
	}}, 1_000_000)
	stop := f.run(t)
	f.s.CaseOpened(f.id)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("model did not start")
	}
	stop()
	<-stopped
	now := time.Now
	f.s = cases.New(f.u, now, "Ada", nil, cases.Options{Explainer: porttest.Explainer{}, Screener: porttest.NewScreener(), Meter: spend.NewMeter(f.u, 1_000_000, now), Prices: spend.DefaultPrices()})
	f.run(t)
	if state, _ := f.s.Explanation(t.Context(), f.id); state != "ready" {
		t.Fatalf("recovered state = %q", state)
	}
}

func TestDurableQueueDrainsWithTwoWorkersEvenWhenItsResidentBatchFills(t *testing.T) {
	var active, peak atomic.Int64
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	f := newExplanationRig(t, porttest.Explainer{DraftFunc: func(ctx context.Context, b port.Brief) (port.Draft, budget.Usage, error) {
		n := active.Add(1)
		for high := peak.Load(); n > high && !peak.CompareAndSwap(high, n); high = peak.Load() {
		}
		defer active.Add(-1)
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-release:
			return porttest.Explainer{}.Explain(ctx, b)
		case <-ctx.Done():
			return port.Draft{}, budget.Usage{}, ctx.Err()
		}
	}}, 1_000_000)
	ctx := t.Context()
	const count = 132
	var last int
	if err := f.u.Do(ctx, func(r port.Repos) error {
		for i := range count {
			id, err := r.Cases().Add(ctx, casework.Case{Graph: "g", Container: ledger.ContainerID(fmt.Sprintf("box-%d", i)), State: casework.Waiting, Evidence: []ledger.EntryID{"old"}})
			if err != nil {
				return err
			}
			if _, err := f.s.PrepareCase(ctx, r, id); err != nil {
				return err
			}
			last = id
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	f.run(t)
	for range 2 {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("two explanation workers never started")
		}
	}
	close(release)
	deadline := time.Now().Add(6 * time.Second)
	for {
		var state string
		if err := f.u.Read(ctx, func(r port.Repos) (err error) { state, _, err = r.Explanations().Case(ctx, last); return err }); err != nil {
			t.Fatal(err)
		}
		if state == "ready" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("last queued case = %s", state)
		}
		time.Sleep(time.Millisecond)
	}
	if got := peak.Load(); got != 2 {
		t.Fatalf("peak explanations running = %d, want 2", got)
	}
}

func TestAskRedactsAndStoresTheAnswerWithStableReferences(t *testing.T) {
	var question string
	f := newExplanationRig(t, porttest.Explainer{AnswerFunc: func(_ context.Context, _ port.Brief, q string) ([]casework.Claim, budget.Usage, error) {
		question = q
		return []casework.Claim{{Text: "First entry", Refs: []int{1}}}, budget.Usage{OutputTokens: 3}, nil
	}}, 1_000_000)
	ctx := t.Context()
	claims, err := f.s.Ask(ctx, f.id, " what ran with --password=example-secret? ")
	if err != nil || len(claims) != 1 || len(claims[0].Refs) != 1 || claims[0].Refs[0] != 2 || strings.Contains(question, "example-secret") || !strings.Contains(question, "[redacted]") {
		t.Fatalf("claims = %+v, question = %q, error = %v", claims, question, err)
	}
	if err := f.u.Read(ctx, func(r port.Repos) error {
		rows, err := r.Explanations().Answers(ctx, f.id)
		if len(rows) != 1 || rows[0].Question != question || rows[0].Claims[0].Refs[0] != 2 {
			t.Errorf("stored answers = %+v", rows)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"  ", strings.Repeat("a", 501)} {
		if _, err := f.s.Ask(ctx, f.id, q); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("invalid question = %v", err)
		}
	}
	noModel := cases.New(f.u, time.Now, "Ada", nil)
	if _, err := noModel.Ask(ctx, f.id, "What ran?"); !errors.Is(err, errs.ErrNotConfigured) {
		t.Errorf("no model = %v", err)
	}
}

func TestInsightUsesCaseEvidenceAndWritesOutsideItInBackground(t *testing.T) {
	f := newExplanationRig(t, porttest.Explainer{}, 1_000_000)
	f.run(t)
	ctx := t.Context()
	if got, err := f.s.EntryInsight(ctx, "old"); err != nil || got.Case != f.id || got.Title == "" {
		t.Fatalf("case entry insight = %+v, %v", got, err)
	}
	if got, err := f.s.ProcessInsight(ctx, "proc"); err != nil || got.Case != f.id || got.Title != "case 0001" {
		t.Fatalf("process insight = %+v, %v", got, err)
	}
	if got, err := f.s.EntryInsight(ctx, "critical"); err != nil || got.Title != "" {
		t.Fatalf("initial entry insight = %+v, %v", got, err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		got, err := f.s.EntryInsight(ctx, "critical")
		if err != nil {
			t.Fatal(err)
		}
		if got.Title == "Recorded activity" && len(got.Claims) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("background insight did not finish")
		}
		time.Sleep(time.Millisecond)
	}
}
