package hostinfo_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
)

func TestScanHostMemoryFromSyntheticProc(t *testing.T) {
	root := t.TempDir()
	// Kernel thread (PID 2) should be skipped
	kdir := filepath.Join(root, "2")
	_ = os.MkdirAll(kdir, 0o755)
	_ = os.WriteFile(filepath.Join(kdir, "stat"), []byte("2 (kthreadd) S 0 0 0 0 -1 2129984 0 0 0 0 0 0 0 0 20 0 1 0 1 0 0\n"), 0o600)

	// User process (PID 1337) with RWX and memfd regions
	udir := filepath.Join(root, "1337")
	_ = os.MkdirAll(udir, 0o755)
	_ = os.WriteFile(filepath.Join(udir, "stat"), []byte("1337 (python3) S 1 1337 1337 0 -1 4194304 0 0 0 0 0 0 0 0 20 0 2 0 100 0 0\n"), 0o600)
	_ = os.WriteFile(filepath.Join(udir, "cmdline"), []byte("/usr/bin/python3\x00app.py\x00"), 0o600)
	_ = os.WriteFile(filepath.Join(udir, "status"), []byte("Name:\tpython3\nVmSize:\t  40960 kB\nVmRSS:\t   8192 kB\nThreads:\t2\nSeccomp:\t2\nNoNewPrivs:\t1\nCapEff:\t0000000000000000\n"), 0o600)
	_ = os.WriteFile(filepath.Join(udir, "smaps_rollup"), []byte("Rss:               8200 kB\nPss:               6100 kB\nShared_Clean:      2400 kB\nPrivate_Dirty:     5800 kB\nAnonymous:         5400 kB\nSwap:                 0 kB\n"), 0o600)
	_ = os.WriteFile(filepath.Join(udir, "maps"), []byte(
		"550000000000-550000080000 r-xp 00000000 08:01 1234 /usr/bin/python3\n"+
			"7f1000000000-7f1000004000 rwxp 00000000 00:00 0\n"+
			"7f1000100000-7f1000110000 r-xp 00000000 00:01 99 /memfd:payload (deleted)\n"+
			"00400000-00401000 r-xp 00000000 08:01 1234 00 (deleted)\n",
	), 0o600)

	procs, live := hostinfo.ScanHostMemoryFrom(root)
	if !live || len(procs) != 1 {
		t.Fatalf("live=%v len=%d, want true, 1", live, len(procs))
	}
	p := procs[0]
	if p.PID != 1337 || !p.MapsReadable || len(p.Regions) != 4 {
		t.Fatalf("unexpected process: %+v", p)
	}
	if p.Totals.PssKB != 6100 || p.Totals.PrivateDirtyKB != 5800 || p.Totals.SeccompMode != 2 || !p.Totals.NoNewPrivs {
		t.Fatalf("unexpected totals: %+v", p)
	}
	if p.Regions[2].Pathname != "/memfd:payload (deleted)" {
		t.Fatalf("memfd pathname = %q, want /memfd:payload (deleted)", p.Regions[2].Pathname)
	}
	if p.Regions[3].Pathname != "00 (deleted)" {
		t.Fatalf("ambiguous pathname sliced wrong column: got %q, want %q", p.Regions[3].Pathname, "00 (deleted)")
	}
}
