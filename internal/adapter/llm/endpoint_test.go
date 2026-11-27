package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func wireReply(kind, mode, content string) any {
	switch kind {
	case "openai-chat":
		end := "stop"
		message := map[string]any{"role": "assistant", "content": content}
		switch mode {
		case "refusal":
			message["refusal"] = "declined"
		case "max_tokens":
			end = "length"
		}
		return map[string]any{"choices": []any{map[string]any{"finish_reason": end, "message": message}}, "usage": map[string]int{"prompt_tokens": 5, "completion_tokens": 3}}
	case "openai-responses":
		status := "completed"
		part := map[string]any{"type": "output_text", "text": content}
		switch mode {
		case "refusal":
			part = map[string]any{"type": "refusal", "refusal": "declined"}
		case "max_tokens":
			status = "incomplete"
		}
		return map[string]any{"status": status, "output": []any{map[string]any{"type": "reasoning", "summary": []any{}}, map[string]any{"type": "message", "role": "assistant", "content": []any{part}}}, "usage": map[string]int{"input_tokens": 5, "output_tokens": 3}}
	default:
		stop := "end_turn"
		if mode == "refusal" {
			stop = "refusal"
		} else if mode == "max_tokens" {
			stop = "max_tokens"
		}
		return map[string]any{"stop_reason": stop, "content": []any{map[string]any{"type": "text", "text": content}}, "usage": map[string]int{"input_tokens": 5, "output_tokens": 3}}
	}
}

func TestConfiguredEndpointContracts(t *testing.T) {
	for _, proto := range []string{"openai-chat", "openai-responses", "anthropic"} {
		t.Run(proto, func(t *testing.T) {
			porttest.RunExplainerContract(t, func(t *testing.T, mode string) port.Explainer {
				s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					raw, _ := io.ReadAll(r.Body)
					content := `{"claims":` + replyClaims + `}`
					if !strings.Contains(string(raw), "Operator question:") {
						content = `{"title":"Recorded activity","reason":"Reviewed","claims":` + replyClaims + `}`
					}
					if mode == "malformed" {
						content = `{"claims":[{"text":"Bad reference","refs":[99]}]}`
					}
					json.NewEncoder(w).Encode(wireReply(proto, mode, content))
				}))
				t.Cleanup(s.Close)
				return llm.NewEndpoint(proto, s.URL, "test-model", nil, "schema")
			})
		})
	}
}

func TestStructuredWireAndAuthentication(t *testing.T) {
	for _, proto := range []string{"openai-chat", "openai-responses", "anthropic"} {
		for _, format := range []string{"schema", "json", "prompt"} {
			t.Run(proto+"/"+format, func(t *testing.T) {
				t.Setenv("OPENAI_API_KEY", "CANARY_OTHER_KEY")
				t.Setenv("ANTHROPIC_API_KEY", "CANARY_OTHER_KEY")
				s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					raw, _ := io.ReadAll(r.Body)
					var payload map[string]any
					if err := json.Unmarshal(raw, &payload); err != nil {
						t.Error(err)
						return
					}
					if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || payload["model"] != "test-model" || !strings.Contains(string(raw), "marker-evidence") || strings.Contains(string(raw), "CANARY") {
						t.Error("bad request metadata or unscreened data")
					}
					wantBearer, wantAnthropic := "Bearer explicit", ""
					var f map[string]any
					switch proto {
					case "openai-chat":
						if r.URL.Path != "/proxy/v1/chat/completions" || payload["max_completion_tokens"] != float64(port.ModelMaxOutputTokens) {
							t.Error("bad chat path or limit")
						}
						f, _ = payload["response_format"].(map[string]any)
						if format == "schema" {
							nested, _ := f["json_schema"].(map[string]any)
							if nested["strict"] != true || nested["schema"] == nil {
								t.Error("missing strict chat schema")
							}
						}
					case "openai-responses":
						if r.URL.Path != "/proxy/v1/responses" || payload["max_output_tokens"] != float64(port.ModelMaxOutputTokens) || payload["store"] != false {
							t.Error("bad responses path, limit or retention")
						}
						text, _ := payload["text"].(map[string]any)
						f, _ = text["format"].(map[string]any)
						if format == "schema" && (f["strict"] != true || f["schema"] == nil) {
							t.Error("missing strict responses schema")
						}
					case "anthropic":
						if r.URL.Path != "/proxy/v1/messages" || r.Header.Get("Anthropic-Version") == "" || payload["max_tokens"] != float64(port.ModelMaxOutputTokens) {
							t.Error("bad messages path, version or limit")
						}
						wantBearer, wantAnthropic = "", "explicit"
						config, _ := payload["output_config"].(map[string]any)
						f, _ = config["format"].(map[string]any)
					}
					if r.Header.Get("Authorization") != wantBearer || r.Header.Get("X-Api-Key") != wantAnthropic || r.Header.Get("X-Goog-Api-Key") != "" {
						t.Error("credential reached the wrong header")
					}
					switch {
					case format == "schema" && f["type"] != "json_schema":
						t.Error("missing schema")
					case format == "json" && proto != "anthropic" && f["type"] != "json_object":
						t.Error("missing JSON mode")
					case format == "prompt" && f != nil:
						t.Error("prompt mode sent a native format")
					}
					if format != "schema" && !strings.Contains(string(raw), "properties") {
						t.Error("fallback prompt omitted the expected shape")
					}
					json.NewEncoder(w).Encode(wireReply(proto, "ready", `{"claims":`+replyClaims+`}`))
				}))
				defer s.Close()
				base := s.URL + "/proxy/v1"
				if proto == "anthropic" {
					base = s.URL + "/proxy"
				}
				c := llm.NewEndpoint(proto, base, "test-model", func() string { return "explicit" }, format)
				claims, usage, err := c.Answer(t.Context(), port.Brief{Document: "marker-evidence", Evidence: 1}, "Which entry? --password=CANARY_QUESTION")
				if err != nil || len(claims) != 1 || usage.InputTokens != 5 || usage.OutputTokens != 3 {
					t.Fatalf("claims %d usage %+v error %v", len(claims), usage, err)
				}
			})
		}
	}
}

