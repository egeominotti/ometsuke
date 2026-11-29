package decide

import (
	"context"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type stubInvestigateExplainer struct {
	text string
	err  error
}

func (stubInvestigateExplainer) Protocol() string { return "openai" }
func (stubInvestigateExplainer) Model() string    { return "test-investigator" }
func (stubInvestigateExplainer) Explain(context.Context, port.Brief) (port.Draft, budget.Usage, error) {
	return port.Draft{}, budget.Usage{}, nil
}
func (s stubInvestigateExplainer) Answer(context.Context, port.Brief, string) ([]casework.Claim, budget.Usage, error) {
	if s.err != nil {
		return nil, budget.Usage{}, s.err
	}
	return []casework.Claim{{Text: s.text, Refs: []int{1}}}, budget.Usage{InputTokens: 100, OutputTokens: 20}, nil
}

func TestOracleInvestigateUsesExplainerAndFallsBackSafely(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	store := porttest.NewStore()
	entry := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "e1", Container: "c1", Binary: "/tmp/implant", At: now})
	if err := store.Do(t.Context(), func(r port.Repos) error {
		return porttest.AddEntries(t.Context(), r.Entries(), entry)
	}); err != nil {
		t.Fatal(err)
	}
	g, err := decision.NewGraph(decision.Fields{
		Name:     "ai-graph",
		Revision: 1,
		Enter:    "true",
		Start:    "ai",
		Steps: []decision.Step{
			{
				Name:        "ai",
				Kind:        decision.KindInvestigated,
				Ask:         "Is this malicious?",
				Proposition: "Binary /tmp/implant is an unauthorized payload.",
				Evidence:    decision.Evidence{Scope: decision.ScopeContainer, Window: time.Minute, MaxEntries: 10},
				Exits:       map[decision.Answer]string{decision.Yes: "isolate", decision.No: decision.Close, decision.Uncertain: "review"},
			},
			{Name: "isolate", Kind: decision.KindAction, Propose: decision.ProposeIsolate},
			{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	meter := spend.NewMeter(store, budget.Micros(10_000_000), func() time.Time { return now })
	exprs := &porttest.Expressions{Table: map[string]porttest.Expression{
		"true": {Answer: func(decision.Facts) bool { return true }},
	}}
	svc, err := New([]decision.Graph{g}, exprs, nil, &porttest.Screener{}, meter, spend.DefaultPrices(), store, func() time.Time { return now }, Options{
		Explainer: stubInvestigateExplainer{text: "YES: Executed from /tmp with no image backing."},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	step, _ := g.Step("ai")
	o := &oracle{facts: decision.Facts{Entry: entry}, s: svc, p: svc.programs[0], judging: svc.judging.Load()}
	ans, note, err := o.Investigate(t.Context(), step, o.facts)
	if err != nil || ans != decision.Yes || note != "Executed from /tmp with no image backing." {
		t.Fatalf("Investigate(YES) = %q, %q, %v", ans, note, err)
	}

	// Without a configured explainer, safely falls back to Uncertain.
	svc.SetExplainer(nil)
	ans, _, err = o.Investigate(t.Context(), step, o.facts)
	if err != nil || ans != decision.Uncertain {
		t.Fatalf("Investigate(nil explainer) = %q, %v; want uncertain", ans, err)
	}
}
