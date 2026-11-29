package forensics_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestDiffSweepsDetectsNewPersistenceModulesAndTaint(t *testing.T) {
	t0 := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	base := forensics.BuildSweepReport(t0, forensics.RawHostSweep{
		Hostname:      "prod-1",
		Live:          true,
		LoadedModules: 40,
		Persistence:   []forensics.PersistenceArtifact{{Category: "cron", Path: "/etc/cron.d/e2scrub", Detail: "clean"}},
	}, 2)
	curr := forensics.BuildSweepReport(t0.Add(15*time.Minute), forensics.RawHostSweep{
		Hostname:          "prod-1",
		Live:              true,
		TaintMask:         1 << 12,
		LoadedModules:     41,
		SuspiciousModules: []string{"evil_lkm"},
		Persistence: []forensics.PersistenceArtifact{
			{Category: "cron", Path: "/etc/cron.d/e2scrub", Detail: "clean"},
			{Category: "ld-preload", Path: "/etc/ld.so.preload", Detail: "/tmp/hook.so"},
		},
	}, 2)

	diff := forensics.DiffSweeps(&base, curr)
	if !diff.HasBaseline || !diff.DriftDetected || !diff.TaintChanged {
		t.Fatalf("expected drift & taint change, got %+v", diff)
	}
	if len(diff.AddedPersistence) != 1 || len(diff.AddedSuspiciousMods) != 1 || diff.AddedSuspiciousMods[0] != "evil_lkm" {
		t.Fatalf("unexpected added items: %+v", diff)
	}
}

func TestWatchlistImportSTIXCSVAndRealtimeMatch(t *testing.T) {
	stix := `{"type":"bundle","objects":[
		{"type":"indicator","name":"C2 Node","pattern":"[ipv4-addr:value = '198.51.100.42']"},
		{"type":"indicator","name":"Bad Binary","pattern":"[file:hashes.'SHA-256' = 'deadbeefcafebabe1234']"}
	]}`
	items, err := forensics.ParseWatchlistImport("stix", stix, "threat-feed")
	if err != nil || len(items) != 2 {
		t.Fatalf("stix parse failed: err=%v items=%+v", err, items)
	}

	csvText := "kind,value,label,severity,mitre\nport,4444,Metasploit default,critical,T1059\ndomain,evil.example,C2 domain,high,T1071\n"
	csvItems, err := forensics.ParseWatchlistImport("csv", csvText, "soc")
	if err != nil || len(csvItems) != 2 {
		t.Fatalf("csv parse failed: err=%v items=%+v", err, csvItems)
	}

	e := ledger.Entry{
		At:      time.Now().UTC(),
		Hook:    "tcp_connect",
		Args:    []string{"198.51.100.42:4444", "https://evil.example/payload"},
		Process: ledger.ProcessRef{PID: 4242, Binary: "/usr/bin/curl"},
	}
	all := append(items, csvItems...)
	hits := forensics.MatchEntryAgainstWatchlist(e, all)
	if len(hits) != 3 {
		t.Fatalf("expected 3 realtime watchlist matches (ip, port, domain), got %d: %+v", len(hits), hits)
	}
}
