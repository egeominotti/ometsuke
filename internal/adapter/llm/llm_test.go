package llm_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

const replyClaims = `[{"text":"An entry was recorded.","refs":[1]}]`

func modelResponse(w http.ResponseWriter, stop, content string) {
	b, _ := json.Marshal(content)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"id":"local","type":"message","role":"assistant","model":"model","content":[{"type":"text","text":%s}],"stop_reason":%q,"usage":{"input_tokens":5,"output_tokens":3}}`, b, stop)
}

func TestSDKRejectsMalformedSuccessEnvelopesAsInvalidResponses(t *testing.T) {
	for _, contentType := range []string{"application/json", "text/plain"} {
		t.Run(contentType, func(t *testing.T) {
			stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", contentType)
				_, _ = io.WriteString(w, "synthetic-private-reply")
			}))
			defer stub.Close()
			_, _, err := llm.New(func() string { return "synthetic-key" }, stub.URL, "model", nil).Answer(t.Context(), port.Brief{}, "Explain.")
			if !errors.Is(err, port.ErrInvalidResponse) || strings.Contains(err.Error(), "synthetic-private-reply") {
				t.Fatal("malformed successful response was not classified privately")
			}
		})
	}
}

func TestExplainer(t *testing.T) {
	porttest.RunExplainerContract(t, func(t *testing.T, mode string) port.Explainer {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			var p struct {
				Model        string
				MaxTokens    int `json:"max_tokens"`
				OutputConfig struct {
					Effort string
					Format struct {
						Schema struct{ Properties map[string]any }
					}
				} `json:"output_config"`
				Fallbacks string
			}
			if err := json.Unmarshal(body, &p); err != nil {
				t.Error(err)
			}
			if p.Model != "model" || p.MaxTokens != 8192 || p.OutputConfig.Effort != "medium" || p.Fallbacks != "default" || !strings.Contains(r.Header.Get("Anthropic-Beta"), "server-side-fallback") || !strings.Contains(string(body), "synthetic event") || !strings.Contains(string(body), "numbered entries") {
				t.Error("request did not match the model contract")
			}
			if r.Header.Get("Authorization") != "" || r.URL.Path != "/v1/messages" || r.Header.Get("X-Api-Key") != "synthetic-secret" || strings.Contains(string(body), "synthetic-secret") {
				t.Errorf("destination %q, expected header present %v, key in body %v", r.URL.Path, r.Header.Get("X-Api-Key") == "synthetic-secret", strings.Contains(string(body), "synthetic-secret"))
			}
			stop, txt := "end_turn", `{"claims":`+replyClaims+`}`
			if _, ok := p.OutputConfig.Format.Schema.Properties["title"]; ok {
				txt = `{"title":"A recorded event","claims":` + replyClaims + `,"reason":"Read the entry."}`
			}
			switch mode {
			case "refusal", "max_tokens":
				stop = mode
			case "malformed":
				txt = `{"extra":true}`
			}
			modelResponse(w, stop, txt)
		}))
		t.Cleanup(server.Close)
		return llm.New(func() string { return "synthetic-secret" }, server.URL, "model", nil)
	})
}

func TestRetryThenCheckReference(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(529)
			return
		}
		modelResponse(w, "end_turn", `{"title":"A case","claims":[{"text":"Unknown","refs":[9]}],"reason":"Check."}`)
	}))
	defer srv.Close()
	ctx, attempts := port.CountProviderAttempts(t.Context(), nil)
	_, u, err := llm.New(func() string { return "synthetic" }, srv.URL, "model", nil).Explain(ctx, port.Brief{Document: "one entry", Evidence: 1})
	if err == nil || calls.Load() != 2 || attempts() != 2 || u.OutputTokens != 3 {
		t.Fatalf("calls=%d usage=%+v err=%v", calls.Load(), u, err)
	}
}
