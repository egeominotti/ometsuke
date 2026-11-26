package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

const providerPath = "/api/v1/settings/providers"

func putProviders(t *testing.T, p *proc, body map[string]any, operator bool) (int, string) {
	t.Helper()
	return putJSON(t, p, providerPath, body, operator)
}

func putJSON(t *testing.T, p *proc, path string, body map[string]any, operator bool) (int, string) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.NewRequest(http.MethodPut, p.base+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Origin", p.base)
	r.Header.Set("Content-Type", "application/json")
	if operator {
		r.Header.Set("Ometsuke-Token", p.token())
	}
	resp, err := client.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(out)
}

func TestOperatorChangesProvidersWithoutRestart(t *testing.T) {
	localDecisionEnv(t)
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	data := t.TempDir()
	key := "only-this-synthetic-llm"
	keys := []string{key, "only-this-synthetic-judge"}
	calls := &modelRequests{}
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key || r.URL.Path != "/chat/completions" {
			w.WriteHeader(401)
			return
		}
		body, _ := io.ReadAll(r.Body)
		calls.record(body)
		w.Header().Set("Content-Type", "application/json")
		part, _ := json.Marshal(`{"claims":[{"text":"A synthetic observation.","refs":[1]}]}`)
		fmt.Fprintf(w, protocolFixtures["openai-chat"], part)
	}))
	t.Cleanup(model.Close)
	replay := filepath.Join(root, "testdata/recordings/hostile-case.jsonl")
	start := func() *proc { return startSettingsIn(t, data, keys, "-replay", replay) }
	p := start()
	casePath := "/api/v1/decisions/" + p.waitingDecision().ID + "/questions"
	var conf map[string]any
	p.getJSON(providerPath, &conf)
	delete(conf["jev"].(map[string]any), "has_key")
	delete(conf["liquid"].(map[string]any), "has_key")
	conf["llm"] = map[string]any{"provider": "openai-chat", "base_url": model.URL, "model": "test-model", "format": "json", "key": key}
	conf["jev"].(map[string]any)["key"] = keys[1]
	conf["budget_usd"] = "2.50"
	conf["when_out"] = "record"
	if code, _ := putProviders(t, p, conf, false); code != 403 {
		t.Fatalf("unauthenticated save: %d", code)
	}
	code, body := putProviders(t, p, conf, true)
	assertNoCredentialValues(t, body, keys)
	if code != 200 {
		t.Fatalf("authenticated save: %d", code)
	}
	if stale, _ := putProviders(t, p, conf, true); stale != 409 {
		t.Fatalf("stale save: %d", stale)
	}
	var updated map[string]any
	p.getJSON(providerPath, &updated)
	if updated["llm"].(map[string]any)["has_key"] != true || updated["budget_usd"] != "2.50" {
		t.Fatal("missing saved settings")
	}
	if code := p.casePost(casePath, map[string]string{"question": "What happened?"}, nil); code != 200 || calls.count() == 0 {
		t.Fatalf("new model did not answer existing case (%d)", code)
	}
	for _, k := range []string{"llm", "jev", "liquid"} {
		delete(updated[k].(map[string]any), "has_key")
	}
	llm := updated["llm"].(map[string]any)
	llm["base_url"] = "https://different.example"
	if code, _ := putProviders(t, p, updated, true); code != 400 {
		t.Fatalf("credential reuse across destinations: %d", code)
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(data, "providers.json"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("saved provider configuration is not owner-only")
	}
	p = start()
	if code := p.casePost(casePath, map[string]string{"question": "Which entry?"}, nil); code != 200 || calls.count() < 2 {
		t.Fatalf("persisted provider did not answer after restart (%d)", code)
	}
	journal := settingsBody(t, p, "/api/v1/audit/export", keys)
	if !strings.Contains(journal, "provider-settings") || !strings.Contains(journal, "Test operator") {
		t.Fatal("the committed provider edit lacks a sanitized, attributed audit record")
	}
	body = settingsBody(t, p, "/api/v1/settings", keys)
	if !strings.Contains(body, "test-model") {
		t.Fatal("Settings summary did not reflect the applied provider")
	}
}

