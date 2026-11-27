package decide_test

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/decision"

	"errors"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"testing"
	"time"
)

func TestUnavailableJudgmentAndBudget(t *testing.T) {
	for _, tc := range []struct {
		name, why, policy string
		cap               budget.Micros
		calls             int
		closed            bool
	}{
		{"no-judge", "no-judge", "person", 100, 0, false}, {"offers", "pin-not-offered", "person", 100, 0, false}, {"failure", "no-answer", "person", 100, 1, false},
		{"budget", "budget", "person", 0, 0, false}, {"record", "budget", "record", 0, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j := porttest.NewJudge("jev", "synthetic")
			switch tc.name {
			case "no-judge":
				j = nil
			case "offers":
				j.Offer("other-pin")
			case "failure":
				j.Fail(errors.New("synthetic failure"))
			}
			h := setup(t, j, tc.cap, tc.policy)
			h.start(t)
			e := event(t, "x", 0)
			h.store(t, e)
			h.s.Publish(e)
			// Allow the matcher to schedule the work even on a busy race-test runner.
			stop := advance(t, h)
			defer stop()
			cs, _ := h.wait(t, 1)
			if tc.closed {
				if len(cs) != 0 {
					t.Fatal(cs)
				}
			} else if len(cs) != 1 || cs[0].Propose != "review" || cs[0].Route.Hops[1].Judgment.Why != tc.why {
				t.Fatal(cs)
			}
			if j != nil && len(j.Calls()) != tc.calls {
				t.Fatalf("calls=%d want %d", len(j.Calls()), tc.calls)
			}
		})
	}
}
func advance(t *testing.T, h *harness) func() {
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				h.time.Add(int64(4 * time.Second))
			}
		}
	}()
	return func() { close(done); <-stopped }
}
func TestAnOrdinaryExecClosesWithoutTheJudge(t *testing.T) {
	j := porttest.NewJudge("jev", "test")
	h := setup(t, j, 100, "person")
	h.start(t)
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "x", Binary: "/bin/true", Container: "web", At: time.Now()})
	h.store(t, e)
	h.s.Publish(e)
	stop := advance(t, h)
	defer stop()
	cs, _ := h.wait(t, 1)
	if len(cs) != 0 || len(j.Calls()) != 0 {
		t.Fatal(cs, j.Calls())
	}
}

type noWindow struct{ port.UnitOfWork }
type noWindowRepos struct{ port.Repos }
type noWindowEntries struct{ port.EntryRepository }
type noContainerReads struct{ port.ContainerRepository }

func (noContainerReads) Get(context.Context, ledger.ContainerID) (ledger.Container, error) {
	return ledger.Container{}, errors.New("container is unavailable")
}

func (n noWindow) Read(ctx context.Context, fn func(port.Repos) error) error {
	return n.UnitOfWork.Read(ctx, func(r port.Repos) error { return fn(noWindowRepos{r}) })
}
func (n noWindowRepos) Containers() port.ContainerRepository {
	return noContainerReads{n.Repos.Containers()}
}
func (n noWindowRepos) Entries() port.EntryRepository { return noWindowEntries{n.Repos.Entries()} }
func (noWindowEntries) List(context.Context, ledger.Query) (ledger.Page, error) {
	return ledger.Page{}, errors.New("evidence is unavailable")
}

func TestCheapClosedRouteDoesNotScanEvidence(t *testing.T) {
	checkGraphClosesWithoutWindow(t, graph(t, 0), porttest.NewExpressions())
}

