package llm_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func fixtureReply(draft bool) string {
	if draft {
		return `{"title":"Local observation","claims":` + replyClaims + `,"reason":"Review the entry."}`
	}
	return `{"claims":` + replyClaims + `}`
}

func TestGeminiNativeContract(t *testing.T) {
	porttest.RunExplainerContract(t, func(t *testing.T, mode string) port.Explainer {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" || r.URL.EscapedPath() != "/v1beta/models/custom%20preview:generateContent" || r.URL.RawQuery != "" || r.Header.Get("x-goog-api-key") != "local-gemini" || r.Header.Get("Authorization") != "" {
				t.Error("native Gemini destination or credential mismatch")
			}
			var in struct {
				SystemInstruction struct{ Parts []struct{ Text string } }
				Contents          []struct {
					Role  string
					Parts []struct{ Text string }
				}
				GenerationConfig struct {
					ResponseMimeType   string
					ResponseJSONSchema struct{ Properties map[string]any }
					MaxOutputTokens    int
				}
				Tools json.RawMessage
			}
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				t.Error(err)
				return
			}
			if len(in.Tools) > 0 || len(in.SystemInstruction.Parts) != 1 || !strings.Contains(in.SystemInstruction.Parts[0].Text, "numbered entries") || len(in.Contents) != 1 || in.Contents[0].Role != "user" || len(in.Contents[0].Parts) != 1 || !strings.Contains(in.Contents[0].Parts[0].Text, "synthetic event") || in.GenerationConfig.ResponseMimeType != "application/json" || in.GenerationConfig.MaxOutputTokens != port.ModelMaxOutputTokens || in.GenerationConfig.ResponseJSONSchema.Properties["claims"] == nil {
				t.Error("native Gemini shape mismatch")
			}
			finish, txt := "STOP", fixtureReply(in.GenerationConfig.ResponseJSONSchema.Properties["title"] != nil)
			switch mode {
			case "refusal":
				finish = "SAFETY"
			case "max_tokens":
				finish = "MAX_TOKENS"
			case "malformed":
				txt = "incomplete"
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"candidates": []any{map[string]any{"finishReason": finish, "content": map[string]any{"role": "model", "parts": []any{map[string]any{"thought": true, "text": "internal reasoning"}, map[string]any{"text": txt}}}}}, "usageMetadata": map[string]int{"promptTokenCount": 5, "candidatesTokenCount": 3, "thoughtsTokenCount": 2}})
		}))
		t.Cleanup(srv.Close)
		return llm.NewEndpoint("gemini", srv.URL+"/v1beta", "models/custom preview", func() string { return "local-gemini" }, "schema")
	})
}

func TestGeminiRejectsAmbiguousModelPathsBeforeSending(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	defer srv.Close()
	for _, name := range []string{"", "models/", "other/model", "models/..", "a%2Fb", "model?version=one", "model#one", "model\\other", "model\nname"} {
		_, _, err := llm.NewEndpoint("gemini", srv.URL+"/v1beta", name, func() string { return "dummy" }, "schema").Explain(t.Context(), port.Brief{Evidence: 1})
		if err == nil || requests.Load() != 0 {
			t.Fatalf("ambiguous model accepted, requests %d", requests.Load())
		}
	}
}
