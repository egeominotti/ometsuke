package decision_test

import (
	"context"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
)

type plainOracle struct{}

func (plainOracle) Read(context.Context, decision.Step, decision.Facts) (bool, error) {
	return true, nil
}
func (plainOracle) Judge(context.Context, decision.Step, decision.Facts) (decision.Judgment, error) {
	return decision.Judgment{}, nil
}

type investigatingOracle struct {
	plainOracle
	ans  decision.Answer
	note string
}

func (o investigatingOracle) Investigate(context.Context, decision.Step, decision.Facts) (decision.Answer, string, error) {
	return o.ans, o.note, nil
}

func investigatedGraph(t *testing.T) decision.Graph {
	t.Helper()
	g, err := decision.NewGraph(decision.Fields{
		Name:     "ai-triage",
		Revision: 1,
		Enter:    `entry.kind == "exec"`,
		Start:    "investigate",
		Steps: []decision.Step{
			{
				Name:        "investigate",
				Kind:        decision.KindInvestigated,
				Ask:         "Does the lineage look malicious?",
				Proposition: "The process lineage shows unauthorized lateral movement.",
				Evidence:    decision.Evidence{Scope: decision.ScopeProcessTree, Window: time.Minute, MaxEntries: 20},
				Exits: map[decision.Answer]string{
					decision.Yes:       "isolate",
					decision.No:        decision.Close,
					decision.Uncertain: "review",
				},
			},
			{Name: "isolate", Kind: decision.KindAction, Propose: decision.ProposeIsolate},
			{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview},
		},
	})
	if err != nil {
		t.Fatalf("NewGraph: %v", err)
	}
	return g
}

func TestWalkInvestigatedRoutesByVerdictAndFallsBackWithoutInvestigator(t *testing.T) {
	g := investigatedGraph(t)

	// Plain Oracle (no Investigator) takes Uncertain -> review.
	route, out, err := decision.Walk(t.Context(), g, decision.Facts{}, plainOracle{})
	if err != nil || out.Propose != decision.ProposeReview || !route.Uncertain() {
		t.Fatalf("plain oracle = %+v, %+v, %v", route, out, err)
	}

	// Investigator returning Yes -> isolate, carrying note in hop.Rule.
	route, out, err = decision.Walk(t.Context(), g, decision.Facts{}, investigatingOracle{ans: decision.Yes, note: "Matched unauthorized shell chain."})
	if err != nil || out.Propose != decision.ProposeIsolate || route.Uncertain() || route.Hops[0].Rule != "Matched unauthorized shell chain." {
		t.Fatalf("yes investigator = %+v, %+v, %v", route, out, err)
	}

	// Investigator returning No -> Close.
	_, out, err = decision.Walk(t.Context(), g, decision.Facts{}, investigatingOracle{ans: decision.No, note: "Expected deploy script."})
	if err != nil || !out.Closed {
		t.Fatalf("no investigator = %+v, %v", out, err)
	}
}
