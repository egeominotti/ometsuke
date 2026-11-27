package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"
	"syscall"
	"testing"
	"time"
)

// client opens one connection per request, so no spare connection is left
// idle on the server when the process is stopped.
var client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

// fixture is the recorded attack the tests replay.
func fixture(t *testing.T) string {
	t.Helper()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(root, "testdata", "recordings", "checkout-attack.jsonl")
}

const testListenAddr = "127.0.0.1:0"

var listeningAddress = regexp.MustCompile(` level=INFO msg=listening addr=(127\.0\.0\.1:[1-9][0-9]{0,4})\r?\n`)

func TestReadinessWaitsForCompleteListeningLine(t *testing.T) {
	const partial = "time=2026-11-27T12:00:00Z level=INFO msg=listening addr=127.0.0.1:54"
	if match := listeningAddress.FindStringSubmatch(partial); match != nil {
		t.Fatalf("readiness accepted a partial address: %s", match[1])
	}
	match := listeningAddress.FindStringSubmatch(partial + "321\n")
	if match == nil || match[1] != "127.0.0.1:54321" {
		t.Fatalf("complete listening address: %v", match)
	}
}

func TestReadinessUsesThePortBoundByTheChild(t *testing.T) {
	p := spawn(t, "-listen", "127.0.0.1:0", "-data", t.TempDir(), "-replay", fixture(t))
	p.waitReady()
	if p.base == "" || p.base == "http://127.0.0.1:0" || p.token() == "" {
		t.Fatal("readiness did not identify the process that issued the console link")
	}
}

// proc is one running ometsuke process.
type proc struct {
	t      *testing.T
	cmd    *exec.Cmd
	base   string
	stderr *syncBuffer
	exited chan struct{}
	err    error // the Wait result, valid once exited is closed
}

// syncBuffer is the standard error of a process, safe to read while the
// process writes it: a test reads the console's link from it.
type syncBuffer struct {
	mu      sync.Mutex
	buf     bytes.Buffer
	changed chan struct{}
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n, err := b.buf.Write(p)
	if b.changed != nil {
		close(b.changed)
		b.changed = nil
	}
	return n, err
}

// snapshot pairs the current bytes with the next write under the same lock.
func (b *syncBuffer) snapshot() (string, <-chan struct{}) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.changed == nil {
		b.changed = make(chan struct{})
	}
	return b.buf.String(), b.changed
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// spawn starts the binary with args and returns without waiting for it to
// serve. Cleanup stops it and, if the test failed, prints its stderr.
func spawn(t *testing.T, args ...string) *proc {
	t.Helper()
	p := &proc{t: t, stderr: &syncBuffer{}, exited: make(chan struct{})}
	p.cmd = exec.Command(binary, args...)
	p.cmd.Stderr = p.stderr
	if err := p.cmd.Start(); err != nil {
		t.Fatalf("start ometsuke: %v", err)
	}
	go func() { p.err = p.cmd.Wait(); close(p.exited) }()
	t.Cleanup(func() {
		p.stop(5 * time.Second)
		if t.Failed() {
			t.Logf("ometsuke stderr:\n%s", consoleLink.ReplaceAllString(p.stderr.String(), "Open the console: ${1}/#k=[redacted]\n"))
		}
	})
	return p
}

// start runs the binary on the fixture, a fresh data directory (unless dir is
// set) and a free loopback port, and waits until the API answers.
func start(t *testing.T, dir string, extra ...string) *proc {
	t.Helper()
	if dir == "" {
		dir = filepath.Join(t.TempDir(), "data")
	}
	args := append([]string{"-listen", testListenAddr, "-data", dir, "-replay", fixture(t)}, extra...)
	p := spawn(t, args...)
	p.waitReady()
	return p
}

// waitReady uses the port the child actually bound, including in private-link
// mode, then checks that its entries endpoint is serving.
func (p *proc) waitReady() {
	p.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-p.exited:
			p.t.Fatalf("ometsuke exited before it answered: %v", p.err)
		default:
		}
		if p.base == "" {
			match := listeningAddress.FindStringSubmatch(p.stderr.String())
			if match == nil {
				time.Sleep(25 * time.Millisecond)
				continue
			}
			p.base = "http://" + match[1]
		}
		resp, err := client.Get(p.base + "/api/v1/entries")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	p.t.Fatal("ometsuke did not answer within 5 seconds")
}

// stop sends SIGINT, waits up to d for the exit and kills the process after
// that. It returns the exit error from Wait.
func (p *proc) stop(d time.Duration) error {
	select {
	case <-p.exited:
		return p.err
	default:
	}
	_ = p.cmd.Process.Signal(syscall.SIGINT)
	select {
	case <-p.exited:
	case <-time.After(d):
		_ = p.cmd.Process.Kill()
		<-p.exited
		p.t.Errorf("ometsuke did not exit within %v of SIGINT", d)
	}
	return p.err
}

// exitCode is the process's exit status, or -1 if it was not an exit.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	}
	return -1
}

// getJSON GETs path and decodes the 200 response into v.
func (p *proc) getJSON(path string, v any) {
	p.t.Helper()
	resp, err := client.Get(p.base + path)
	if err != nil {
		p.t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		p.t.Fatalf("GET %s = %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		p.t.Fatalf("decode %s: %v", path, err)
	}
}

// The wire shapes the tests read (api/openapi.yaml), reduced to what they use.
type (
	wireProcess struct {
		ExecID string `json:"exec_id"`
		Binary string `json:"binary"`
	}
	wireEntry struct {
		ID       string      `json:"id"`
		Kind     string      `json:"kind"`
		Severity string      `json:"severity"`
		Process  wireProcess `json:"process"`
	}
	wirePage struct {
		Entries []wireEntry `json:"entries"`
		Next    *string     `json:"next"`
	}
	wireDetail struct {
		Entry     wireEntry `json:"entry"`
		Container struct {
			Name string `json:"name"`
		} `json:"container"`
		Lineage []wireProcess `json:"lineage"`
	}
	wireNode struct {
		Process  wireProcess `json:"process"`
		Children []wireNode  `json:"children"`
	}
	wireTree struct {
		Roots     []wireNode `json:"roots"`
		Truncated *bool      `json:"truncated"`
	}
)

// entries polls until the API lists n entries within d, newest first.
func (p *proc) entries(n int, d time.Duration) []wireEntry {
	p.t.Helper()
	deadline := time.Now().Add(d)
	for {
		var page wirePage
		resp, err := client.Get(p.base + "/api/v1/entries?limit=50")
		if err == nil {
			err = json.NewDecoder(resp.Body).Decode(&page)
			resp.Body.Close()
		}
		if err == nil && len(page.Entries) == n {
			return page.Entries
		}
		if time.Now().After(deadline) {
			p.t.Fatalf("want %d entries within %v, got %d (err %v)", n, d, len(page.Entries), err)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func lineageBinaries(ps []wireProcess) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Binary)
	}
	return out
}

func same(a, b []string) bool { return fmt.Sprint(a) == fmt.Sprint(b) }
