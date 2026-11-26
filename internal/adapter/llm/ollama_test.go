package llm_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestOllamaNativeContract(t *testing.T) {
	porttest.RunExplainerContract(t, func(t *testing.T, mode string) port.Explainer {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" || r.URL.Path != "/api/chat" || r.URL.RawQuery != "" || r.Header.Get("Authorization") != "" || r.Header.Get("X-Api-Key") != "" || r.Header.Get("x-goog-api-key") != "" {
				t.Error("native keyless Ollama destination mismatch")
			}
			var in struct {
				Model    string
				Messages []struct{ Role, Content string }
				Format   struct{ Properties map[string]any }
				Stream   *bool
				Options  struct {
					NumPredict int `json:"num_predict"`
				}
				Tools json.RawMessage
			}
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				t.Error(err)
				return
			}
			if in.Model != "lab/custom:november" || len(in.Tools) > 0 || len(in.Messages) != 2 || in.Messages[0].Role != "system" || in.Messages[1].Role != "user" || !strings.Contains(in.Messages[0].Content, "numbered entries") || !strings.Contains(in.Messages[1].Content, "synthetic event") || in.Stream == nil || *in.Stream || in.Options.NumPredict != port.ModelMaxOutputTokens || in.Format.Properties["claims"] == nil {
				t.Error("native Ollama shape mismatch")
			}
			finish, txt := "stop", fixtureReply(in.Format.Properties["title"] != nil)
			switch mode {
			case "refusal":
				finish = "refusal"
			case "max_tokens":
				finish = "length"
			case "malformed":
				txt = "incomplete"
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"model": in.Model, "done": true, "done_reason": finish, "message": map[string]string{"role": "assistant", "content": txt}, "prompt_eval_count": 11, "eval_count": 18})
		}))
		t.Cleanup(srv.Close)
		return llm.NewEndpoint("ollama", srv.URL, "lab/custom:november", nil, "schema")
	})
}
