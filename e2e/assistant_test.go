package e2e

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestContextualAssistantUsesLocalEvidenceAndAnExplicitDraftRequest(t *testing.T) {
	localDecisionEnv(t)
	calls := modelStub(t, `{"title":"unused","claims":[]}`)
	file := filepath.Join(t.TempDir(), "observation.jsonl")
	const path = "/srv/private-customer/app"
	event := `{"process_kprobe":{"process":{"exec_id":"private-exec","binary":"` + path + `","arguments":"--private-marker=never-to-model","pid":42},"function_name":"tcp_connect"},"node_name":"private-host","time":"2026-06-01T10:00:00Z"}`
	if err := os.WriteFile(file, []byte(event+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p := startSettings(t, nil, "-replay", file)
	deadline := time.Now().Add(5 * time.Second)
	for {
		var page wirePage
		p.getJSON("/api/v1/entries?limit=1", &page)
		if len(page.Entries) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("synthetic observation never entered the ledger")
		}
		time.Sleep(10 * time.Millisecond)
	}
	req, err := http.NewRequest(http.MethodPost, p.base+"/api/v1/assist", strings.NewReader(`{"section":"providers","topic":"provider-setup","question":"How do I configure the model?"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", p.base)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden || calls.count() != 0 {
		t.Fatalf("provider help without the operator token: %d", resp.StatusCode)
	}
	if calls.count() != 0 {
		t.Fatal("viewing the console must not trigger contextual assistance")
	}
	if status := p.casePost("/api/v1/assist", map[string]string{"section": "unknown", "question": "What is recorded?"}, nil); status != 400 {
		t.Fatalf("unsupported context: got %d, want 400", status)
	}
	type response struct {
		Model  string
		Claims []struct {
			Text string
			Refs []int
		}
		Sources []struct {
			N     int
			Label string
		}
		Draft *struct{ Activity, Scope, Path string }
	}
	oldAlertID := strings.Repeat("a6", 32)
	mailHelp := map[string]string{"section": "alerts", "question": "Verify <" + oldAlertID + "@ometsuke.localhost> in the relay."}
	if status := p.casePost("/api/v1/assist", mailHelp, nil); status != http.StatusOK || calls.matches(oldAlertID) || !calls.matches("Verify [redacted] in the relay.") {
		t.Fatal("help must screen a copied email receipt even when the alert is outside the recent history")
	}
	for _, section := range []string{"overview", "events", "tree", "graphs", "health", "policies", "decisions", "audit", "settings", "providers", "onboarding", "navigation"} {
		q := map[string]any{"section": section, "question": "What is recorded?"}
		var out response
		if status := p.casePost("/api/v1/assist", q, &out); status != 200 || out.Model == "" || len(out.Sources) == 0 || len(out.Claims) != 1 || out.Draft != nil {
			t.Fatalf("%s report status %d, sources %d, claims %d", section, status, len(out.Sources), len(out.Claims))
		}
	}
	for _, tc := range []struct{ section, topic, want string }{
		{"onboarding", "install", "replay"},
		{"providers", "provider-setup", "daily budget"},
		{"policies", "policy-load", "watch mode"},
		{"policies", "policy-enforce", "approval"},
		{"policies", "policy-watch", "watch mode"},
		{"decisions", "case-detail", "seal"},
	} {
		var out response
		status := p.casePost("/api/v1/assist", map[string]string{"section": tc.section, "topic": tc.topic, "question": "How can I use this view?"}, &out)
		found := false
		for _, src := range out.Sources {
			found = found || strings.Contains(src.Label, tc.want)
		}
		if status != 200 || !found {
			t.Errorf("%s/%s: status %d, expected source present %t", tc.section, tc.topic, status, found)
		}
	}
	for _, step := range []struct{ id, want string }{{"dropped", "no threshold"}, {"close", "without opening a case"}, {"propose-kill", "A person reviews"}} {
		var out response
		q := map[string]string{"section": "graphs", "graph_name": "exec-in-container", "graph_step": step.id, "question": "How does this step use evidence?"}
		code := p.casePost("/api/v1/assist", q, &out)
		found := false
		for _, source := range out.Sources {
			found = found || strings.Contains(source.Label, step.want)
		}
		if code != 200 || !found {
			t.Errorf("selected step %s: HTTP %d, expected explanation present %t", step.id, code, found)
		}
	}
	beforeLookups := calls.count()
	for _, q := range []map[string]string{
		{"section": "graphs", "graph_name": "exec-in-container", "graph_step": "unknown"},
		{"section": "decisions", "case_id": "0123", "topic": "case-detail"},
		{"section": "policies", "policy_name": "private-missing", "topic": "policy-detail"},
	} {
		q["question"] = "What is selected?"
		if status := p.casePost("/api/v1/assist", q, nil); status != 404 || calls.count() != beforeLookups {
			t.Errorf("unknown local selection: %d", status)
		}
	}
	var suggestion response
	q := map[string]any{"section": "policies", "question": "Suggest a watch for this activity.", "draft_policy": true}
	if status := p.casePost("/api/v1/assist", q, &suggestion); status != 200 || suggestion.Draft == nil || suggestion.Draft.Path != path || suggestion.Draft.Scope != "exact" || suggestion.Draft.Activity != "connections" {
		t.Fatalf("draft response status %d, suggestion present %t", status, suggestion.Draft != nil)
	}
	for _, private := range []string{path, "private-host", "private-exec", "never-to-model"} {
		if calls.matches(private) {
			t.Fatal("private event text reached the provider")
		}
	}
	q["section"] = "settings"
	if status := p.casePost("/api/v1/assist", q, nil); status != 400 {
		t.Errorf("unexpected section status %d", status)
	}
	var conf map[string]any
	p.getJSON(providerPath, &conf)
	for _, svc := range []string{"jev", "liquid", "llm"} {
		delete(conf[svc].(map[string]any), "has_key")
	}
	conf["budget_usd"] = "0"
	if status, _ := putProviders(t, p, conf, true); status != 200 {
		t.Fatalf("set zero budget: %d", status)
	}
	q["section"] = "policies"
	before := calls.count()
	if status := p.casePost("/api/v1/assist", q, nil); status != 409 || calls.count() != before {
		t.Fatalf("exhausted budget: %d", status)
	}
}

func TestAssistantOffersAnExecBackedWatchForTheRequestedLocalTarget(t *testing.T) {
	localDecisionEnv(t)
	calls := modelStub(t, `{"title":"unused","claims":[]}`)
	file := filepath.Join(t.TempDir(), "execs.jsonl")
	const target = "/opt/private app/worker"
	const event = `{"process_exec":{"process":{"exec_id":"local-worker","binary":"/opt/private app/worker","pid":100}},"node_name":"private-node","time":"2026-06-01T01:00:00Z"}`
	if err := os.WriteFile(file, []byte(event+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p := startSettings(t, nil, "-replay", file)
	deadline := time.Now().Add(5 * time.Second)
	for {
		var page wirePage
		p.getJSON("/api/v1/entries?limit=1", &page)
		if len(page.Entries) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("synthetic exec missing")
		}
		time.Sleep(10 * time.Millisecond)
	}
	request := map[string]any{"section": "policies", "draft_policy": true, "question": "Suggest a network watch for '" + target + "'."}
	var out struct {
		Draft   *struct{ Path, Activity string }
		Sources []struct{ Label string }
	}
	if status := p.casePost("/api/v1/assist", request, &out); status != 200 || out.Draft == nil || out.Draft.Path != target || out.Draft.Activity != "connections" {
		t.Fatalf("targeted watch returned %d, draft present %v", status, out.Draft != nil)
	}
	if calls.matches(target) || !calls.matches("candidate 1") || !calls.matches("no TCP connection is established by this observation") {
		t.Fatal("provider did not receive the local alias and the scope of the evidence")
	}
	before := calls.count()
	for _, question := range []string{"Suggest a network watch for " + target + "-other", "Suggest a file-open watch for " + target, "Watch /unknown/private-file."} {
		request["question"] = question
		if status := p.casePost("/api/v1/assist", request, nil); status != 409 {
			t.Errorf("unobserved target should be explained locally, status %d", status)
		}
	}
	if calls.count() != before {
		t.Fatal("unmatched requests contacted the model")
	}
}
