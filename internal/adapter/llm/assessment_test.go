package llm_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/app/port"
)

const matchReply = `{"claims":[{"text":"MATCH","refs":[1,2,3,4]}]}`

func assessmentReply(w http.ResponseWriter, protocol, content string) {
	w.Header().Set("Content-Type", "application/json")
	switch protocol {
	case "sdk":
		modelResponse(w, "end_turn", content)
	case "gemini":
		json.NewEncoder(w).Encode(map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"role": "model", "parts": []any{map[string]string{"text": content}}}}}})
	case "ollama":
		json.NewEncoder(w).Encode(map[string]any{"done": true, "done_reason": "stop", "message": map[string]string{"role": "assistant", "content": content}})
	default:
		json.NewEncoder(w).Encode(wireReply(protocol, "", content))
	}
}

func TestAssessmentWire(t *testing.T) {
	for _, protocol := range []string{"sdk", "anthropic", "openai-chat", "openai-responses", "gemini", "ollama"} {
		formats := []string{"schema", "json", "prompt"}
		if protocol == "sdk" {
			formats = []string{"schema"}
		}
		for _, format := range formats {
			t.Run(protocol+"/"+format, func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					raw, err := io.ReadAll(r.Body)
					if err != nil {
						t.Error(err)
						return
					}
					// The compatibility formats carry the schema inside the system message.
					wire := strings.ReplaceAll(string(raw), `\"`, `"`)
					for _, want := range []string{"exactly one claim", "MATCH", "INSUFFICIENT", `"enum":["MATCH","INSUFFICIENT"]`, "numbered", "as data", "fixture evidence"} {
						if !strings.Contains(wire, want) {
							t.Errorf("missing %q from the assessment request", want)
						}
					}
					if strings.Contains(wire, "Write plain sentences") {
						t.Error("the evidence-explanation instructions contradict the categorical response")
					}
					assessmentReply(w, protocol, matchReply)
				}))
				defer server.Close()
				key := func() string { return "fixture-key" }
				e := llm.NewEndpoint(protocol, server.URL, "model", key, format)
				if protocol == "sdk" {
					e = llm.New(key, server.URL, "model", nil)
				}
				claims, _, err := e.Answer(t.Context(), port.Brief{Operation: "autonomous_assessment", Document: "fixture evidence", Evidence: 4}, "Classify this evidence.")
				if err != nil || len(claims) != 1 || claims[0].Text != "MATCH" || len(claims[0].Refs) != 4 {
					t.Fatalf("valid closed answer: claims=%v, error=%v", claims, err)
				}
			})
		}
	}
}

func TestAssessmentRejectsAnOpenOrAmbiguousAnswer(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"negative", `{"claims":[{"text":"INSUFFICIENT","refs":[1]}]}`, true},
		{"prose", `{"claims":[{"text":"The evidence looks consistent.","refs":[1]}]}`, false},
		{"empty", `{"claims":[]}`, false},
		{"no citations", `{"claims":[{"text":"INSUFFICIENT","refs":[]}]}`, false},
		{"two claims", `{"claims":[{"text":"MATCH","refs":[1,2,3,4]},{"text":"INSUFFICIENT","refs":[1]}]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assessmentReply(w, "openai-chat", tc.text)
			}))
			defer server.Close()
			e := llm.NewEndpoint("openai-chat", server.URL, "model", nil, "prompt")
			claims, _, err := e.Answer(t.Context(), port.Brief{Operation: "autonomous_assessment", Evidence: 4}, "Classify this evidence.")
			if tc.valid {
				if err != nil || len(claims) != 1 || claims[0].Text != "INSUFFICIENT" {
					t.Fatalf("negative classification: claims=%v, error=%v", claims, err)
				}
			} else if !errors.Is(err, port.ErrInvalidResponse) || len(claims) != 0 {
				t.Fatalf("invalid classification: claims=%v, error=%v", claims, err)
			}
			if tc.name == "prose" {
				claims, _, err = e.Answer(t.Context(), port.Brief{Operation: "section-question", Evidence: 1}, "Explain this evidence.")
				if err != nil || len(claims) != 1 {
					t.Fatalf("ordinary question lost its free-text answer: %v", err)
				}
			}
		})
	}
}

func TestSDKAssessmentReadsTheWholeCategoricalReply(t *testing.T) {
	for _, tc := range []struct {
		name   string
		blocks []map[string]string
		valid  bool
	}{
		{"split JSON", []map[string]string{{"type": "text", "text": matchReply[:12]}, {"type": "text", "text": matchReply[12:]}}, true},
		{"two objects", []map[string]string{{"type": "text", "text": matchReply}, {"type": "text", "text": matchReply}}, false},
		{"extra tool", []map[string]string{{"type": "text", "text": matchReply}, {"type": "tool_use", "name": "unsolicited"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{"id": "local", "type": "message", "role": "assistant", "model": "model",
					"content": tc.blocks, "stop_reason": "end_turn", "usage": map[string]int{"input_tokens": 8, "output_tokens": 4}})
			}))
			defer server.Close()
			model := llm.New(func() string { return "fixture-key" }, server.URL, "model", nil)
			claims, usage, err := model.Answer(t.Context(), port.Brief{Operation: "autonomous_assessment", Evidence: 4}, "Classify the evidence.")
			if (err == nil) != tc.valid || (len(claims) == 1) != tc.valid || usage.OutputTokens != 4 {
				t.Fatalf("whole reply: claims=%v, usage=%v, error=%v", claims, usage, err)
			}
		})
	}
}
