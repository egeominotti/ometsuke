package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

const (
	suiteModel     = "case-test-model"
	modelKey       = "synthetic-endpoint-test-credential"
	unrelatedKey   = "synthetic-other-service-credential"
	questionSecret = "synthetic-question-secret"
	modelQuestion  = "Which entry contains --password=" + questionSecret + "?"
)

type protocolCase struct {
	protocol, base, path, header, format string
}

func TestModelProvidersExplainAndAnswerThroughTheBinary(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []protocolCase{
		{"anthropic", "", "/v1/messages", "X-Api-Key", "schema"},
		{"openai-chat", "/v1", "/chat/completions", "Authorization", "json"},
		{"openai-responses", "/v1", "/responses", "Authorization", "prompt"},
		{"gemini", "/v1beta", "/models/" + suiteModel + ":generateContent", "X-Goog-Api-Key", "schema"},
		{"ollama", "", "/api/chat", "", "schema"},
	} {
		t.Run(tc.protocol, func(t *testing.T) {
			localDecisionEnv(t)
			judge := judgeStub(t, .94)
			calls := &modelRequests{}
			s := httptest.NewServer(tc.handler(t, calls))
			t.Cleanup(s.Close)
			base := s.URL + "/fixture" + tc.base
			t.Setenv("OMETSUKE_LLM_PROVIDER", tc.protocol)
			t.Setenv("OMETSUKE_LLM_BASE_URL", base)
			t.Setenv("OMETSUKE_LLM_MODEL", suiteModel)
			t.Setenv("OMETSUKE_LLM_FORMAT", tc.format)
			t.Setenv("OPENAI_API_KEY", unrelatedKey)
			t.Setenv("GEMINI_API_KEY", unrelatedKey)
			t.Setenv("ANTHROPIC_API_KEY", unrelatedKey)
			keys := []string{modelKey, unrelatedKey, "local-judge"}
			if tc.header != "" {
				t.Setenv("OMETSUKE_LLM_API_KEY", modelKey)
			}
			p := startSettings(t, keys, "-replay", filepath.Join(root, "testdata/recordings/hostile-case.jsonl"))
			path := "/api/v1/decisions/" + p.waitingDecision().ID
			var page casePage
			p.getJSON(path, &page)
			if page.Status != "waiting" || page.Seal.Reason != "Reviewed the recorded entry." ||
				len(page.Explanation) == 0 || page.Explanation[len(page.Explanation)-1].Ref != 1 {
				t.Fatal("the case omitted the provider's referenced draft")
			}
			type result struct {
				Answer []struct {
					Kind, Text string
					Ref        int
				}
			}
			var answer result
			code := p.casePost(path+"/questions", map[string]string{"question": modelQuestion}, &answer)
			hasAnswer := func(r result) bool {
				return len(r.Answer) >= 2 && r.Answer[0].Text == "The first entry records it." && r.Answer[len(r.Answer)-1].Kind == "ref" && r.Answer[len(r.Answer)-1].Ref == 1
			}
			if code != http.StatusOK || !hasAnswer(answer) {
				t.Fatalf("missing cited answer (HTTP %d)", code)
			}
			var saved struct {
				Status string
				Ask    struct{ Answers []result }
			}
			p.getJSON(path, &saved)
			if saved.Status != "waiting" || len(saved.Ask.Answers) != 1 || !hasAnswer(saved.Ask.Answers[0]) {
				t.Fatal("the case did not retain the cited answer and waiting state")
			}
			if judge.count() == 0 || calls.count() != 2 || !calls.matches("Operator question:") {
				t.Fatal("the selected judge and language model did not receive the expected calls")
			}
			telemetry := settingsBody(t, p, "/api/v1/model-usage", append(keys, questionSecret, base, "hunter2", "The first entry records it."))
			var usage struct {
				Totals struct{ Calls, Failures int }
				Recent []struct {
					Model, Protocol, Operation, Outcome string
					Input                               int    `json:"input_tokens"`
					InputSource                         string `json:"input_source"`
				}
			}
			if err := json.Unmarshal([]byte(telemetry), &usage); err != nil {
				t.Fatal(err)
			}
			ops := map[string]bool{}
			for _, attempt := range usage.Recent {
				if attempt.Protocol == tc.protocol && attempt.Model == suiteModel && attempt.Outcome == "success" && attempt.Input > 0 && attempt.InputSource == "reported" || attempt.Protocol == "jev" && attempt.Operation == "judgment" {
					ops[attempt.Operation] = true
				}
			}
			if !ops["case-explanation"] || !ops["case-question"] || !ops["judgment"] || usage.Totals.Calls != 3 || usage.Totals.Failures != 0 {
				t.Fatalf("missing recorded operations or usage: %+v", usage)
			}
			body := settingsBody(t, p, "/api/v1/settings", keys)
			for _, want := range []string{tc.protocol, base, suiteModel, tc.format} {
				if !strings.Contains(body, want) {
					t.Errorf("Settings omitted %q", want)
				}
			}
			for _, path := range []string{"/api/v1/audit", "/api/v1/audit/export"} {
				settingsBody(t, p, path, keys)
			}
			assertNoCredentialValues(t, p.stderr.String(), keys)
		})
	}
}

