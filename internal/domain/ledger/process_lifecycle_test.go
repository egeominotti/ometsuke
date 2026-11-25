package ledger_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// The exec IDs below are the real ones of the lab recording (Tetragon v1.8.0,
// Debian 13, 2026-11-25): pid 21420 ran /proc/self/exe with a clone, then
// replaced its image with /dev/fd/6 by an exec without one.
const (
	selfExe   ledger.ExecID = "b21ldHN1a2UtbGFiOjU5OTIwNDQxMDY1NjoyMTQyMA=="
	devFd6    ledger.ExecID = "b21ldHN1a2UtbGFiOjU5OTIwNzA1NzYyMzoyMTQyMA=="
	runcParen ledger.ExecID = "b21ldHN1a2UtbGFiOjU5OTIwMDY5OTUzODoyMTQxMg=="
)

func mustEntry(t *testing.T, f ledger.EntryFields) ledger.Entry {
	t.Helper()
	f.Node = "ometsuke-lab"
	e, err := ledger.NewEntry(f)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// upsert merges ps into a map the way a ProcessRepository does.
func upsert(store map[ledger.ExecID]ledger.Process, ps []ledger.Process) {
	for _, p := range ps {
		if old, ok := store[p.ExecID]; ok {
			p = old.Merge(p)
		}
		store[p.ExecID] = p
	}
}

func TestExecWithoutCloneClosesTheReplacedImage(t *testing.T) {
	t0 := time.Date(2026, 11, 25, 12, 27, 56, 124157224, time.UTC)
	t1 := time.Date(2026, 11, 25, 12, 27, 56, 126804432, time.UTC)
	exitAt := time.Date(2026, 11, 25, 12, 27, 56, 153534000, time.UTC)
	first := mustEntry(t, ledger.EntryFields{At: t0, Kind: ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: selfExe, Parent: runcParen, PID: 21420, Binary: "/proc/self/exe", Started: t0}})
	second := mustEntry(t, ledger.EntryFields{At: t1, Kind: ledger.KindExec, ReplacesParent: true,
		Process:       ledger.ProcessRef{ExecID: devFd6, Parent: selfExe, PID: 21420, Binary: "/dev/fd/6", Started: t1},
		ParentProcess: ledger.ProcessRef{ExecID: selfExe, Parent: runcParen, PID: 21420, Binary: "/proc/self/exe", Started: t0}})
	exit := mustEntry(t, ledger.EntryFields{At: exitAt, Kind: ledger.KindExit, ExitStatus: new(uint32(0)),
		Process: ledger.ProcessRef{ExecID: devFd6, Parent: selfExe, PID: 21420, Binary: "/dev/fd/6"}})

	store := map[ledger.ExecID]ledger.Process{}
	upsert(store, ledger.ProcessUpdates([]ledger.Entry{first, second, exit}))

	old := store[selfExe]
	if !old.Exited.Equal(t1) || old.ReplacedBy != devFd6 {
		t.Errorf("replaced image: exited %v replaced_by %q, want %v and %q", old.Exited, old.ReplacedBy, t1, devFd6)
	}
	if old.ExitStatus != nil || old.ExitSignal != "" {
		t.Errorf("replaced image: status %v signal %q, want none: it did not exit", old.ExitStatus, old.ExitSignal)
	}
	if old.Binary != "/proc/self/exe" || !old.ExecSeen {
		t.Errorf("replaced image lost its exec record: %+v", old)
	}
	cur := store[devFd6]
	if !cur.Exited.Equal(exitAt) || cur.ReplacedBy != "" || cur.ExitStatus == nil || *cur.ExitStatus != 0 {
		t.Errorf("new image = %+v, want exited at %v with status 0", cur, exitAt)
	}
}

func TestExecWithCloneLeavesTheParentRunning(t *testing.T) {
	t0 := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	child := mustEntry(t, ledger.EntryFields{At: t0, Kind: ledger.KindExec,
		Process:       ledger.ProcessRef{ExecID: "child", Parent: "sh", PID: 2},
		ParentProcess: ledger.ProcessRef{ExecID: "sh", PID: 1, Binary: "/bin/sh"}})
	store := map[ledger.ExecID]ledger.Process{}
	upsert(store, ledger.ProcessUpdates([]ledger.Entry{child}))
	if p := store["sh"]; !p.Exited.IsZero() || p.ReplacedBy != "" || p.Binary != "/bin/sh" {
		t.Errorf("parent = %+v, want running /bin/sh", p)
	}
}

