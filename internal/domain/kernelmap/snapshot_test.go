package kernelmap_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/kernelmap"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestEnrichWithLedgerBuildsHookBridgesAndSubsystems(t *testing.T) {
	t0 := time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC)
	cid := ledger.ContainerID("11223344556677889900aabbccddeef")
	e, err := ledger.NewEntry(ledger.EntryFields{
		At:     t0,
		Node:   "ometsuke-lab",
		Kind:   ledger.KindKprobe,
		Hook:   "tcp_connect",
		Policy: "ometsuke-reverse-shell",
		Process: ledger.ProcessRef{
			ExecID:    "exec-1",
			PID:       500,
			Binary:    "/usr/bin/bash",
			Container: cid,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	snap := kernelmap.Snapshot{
		Live: true,
		UserNodes: []kernelmap.ProcessNode{
			{PID: 500, PPID: 1, Name: "bash", Binary: "/usr/bin/bash", Space: kernelmap.SpaceUser, ContainerID: string(cid)},
		},
	}
	enriched := kernelmap.EnrichWithLedger(snap, []ledger.Entry{e}, map[ledger.ContainerID]string{cid: "api-prod"})
	if len(enriched.Bridges) != 1 {
		t.Fatalf("bridges = %d, want 1", len(enriched.Bridges))
	}
	if enriched.Bridges[0].KernelSubsystem != "network" || enriched.Bridges[0].Container != "api-prod" {
		t.Fatalf("unexpected bridge: %+v", enriched.Bridges[0])
	}
	if enriched.UserNodes[0].RecentEvents != 1 || enriched.UserNodes[0].Container != "api-prod" {
		t.Fatalf("unexpected enriched user node: %+v", enriched.UserNodes[0])
	}
}
