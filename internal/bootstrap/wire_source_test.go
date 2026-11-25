package bootstrap

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
)

const labRecording = "../../testdata/recordings/lab-docker-exec.jsonl"

// agentState polls GET /api/v1/agent until its state is want.
func (r *running) agentState(t *testing.T, want apitypes.AgentState) apitypes.Agent {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var a apitypes.Agent
		get(t, r.base+"/api/v1/agent", &a)
		if a.State == want {
			return a
		}
		if time.Now().After(deadline) {
			t.Fatalf("the agent is %+v, want %s within 5 s", a, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestNeitherSourceOpensOnFirstRun(t *testing.T) {
	r := startOn(t, listen(t), Config{DataDir: filepath.Join(t.TempDir(), "data")})
	r.agentState(t, apitypes.AgentStateNone)
	var page apitypes.EntryPage
	get(t, r.base+"/api/v1/entries", &page)
	if len(page.Entries) != 0 {
		t.Errorf("the ledger holds %d entries, want none", len(page.Entries))
	}
	if err := r.stop(t); err != nil {
		t.Errorf("Serve = %v, want nil", err)
	}
}

func TestTheLiveAgentFillsTheLedger(t *testing.T) {
	fake := tetragontest.Start(t, tetragontest.Options{Recording: labRecording})
	r := startOn(t, listen(t), Config{DataDir: filepath.Join(t.TempDir(), "data"), Tetragon: fake.Addr(), TetragonFilter: "true"})
	a := r.agentState(t, apitypes.AgentStateConnected)
	if a.Socket != fake.Addr() || a.Filter != "true" || a.Since == nil {
		t.Errorf("agent = %+v, want connected to the fake with the filter", a)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		var page apitypes.EntryPage
		get(t, r.base+"/api/v1/entries?limit=100", &page)
		if len(page.Entries) == 53 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("want the recording's 53 entries within 5 s, got %d", len(page.Entries))
		}
		time.Sleep(20 * time.Millisecond)
	}
	if got := fake.Filters(); len(got) == 0 || got[0] != "true" {
		t.Errorf("the filters sent = %q, want the configured one", got)
	}
	if err := r.stop(t); err != nil {
		t.Errorf("Serve = %v, want nil", err)
	}
}

func TestAReplayIsTheAgentsState(t *testing.T) {
	r := start(t, filepath.Join(t.TempDir(), "data"))
	r.agentState(t, apitypes.AgentStateReplay)
}

func TestAFilterTetragonRefusesStopsServe(t *testing.T) {
	fake := tetragontest.Start(t, tetragontest.Options{Recording: labRecording, RefuseFilter: "no_such_field"})
	r := startOn(t, listen(t), Config{DataDir: filepath.Join(t.TempDir(), "data"), Tetragon: fake.Addr(), TetragonFilter: "no_such_field"})
	select {
	case err := <-r.done:
		r.done <- err
		if !errors.Is(err, tetragon.ErrRefused) || !strings.Contains(err.Error(), "-tetragon-filter") {
			t.Errorf("Serve = %v, want the refusal naming -tetragon-filter", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve went on serving after Tetragon refused the filter")
	}
	if _, err := http.Get(r.base + "/api/v1/agent"); err == nil {
		t.Error("the server still answers after Serve returned")
	}
}

func TestFirstRunKeepsItsDataOwnerOnly(t *testing.T) {
	data := filepath.Join(t.TempDir(), "data")
	r := startOn(t, listen(t), Config{DataDir: data})
	r.agentState(t, apitypes.AgentStateNone)
	if fi, err := os.Stat(data); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("data directory: %v, %v; want it made 0700", fi, err)
	}
}

func TestAMissingSocketKeepsServingAndSaysSo(t *testing.T) {
	// A short path: macOS refuses a socket path past 104 bytes before it looks.
	dir, err := os.MkdirTemp("", "om")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	missing := "unix://" + filepath.Join(dir, "tetragon.sock")
	r := startOn(t, listen(t), Config{DataDir: filepath.Join(t.TempDir(), "data"), Tetragon: missing})
	a := r.agentState(t, apitypes.AgentStateReconnecting)
	if a.Problem == nil || !strings.Contains(*a.Problem, "no socket at") || a.Socket != missing {
		t.Errorf("agent = %+v (problem %v), want reconnecting to the socket with why", a, a.Problem)
	}
	if err := r.stop(t); err != nil {
		t.Errorf("Serve = %v, want nil", err)
	}
}