// TestContainerdReplacedOnceInLineage follows the real lineage of the lab's
// containerd, pid 17027: systemd exec'd /proc/self/fd/16, which replaced
// itself with /usr/bin/containerd. The walk still passes both images, and
// only the first is closed.
func TestContainerdReplacedOnceInLineage(t *testing.T) {
	const (
		systemd ledger.ExecID = "b21ldHN1a2UtbGFiOjExMDAwMDAwMDox"
		fd16    ledger.ExecID = "b21ldHN1a2UtbGFiOjQwMzg2MjgzMjc5ODoxNzAyNw=="
		ctrd    ledger.ExecID = "b21ldHN1a2UtbGFiOjQwMzg2NDk2NjQ1MjoxNzAyNw=="
		shim    ledger.ExecID = "shim"
	)
	t0 := time.Date(2026, 11, 25, 12, 24, 40, 782579247, time.UTC)
	t1 := time.Date(2026, 11, 25, 12, 24, 40, 784712732, time.UTC)
	es := []ledger.Entry{
		mustEntry(t, ledger.EntryFields{At: t0, Kind: ledger.KindExec,
			Process:       ledger.ProcessRef{ExecID: fd16, Parent: systemd, PID: 17027, Binary: "/proc/self/fd/16"},
			ParentProcess: ledger.ProcessRef{ExecID: systemd, Parent: "b21ldHN1a2UtbGFiOjE6MA==", PID: 1, Binary: "/usr/lib/systemd/systemd"}}),
		mustEntry(t, ledger.EntryFields{At: t1, Kind: ledger.KindExec, ReplacesParent: true,
			Process:       ledger.ProcessRef{ExecID: ctrd, Parent: fd16, PID: 17027, Binary: "/usr/bin/containerd"},
			ParentProcess: ledger.ProcessRef{ExecID: fd16, Parent: systemd, PID: 17027, Binary: "/proc/self/fd/16"}}),
		mustEntry(t, ledger.EntryFields{At: t1.Add(time.Minute), Kind: ledger.KindExec,
			Process:       ledger.ProcessRef{ExecID: shim, Parent: ctrd, PID: 21394, Binary: "/usr/bin/containerd-shim-runc-v2"},
			ParentProcess: ledger.ProcessRef{ExecID: ctrd, Parent: fd16, PID: 17027, Binary: "/usr/bin/containerd"}}),
	}
	store := map[ledger.ExecID]ledger.Process{}
	upsert(store, ledger.ProcessUpdates(es))
	got := ledger.Lineage(store[shim], func(id ledger.ExecID) (ledger.Process, bool) {
		p, ok := store[id]
		return p, ok
	}, ledger.LineageLimit)
	if !sameIDs(got, ctrd, fd16, systemd) {
		t.Fatalf("lineage = %v, want containerd, /proc/self/fd/16, systemd", ids(got))
	}
	if !got[0].Exited.IsZero() || got[0].ReplacedBy != "" {
		t.Errorf("containerd = %+v, want running", got[0])
	}
	if !got[1].Exited.Equal(t1) || got[1].ReplacedBy != ctrd {
		t.Errorf("/proc/self/fd/16 = %+v, want replaced by containerd at %v", got[1], t1)
	}
	if got[2].Binary != "/usr/lib/systemd/systemd" || got[2].ExecSeen {
		t.Errorf("systemd = %+v, want inferred from the parent object", got[2])
	}
}

func TestEveryEventUpsertsItsParent(t *testing.T) {
	t0 := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	parent := ledger.ProcessRef{ExecID: "bash", PID: 21300, Binary: "/usr/bin/bash", Cwd: "/home/ometsuke", AUID: new(uint32(1000))}
	for _, kind := range []ledger.Kind{ledger.KindExec, ledger.KindExit, ledger.KindKprobe} {
		e := mustEntry(t, ledger.EntryFields{At: t0, Kind: kind, Hook: "h",
			Process: ledger.ProcessRef{ExecID: "x", Parent: "bash"}, ParentProcess: parent})
		store := map[ledger.ExecID]ledger.Process{}
		upsert(store, ledger.ProcessUpdates([]ledger.Entry{e}))
		got, ok := store["bash"]
		if !ok || got.Binary != "/usr/bin/bash" || got.Cwd != "/home/ometsuke" || got.AUID == nil || *got.AUID != 1000 {
			t.Errorf("%s: parent = %+v, %v", kind, got, ok)
		}
		if got.ExecSeen || !got.Exited.IsZero() {
			t.Errorf("%s: parent = %+v, want inferred and running", kind, got)
		}
	}
}

