package memmap_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

func TestAnalyzeProcessDetectsFilelessAndRWXAnomalies(t *testing.T) {
	now := time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC)
	raw := memmap.RawProcess{
		PID:          4242,
		PPID:         1,
		Name:         "implant",
		Binary:       "/usr/bin/python3",
		ContainerID:  "ctr123",
		MapsReadable: true,
		Totals: memmap.Totals{
			VmSizeKB:       65536,
			RssKB:          14200,
			PssKB:          12000,
			PrivateDirtyKB: 8100,
			AnonKB:         7200,
			SeccompMode:    0,
			NoNewPrivs:     false,
			CapEff:         "000001ffffffffff",
		},
		Regions: []memmap.Region{
			{Start: "550000000000", End: "550000100000", SizeKB: 1024, Perms: "r-xp", Readable: true, Executable: true, Private: true, Pathname: "/usr/bin/python3"},
			{Start: "7f0000000000", End: "7f0000004000", SizeKB: 16, Perms: "rwxp", Readable: true, Writable: true, Executable: true, Private: true, Pathname: ""},
			{Start: "7f0000100000", End: "7f0000110000", SizeKB: 64, Perms: "r-xp", Readable: true, Executable: true, Private: true, Pathname: "/memfd:stage2 (deleted)"},
			{Start: "7f0000200000", End: "7f0000208000", SizeKB: 32, Perms: "r-xp", Readable: true, Executable: true, Private: true, Pathname: "/tmp/libhook.so"},
			{Start: "7fff00000000", End: "7fff00021000", SizeKB: 132, Perms: "rwxp", Readable: true, Writable: true, Executable: true, Private: true, Pathname: "[stack]"},
		},
	}

	entries := []ledger.Entry{{
		ID:       "ev-1",
		At:       now,
		Kind:     ledger.KindKprobe,
		Hook:     "__x64_sys_memfd_create",
		Policy:   "ometsuke-fileless-memfd-exec",
		Severity: ledger.SeverityHigh,
		Process:  ledger.ProcessRef{PID: 4242, Binary: "/usr/bin/python3"},
	}}

	rep := memmap.AnalyzeProcess(now, "lab-vm", true, raw, "web-ctr", entries)
	if rep.TopSeverity != "critical" {
		t.Fatalf("TopSeverity = %q, want critical", rep.TopSeverity)
	}
	if rep.AnomalyScore < 80 {
		t.Fatalf("AnomalyScore = %d, want >= 80", rep.AnomalyScore)
	}
	if len(rep.MemoryEvents) != 1 {
		t.Fatalf("MemoryEvents = %d, want 1", len(rep.MemoryEvents))
	}
	codes := make(map[string]bool)
	for _, f := range rep.Findings {
		codes[f.Code] = true
	}
	for _, want := range []string{"RWX_MAPPING", "ANON_EXEC", "MEMFD_EXEC", "TMP_SHARED_OBJECT", "HEAP_OR_STACK_EXEC", "CAP_PRIV_NO_SECCOMP"} {
		if !codes[want] {
			t.Errorf("missing expected finding %q (got %v)", want, codes)
		}
	}
}

func TestBuildHostOverviewRanksFlaggedFirst(t *testing.T) {
	now := time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC)
	clean := memmap.RawProcess{
		PID: 100, Name: "sshd", Binary: "/usr/sbin/sshd", MapsReadable: true,
		Totals:  memmap.Totals{RssKB: 90000, SeccompMode: 2, NoNewPrivs: true},
		Regions: []memmap.Region{{Start: "1000", End: "2000", SizeKB: 4, Perms: "r-xp", Readable: true, Executable: true, Pathname: "/usr/sbin/sshd"}},
	}
	dirty := memmap.RawProcess{
		PID: 200, Name: "loader", Binary: "/tmp/loader", MapsReadable: true,
		Totals:  memmap.Totals{RssKB: 4000},
		Regions: []memmap.Region{{Start: "7f00", End: "7f10", SizeKB: 16, Perms: "rwxp", Readable: true, Writable: true, Executable: true, Pathname: "/memfd:x (deleted)"}},
	}
	ov := memmap.BuildHostOverview(now, "lab", true, []memmap.RawProcess{clean, dirty}, nil, nil)
	if ov.FlaggedProcesses != 1 || ov.TotalMemfdExec != 1 || ov.TotalRWXRegions != 1 {
		t.Fatalf("unexpected overview counts: %+v", ov)
	}
	if ov.Processes[0].PID != 200 {
		t.Fatalf("top ranked PID = %d, want 200", ov.Processes[0].PID)
	}
}
