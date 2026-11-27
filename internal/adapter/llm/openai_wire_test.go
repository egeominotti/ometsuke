package llm

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestChatRejectsMixedActionsAndReportsUsage(t *testing.T) {
	const draft = `{\"title\":\"Recorded activity\",\"reason\":\"Seen\",\"claims\":[{\"text\":\"Recorded\",\"refs\":[1]}]}`
	for _, extra := range []string{`"tool_calls":[{"id":"synthetic-tool"}]`, `"function_call":{"name":"synthetic-tool"}`} {
		raw := fmt.Sprintf(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"%s",%s}}],"usage":{"prompt_tokens":5,"completion_tokens":3}}`, draft, extra)
		_, usage, err := chatResponse([]byte(raw))
		if !errors.Is(err, errs.ErrInvalid) || usage.InputTokens != 5 || usage.OutputTokens != 3 {
			t.Errorf("mixed content accepted, usage %+v, error %v", usage, err)
		}
	}
}
func TestSuccessfulResponseWithMissingUsageKeepsAnEstimate(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"title\":\"Observed\",\"reason\":\"Seen\",\"claims\":[{\"text\":\"Seen\",\"refs\":[1]}]}"}}]}`)
	}))
	defer s.Close()
	c := NewEndpoint("openai-chat", s.URL, "local", nil, "prompt")
	_, usage, err := c.Explain(t.Context(), port.Brief{Document: "one entry", Evidence: 1})
	if err != nil || !usage.Estimated || usage.InputTokens <= 0 || usage.OutputTokens != port.ModelMaxOutputTokens {
		t.Fatalf("usage %+v, err %v", usage, err)
	}
}

func TestInvalidProviderUsageIsDiscarded(t *testing.T) {
	for _, tc := range []struct{ protocol, envelope string }{
		{"openai-chat", `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"text"}}],"usage":{"prompt_tokens":-1,"completion_tokens":1}}`},
		{"openai-responses", `{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"text"}]}],"usage":{"input_tokens":1,"output_tokens":-1}}`},
		{"anthropic", `{"stop_reason":"end_turn","content":[{"type":"text","text":"text"}],"usage":{"input_tokens":4,"cache_read_input_tokens":-1}}`},
		{"anthropic", `{"stop_reason":"end_turn","content":[{"type":"text","text":"text"}],"usage":{"input_tokens":9223372036854775807,"cache_read_input_tokens":1}}`},
	} {
		t.Run(tc.protocol, func(t *testing.T) {
			_, u, err := protocols[tc.protocol].response([]byte(tc.envelope))
			if !errors.Is(err, errs.ErrInvalid) || u.InputTokens != 0 || u.OutputTokens != 0 {
				t.Fatalf("invalid provider token count accepted, usage %+v", u)
			}
		})
	}
}

func TestBudgetFillsOnlyMissingProviderCounts(t *testing.T) {
	for _, tc := range []struct {
		usage                     string
		input, output             int64 // -1 expects a positive input estimate
		inputSource, outputSource string
	}{
		{`{"prompt_tokens":0,"completion_tokens":0}`, 0, 0, "reported", "reported"},
		{`{"completion_tokens":4}`, -1, 4, "unknown", "reported"},
		{`{"completion_tokens":0}`, -1, 0, "unknown", "reported"},
		{`{"prompt_tokens":3}`, 3, port.ModelMaxOutputTokens, "reported", "unknown"},
		{`{"prompt_tokens":0}`, 0, port.ModelMaxOutputTokens, "reported", "unknown"},
	} {
		t.Run(tc.usage, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprintf(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"title\":\"Observed\",\"reason\":\"Seen\",\"claims\":[{\"text\":\"Seen\",\"refs\":[1]}]}"}}],"usage":%s}`, tc.usage)
			}))
			defer s.Close()
			c := NewEndpoint("openai-chat", s.URL, "local", nil, "prompt")
			_, u, err := c.Explain(t.Context(), port.Brief{Document: "one entry", Evidence: 1})
			in, out := u.Counts()
			if err != nil || tc.input == -1 && u.InputTokens <= 0 || tc.input >= 0 && u.InputTokens != tc.input ||
				u.OutputTokens != tc.output || in.Source != tc.inputSource || out.Source != tc.outputSource {
				t.Fatalf("budget input/output %d/%d, observations %+v/%+v, error %v", u.InputTokens, u.OutputTokens, in, out, err)
			}
		})
	}
}
