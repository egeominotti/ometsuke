package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Local model stubs keep requests in memory and never log evidence bodies.
type modelRequests struct {
	mu     sync.Mutex
	bodies [][]byte
}

func (s *modelRequests) record(body []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bodies = append(s.bodies, body)
}
func (s *modelRequests) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.bodies)
}
func (s *modelRequests) matches(text string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range s.bodies {
		if bytes.Contains(b, []byte(text)) {
			return true
		}
	}
	return false
}

func judgeStub(t *testing.T, probability float64) *modelRequests {
	t.Helper()
	calls := &modelRequests{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/systemone" || r.Header.Get("Authorization") != "Bearer local-judge" {
			http.NotFound(w, r)
			return
		}
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		calls.record(b)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"model":"jev-1.14.0","answers":{"q":{"type":"noul","noul":%g}}}`, probability)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("TYPESAFE_API_KEY", "local-judge")
	t.Setenv("TYPESAFE_BASE_URL", srv.URL)
	return calls
}
func modelStub(t *testing.T, draftJSON string) *modelRequests {
	t.Helper()
	calls := &modelRequests{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" || r.Header.Get("X-Api-Key") != "local-model" {
			http.NotFound(w, r)
			return
		}
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		calls.record(b)
		var in struct {
			Output struct {
				Format struct {
					Schema struct{ Properties map[string]any }
				}
			} `json:"output_config"`
		}
		if err = json.Unmarshal(b, &in); err != nil {
			t.Error(err)
			return
		}
		reply := `{"claims":[{"text":"The first entry records it.","refs":[1]}]}`
		if _, ok := in.Output.Format.Schema.Properties["title"]; ok {
			reply = draftJSON
		}
		raw, _ := json.Marshal(reply)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"test","type":"message","role":"assistant","model":"local","content":[{"type":"text","text":%s}],"stop_reason":"end_turn","usage":{"input_tokens":5,"output_tokens":3}}`, raw)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ANTHROPIC_API_KEY", "local-model")
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	return calls
}
func localDecisionEnv(t *testing.T) {
	t.Helper()
	clearModelSettings(t)
	for _, k := range []string{"TYPESAFE_API_KEY", "LIQUID_API_KEY", "TYPESAFE_BASE_URL", "LIQUID_BASE_URL"} {
		t.Setenv(k, "")
	}
	t.Setenv("OMETSUKE_JUDGE", "")
	t.Setenv("OMETSUKE_OPERATOR", "Test operator")
	t.Setenv("OMETSUKE_DOCKER", "off")
	t.Setenv("OMETSUKE_BUDGET_USD", "3")
}

func clearModelSettings(t *testing.T) {
	t.Helper()
	for _, k := range []string{"OMETSUKE_LLM_PROVIDER", "OMETSUKE_LLM_MODEL", "OMETSUKE_LLM_BASE_URL",
		"OMETSUKE_LLM_FORMAT", "OMETSUKE_LLM_API_KEY", "ANTHROPIC_API_KEY", "ANTHROPIC_BASE_URL", "OPENAI_API_KEY", "GEMINI_API_KEY"} {
		t.Setenv(k, "")
	}
}
