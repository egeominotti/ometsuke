package firewallmap_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestBuildSnapshotCorrelatesFlowsVerdictsAndListeners(t *testing.T) {
	now := time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC)
	cid := ledger.ContainerID("aabbccddeeff0011223344556677889")
	e, err := ledger.NewEntry(ledger.EntryFields{
		At:     now,
		Node:   "ometsuke-lab",
		Kind:   ledger.KindKprobe,
		Hook:   "tcp_connect",
		Policy: "ometsuke-cloud-metadata-access",
		Args:   []string{"tcp 10.0.0.5:42000 -> 169.254.169.254:80"},
		Process: ledger.ProcessRef{
			ExecID:    "exec-fw",
			PID:       901,
			Binary:    "/usr/bin/curl",
			Container: cid,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	socks := []firewallmap.SocketInfo{
		{Protocol: "tcp", LocalAddr: "0.0.0.0", LocalPort: 22, State: "LISTEN", Scope: "exposed"},
		{Protocol: "tcp", LocalAddr: "127.0.0.1", LocalPort: 7070, State: "LISTEN", Scope: "loopback"},
	}
	snap := firewallmap.BuildSnapshot(now, "ometsuke-lab", true, socks, nil, []ledger.Entry{e}, map[ledger.ContainerID]string{cid: "api-worker"})
	if snap.TotalListeners != 2 || snap.ExposedListeners != 1 {
		t.Fatalf("listeners total=%d exposed=%d, want 2/1", snap.TotalListeners, snap.ExposedListeners)
	}
	if snap.FlaggedFlows != 1 || snap.Flows[0].DestClass != "cloud-imds" || snap.Flows[0].Workload != "api-worker" {
		t.Fatalf("unexpected flow: %+v", snap.Flows)
	}
}

func TestBuildSnapshotWorkloadCountersSurviveSliceReallocation(t *testing.T) {
	now := time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC)
	gates := []firewallmap.WorkloadGate{
		{Key: "host:node-0", Name: "node-0", Kind: "host", Mode: "enforce"},
	}
	var entries []ledger.Entry
	// Emit flows for 12 distinct workloads + multiple flows on pre-existing gate "node-0"
	// so snap.Workloads reallocates its backing array mid-loop.
	for i := range 12 {
		node := "node-" + string(rune('a'+i))
		if i == 0 || i == 11 {
			node = "node-0"
		}
		e, err := ledger.NewEntry(ledger.EntryFields{
			At:     now.Add(time.Duration(i) * time.Second),
			Node:   node,
			Kind:   ledger.KindKprobe,
			Hook:   "tcp_connect",
			Policy: "ometsuke-cloud-metadata-access",
			Args:   []string{"tcp 10.0.0.5:4200" + string(rune('0'+(i%10))) + " -> 169.254.169.254:80"},
			Process: ledger.ProcessRef{
				ExecID: ledger.ExecID("exec-" + string(rune('a'+i))),
				PID:    uint32(1000 + i),
				Binary: "/usr/bin/curl-" + string(rune('a'+i)),
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		entries = append(entries, e)
	}
	snap := firewallmap.BuildSnapshot(now, "hub", true, nil, gates, entries, nil)
	var found bool
	for _, w := range snap.Workloads {
		if w.Name == "node-0" {
			found = true
			if w.Flows != 2 || w.Flagged != 2 {
				t.Fatalf("node-0 workload counters lost after slice reallocation: flows=%d flagged=%d, want 2/2", w.Flows, w.Flagged)
			}
		}
	}
	if !found {
		t.Fatal("pre-existing workload gate node-0 missing")
	}
}
