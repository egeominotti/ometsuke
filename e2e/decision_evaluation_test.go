package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBinaryRejectsAnInvalidDecisionGraph(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "broken.yaml"), []byte("unknown: key\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p := spawn(t, "-data", filepath.Join(t.TempDir(), "data"), "-listen", testListenAddr, "-graphs", dir)
	if code := exited(t, p); code != 1 || !strings.Contains(p.stderr.String(), "broken.yaml") {
		t.Fatalf("status %d: %s", code, p.stderr.String())
	}
}

func TestGraphReplayCanCloseOnAStoredProcessField(t *testing.T) {
	localDecisionEnv(t)
	dir := t.TempDir()
	const graph = `graph: process-field
revision: 1
enter: {when: 'event.kind == "exec" && process.binary != "container"'}
start: host
steps:
  host: {kind: read, expr: 'process.container_id == "" && !process.binary.endsWith("/entries")', yes: close, no: review}
  review: {kind: action, propose: review}
`
	if err := os.WriteFile(filepath.Join(dir, "process-field.yaml"), []byte(graph), 0600); err != nil {
		t.Fatal(err)
	}
	recording := alertRecording(t, "2026-01-02T12:00:01Z", "/usr/bin/true")
	p := start(t, "", "-graphs", dir, "-replay", recording)
	p.count(1)
	var result struct{ Sampled, Closed int }
	p.getJSON("/api/v1/graphs/process-field/replay", &result)
	if result.Sampled != 1 || result.Closed != 1 {
		t.Fatalf("replay = %+v", result)
	}
}
func TestBinaryEvaluatesWithOnlyTheSelectedJudge(t *testing.T) {
	var calls atomic.Int32
	judge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer local-test-key" || r.URL.Path != "/v1/systemone" {
			t.Errorf("incorrect judge route or credential")
			w.WriteHeader(400)
			return
		}
		var request struct{ Model, State string }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Model != "jev-1.14.0" || strings.Contains(request.State, "--token=synthetic") || !strings.Contains(request.State, "--token=[redacted]") {
			t.Error("unexpected pin or unscreened document")
			w.WriteHeader(400)
			return
		}
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"model":"jev-1.14.0","answers":{"q":{"type":"noul","noul":0.94}}}`)
	}))
	defer judge.Close()
	t.Setenv("TYPESAFE_API_KEY", "local-test-key")
	t.Setenv("LIQUID_API_KEY", "other-test-key")
	t.Setenv("TYPESAFE_BASE_URL", judge.URL)
	t.Setenv("LIQUID_BASE_URL", judge.URL)
	// The fixture contains synthetic checkout events. Keep the entering exec
	// explicit so changes to unrelated fixture rows cannot suppress the walk.
	raw := `{"node_name":"test-node","time":"2026-01-01T12:00:00Z","process_exec":{"process":{"exec_id":"test-exec","pid":21,"binary":"/tmp/evidence","arguments":"--token=synthetic","docker":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","start_time":"2026-01-01T12:00:00Z"}}}`
	rec := filepath.Join(t.TempDir(), "synthetic.jsonl")
	if err := os.WriteFile(rec, []byte(raw+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, selected := range []string{"liquid", "jev"} {
		t.Run(selected, func(t *testing.T) {
			t.Setenv("OMETSUKE_JUDGE", selected)
			p := start(t, "", "-replay", rec)
			end := time.Now().Add(8 * time.Second)
			for {
				var log struct{ Rows []wireAuditRow }
				p.getJSON("/api/v1/audit", &log)
				if len(log.Rows) == 1 && strings.HasPrefix(log.Rows[0].What, "Opened case") {
					if selected == "jev" && log.Rows[0].Reason != "Route confidence 0.94" {
						t.Fatalf("expected a judged route: %+v", log.Rows[0])
					}
					break
				}
				if time.Now().After(end) {
					t.Fatalf("missing case-open after replay: %v", log.Rows)
				}
				time.Sleep(20 * time.Millisecond)
			}
			want := int32(0)
			if selected == "jev" {
				want = 1
			}
			if n := calls.Load(); n != want {
				t.Errorf("judge requests %d; want %d", n, want)
			}
		})
	}
}
