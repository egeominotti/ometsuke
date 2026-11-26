package decide_test

import (
	"errors"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestGraphsDrawLongestPathAndActualExits(t *testing.T) {
	h := setup(t, nil, 0, "to-person")
	v, err := h.s.View(t.Context(), "screen")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Graphs) != 1 || !v.Graphs[0].Selected || v.Graphs[0].To != "/graphs?graph=screen" || !strings.Contains(v.Graphs[0].Note, "not judging: configure jev in Settings") {
		t.Fatalf("tabs %+v", v.Graphs)
	}
	if len(v.Steps) != 5 {
		t.Fatalf("steps %+v", v.Steps)
	}
	// The fixture lists its review action before isolate, so the equal-length
	// branches at the final predicate draw the no exit.
	for i, want := range []string{"yes", "yes", "yes", "no"} {
		s := v.Steps[i]
		if s.Onward != want {
			t.Errorf("step %d onward %q", i, s.Onward)
		}
	}
	if len(v.Steps[0].Exits) != 1 || v.Steps[0].Exits[0].Then != "record and close" || v.Steps[1].Rule != "no at 0.15, yes at 0.85" || !v.Steps[1].Selected || !v.Steps[4].Action || v.Steps[4].Exits[0].Then != "record the decision" {
		t.Fatalf("steps %+v", v.Steps)
	}
	if v.Question.Judge != "jev 1" || v.Question.Low != "0.15" || v.Answers.BarLabel != "0 no, 0 uncertain, 0 yes" {
		t.Fatalf("question %+v, answers %+v", v.Question, v.Answers)
	}
	if _, err = h.s.View(t.Context(), "missing"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("missing graph: %v", err)
	}
}

func TestGraphRouteIgnoresCasesFromOtherRevisionsAndIncompatibleRecordedHops(t *testing.T) {
	h := setup(t, nil, 0, "person")
	g := graph(t, 0)
	ctx := t.Context()
	view, err := h.s.View(ctx, g.Name())
	if err != nil || view.Topology == nil || view.Topology.Recorded != nil {
		t.Fatal("expected the definition alone with an empty ledger")
	}
	c := casework.Case{Graph: g.Name(), Revision: g.Revision(), State: casework.Waiting, Propose: decision.ProposeReview, OpenedAt: time.Now()}
	for _, pair := range []struct {
		name   string
		answer decision.Answer
	}{{"path", decision.Yes}, {"ask", decision.Uncertain}} {
		s, _ := g.Step(pair.name)
		hop := decision.Hop{Step: s.Name, Kind: s.Kind, Ask: s.Ask, Rule: s.Expr, Answer: pair.answer}
		if s.Kind == decision.KindJudged {
			hop.Judgment = &decision.Judgment{Pin: g.Judge()}
		}
		c.Route.Hops = append(c.Route.Hops, hop)
	}
	err = h.u.Do(ctx, func(r port.Repos) error {
		for _, mutate := range []func(*casework.Case){
			func(*casework.Case) {},
			func(c *casework.Case) { c.Revision++ },
			func(c *casework.Case) { c.Propose = decision.ProposeIsolate },
			func(c *casework.Case) { c.Route.Hops = c.Route.Hops[1:] },
			func(c *casework.Case) {
				c.Route.Hops[1].Judgment = &decision.Judgment{Pin: decision.JudgePin{Name: "other", Version: "model"}}
			},
		} {
			cc := c
			cc.Route.Hops = slices.Clone(c.Route.Hops)
			mutate(&cc)
			cc.Container = ledger.ContainerID(cc.OpenedAt.String())
			if _, err := r.Cases().Add(ctx, cc); err != nil {
				return err
			}
			c.OpenedAt = c.OpenedAt.Add(time.Minute)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	view, err = h.s.View(ctx, g.Name())
	if err != nil {
		t.Fatal(err)
	}
	recorded := view.Topology.Recorded
	if recorded == nil || recorded.CaseID != "0001" || !slices.Equal(recorded.Nodes, []string{"path", "ask", "review"}) {
		t.Fatal("a case from another revision or incompatible path displaced the matching case")
	}
}