func TestProcessContainerFieldClosesWithoutReadingRelatedEvidence(t *testing.T) {
	const expr = `process.container_id != "" && process.binary != "/entries" && process.binary != "container"`
	engine := porttest.NewExpressions()
	engine.Table[expr] = porttest.Expression{Answer: func(f decision.Facts) bool {
		return f.Entry.Process.Container != "" && f.Entry.Process.Binary != "/entries" && f.Entry.Process.Binary != "container"
	}}
	g, err := decision.NewGraph(decision.Fields{
		Name: "container-field", Revision: 1, Start: "stored", Enter: expr,
		Steps: []decision.Step{
			{Name: "stored", Kind: decision.KindRead, Expr: expr, Exits: map[decision.Answer]string{decision.Yes: "close", decision.No: "review"}},
			{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	checkGraphClosesWithoutWindow(t, g, engine)
}

func checkGraphClosesWithoutWindow(t *testing.T, g decision.Graph, engine port.ExpressionEngine) {
	t.Helper()
	h := setup(t, nil, 100, "person")
	clock := func() time.Time { return time.Unix(0, h.time.Load()) }
	store := noWindow{h.u}
	s, err := decide.New([]decision.Graph{g}, engine, nil, porttest.NewScreener(), spend.NewMeter(h.u, 100, clock), spend.DefaultPrices(), store, clock, decide.Options{Tick: time.Millisecond}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h.s = s
	h.start(t)
	e := event(t, "test", 0)
	e.Process.Binary = "/bin/true"
	h.store(t, e)
	h.s.Publish(e)
	h.wait(t, 1)
	err = h.u.Read(t.Context(), func(r port.Repos) error {
		_, closed, _, _, err := r.Evaluations().Counts(t.Context(), time.Time{})
		if closed != 1 {
			t.Errorf("closed=%d; want 1", closed)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

type billedJudge struct{ provider *porttest.Judge }

func (j billedJudge) Name() string { return j.provider.Name() }
func (j billedJudge) Offers(ctx context.Context, name string) (bool, error) {
	return j.provider.Offers(ctx, name)
}
func (j billedJudge) Judge(ctx context.Context, model, question, document string) (decision.Judgment, budget.Usage, error) {
	answer, _, err := j.provider.Judge(ctx, model, question, document)
	return answer, budget.Usage{InputTokens: 2380}, err // 100 micros at the configured price
}

func TestBudgetPaysOnceAndStopsTheNextCall(t *testing.T) {
	j := porttest.NewJudge("jev", "synthetic")
	h := setup(t, j, 100, "record")
	clock := func() time.Time { return time.Unix(0, h.time.Load()) }
	var err error
	h.s, err = decide.New([]decision.Graph{graph(t, 3*time.Second)}, porttest.NewExpressions(), map[string]port.Judge{"jev": billedJudge{j}}, porttest.NewScreener(), spend.NewMeter(h.u, 100, clock), spend.DefaultPrices(), h.u, clock, decide.Options{Tick: time.Millisecond, WhenBudgetOut: "record"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h.start(t)
	stop := advance(t, h)
	defer stop()
	for i, id := range []string{"first", "second"} {
		e := event(t, id, time.Duration(i)*time.Hour)
		h.store(t, e)
		h.s.Publish(e)
		h.wait(t, i+1)
	}
	if n := len(j.Calls()); n != 1 {
		t.Fatalf("paid calls=%d want 1", n)
	}
	if err := h.u.Read(t.Context(), func(r port.Repos) error {
		n, closed, person, _, err := r.Evaluations().Counts(t.Context(), time.Time{})
		if n != 2 || closed != 1 || person != 1 {
			t.Errorf("counts %d %d %d", n, closed, person)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestMatcherCanReadTheContainerName(t *testing.T) {
	h := setup(t, nil, 100, "person")
	engine := porttest.NewExpressions()
	engine.Table["container.name == 'named'"] = porttest.Expression{Reads: port.PredicateInputs{Container: true}, Answer: func(f decision.Facts) bool { return f.Container.Name == "named" }}
	g, err := decision.NewGraph(decision.Fields{Name: "container", Enter: "container.name == 'named'", Revision: 1, Start: "review", Steps: []decision.Step{{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview}}})
	if err != nil {
		t.Fatal(err)
	}
	h.s, err = decide.New([]decision.Graph{g}, engine, nil, porttest.NewScreener(), spend.NewMeter(h.u, 100, time.Now), spend.DefaultPrices(), h.u, time.Now, decide.Options{Tick: time.Millisecond}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h.start(t)
	e := event(t, "p", 0)
	h.store(t, e)
	if err = h.u.Do(t.Context(), func(r port.Repos) error {
		return r.Containers().Put(t.Context(), ledger.Container{ID: "web", Name: "named"})
	}); err != nil {
		t.Fatal(err)
	}
	h.s.Publish(e)
	cs, _ := h.wait(t, 1)
	if len(cs) != 1 || cs[0].ContainerName != "named" {
		t.Fatal(cs)
	}
}
