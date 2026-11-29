package decide

import (
	"cmp"
	"context"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
)

// Topology is the installed definition and, when one exists, a separately
// identified observed route whose steps agree with that definition.
type Topology struct {
	Name, Enter, Start string
	Revision           int
	Judge              decision.JudgePin
	Nodes              []GraphNode
	Edges              []GraphEdge
	Recorded           *RecordedRoute
}
type GraphNode struct{ ID, Kind, Label, Rule string }
type GraphHop struct {
	From, To string
	Answer   decision.Answer
}
type GraphEdge struct {
	GraphHop
	Label string
}
type RecordedRoute struct {
	CaseID, To string
	Nodes      []string
	Edges      []GraphHop
}

func graphTopology(ctx context.Context, repo port.CaseRepository, g decision.Graph) (*Topology, error) {
	t := &Topology{Name: g.Name(), Revision: g.Revision(), Enter: g.Enter(), Start: g.Start(), Judge: g.Judge()}
	closes := false
	for _, s := range g.Steps() {
		rule := s.Expr
		switch s.Kind {
		case decision.KindJudged:
			rule = fmt.Sprintf("%s (no at %g, yes at %g)", s.Proposition, s.Thresholds.No, s.Thresholds.Yes)
		case decision.KindInvestigated:
			rule = s.Proposition
		case decision.KindAction:
			rule = s.Propose
		}
		t.Nodes = append(t.Nodes, GraphNode{s.Name, string(s.Kind), cmp.Or(s.Ask, s.Name), rule})
		for _, answer := range []decision.Answer{decision.Yes, decision.No, decision.Uncertain} {
			if to, ok := s.Exits[answer]; ok {
				t.Edges = append(t.Edges, GraphEdge{GraphHop{s.Name, to, answer}, s.Says[answer]})
				closes = closes || to == decision.Close
			}
		}
	}
	if closes {
		t.Nodes = append(t.Nodes, GraphNode{ID: decision.Close, Kind: "close", Label: "Record and close"})
	}
	for c, err := range repo.GraphRoutes(ctx, g.Name(), g.Revision()) {
		if err != nil {
			return nil, err
		}
		if t.Recorded = recordedRoute(g, c); t.Recorded != nil {
			break
		}
	}
	return t, nil
}

// Walk records answered steps but no hop for its terminal proposal. Only add
// that terminal if the recorded proposal and the last answered exit agree.
func recordedRoute(g decision.Graph, c port.CaseRoute) *RecordedRoute {
	next := g.Start()
	r := &RecordedRoute{CaseID: words.CaseID(c.ID), To: words.CaseTo(c.ID), Nodes: []string{next}}
	for _, h := range c.Route.Hops {
		s, ok := g.Step(next)
		if !ok || h.Step != next || h.Kind != s.Kind || h.Ask != s.Ask ||
			((h.Kind == decision.KindRead || h.Kind == decision.KindCheck) && h.Rule != "" && h.Rule != s.Expr) ||
			(h.Judgment != nil && h.Judgment.Pin != g.Judge()) ||
			(h.Thresholds != (decision.Thresholds{}) && h.Thresholds != s.Thresholds) ||
			(h.Scope != "" && h.Scope != s.Evidence.Scope) || (h.Says != "" && h.Says != s.Says[h.Answer]) {
			return nil
		}
		to, ok := s.Exits[h.Answer]
		if !ok {
			return nil
		}
		r.Edges = append(r.Edges, GraphHop{next, to, h.Answer})
		r.Nodes = append(r.Nodes, to)
		next = to
	}
	s, ok := g.Step(next)
	if !ok || s.Kind != decision.KindAction || s.Propose != c.Propose {
		return nil
	}
	return r
}
