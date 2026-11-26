package bootstrap

import (
	"bytes"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/docker"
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

// labContainer is the container of labRecording, as Tetragon reports it.
const labContainer = "79468db89ca1f24eedc282e9a74ba93"

// fakeDockerSocket serves Docker's inspect of labContainer on a Unix socket
// and returns its unix:// address. Any method but GET fails the test.
func fakeDockerSocket(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "dk")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "docker.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("%s %s sent to Docker", r.Method, r.URL.Path)
		}
		if r.URL.Path != "/containers/"+labContainer+"/json" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"Id":"` + labContainer + `0123456789abcdef0123456789abcdef0","Name":"/lab-web","Config":{"Image":"nginx:1.27"}}`))
	}))
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return "unix://" + sock
}

func TestDockerNamesTheLiveAgentsContainers(t *testing.T) {
	fake := tetragontest.Start(t, tetragontest.Options{Recording: labRecording})
	r := startOn(t, listen(t), Config{DataDir: filepath.Join(t.TempDir(), "data"), Tetragon: fake.Addr(), Docker: fakeDockerSocket(t)})
	want := apitypes.Container{ID: labContainer, Name: "lab-web", Image: "nginx:1.27"}
	deadline := time.Now().Add(5 * time.Second)
	for {
		var list apitypes.ContainerList
		get(t, r.base+"/api/v1/containers", &list)
		if len(list.Containers) == 1 && list.Containers[0] == want {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("containers = %+v, want %+v within 5 s", list.Containers, want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestContainerNamesNeedDockersSocket(t *testing.T) {
	missing := "unix://" + filepath.Join(t.TempDir(), "docker.sock")
	for _, tc := range []struct {
		name, docker string
		named        bool
		log          string
	}{
		{"off", "off", false, "-docker is off"},
		{"unset", "", false, "-docker is off"},
		{"no socket", missing, false, "no Docker socket at " + strings.TrimPrefix(missing, "unix://")},
		{"a socket", fakeDockerSocket(t), true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			dir, available := containerDirectory(Config{Docker: tc.docker}, slog.New(slog.NewTextHandler(&logs, nil)))
			if _, named := dir.(*docker.Directory); named != tc.named || available != tc.named {
				t.Errorf("directory %T, want Docker's: %v", dir, tc.named)
			}
			if lines := strings.Count(logs.String(), "\n"); tc.log == "" && lines != 0 || tc.log != "" && lines != 1 {
				t.Errorf("%d log lines, want %d:\n%s", lines, min(len(tc.log), 1), logs.String())
			}
			if !strings.Contains(logs.String(), tc.log) || tc.log != "" && !strings.Contains(logs.String(), "container names are off") {
				t.Errorf("log %q, want container names are off, and %q", logs.String(), tc.log)
			}
		})
	}
}
