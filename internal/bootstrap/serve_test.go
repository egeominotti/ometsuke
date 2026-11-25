package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

const (
	fixture     = "../../testdata/recordings/checkout-attack.jsonl"
	containerID = "9c41d07be2a1f3c5d8e0b7a6c4f2e1d"
)

// running is a Serve call on a loopback port.
type running struct {
	base   string
	cancel context.CancelFunc
	done   chan error
}

// listen returns a listener on a free loopback port.
func listen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return ln
}

// start serves the fixture from dataDir on a free loopback port.
func start(t *testing.T, dataDir string) *running {
	t.Helper()
	return startOn(t, listen(t), Config{DataDir: dataDir, Replay: fixture})
}

// startOn runs Serve with cfg on ln, its Listen set to ln's address.
func startOn(t *testing.T, ln net.Listener, cfg Config) *running {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	r := &running{base: "http://" + ln.Addr().String(), cancel: cancel, done: make(chan error, 1)}
	cfg.Listen = ln.Addr().String()
	go func() { r.done <- Serve(ctx, cfg, ln, slog.New(slog.NewTextHandler(io.Discard, nil)), nil) }()
	t.Cleanup(func() { cancel(); <-r.done })
	return r
}

// stop cancels Serve and returns what it returned, failing after 5 seconds.
func (r *running) stop(t *testing.T) error {
	t.Helper()
	r.cancel()
	select {
	case err := <-r.done:
		r.done <- err // for the cleanup
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return within 5 seconds of cancel")
		return nil
	}
}

func get(t *testing.T, url string, into any) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d", url, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(into); err != nil {
		t.Fatalf("decode %s: %v", url, err)
	}
}

// entries polls until the API lists n entries (newest first).
func (r *running) entries(t *testing.T, n int) []apitypes.Entry {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		var page apitypes.EntryPage
		resp, err := http.Get(r.base + "/api/v1/entries?limit=20")
		if err == nil {
			err = json.NewDecoder(resp.Body).Decode(&page)
			resp.Body.Close()
		}
		if err == nil && len(page.Entries) == n {
			return page.Entries
		}
		if time.Now().After(deadline) {
			t.Fatalf("want %d entries within 3 s, got %d (err %v)", n, len(page.Entries), err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func binaries(ps []apitypes.Process) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Binary)
	}
	return out
}

func nodeBinaries(ns []apitypes.TreeNode) []string {
	out := make([]string, 0, len(ns))
	for _, n := range ns {
		out = append(out, n.Process.Binary)
	}
	return out
}

func equal(a, b []string) bool { return fmt.Sprint(a) == fmt.Sprint(b) }

func TestServeEndToEnd(t *testing.T) {
	r := start(t, filepath.Join(t.TempDir(), "data"))
	entries := r.entries(t, 11)

	if entries[0].Kind != apitypes.Kind("exit") {
		t.Errorf("entry 0 kind = %q, want exit", entries[0].Kind)
	}
	if entries[1].Kind != apitypes.Kind("kprobe") || entries[1].Severity != apitypes.Severity("critical") {
		t.Errorf("entry 1 = %s/%s, want kprobe/critical", entries[1].Kind, entries[1].Severity)
	}

	var detail apitypes.EntryDetail
	get(t, r.base+"/api/v1/entries/"+entries[1].ID, &detail)
	if got, want := binaries(detail.Lineage), []string{"/bin/sh", "/bin/sh", "/usr/bin/node"}; !equal(got, want) {
		t.Errorf("lineage = %v, want %v", got, want)
	}
	if detail.Container.Name != "checkout-api" {
		t.Errorf("container name = %q, want checkout-api", detail.Container.Name)
	}

	var tree apitypes.ProcessTree
	get(t, r.base+"/api/v1/containers/"+containerID+"/tree", &tree)
	if got := nodeBinaries(tree.Roots); !equal(got, []string{"/usr/bin/node"}) {
		t.Fatalf("roots = %v, want [/usr/bin/node]", got)
	}
	root := tree.Roots[0]
	if got := nodeBinaries(root.Children); !equal(got, []string{"/usr/bin/tar", "/bin/sh"}) {
		t.Fatalf("root children = %v, want [/usr/bin/tar /bin/sh]", got)
	}
	if got := nodeBinaries(root.Children[1].Children); !equal(got, []string{"/bin/sh", "/usr/bin/curl"}) {
		t.Errorf("sh children = %v, want [/bin/sh /usr/bin/curl]", got)
	}

	if err := r.stop(t); err != nil {
		t.Errorf("Serve returned %v after cancel, want nil", err)
	}
}

func TestServeTwiceKeepsOneCopy(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	first := start(t, dir)
	first.entries(t, 11)
	if err := first.stop(t); err != nil {
		t.Fatalf("first Serve: %v", err)
	}
	second := start(t, dir)
	second.entries(t, 11)
	// Give a duplicate time to show up, then count again.
	time.Sleep(200 * time.Millisecond)
	second.entries(t, 11)
	if err := second.stop(t); err != nil {
		t.Fatalf("second Serve: %v", err)
	}
}

func TestServeServesTheConsole(t *testing.T) {
	r := start(t, filepath.Join(t.TempDir(), "data"))
	for _, path := range []string{"/", "/events"} {
		resp, err := http.Get(r.base + path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/html; charset=utf-8" {
			t.Fatalf("GET %s = %d %s, want 200 text/html", path, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
		if !strings.Contains(string(body), `<div id="root"></div>`) {
			t.Errorf("GET %s is not the console's index:\n%s", path, body)
		}
	}
}
