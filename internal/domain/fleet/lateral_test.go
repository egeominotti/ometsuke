package fleet_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestCorrelateLateralMovementDetectsCrossNodeChain(t *testing.T) {
	now := time.Date(2026, 11, 29, 21, 30, 0, 0, time.UTC)
	nodes := []fleet.Node{
		{ID: "ai-gpu-01", Hostname: "ai-gpu-01", Labels: map[string]string{"ip": "10.30.0.141"}},
		{ID: "db-prod-02", Hostname: "db-prod-02", Labels: map[string]string{"ip": "10.30.0.142"}},
	}
	e1, err := ledger.NewEntry(ledger.EntryFields{
		At:     now.Add(-2 * time.Minute),
		Node:   "ai-gpu-01",
		Kind:   ledger.KindExec,
		Policy: "ometsuke-lateral-ssh-egress",
		Process: ledger.ProcessRef{
			ExecID: "exec-ssh-1",
			PID:    5001,
			Binary: "/usr/bin/ssh",
			Args:   "ssh root@10.30.0.142 id",
		},
	})
	if err != nil {
		t.Fatalf("e1: %v", err)
	}
	e2, err := ledger.NewEntry(ledger.EntryFields{
		At:     now.Add(-1 * time.Minute),
		Node:   "db-prod-02",
		Kind:   ledger.KindKprobe,
		Hook:   "security_file_open",
		Policy: "ometsuke-credential-theft",
		Tags:   []string{"critical"},
		Process: ledger.ProcessRef{
			ExecID: "exec-cat-2",
			PID:    8122,
			Binary: "/usr/bin/cat",
			Args:   "/etc/shadow",
		},
	})
	if err != nil {
		t.Fatalf("e2: %v", err)
	}

	rep := fleet.CorrelateLateralMovement(now, nodes, []ledger.Entry{e1, e2}, 15*time.Minute)
	if rep.EdgeCount != 1 {
		t.Fatalf("EdgeCount = %d, want 1", rep.EdgeCount)
	}
	edge := rep.Edges[0]
	if edge.SourceNode != "ai-gpu-01" || edge.TargetNode != "db-prod-02" {
		t.Fatalf("edge = %s -> %s, want ai-gpu-01 -> db-prod-02", edge.SourceNode, edge.TargetNode)
	}
	if edge.Severity != "critical" || edge.Confidence < 90 || edge.MITRE != "T1021.004" {
		t.Fatalf("unexpected edge scoring: %+v", edge)
	}
	if len(edge.EvidenceIDs) != 2 {
		t.Fatalf("EvidenceIDs = %v, want 2 correlated entries", edge.EvidenceIDs)
	}
}

func TestCorrelateLateralMovementHandlesEmptyInputsSafely(t *testing.T) {
	now := time.Now().UTC()
	rep := fleet.CorrelateLateralMovement(now, nil, nil, 0)
	if rep.EdgeCount != 0 || rep.WindowSec != 900 {
		t.Fatalf("unexpected empty report: %+v", rep)
	}
}
