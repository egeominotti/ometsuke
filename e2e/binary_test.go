package e2e

import (
	"bufio"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const containerID = "9c41d07be2a1f3c5d8e0b7a6c4f2e1d"

func TestBinaryReadsEveryLedgerPageInOrder(t *testing.T) {
	p := start(t, "")
	want := p.entries(11, 5*time.Second)
	const first = "/api/v1/entries?limit=2"
	path := first
	for i := 0; i < len(want); i += 2 {
		var page wirePage
		p.getJSON(path, &page)
		if len(page.Entries) != min(2, len(want)-i) {
			t.Fatalf("page starting at %d has %d entries", i, len(page.Entries))
		}
		for j, entry := range page.Entries {
			if entry.ID != want[i+j].ID {
				t.Fatalf("entry %d = %s, want %s", i+j, entry.ID, want[i+j].ID)
			}
		}
		more := i+len(page.Entries) < len(want)
		if (page.Next != nil) != more {
			t.Fatalf("page starting at %d: next cursor present = %t, want %t", i, page.Next != nil, more)
		}
		if more {
			path = first + "&before=" + url.QueryEscape(*page.Next)
		}
	}
}

func TestBinaryPrintsVersion(t *testing.T) {
	out, err := exec.Command(binary, "-version").Output()
	if err != nil {
		t.Fatalf("ometsuke -version: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != "ometsuke dev" {
		t.Fatalf("output = %q, want %q", got, "ometsuke dev")
	}
}

func TestBinaryServesRecording(t *testing.T) {
	p := start(t, "")
	entries := p.entries(11, 5*time.Second)

	kprobe := entries[1]
	if kprobe.Kind != "kprobe" {
		t.Fatalf("entry 1 kind = %q, want kprobe", kprobe.Kind)
	}
	var detail wireDetail
	p.getJSON("/api/v1/entries/"+kprobe.ID, &detail)
	if detail.Container.Name != "checkout-api" {
		t.Errorf("container name = %q, want checkout-api", detail.Container.Name)
	}
	if got, want := lineageBinaries(detail.Lineage), []string{"/bin/sh", "/bin/sh", "/usr/bin/node"}; !same(got, want) {
		t.Errorf("lineage = %v, want %v", got, want)
	}

	var tree wireTree
	p.getJSON("/api/v1/containers/"+containerID+"/tree", &tree)
	if len(tree.Roots) != 1 || tree.Roots[0].Process.Binary != "/usr/bin/node" {
		t.Errorf("roots = %+v, want the single root /usr/bin/node", tree.Roots)
	}
	if tree.Truncated == nil || *tree.Truncated {
		t.Errorf("truncated = %v, want false for a tree of a few processes", tree.Truncated)
	}
}

func TestBinaryStreamsLive(t *testing.T) {
	p := start(t, "", "-replay-speed", "50")
	req, err := http.NewRequest(http.MethodGet, p.base+"/api/v1/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET stream: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stream status = %d", resp.StatusCode)
	}

	got := make(chan wireEntry, 1)
	failed := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
		event := ""
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "event: "):
				event = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: ") && event == "entry":
				var e wireEntry
				if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &e); err != nil {
					failed <- "data line is not an entry: " + err.Error()
					return
				}
				got <- e
				return
			}
		}
		failed <- "stream ended without an entry event"
	}()
	select {
	case e := <-got:
		if e.ID == "" || e.Kind == "" || e.Process.Binary == "" {
			t.Errorf("streamed entry looks empty: %+v", e)
		}
	case msg := <-failed:
		t.Fatal(msg)
	case <-time.After(10 * time.Second):
		t.Fatal("no entry event within 10 seconds")
	}
}

func TestBinaryShutsDownCleanly(t *testing.T) {
	p := start(t, "")
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatalf("exit status: %v, want 0", err)
	}
}

func TestBinaryRefusesNonLoopback(t *testing.T) {
	p := spawn(t, "-replay", fixture(t), "-data", filepath.Join(t.TempDir(), "data"), "-listen", "0.0.0.0:0")
	select {
	case <-p.exited:
	case <-time.After(5 * time.Second):
		t.Fatal("ometsuke kept running on a non-loopback address")
	}
	if code := exitCode(p.err); code != 2 {
		t.Errorf("exit status = %d, want 2", code)
	}
	if !strings.Contains(p.stderr.String(), "loopback") {
		t.Errorf("stderr %q does not name loopback", p.stderr.String())
	}
}

func TestBinaryRefusesARecordingThatIsNotAFile(t *testing.T) {
	data := filepath.Join(t.TempDir(), "data")
	p := spawn(t, "-replay", t.TempDir(), "-data", data, "-listen", testListenAddr)
	select {
	case <-p.exited:
	case <-time.After(5 * time.Second):
		t.Fatal("ometsuke kept running on a recording that is a directory")
	}
	if code := exitCode(p.err); code != 1 {
		t.Errorf("exit status = %d, want 1", code)
	}
	if stderr := p.stderr.String(); !strings.Contains(stderr, "not a regular file") {
		t.Errorf("stderr %q does not say the recording is not a file", stderr)
	}
	if _, err := os.Stat(data); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the data directory was created: %v", err)
	}
}

func TestBinaryRestartKeepsOneCopy(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	first := start(t, dir)
	first.entries(11, 5*time.Second)
	if err := first.stop(5 * time.Second); err != nil {
		t.Fatalf("first run exit: %v", err)
	}
	second := start(t, dir)
	second.entries(11, 5*time.Second)
	time.Sleep(200 * time.Millisecond) // let a duplicate show up, if any
	second.entries(11, time.Second)
}