func (tc protocolCase) handler(t *testing.T, calls *modelRequests) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/fixture"+tc.base+tc.path || r.URL.RawQuery != "" {
			t.Error("provider got an unexpected method, path or query")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for _, header := range []string{"X-Api-Key", "Authorization", "X-Goog-Api-Key"} {
			want := ""
			if header == tc.header {
				want = modelKey
				if header == "Authorization" {
					want = "Bearer " + want
				}
			}
			if r.Header.Get(header) != want {
				t.Error("provider got the wrong credential for its protocol")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		body := string(raw)
		for _, secret := range []string{modelKey, unrelatedKey, "hunter2", questionSecret, "local-judge"} {
			if strings.Contains(body, secret) {
				t.Error("a raw credential reached the provider request body")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		if !strings.Contains(body, "ledger_entries") || !strings.Contains(body, "--token=[redacted]") ||
			(tc.protocol != "gemini" && !strings.Contains(body, `"model":"`+suiteModel+`"`)) {
			t.Error("provider request omitted the configured model or the screened evidence")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		document := `{"title":"A recorded event","claims":[{"text":"Recorded evidence.","refs":[1]}],"reason":"Reviewed the recorded entry."}`
		if strings.Contains(body, "Operator question:") {
			if !strings.Contains(body, "Which entry contains --password=[redacted]") {
				t.Error("provider request omitted the screened operator question")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			document = `{"claims":[{"text":"The first entry records it.","refs":[1]}]}`
		}
		calls.record(raw)
		part, _ := json.Marshal(document)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, protocolFixtures[tc.protocol], part)
	})
}

// Each fixture is the provider's native, non-streaming response envelope.
var protocolFixtures = map[string]string{
	"anthropic":        `{"type":"message","role":"assistant","stop_reason":"end_turn","content":[{"type":"text","text":%s}],"usage":{"input_tokens":6,"output_tokens":4}}`,
	"openai-chat":      `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":%s}}],"usage":{"prompt_tokens":6,"completion_tokens":4}}`,
	"openai-responses": `{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":%s}]}],"usage":{"input_tokens":6,"output_tokens":4}}`,
	"gemini":           `{"candidates":[{"finishReason":"STOP","content":{"role":"model","parts":[{"text":%s}]}}],"usageMetadata":{"promptTokenCount":6,"candidatesTokenCount":4}}`,
	"ollama":           `{"done":true,"done_reason":"stop","message":{"role":"assistant","content":%s},"prompt_eval_count":6,"eval_count":4}`,
}