// Each local service requires its own key, native path and graph-pinned model.
// Use a synthetic graph revision for Liquid. These probabilities are test data.
func TestDashboardSelectsEachPinnedJudge(t *testing.T) {
	for _, name := range []string{"jev", "liquid"} {
		t.Run(name, func(t *testing.T) {
			localDecisionEnv(t)
			root, err := repoRoot()
			if err != nil {
				t.Fatal(err)
			}
			graph, err := os.ReadFile(filepath.Join(root, "graphs/exec-in-container.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			model, route := "jev-1.14.0", "/v1/systemone"
			if name == "liquid" {
				model, route = "d1-ultra-synthetic", "/decisions/v1/systemone"
			}
			graphText := strings.Replace(string(graph), "name: jev, version: jev-1.14.0", "name: "+name+", version: "+model, 1)
			graphText = strings.Replace(graphText, "revision: 1", "revision: 2", 1)
			// Allow the operator to save the selected judge after HTTP readiness and
			// before the running graph requests its first probability.
			graphText = strings.Replace(graphText, "settle: 3s", "settle: 6s", 1)
			graphDir := t.TempDir()
			if err := os.WriteFile(filepath.Join(graphDir, "exercise.yaml"), []byte(graphText), 0600); err != nil {
				t.Fatal(err)
			}
			calls := &modelRequests{}
			key := "synthetic-credential-for-" + name
			stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct{ Model, State string }
				if r.URL.Path != route || r.Header.Get("Authorization") != "Bearer "+key || json.NewDecoder(r.Body).Decode(&req) != nil || req.Model != model || strings.Contains(req.State, "hunter2") {
					w.WriteHeader(http.StatusUnauthorized)
					t.Error("judge received wrong credential, endpoint, version or disclosure")
					return
				}
				calls.record(nil)
				if calls.count() == 1 {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"model":%q,"answers":{"q":{"type":"noul","noul":0.94}}}`, model)
			}))
			t.Cleanup(stub.Close)
			data := t.TempDir()
			replay := filepath.Join(root, "testdata/recordings/hostile-case.jsonl")
			p := startSettingsIn(t, data, []string{key}, "-graphs", graphDir, "-replay", replay)
			var edit map[string]any
			p.getJSON(providerPath, &edit)
			for _, k := range []string{"jev", "liquid", "llm"} {
				delete(edit[k].(map[string]any), "has_key")
			}
			edit[name] = map[string]any{"base_url": stub.URL, "key": key}
			edit["judge"] = name
			code, body := putProviders(t, p, edit, true)
			assertNoCredentialValues(t, body, []string{key})
			if code != 200 {
				t.Fatalf("select judge: HTTP %d", code)
			}
			row := p.waitingDecision()
			if calls.count() != 2 || row.Confidence != .94 {
				t.Fatalf("the running graph made %d judge calls, confidence %v", calls.count(), row.Confidence)
			}
			var report apitypes.ModelUsageReport
			p.getJSON("/api/v1/model-usage?operation=judgment", &report)
			if len(report.Recent) != 1 || report.Recent[0].Protocol != name || report.Recent[0].Model != model || report.Recent[0].HTTPAttempts != 2 || report.Recent[0].Retries != 1 || report.Recent[0].CostComplete || report.Totals.UnknownOutputCalls != 1 {
				t.Fatalf("wrong retry or token accounting: %+v", report)
			}
			if err := p.stop(5 * time.Second); err != nil {
				t.Fatal(err)
			}
			p = startSettingsIn(t, data, []string{key}, "-graphs", graphDir)
			if after := p.waitingDecision(); after.ID != row.ID || after.Confidence != .94 || calls.count() != 2 {
				t.Fatal("restart changed the recorded judgment")
			}
		})
	}
}
