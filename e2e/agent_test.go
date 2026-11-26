package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
)

// wireAgent is the answer of GET /api/v1/agent.
type wireAgent struct {
	State   string  `json:"state"`
	Socket  string  `json:"socket"`
	Since   *string `json:"since"`
	Filter  string  `json:"filter"`
	Problem *string `json:"problem"`
}

// fakeTetragon serves the lab recording on a socket in the test process.
func fakeTetragon(t *testing.T) *tetragontest.Server {
	t.Helper()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	return tetragontest.Start(t, tetragontest.Options{Recording: filepath.Join(root, "testdata", "recordings", "lab-docker-exec.jsonl")})
}

// startWithout runs the binary with neither -tetragon nor -replay on dir.
func startWithout(t *testing.T, dir string) *proc {
	t.Helper()
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", dir)
	p.base = "http://" + addr
	p.waitReady()
	return p
}

// agent reads GET /api/v1/agent.
func (p *proc) agent() wireAgent {
	p.t.Helper()
	var a wireAgent
	p.getJSON("/api/v1/agent", &a)
	return a
}

// waitAgent polls the agent until its state is want, at most 5 s, and
// returns every state it saw on the way.
func (p *proc) waitAgent(want string) []string {
	p.t.Helper()
	var seen []string
	deadline := time.Now().Add(5 * time.Second)
	for {
		a := p.agent()
		if len(seen) == 0 || seen[len(seen)-1] != a.State {
			seen = append(seen, a.State)
		}
		if a.State == want {
			return seen
		}
		if time.Now().After(deadline) {
			p.t.Fatalf("the agent went %v, not to %s within 5 s", seen, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// connect posts socket to connectAgent from the console's own origin with
// this run's token, and returns the status and the problem's title and
// detail, if any.
func (p *proc) connect(socket string) (int, string, string) {
	p.t.Helper()
	body, _ := json.Marshal(map[string]string{"socket": socket})
	req, err := http.NewRequest(http.MethodPost, p.base+"/api/v1/agent/connect", strings.NewReader(string(body)))
	if err != nil {
		p.t.Fatal(err)
	}
	req.Header.Set("Origin", p.base)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Ometsuke-Token", p.token())
	resp, err := client.Do(req)
	if err != nil {
		p.t.Fatalf("POST connect: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var problem struct{ Title, Detail string }
	_ = json.Unmarshal(raw, &problem)
	return resp.StatusCode, problem.Title, problem.Detail
}

// count polls the ledger until it holds n entries, at most 5 s.
func (p *proc) count(n int) {
	p.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var page struct{ Entries []json.RawMessage }
		p.getJSON("/api/v1/entries?limit="+strconv.Itoa(max(n, 100)), &page)
		if len(page.Entries) == n {
			return
		}
		if time.Now().After(deadline) {
			p.t.Fatalf("want %d entries within 5 s, got %d", n, len(page.Entries))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestFirstRunConnects(t *testing.T) {
	fake := fakeTetragon(t)
	p := startWithout(t, filepath.Join(t.TempDir(), "data"))
	if a := p.agent(); a.State != "none" || a.Socket != "" {
		t.Fatalf("agent at start = %+v, want none", a)
	}
	p.count(0)
	if status, title, detail := p.connect(fake.Addr()); status != http.StatusNoContent {
		t.Fatalf("connect = %d %q %q, want 204", status, title, detail)
	}
	p.count(53)
	if a := p.agent(); a.State != "connected" || a.Socket != fake.Addr() || a.Since == nil {
		t.Errorf("agent = %+v, want connected to the fake", a)
	}
}

func TestConnectionSurvivesARestart(t *testing.T) {
	fake := fakeTetragon(t)
	dir := filepath.Join(t.TempDir(), "data")
	p := startWithout(t, dir)
	if status, _, _ := p.connect(fake.Addr()); status != http.StatusNoContent {
		t.Fatalf("connect = %d, want 204", status)
	}
	p.count(53)
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatalf("stop: %v", err)
	}
	next := startWithout(t, dir)
	next.waitAgent("connected")
	if a := next.agent(); a.Socket != fake.Addr() {
		t.Errorf("after a restart the agent is %+v, want the kept socket", a)
	}
	next.count(53) // the recording, sent again on the new stream, is stored once
}

func TestStreamBreak(t *testing.T) {
	fake := fakeTetragon(t)
	p := startWithout(t, filepath.Join(t.TempDir(), "data"))
	if status, _, _ := p.connect(fake.Addr()); status != http.StatusNoContent {
		t.Fatalf("connect = %d, want 204", status)
	}
	p.count(53)
	fake.Break()
	seen := p.waitAgent("reconnecting")
	seen = append(seen, p.waitAgent("connected")...)
	if a := p.agent(); a.Problem != nil {
		t.Errorf("connected again with a problem: %q", *a.Problem)
	}
	t.Logf("states: %v", seen)
	deadline := time.Now().Add(5 * time.Second)
	for {
		fake.Send(`{"process_exec":{"process":{"exec_id":"ZTJlLWFmdGVyLWJyZWFr","pid":4242,"binary":"/usr/bin/true","arguments":"after-break","start_time":"2026-11-25T12:30:00Z"}},"node_name":"lab","time":"2026-11-25T12:30:00Z"}`)
		var page struct {
			Entries []struct{ Process struct{ Args string } }
		}
		p.getJSON("/api/v1/entries?limit=100", &page)
		if len(page.Entries) == 54 && page.Entries[0].Process.Args == "after-break" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the line sent after the break did not arrive once within 5 s: %d entries", len(page.Entries))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestConnectRefusals(t *testing.T) {
	p := startWithout(t, filepath.Join(t.TempDir(), "data"))
	dir, err := os.MkdirTemp("", "om")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	missing := filepath.Join(dir, "tetragon.sock")
	status, title, detail := p.connect("unix://" + missing)
	if status != http.StatusBadGateway || title != "Tetragon did not answer" || !strings.Contains(detail, missing) {
		t.Errorf("a missing socket: %d %q %q, want 502 naming it", status, title, detail)
	}
	if a := p.agent(); a.State != "none" {
		t.Errorf("after a refused connect the agent is %+v, want none", a)
	}
	if status, title, _ := p.connect("tcp://127.0.0.1:54321"); status != http.StatusBadRequest || title != "Not a Tetragon socket" {
		t.Errorf("a TCP address: %d %q, want 400", status, title)
	}

	replaying := start(t, "")
	if status, title, _ := replaying.connect("unix://" + missing); status != http.StatusConflict || title != "This instance replays a recording." {
		t.Errorf("while replaying: %d %q, want 409", status, title)
	}
	if a := replaying.agent(); a.State != "replay" {
		t.Errorf("a replay's agent is %+v, want replay", a)
	}
}
