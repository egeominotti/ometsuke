package ledger_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func proc(id, parent ledger.ExecID, started int) ledger.Process {
	return ledger.Process{
		ExecID:  id,
		Parent:  parent,
		Started: time.Date(2026, 11, 25, 12, 0, started, 0, time.UTC),
	}
}

func lookup(ps ...ledger.Process) func(ledger.ExecID) (ledger.Process, bool) {
	m := map[ledger.ExecID]ledger.Process{}
	for _, p := range ps {
		m[p.ExecID] = p
	}
	return func(id ledger.ExecID) (ledger.Process, bool) {
		p, ok := m[id]
		return p, ok
	}
}

func ids(ps []ledger.Process) []ledger.ExecID {
	out := make([]ledger.ExecID, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.ExecID)
	}
	return out
}

func sameIDs(got []ledger.Process, want ...ledger.ExecID) bool {
	g := ids(got)
	if len(g) != len(want) {
		return false
	}
	for i := range g {
		if g[i] != want[i] {
			return false
		}
	}
	return true
}

func TestLineageStopsAtMissingParent(t *testing.T) {
	a, b, c := proc("a", "ghost", 1), proc("b", "a", 2), proc("c", "b", 3)
	got := ledger.Lineage(c, lookup(a, b, c), ledger.LineageLimit)
	if !sameIDs(got, "b", "a") {
		t.Errorf("got %v, want [b a]", ids(got))
	}
}

func TestLineageStopsAtEmptyParent(t *testing.T) {
	a, b := proc("a", "", 1), proc("b", "a", 2)
	if got := ledger.Lineage(b, lookup(a, b), ledger.LineageLimit); !sameIDs(got, "a") {
		t.Errorf("got %v, want [a]", ids(got))
	}
}

func TestLineageStopsAtCycleAndLimit(t *testing.T) {
	a, b := proc("a", "b", 1), proc("b", "a", 2)
	if got := ledger.Lineage(a, lookup(a, b), ledger.LineageLimit); !sameIDs(got, "b") {
		t.Errorf("cycle: got %v, want [b]", ids(got))
	}
	a2, b2, c2 := proc("a", "", 1), proc("b", "a", 2), proc("c", "b", 3)
	if got := ledger.Lineage(c2, lookup(a2, b2, c2), 1); !sameIDs(got, "b") {
		t.Errorf("limit: got %v, want [b]", ids(got))
	}
}

func TestForest(t *testing.T) {
	ps := []ledger.Process{
		proc("c2", "r", 2),
		proc("orphan", "ghost", 0),
		proc("r", "", 1),
		proc("c1", "r", 1),
		proc("tie", "", 1),
	}
	got := ledger.Forest(ps)
	if len(got) != 3 {
		t.Fatalf("got %d roots, want 3", len(got))
	}
	if got[0].Process.ExecID != "orphan" || got[1].Process.ExecID != "r" || got[2].Process.ExecID != "tie" {
		t.Errorf("roots = %v %v %v", got[0].Process.ExecID, got[1].Process.ExecID, got[2].Process.ExecID)
	}
	kids := got[1].Children
	if len(kids) != 2 || kids[0].Process.ExecID != "c1" || kids[1].Process.ExecID != "c2" {
		t.Errorf("children = %+v", kids)
	}
}

func TestFoldExecReplacementsCollapsesSameProcessChain(t *testing.T) {
	sh := proc("sh", "runc", 4)
	runcFinal := proc("runc", "runc-init", 3)
	runcInit := proc("runc-init", "runc-exe", 2)
	runcInit.ReplacedBy = "runc"
	runcExe := proc("runc-exe", "systemd", 1)
	runcExe.ReplacedBy = "runc-init"
	systemd := proc("systemd", "", 0)

	raw := []ledger.Process{sh, runcFinal, runcInit, runcExe, systemd}
	folded := ledger.FoldExecReplacements(raw)
	if !sameIDs(folded, "sh", "runc", "systemd") {
		t.Fatalf("folded = %v, want [sh runc systemd]", ids(folded))
	}
}
