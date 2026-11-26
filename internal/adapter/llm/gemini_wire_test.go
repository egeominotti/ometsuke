package llm

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestGeminiOutputModes(t *testing.T) {
	for _, format := range []string{"schema", "json", "prompt"} {
		_, body, err := geminiRequest(wireInput{Model: "custom@sandbox", Format: format, Schema: answerOutput.schema()})
		cfg := body.(map[string]any)["generationConfig"].(map[string]any)
		_, hasSchema := cfg["responseJsonSchema"]
		_, jsonType := cfg["responseMimeType"]
		if err != nil || hasSchema != (format == "schema") || jsonType != (format != "prompt") {
			t.Fatalf("unexpected format %s", format)
		}
	}
}

func TestGeminiResponseReturnsOnlyCompletedVisibleText(t *testing.T) {
	tests := []struct {
		name, reason, parts string
		want                error
	}{
		{"answer", "STOP", `[{"thought":true,"text":"hidden"},{"text":"ans"},{"text":"wer","thoughtSignature":"signature"}]`, nil},
		{"unrequested tool", "STOP", `[{"text":"answer"},{"functionCall":{"name":"unused"}}]`, errs.ErrInvalid},
		{"mixed part", "STOP", `[{"text":"answer","functionCall":{"name":"unused"}}]`, errs.ErrInvalid},
		{"thought only", "STOP", `[{"thought":true,"text":"hidden"}]`, errs.ErrInvalid},
		{"null text", "STOP", `[{"text":null}]`, errs.ErrInvalid},
		{"limited", "MAX_TOKENS", `[{"text":"answer"}]`, errs.ErrUnavailable},
		{"safety", "SAFETY", `[{"text":"answer"}]`, port.ErrDeclined},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := `{"candidates":[{"finishReason":"` + tt.reason + `","content":{"role":"model","parts":` + tt.parts + `}}],"usageMetadata":{"promptTokenCount":5,"candidatesTokenCount":3,"thoughtsTokenCount":2}}`
			got, u, err := geminiResponse([]byte(data))
			if !errors.Is(err, tt.want) || u != (budget.Usage{InputTokens: 5, OutputTokens: 5}) || (err == nil && got != "answer") || (err != nil && got != "") {
				t.Fatalf("response %q, usage %+v, error %v", got, u, err)
			}
		})
	}
	for _, raw := range []string{`{"candidates":[]}`, `{"candidates":[{},{}]}`, `{"error":{"message":"private provider body"}}`, `{}` + `{}`} {
		if _, _, err := geminiResponse([]byte(raw)); err == nil || strings.Contains(err.Error(), "private provider body") {
			t.Fatal("malformed envelope was accepted or reflected")
		}
	}
	if _, _, err := geminiResponse(json.RawMessage(`{"promptFeedback":{"blockReason":"SAFETY"}}`)); !errors.Is(err, port.ErrDeclined) {
		t.Fatal(err)
	}
}
