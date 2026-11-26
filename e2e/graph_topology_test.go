package e2e

import (
	"slices"
	"testing"
)

func TestGraphTopologyExposesBranchesAndTheRecordedCase(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .94)
	p, _ := startLab(t)
	id := p.waitingDecision().ID
	type edge struct{ From, To, Answer, Label string }
	var v struct {
		Topology struct {
			Name, Enter, Start string
			Revision           int
			Judge              struct{ Name, Version string }
			Nodes              []struct{ ID, Kind, Label, Rule string }
			Edges              []edge
			Recorded           struct {
				CaseID string `json:"case_id"`
				To     string
				Nodes  []string
				Edges  []edge
			}
		}
	}
	p.getJSON("/api/v1/graphs?graph=exec-in-container", &v)
	g := v.Topology
	if g.Name != "exec-in-container" || g.Revision != 1 || g.Enter == "" || g.Start != "writable-path" || g.Judge.Name != "jev" || g.Judge.Version != "jev-1.14.0" {
		t.Fatal("missing the installed graph identity, entry rule or pinned judge")
	}
	ids := make(map[string]string)
	for _, n := range g.Nodes {
		ids[n.ID] = n.Kind
		if n.Label == "" {
			t.Errorf("missing node label for %s", n.ID)
		}
	}
	if len(ids) != 8 || ids["close"] != "close" || ids["propose-kill"] != "action" || ids["to-a-person"] != "action" || len(g.Edges) != 9 {
		t.Fatal("an installed step, a terminal or an exit is missing")
	}
	if !slices.Contains(g.Edges, edge{"dropped", "to-a-person", "uncertain", "may have been dropped"}) {
		t.Fatal("uncertain branch is missing its target or description")
	}
	want := []string{"writable-path", "dropped", "called-out", "confident", "propose-isolate"}
	seen := g.Recorded
	if seen.CaseID != id || seen.To != "/decisions/"+id || !slices.Equal(seen.Nodes, want) || len(seen.Edges) != len(want)-1 {
		t.Fatal("the recorded route does not identify the real replay case and each visited node")
	}
	for i, e := range seen.Edges {
		if e.From != want[i] || e.To != want[i+1] || e.Answer != "yes" {
			t.Fatal("the recorded route does not match the case answers")
		}
	}
}