func TestMergeExecSeenBeatsInferred(t *testing.T) {
	inferred := ledger.Process{ExecID: "x", Binary: "/bin/old", Cwd: "/"}
	seen := ledger.Process{ExecSeen: true, ExecID: "x", Binary: "/bin/sh", PID: 7}
	for name, got := range map[string]ledger.Process{
		"inferred first": inferred.Merge(seen),
		"seen first":     seen.Merge(inferred),
	} {
		if got.Binary != "/bin/sh" || got.PID != 7 || got.Cwd != "/" || !got.ExecSeen {
			t.Errorf("%s: got %+v, want the exec record filled from the inferred one", name, got)
		}
	}
}

func TestMergeNeverReopens(t *testing.T) {
	exited := time.Date(2026, 11, 25, 12, 1, 0, 0, time.UTC)
	closed := ledger.Process{ExecID: "x", Exited: exited,
		ExitStatus: new(uint32(127)), ExitSignal: "", ReplacedBy: ""}
	for name, newer := range map[string]ledger.Process{
		"inferred": {ProcessRef: ledger.ProcessRef{ExecID: "x", Binary: "/bin/bash"}},
		"exec":     {ExecSeen: true, ProcessRef: ledger.ProcessRef{ExecID: "x", Binary: "/bin/bash"}},
	} {
		got := closed.Merge(newer)
		if !got.Exited.Equal(exited) || got.ExitStatus == nil || *got.ExitStatus != 127 {
			t.Errorf("%s: got %+v, want still exited with 127", name, got)
		}
	}
	replaced := ledger.Process{ExecID: "x", Exited: exited, ReplacedBy: "y"}
	if got := replaced.Merge(ledger.Process{ExecSeen: true, ExecID: "x"}); got.ReplacedBy != "y" || !got.Exited.Equal(exited) {
		t.Errorf("replaced: got %+v, want still replaced by y", got)
	}
}

func TestExitCarriesItsStatus(t *testing.T) {
	at := time.Date(2026, 11, 25, 12, 23, 9, 320070213, time.UTC)
	e := mustEntry(t, ledger.EntryFields{At: at, Kind: ledger.KindExit, ExitStatus: new(uint32(127)),
		Process: ledger.ProcessRef{ExecID: "bash", Binary: "/bin/bash"}})
	ps := ledger.ProcessUpdates([]ledger.Entry{e})
	if len(ps) != 1 || ps[0].ExitStatus == nil || *ps[0].ExitStatus != 127 || !ps[0].Exited.Equal(at) {
		t.Fatalf("updates = %+v, want one exited with status 127", ps)
	}
}

func TestEveryEventUpsertsItsOwnProcess(t *testing.T) {
	t0 := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	for _, kind := range []ledger.Kind{ledger.KindKprobe, ledger.KindTracepoint, ledger.KindLSM, ledger.KindUprobe, ledger.KindUSDT, ledger.KindLoader} {
		e := mustEntry(t, ledger.EntryFields{At: t0, Kind: kind, Hook: "h",
			Process: ledger.ProcessRef{ExecID: "x", Parent: "p", Binary: "/tmp/x", Container: "c"}})
		store := map[ledger.ExecID]ledger.Process{}
		upsert(store, ledger.ProcessUpdates([]ledger.Entry{e}))
		got, ok := store["x"]
		if !ok || got.Binary != "/tmp/x" || got.Container != "c" || got.ExecSeen || !got.Exited.IsZero() {
			t.Errorf("%s: process = %+v, %v, want an inferred, running record", kind, got, ok)
		}
	}
	// A later kprobe never overwrites what the exec recorded.
	exec := mustEntry(t, ledger.EntryFields{At: t0, Kind: ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: "x", Binary: "/tmp/x", Args: "-c real"}})
	kprobe := mustEntry(t, ledger.EntryFields{At: t0.Add(time.Second), Kind: ledger.KindKprobe, Hook: "h",
		Process: ledger.ProcessRef{ExecID: "x", Binary: "/tmp/other", Args: "-c other"}})
	store := map[ledger.ExecID]ledger.Process{}
	upsert(store, ledger.ProcessUpdates([]ledger.Entry{exec, kprobe}))
	if p := store["x"]; p.Binary != "/tmp/x" || p.Args != "-c real" || !p.ExecSeen {
		t.Errorf("after exec then kprobe = %+v, want the exec record", p)
	}
}
