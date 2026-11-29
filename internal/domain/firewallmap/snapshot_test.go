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
