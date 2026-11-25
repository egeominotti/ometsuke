package e2e

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestBinaryKnowsAContainerSeenOnlyThroughAKprobe replays one kprobe of a
// process whose exec came before the recording and whose parent is on the
// host, as a docker exec session's is. Its container must still be listed,
// filterable and have a tree.
func TestBinaryKnowsAContainerSeenOnlyThroughAKprobe(t *testing.T) {
	f, err := os.Open(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	var line []byte
	for i := 1; sc.Scan() && i <= 10; i++ {
		line = append(line[:0], sc.Bytes()...) // line 10: the kprobe of kworkerd
	}
	f.Close()
	var ev map[string]any
	if err := json.Unmarshal(line, &ev); err != nil {
		t.Fatal(err)
	}
	kprobe, _ := ev["process_kprobe"].(map[string]any)
	parent, _ := kprobe["parent"].(map[string]any)
	if parent == nil {
		t.Fatalf("line 10 is not a kprobe with a parent: %s", line)
	}
	parent["docker"] = "" // a host parent
	out, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	rec := filepath.Join(t.TempDir(), "kprobe-only.jsonl")
	if err := os.WriteFile(rec, append(out, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}

	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", filepath.Join(t.TempDir(), "data"), "-replay", rec)
	p.base = "http://" + addr
	p.waitReady()
	p.entries(1, 5*time.Second)

	var page wirePage
	p.getJSON("/api/v1/entries?container="+containerID, &page)
	if len(page.Entries) != 1 {
		t.Errorf("entries of the container = %d, want 1", len(page.Entries))
	}
	var tree wireTree
	p.getJSON("/api/v1/containers/"+containerID[:12]+"/tree", &tree)
	if len(tree.Roots) != 1 || tree.Roots[0].Process.Binary != "/tmp/.x/kworkerd" {
		t.Errorf("tree = %+v, want the kprobe's process as its root", tree.Roots)
	}
	var list struct{ Containers []struct{ ID string } }
	p.getJSON("/api/v1/containers", &list)
	if len(list.Containers) != 1 || list.Containers[0].ID != containerID {
		t.Errorf("containers = %+v, want %s", list.Containers, containerID)
	}
}