func TestEndpointFailsClosed(t *testing.T) {
	var reached atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Add(1) }))
	defer target.Close()
	for _, mode := range []string{"redirect", "oversize", "status", "cancel", "keyless", "bad-url", "unknown-protocol", "unknown-format"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("OPENAI_API_KEY", "CANARY_ENV")
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch mode {
				case "redirect":
					http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
				case "oversize":
					io.WriteString(w, strings.Repeat(" ", 1<<20)+`{"CANARY":true}`)
				case "status":
					http.Error(w, "CANARY private provider error", 401)
				case "keyless":
					if r.Header.Get("Authorization") != "" {
						t.Error("ambient credential used")
					}
					json.NewEncoder(w).Encode(wireReply("openai-chat", "ready", `{"title":"Case","reason":"Seen","claims":`+replyClaims+`}`))
				default:
					t.Error("configuration or cancellation should prevent this request")
				}
			}))
			defer s.Close()
			ctx := t.Context()
			proto, base, format := "openai-chat", s.URL, "json"
			switch mode {
			case "bad-url":
				base = "http://canary.invalid/v1"
			case "unknown-protocol":
				proto = "other"
			case "unknown-format":
				format = "arbitrary"
			case "cancel":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			_, _, err := llm.NewEndpoint(proto, base, "model", nil, format).Explain(ctx, port.Brief{Evidence: 1})
			if mode == "keyless" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || strings.Contains(err.Error(), "CANARY") || reached.Load() != 0 {
				t.Fatalf("unsafe error or redirect: %v", err)
			}
			if mode == "cancel" && !errors.Is(err, context.Canceled) {
				t.Error("cancellation was lost")
			}
			if mode == "bad-url" && !errors.Is(err, errs.ErrInvalid) {
				t.Error("incorrect URL error")
			}
		})
	}
}

func TestLocalhostEndpointFallsBackToIPv6Loopback(t *testing.T) {
	ln, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skipf("IPv6 loopback unavailable: %v", err)
	}
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(wireReply("openai-chat", "ready", `{"title":"Case","reason":"Seen","claims":`+replyClaims+`}`))
	}))
	s.Listener = ln
	s.Start()
	defer s.Close()
	_, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	c := llm.NewEndpoint("openai-chat", "http://localhost:"+portStr+"/v1", "test-model", nil, "json")
	if _, _, err := c.Explain(t.Context(), port.Brief{Evidence: 1}); err != nil {
		t.Fatalf("Explain against IPv6-only localhost: %v", err)
	}
}
