package tetragonmap

import (
	"bufio"
	"os"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// lab is the curated real recording: Tetragon v1.8.0 on Debian 13, kernel
// 6.12.118, 2026-11-25.
const lab = "../../../../testdata/recordings/lab-docker-exec.jsonl"

// labAt maps line n of the lab recording, counting from 1.
func labAt(t *testing.T, n int) ledger.Entry {
	t.Helper()
	f, err := os.Open(lab)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for i := 1; sc.Scan(); i++ {
		if i == n {
			e, err := Entry(parse(t, sc.Bytes()))
			if err != nil {
				t.Fatalf("line %d: %v", n, err)
			}
			return e
		}
	}
	t.Fatalf("lab recording has no line %d (%v)", n, sc.Err())
	return ledger.Entry{}
}

func status(p *uint32) any {
	if p == nil {
		return nil
	}
	return *p
}

func TestExitStatus(t *testing.T) {
	if e := labAt(t, 3); e.Kind != ledger.KindExit || status(e.ExitStatus) != uint32(127) {
		t.Errorf("line 3: kind %s status %v, want exit 127", e.Kind, status(e.ExitStatus))
	}
	// Tetragon leaves out a zero status, which protojson reads as 0.
	if e := labAt(t, 7); status(e.ExitStatus) != uint32(0) || e.ExitSignal != "" {
		t.Errorf("line 7: status %v signal %q, want 0 and none", status(e.ExitStatus), e.ExitSignal)
	}
	if e := labAt(t, 52); status(e.ExitStatus) != uint32(0) || e.ExitSignal != "SIGKILL" {
		t.Errorf("line 52: status %v signal %q, want 0 and SIGKILL", status(e.ExitStatus), e.ExitSignal)
	}
	for _, n := range []int{1, 47} {
		if e := labAt(t, n); e.ExitStatus != nil {
			t.Errorf("line %d (%s): status %v, want none", n, e.Kind, status(e.ExitStatus))
		}
	}
}

func TestReplacesParent(t *testing.T) {
	for n, want := range map[int]bool{
		25: false, // /proc/self/exe, exec after clone
		26: true,  // /dev/fd/6 replaces /proc/self/exe in pid 21420
		5:  true,  // /usr/bin/containerd replaces /proc/self/fd/16 in pid 17027
		2:  false, // an exit, although its flags lack clone
		47: false, // a kprobe
	} {
		if got := labAt(t, n).ReplacesParent; got != want {
			t.Errorf("line %d: ReplacesParent = %v, want %v", n, got, want)
		}
	}
	// A procFS exec has no clone flag but names its real parent.
	if entryAt(t, 2).ReplacesParent {
		t.Error("checkout-attack line 2 (procFS): ReplacesParent = true, want false")
	}
}

// TestNoCloneWithAnotherPIDIsNotAReplacement covers Tetragon's fallback in
// AddExecEvent: when the exec's own entry was missing from execve_map, the
// parent is the Linux parent, a different process, although the clone flag
// is absent.
func TestNoCloneWithAnotherPIDIsNotAReplacement(t *testing.T) {
	line := `{"process_exec":{"process":{"exec_id":"b","pid":20,"binary":"/bin/b","flags":"execve","parent_exec_id":"a"},` +
		`"parent":{"exec_id":"a","pid":10,"binary":"/bin/a","flags":"execve clone"}},"node_name":"n","time":"2026-11-25T12:00:00Z"}`
	e, err := Entry(parse(t, []byte(line)))
	if err != nil {
		t.Fatal(err)
	}
	if e.ReplacesParent {
		t.Error("ReplacesParent = true for a parent in another pid")
	}
}

func TestParentProcess(t *testing.T) {
	e := labAt(t, 47)
	p := e.ParentProcess
	if p.ExecID != e.Process.Parent || p.PID != 21466 || p.Binary != "/bin/sh" || p.Cwd != "/" {
		t.Errorf("parent = %+v", p)
	}
	if p.Container != "79468db89ca1f24eedc282e9a74ba93" || status(p.AUID) != uint32(4294967295) || p.Started.IsZero() {
		t.Errorf("parent container/auid/started = %q/%v/%v", p.Container, status(p.AUID), p.Started)
	}
	if entryAt(t, 1).ParentProcess != (ledger.ProcessRef{}) {
		t.Error("checkout-attack line 1 has no parent object, want a zero ParentProcess")
	}
}

func TestCwdAndAUID(t *testing.T) {
	e := labAt(t, 1)
	if e.Process.Cwd != "/home/ometsuke" || status(e.Process.AUID) != uint32(1000) {
		t.Errorf("line 1: cwd %q auid %v", e.Process.Cwd, status(e.Process.AUID))
	}
	if k := labAt(t, 47); k.Process.Cwd != "/" || status(k.Process.AUID) != uint32(4294967295) {
		t.Errorf("line 47: cwd %q auid %v", k.Process.Cwd, status(k.Process.AUID))
	}
	line := `{"process_exec":{"process":{"exec_id":"x","pid":1,"binary":"/bin/x"}},"node_name":"n","time":"2026-11-25T12:00:00Z"}`
	e, err := Entry(parse(t, []byte(line)))
	if err != nil {
		t.Fatal(err)
	}
	if e.Process.AUID != nil || e.Process.Cwd != "" {
		t.Errorf("an event without auid or cwd: auid %v cwd %q, want nil and empty", status(e.Process.AUID), e.Process.Cwd)
	}
}
