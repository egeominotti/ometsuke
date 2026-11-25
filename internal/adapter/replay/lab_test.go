package replay_test

import (
	"context"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/replay"
	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/view"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// lab is the curated real recording: Tetragon v1.8.0 on Debian 13, kernel
// 6.12.118, 2026-11-25. Line numbers below count from 1.
const lab = "../../../testdata/recordings/lab-docker-exec.jsonl"

// labLedger replays the lab recording through ingest into the shared fake
// store and returns the recorded entries in order with a view on the store.
func labLedger(t *testing.T) ([]ledger.Entry, *view.Service) {
	t.Helper()
	r, err := replay.Open(lab, replay.Options{})
	if err != nil {
		t.Fatal(err)
	}
	entries := collect(t, r)
	if len(entries) != 53 || r.Skipped() != 0 {
		t.Fatalf("lab recording: %d entries, %d skipped, want 53 and 0", len(entries), r.Skipped())
	}
	store := porttest.NewStore()
	if err := ingest.New(r, r, store, &porttest.Recorder{}, ingest.Config{}, nil).Run(context.Background()); err != nil {
		t.Fatalf("ingest: %v", err)
	}
	return entries, view.New(store)
}

func detail(t *testing.T, v *view.Service, e ledger.Entry) ledger.Detail {
	t.Helper()
	d, err := v.Entry(context.Background(), e.ID)
	if err != nil {
		t.Fatalf("Entry(%s): %v", e.ID, err)
	}
	return d
}

func lineageBinaries(ps []ledger.Process) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Binary)
	}
	return out
}

func TestLabHostKprobeHasThePreRecordingParent(t *testing.T) {
	es, v := labLedger(t)
	kprobe := es[16] // line 17: /tmp/.h/hostfetch connecting out from the host
	if kprobe.Kind != ledger.KindKprobe || kprobe.Process.Binary != "/tmp/.h/hostfetch" {
		t.Fatalf("line 17 = %s %s", kprobe.Kind, kprobe.Process.Binary)
	}
	d := detail(t, v, kprobe)
	if len(d.Lineage) != 1 || d.Lineage[0].Binary != "/usr/bin/bash" || d.Lineage[0].Args != "/home/ometsuke/scenario.sh" {
		t.Fatalf("lineage = %v, want the scenario's bash, whose exec is not in the recording", lineageBinaries(d.Lineage))
	}
	if d.Lineage[0].ExecSeen || d.Lineage[0].Cwd != "/home/ometsuke" {
		t.Errorf("parent = %+v, want inferred, with its cwd", d.Lineage[0])
	}
}

func TestLabContainerKprobeLineageCrossesTheReplacedContainerd(t *testing.T) {
	es, v := labLedger(t)
	d := detail(t, v, es[46]) // line 47: /tmp/.x/kworkerd connecting out from the container
	want := []string{"/bin/sh", "/usr/sbin/runc", "/usr/bin/containerd-shim-runc-v2", "/usr/bin/containerd-shim-runc-v2",
		"/usr/bin/containerd", "/proc/self/fd/16", "/usr/lib/systemd/systemd"}
	if got := lineageBinaries(d.Lineage); len(got) != len(want) || got[4] != want[4] || got[5] != want[5] || got[6] != want[6] {
		t.Fatalf("lineage = %v, want %v", got, want)
	}
	ctrd, fd16 := d.Lineage[4], d.Lineage[5]
	if !ctrd.Exited.IsZero() || ctrd.ReplacedBy != "" {
		t.Errorf("containerd = exited %v replaced_by %q, want running", ctrd.Exited, ctrd.ReplacedBy)
	}
	if fd16.ReplacedBy != ctrd.ExecID || !fd16.Exited.Equal(es[4].At) || fd16.ExitStatus != nil {
		t.Errorf("/proc/self/fd/16 = exited %v replaced_by %q status %v, want replaced by containerd at %v",
			fd16.Exited, fd16.ReplacedBy, fd16.ExitStatus, es[4].At)
	}
	if d.Entry.Severity != ledger.SeverityCritical || d.Process.InInitTree {
		t.Errorf("kworkerd: severity %v in_init_tree %v, want critical and false (docker exec)", d.Entry.Severity, d.Process.InInitTree)
	}
}

func TestLabExecWithoutCloneClosesTheImage(t *testing.T) {
	es, v := labLedger(t)
	first, second := es[24], es[25] // lines 25, 26: pid 21420 /proc/self/exe, then /dev/fd/6
	d := detail(t, v, first)
	if d.Process.ReplacedBy != second.Process.ExecID || !d.Process.Exited.Equal(second.At) || d.Process.ExitStatus != nil {
		t.Errorf("/proc/self/exe = exited %v replaced_by %q status %v, want replaced by %s at %v",
			d.Process.Exited, d.Process.ReplacedBy, d.Process.ExitStatus, second.Process.ExecID, second.At)
	}
	d = detail(t, v, second)
	if d.Process.ReplacedBy != "" || d.Process.ExitStatus == nil || *d.Process.ExitStatus != 0 || d.Process.Exited.IsZero() {
		t.Errorf("/dev/fd/6 = %+v, want exited with status 0", d.Process)
	}
}

func TestLabExitStatus127(t *testing.T) {
	es, v := labLedger(t)
	exit := es[2] // line 3: bash -c "…; docker --version" before docker was installed
	d := detail(t, v, exit)
	if d.Entry.ExitStatus == nil || *d.Entry.ExitStatus != 127 || d.Process.ExitStatus == nil || *d.Process.ExitStatus != 127 {
		t.Fatalf("entry status %v, process status %v, want 127 both", d.Entry.ExitStatus, d.Process.ExitStatus)
	}
	if d.Process.Binary != "/bin/bash" || !d.Process.ExecSeen {
		t.Errorf("process = %+v, want the bash whose exec is line 1", d.Process)
	}
}
