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

func TestThreatSignalLinksTwoObservedEventsAndOnlyDraftsTheirWatch(t *testing.T) {
	localDecisionEnv(t)
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	const question = "Which future activity should we observe?"
	var boundRequests atomic.Int64
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		b, _ := json.Marshal(req)
		if strings.Contains(string(b), question) {
			boundRequests.Add(1)
			if strings.Contains(string(b), "/tmp/x") || strings.Contains(string(b), "hunter2") {
				t.Error("threat assistant disclosed its local target or raw argument")
			}
		}
		part, _ := json.Marshal(`{"claims":[{"text":"These observations warrant review.","refs":[1]}]}`)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, protocolFixtures["openai-chat"], part)
	}))
	t.Cleanup(stub.Close)
	t.Setenv("OMETSUKE_LLM_PROVIDER", "openai-chat")
	t.Setenv("OMETSUKE_LLM_MODEL", "test")
	t.Setenv("OMETSUKE_LLM_BASE_URL", stub.URL)
	t.Setenv("OMETSUKE_LLM_FORMAT", "json")
	data := t.TempDir()
	p := startSettingsIn(t, data, nil, "-replay", filepath.Join(root, "testdata/recordings/hostile-case.jsonl"))
	p.entries(3, 5*time.Second)
	var result struct {
		Scanned int
		Signals []struct {
			ID, Target     string
			ResponsePolicy *struct{ Name, Text string } `json:"response_policy"`
			Evidence       []struct {
				EntryID string `json:"entry_id"`
			}
		}
	}
	p.getJSON("/api/v1/threat-signals", &result)
	if result.Scanned != 3 || len(result.Signals) != 1 {
		t.Fatalf("scanned %d, signals %d", result.Scanned, len(result.Signals))
	}
	s := result.Signals[0]
	if s.Target != "/tmp/x" || len(s.Evidence) != 2 {
		t.Fatal("missing correlated target or evidence")
	}
	if s.ResponsePolicy == nil || !strings.HasPrefix(s.ResponsePolicy.Name, "protect-connect-") || !strings.Contains(s.ResponsePolicy.Text, `values: ["/tmp/x"]`) || !strings.Contains(s.ResponsePolicy.Text, "Override") {
		t.Fatal("the reviewed response must bind its socket operation to the exact observed executable")
	}
	for _, e := range s.Evidence {
		var entry map[string]any
		p.getJSON("/api/v1/entries/"+e.EntryID, &entry)
	}
	var answer struct {
		Draft struct{ Activity, Scope, Path string }
	}
	if code := p.casePost("/api/v1/assist", map[string]any{"section": "policies", "signal_id": s.ID, "draft_policy": true, "question": question}, &answer); code != 200 || answer.Draft.Path != s.Target || answer.Draft.Activity != "connections" || answer.Draft.Scope != "exact" {
		t.Fatalf("bound policy draft HTTP %d: %+v", code, answer.Draft)
	}
	if boundRequests.Load() != 1 {
		t.Fatal("expected one provider request for the selected evidence")
	}
	if code := p.casePost("/api/v1/assist", map[string]any{"section": "policies", "signal_id": "outdated-signal", "draft_policy": true, "question": "Which watch?"}, nil); code != 409 {
		t.Fatalf("stale signal returned %d", code)
	}

	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	// Replay a second connection for the same process into the original ledger.
	recording := filepath.Join(t.TempDir(), "second-connect.jsonl")
	const later = `{"node_name":"synthetic-node","time":"2026-01-02T12:00:03Z","process_kprobe":{"function_name":"tcp_connect","process":{"exec_id":"c3ludGhldGljLXg=","binary":"/tmp/x"}}}`
	if err := os.WriteFile(recording, []byte(later+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p = startSettingsIn(t, data, nil, "-replay", recording)
	p.entries(4, 5*time.Second)
	if code := p.casePost("/api/v1/assist", map[string]any{"section": "threats", "signal_id": s.ID, "question": question}, nil); code != http.StatusConflict || boundRequests.Load() != 1 {
		t.Fatalf("replaced evidence returned HTTP %d with %d provider requests", code, boundRequests.Load())
	}
	result.Signals = nil
	p.getJSON("/api/v1/threat-signals", &result)
	if len(result.Signals) != 1 || len(result.Signals[0].Evidence) != 2 || result.Signals[0].Evidence[0] != s.Evidence[0] || result.Signals[0].Evidence[1] == s.Evidence[1] {
		t.Fatal("the updated finding must link the original start and the new connection")
	}
}
