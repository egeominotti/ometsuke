package forensics_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

func TestRunIOCScanAcrossAllFourPillars(t *testing.T) {
	now := time.Date(2026, 11, 29, 17, 0, 0, 0, time.UTC)
	entries := []ledger.Entry{{
		ID:      "e1",
		At:      now,
		Kind:    ledger.KindKprobe,
		Hook:    "security_file_open",
		Process: ledger.ProcessRef{PID: 500, Binary: "/usr/bin/cat"},
		Args:    []string{"/etc/shadow"},
	}}
	memOv := memmap.HostOverview{
		Processes: []memmap.ProcessSummary{{
			PID: 700, Name: "implant", Binary: "/tmp/implant", MemfdExecCount: 1, RWXCount: 2,
		}},
	}
	fwSnap := firewallmap.Snapshot{
		Flows: []firewallmap.FlowEdge{{
			Workload: "web", Binary: "/usr/bin/curl", PID: 900, Protocol: "tcp",
			DestAddr: "169.254.169.254", DestPort: 4444, Verdict: firewallmap.VerdictFlagged, LastAt: now,
		}},
	}
	dfir := forensics.HostSweepReport{
		Persistence: []forensics.PersistenceArtifact{{Category: "ld-preload", Path: "/etc/ld.so.preload", Detail: "/tmp/libx.so"}},
	}
	hashes := map[uint32]string{700: "deadbeefcafebabe1234567890abcdef"}

	res := forensics.RunIOCScan(now, "lab", forensics.IOCQuery{
		IncludeBuiltin: true,
		Hashes:         []string{"deadbeefcafe"},
		Patterns:       []string{"implant"},
	}, entries, memOv, fwSnap, dfir, hashes)

	if res.TotalMatches < 5 {
		t.Fatalf("TotalMatches = %d, want >= 5 (got %+v)", res.TotalMatches, res.Matches)
	}
	sources := make(map[string]bool)
	for _, m := range res.Matches {
		sources[m.Source] = true
	}
	for _, want := range []string{"ledger", "memory", "network", "persistence"} {
		if !sources[want] {
			t.Errorf("missing IOC hit from source %q", want)
		}
	}
}
