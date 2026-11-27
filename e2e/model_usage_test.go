package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

func TestModelUsageKeepsFailuresPartialCountsAndEstimatesAcrossRestart(t *testing.T) {
	localDecisionEnv(t)
	var calls atomic.Int64
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		reply := `{"claims":[{"text":"Private response marker","refs":[1]}]}`
		var usage string
		switch calls.Add(1) {
		case 1:
			usage = `,"usage":{"prompt_tokens":0,"completion_tokens":0}`
		case 2:
			reply = "malformed response"
			usage = `,"usage":{"prompt_tokens":12}`
		case 3:
			http.Error(w, "Private upstream error", http.StatusServiceUnavailable)
			return
		case 5:
			reply = `{"claims":[{"text":"Answer without evidence","refs":[]}]}`
		}
		text, _ := json.Marshal(reply)
		fmt.Fprintf(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":%s}}]%s}`, text, usage)
	}))
	defer stub.Close()
	t.Setenv("OMETSUKE_LLM_PROVIDER", "openai-chat")
	t.Setenv("OMETSUKE_LLM_MODEL", "synthetic-usage-credential-model")
	t.Setenv("OMETSUKE_LLM_BASE_URL", stub.URL)
	t.Setenv("OMETSUKE_LLM_FORMAT", "json")
	t.Setenv("OMETSUKE_LLM_API_KEY", "synthetic-usage-credential")
	data := t.TempDir()
	p := startSettingsIn(t, data, nil)
	for i, ok := range []bool{true, false, false, true, false} {
		var reply struct{ Model string }
		code := p.casePost("/api/v1/assist", map[string]string{"section": "navigation", "question": "Private question marker"}, &reply)
		if (code == 200) != ok {
			t.Fatalf("question %d returned %d", i+1, code)
		}
		if ok && reply.Model != "undisclosed" {
			t.Fatalf("question %d disclosed the configured credential in the model label", i+1)
		}
		if i == 0 {
			var s apitypes.Settings
			p.getJSON("/api/v1/settings", &s)
			if s.Judgment.BudgetPercent != 0 {
				t.Fatalf("reported zero usage spent %d%% of the daily budget", s.Judgment.BudgetPercent)
			}
		}
	}
	assertNoCredentialValues(t, p.stderr.String(), []string{"synthetic-usage-credential"})
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	p = startSettingsIn(t, data, nil)
	const path = "/api/v1/model-usage"
	raw := settingsBody(t, p, path+"?protocol=openai-chat&model=undisclosed&operation=section-question", []string{"synthetic-usage-credential", stub.URL, "Private question marker", "Private response marker", "Private upstream error"})
	var report apitypes.ModelUsageReport
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		t.Fatal(err)
	}
	if report.Totals.Calls != 5 || report.Totals.Failures != 3 || report.Totals.HTTPAttempts != 5 || report.Totals.Retries != 0 || len(report.Recent) != 5 || len(report.Groups) != 1 {
		t.Fatalf("incorrect totals: %+v", report.Totals)
	}
	for i, want := range []struct{ outcome, in, out string }{{"invalid-response", "estimated", "estimated"}, {"success", "estimated", "estimated"}, {"upstream-error", "unknown", "unknown"}, {"invalid-response", "reported", "unknown"}, {"success", "reported", "reported"}} {
		c := report.Recent[i]
		if c.Outcome != want.outcome || string(c.InputSource) != want.in || string(c.OutputSource) != want.out || c.DurationMs < 0 || c.HTTPAttempts != 1 {
			t.Fatalf("call %d: %+v", i, c)
		}
	}
	if report.Recent[4].InputTokens != 0 || report.Recent[4].EstimatedCostMicros != 0 || !report.Recent[4].CostComplete || report.Totals.IncompleteCostCalls != 2 || report.Totals.ReportedInputTokens != 12 || report.Totals.EstimatedOutputTokens == 0 || report.Recent[1].OutputTokens >= 8192 {
		t.Fatalf("incorrect accounting: %+v", report.Totals)
	}
	p.getJSON(path+"?operation=judgment", &report)
	if report.Totals.Calls != 0 || len(report.Recent) != 0 || len(report.Groups) != 0 {
		t.Fatal("filtered report retained unrelated calls")
	}
	for _, query := range []string{"from=invalid-date", "from=2000-01-01", "to=2100-01-01"} {
		res, _ := p.fetch(http.MethodGet, path+"?"+query, "")
		if res.StatusCode != 400 {
			t.Fatalf("invalid date was accepted: %s", strings.Split(query, "=")[0])
		}
	}
}

func TestModelUsageSurvivesAnInterruptedProviderRequest(t *testing.T) {
	localDecisionEnv(t)
	var sends atomic.Int64
	started, release := make(chan struct{}), make(chan struct{})
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sends.Add(1) == 1 {
			close(started)
		}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer stub.Close()
	defer close(release)
	t.Setenv("OMETSUKE_LLM_PROVIDER", "openai-chat")
	t.Setenv("OMETSUKE_LLM_MODEL", "local-test")
	t.Setenv("OMETSUKE_LLM_BASE_URL", stub.URL)
	t.Setenv("OMETSUKE_LLM_FORMAT", "json")
	data := t.TempDir()
	p := startSettingsIn(t, data, nil)
	req, err := http.NewRequest(http.MethodPost, p.base+"/api/v1/assist", strings.NewReader(`{"section":"navigation","question":"Explain the console."}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", p.base)
	req.Header.Set("Ometsuke-Token", p.token())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		if resp, err := client.Do(req); err == nil {
			resp.Body.Close()
		}
	}()
	select {
	case <-started:
	case <-finished:
		t.Fatal("request finished before contacting the provider")
	case <-time.After(5 * time.Second):
		t.Fatal("the provider did not receive the request")
	}
	check := func(p *proc, state string, failures int) {
		t.Helper()
		var r apitypes.ModelUsageReport
		p.getJSON("/api/v1/model-usage", &r)
		if len(r.Recent) != 1 || r.Totals.Calls != 1 || r.Totals.HTTPAttempts != 1 || r.Totals.Failures != int64(failures) || r.Totals.LatencySamples != 0 ||
			r.Recent[0].Outcome != state || r.Recent[0].DurationKnown || r.Recent[0].CostComplete || r.Totals.UnknownInputCalls != 1 || r.Totals.UnknownOutputCalls != 1 {
			t.Fatalf("unexpected %s call: %+v", state, r)
		}
	}
	check(p, "in-progress", 0)
	// Terminate only this test's child before it can settle the held request.
	if err := p.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-p.exited
	<-finished
	p = startSettingsIn(t, data, nil)
	check(p, "interrupted", 1)
	if sends.Load() != 1 {
		t.Fatal("restart repeated an interrupted provider request")
	}
}
