package e2e

import (
	"path/filepath"
	"testing"
	"time"
)

// The lab recording: real Tetragon v1.8.0 events from a Debian 13 VM.
const (
	labContainer = "79468db89ca1f24eedc282e9a74ba93" // as Tetragon reports it
	labFullID    = "79468db89ca1f24eedc282e9a74ba9342ccc977f9f6a867393ba020b956195d1"
)

type (
	labProcess struct {
		ExecID       string  `json:"exec_id"`
		ParentExecID string  `json:"parent_exec_id"`
		PID          int     `json:"pid"`
		Binary       string  `json:"binary"`
		Args         string  `json:"args"`
		Exited       *string `json:"exited"`
		ExitStatus   *int    `json:"exit_status"`
		ReplacedBy   *string `json:"replaced_by"`
	}
	labEntry struct {
		ID         string     `json:"id"`
		Kind       string     `json:"kind"`
		Severity   string     `json:"severity"`
		ExitStatus *int       `json:"exit_status"`
		Process    labProcess `json:"process"`
	}
	labDetail struct {
		Entry     labEntry   `json:"entry"`
		Process   labProcess `json:"process"`
		Container struct{ ID, Name, Image string }
		Lineage   []labProcess `json:"lineage"`
	}
)

// startLab runs the binary on the lab recording and waits for its 53 entries.
func startLab(t *testing.T) (*proc, []labEntry) {
	t.Helper()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", filepath.Join(t.TempDir(), "data"),
		"-replay", filepath.Join(root, "testdata", "recordings", "lab-docker-exec.jsonl"))
	p.base = "http://" + addr
	p.waitReady()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var page struct{ Entries []labEntry }
		p.getJSON("/api/v1/entries?limit=100", &page)
		if len(page.Entries) == 53 {
			return p, page.Entries
		}
		if time.Now().After(deadline) {
			t.Fatalf("want 53 entries within 5 s, got %d", len(page.Entries))
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// find returns the newest entry of kind whose process runs binary.
func find(t *testing.T, es []labEntry, kind, binary string) labEntry {
	t.Helper()
	for _, e := range es {
		if e.Kind == kind && e.Process.Binary == binary {
			return e
		}
	}
	t.Fatalf("no %s entry of %s", kind, binary)
	return labEntry{}
}

func TestBinaryOnARealRecording(t *testing.T) {
	p, es := startLab(t)

	// The SSH command that ran docker before it was installed.
	exit := find(t, es, "exit", "/bin/bash")
	var d labDetail
	p.getJSON("/api/v1/entries/"+exit.ID, &d)
	if d.Entry.ExitStatus == nil || *d.Entry.ExitStatus != 127 || d.Process.ExitStatus == nil || *d.Process.ExitStatus != 127 {
		t.Errorf("bash exit: entry status %v, process status %v, want 127", d.Entry.ExitStatus, d.Process.ExitStatus)
	}

	// runc's /proc/self/exe replaced its own image with /dev/fd/6, pid 21420.
	next := find(t, es, "exec", "/dev/fd/6")
	var r labDetail
	for _, e := range es {
		if e.Kind == "exec" && e.Process.ExecID == next.Process.ParentExecID {
			p.getJSON("/api/v1/entries/"+e.ID, &r)
		}
	}
	if r.Process.Binary != "/proc/self/exe" || r.Process.PID != 21420 {
		t.Fatalf("the parent of /dev/fd/6 = %+v, want /proc/self/exe in pid 21420", r.Process)
	}
	if r.Process.ReplacedBy == nil || *r.Process.ReplacedBy != next.Process.ExecID || r.Process.Exited == nil || r.Process.ExitStatus != nil {
		t.Errorf("/proc/self/exe = %+v, want closed and replaced by %s without a status", r.Process, next.Process.ExecID)
	}

	// The host binary under /tmp: its parent, the scenario's bash, started before the recording.
	host := find(t, es, "kprobe", "/tmp/.h/hostfetch")
	var h labDetail
	p.getJSON("/api/v1/entries/"+host.ID, &h)
	if len(h.Lineage) == 0 || h.Lineage[0].Binary != "/usr/bin/bash" || h.Lineage[0].Args != "/home/ometsuke/scenario.sh" {
		t.Errorf("host kprobe lineage = %+v, want the scenario's bash first", h.Lineage)
	}

	// The in-container binary connecting out is critical, in the named container.
	kprobe := find(t, es, "kprobe", "/tmp/.x/kworkerd")
	var k labDetail
	p.getJSON("/api/v1/entries/"+kprobe.ID, &k)
	if k.Entry.Severity != "critical" || k.Container.Name != "lab-scenario" || k.Container.Image != "debian:trixie-slim" {
		t.Errorf("kworkerd kprobe: severity %q container %+v, want critical in lab-scenario", k.Entry.Severity, k.Container)
	}

	// The container by its short and full Docker ID.
	for _, id := range []string{labFullID[:12], labFullID, labContainer} {
		var tree wireTree
		p.getJSON("/api/v1/containers/"+id+"/tree", &tree)
		if len(tree.Roots) == 0 {
			t.Errorf("tree of %s has no roots", id)
		}
		var page wirePage
		p.getJSON("/api/v1/entries?limit=100&container="+id, &page)
		if len(page.Entries) == 0 {
			t.Errorf("entries of %s: none", id)
		}
	}
}
