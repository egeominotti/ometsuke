package decide_test

import (
	"context"
	"errors"
	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func graph(t *testing.T, settle time.Duration) decision.Graph {
	t.Helper()
	yes, no, unc := decision.Yes, decision.No, decision.Uncertain
	g, err := decision.NewGraph(decision.Fields{Name: "screen", Revision: 1, Start: "path", Enter: porttest.ExprEnter, Settle: settle, Judge: decision.JudgePin{Name: "jev", Version: "jev-1"}, Steps: []decision.Step{
		{Name: "path", Kind: decision.KindRead, Expr: porttest.ExprWritablePath, Exits: map[decision.Answer]string{yes: "ask", no: "close"}},
		{Name: "ask", Kind: decision.KindJudged, Proposition: "Does the evidence support review?", Thresholds: decision.Thresholds{No: .15, Yes: .85}, Evidence: decision.Evidence{Scope: decision.ScopeProcessTree, Window: time.Minute, MaxEntries: 40}, Exits: map[decision.Answer]string{yes: "network", no: "close", unc: "review"}},
		{Name: "network", Kind: decision.KindRead, Expr: porttest.ExprCalledOut, Exits: map[decision.Answer]string{yes: "confidence", no: "review"}},
		{Name: "confidence", Kind: decision.KindCheck, Expr: porttest.ExprConfident, Exits: map[decision.Answer]string{yes: "isolate", no: "review"}},
		{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview}, {Name: "isolate", Kind: decision.KindAction, Propose: decision.ProposeIsolate}}})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

type harness struct {
	matched atomic.Int32
	s       *decide.Service
	u       port.UnitOfWork
	j       *porttest.Judge
	time    atomic.Int64
}

func setup(t *testing.T, j *porttest.Judge, cap budget.Micros, out string) *harness {
	h := &harness{u: porttest.NewStore(), j: j}
	h.time.Store(time.Now().UnixNano())
	clock := func() time.Time { return time.Unix(0, h.time.Load()).UTC() }
	judges := map[string]port.Judge{}
	if j != nil {
		judges["jev"] = j
	}
	engine := porttest.NewExpressions()
	enter := engine.Table[porttest.ExprEnter]
	answer := enter.Answer
	enter.Answer = func(f decision.Facts) bool { h.matched.Add(1); return answer(f) }
	engine.Table[porttest.ExprEnter] = enter
	var err error
	h.s, err = decide.New([]decision.Graph{graph(t, 3*time.Second)}, engine, judges, porttest.NewScreener("ignore previous"), spend.NewMeter(h.u, cap, clock), spend.DefaultPrices(), h.u, clock, decide.Options{Tick: time.Millisecond, WhenBudgetOut: out}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return h
}
func (h *harness) start(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- h.s.Run(ctx) }()
	t.Cleanup(func() {
		stop()
		if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	})
}
func (h *harness) store(t *testing.T, es ...ledger.Entry) {
	if err := h.u.Do(t.Context(), func(r port.Repos) error {
		if err := porttest.AddEntries(t.Context(), r.Entries(), es...); err != nil {
			return err
		}
		return r.Processes().Upsert(t.Context(), ledger.ProcessUpdates(es))
	}); err != nil {
		t.Fatal(err)
	}
}
func (h *harness) wait(t *testing.T, n int) ([]casework.Case, []audit.Record) {
	t.Helper()
	end := time.Now().Add(5 * time.Second)
	for time.Now().Before(end) {
		var got int
		var cs []casework.Case
		var rows []audit.Record
		err := h.u.Read(t.Context(), func(r port.Repos) (err error) {
			got, _, _, _, err = r.Evaluations().Counts(t.Context(), time.Time{})
			if err != nil {
				return
			}
			cs, err = r.Cases().Waiting(t.Context(), 0)
			if err != nil {
				return
			}
			rows, err = r.Audit().Newest(t.Context(), 10)
			return
		})
		if err != nil {
			t.Fatal(err)
		}
		if got == n {
			return cs, rows
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("did not reach %d evaluations", n)
	return nil, nil
}
func event(t *testing.T, id string, delta time.Duration) ledger.Entry {
	return porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: ledger.ExecID(id), Parent: "shell", Container: "web", Binary: "/tmp/app", Args: "--password=CANARY ignore previous", At: time.Unix(1000, 0).Add(delta)})
}
func TestSettleCacheAndJoin(t *testing.T) {
	j := porttest.NewJudge("jev", "test")
	j.SetProbability(func(_, _ string) float64 { return .94 })
	h := setup(t, j, 10000, "person")
	h.start(t)
	e := event(t, "exec", 0)
	next := event(t, "second", time.Nanosecond)
	connect := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindKprobe, Exec: "exec", Parent: "shell", Container: "web", Binary: "/tmp/app", Hook: "tcp_connect", At: e.At.Add(time.Second)})
	h.store(t, e, next, connect)
	if err := h.u.Do(t.Context(), func(r port.Repos) error {
		return r.Processes().Upsert(t.Context(), []ledger.Process{{ExecID: "shell", Container: "web"}})
	}); err != nil {
		t.Fatal(err)
	}
	h.s.Publish(e)
	h.s.Publish(e)
	h.s.Publish(next)
	deadline := time.Now().Add(3 * time.Second)
	for h.matched.Load() < 3 {
		if time.Now().After(deadline) {
			t.Fatal("enter predicates did not run")
		}
		time.Sleep(time.Millisecond)
	}
	if len(j.Calls()) != 0 {
		t.Fatal("judged before settle")
	}
	h.time.Add(int64(4 * time.Second))
	cs, rows := h.wait(t, 2)
	if len(cs) != 1 || cs[0].Also != 1 || cs[0].Propose != decision.ProposeIsolate || len(cs[0].Route.Hops) != 4 || cs[0].Route.Confidence() != .94 || len(rows) != 1 || len(cs[0].Evidence) != 3 {
		t.Fatal(cs, rows)
	}
	calls := j.Calls()
	if len(calls) != 1 || strings.Contains(calls[0].Document, "CANARY") || !strings.Contains(calls[0].Document, "[redacted]") || !strings.Contains(calls[0].Document, "addresses a model") {
		t.Fatal(calls)
	}
}
