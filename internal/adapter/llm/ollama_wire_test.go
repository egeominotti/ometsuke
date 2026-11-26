package llm

import (
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestOllamaOutputModes(t *testing.T) {
	for _, format := range []string{"schema", "json", "prompt"} {
		_, body, err := ollamaRequest(wireInput{Model: "custom/test:1", Format: format, Schema: answerOutput.schema()})
		f, ok := body.(map[string]any)["format"]
		_, schema := f.(map[string]any)
		if err != nil || ok != (format != "prompt") || schema != (format == "schema") || format == "json" && f != "json" {
			t.Fatalf("unexpected format %s", format)
		}
	}
}

func TestOllamaResponseReturnsOnlyCompletedAssistantText(t *testing.T) {
	for _, tt := range []struct {
		name, message, completion string
		want                      error
	}{
		{"complete", `{"role":"assistant","content":"answer","thinking":"hidden"}`, `"done":true,"done_reason":"stop"`, nil},
		{"complete without optional reason", `{"role":"assistant","content":"answer"}`, `"done":true`, nil},
		{"tool call", `{"role":"assistant","content":"answer","tool_calls":[{"function":{"name":"unused"}}]}`, `"done":true,"done_reason":"stop"`, errs.ErrInvalid},
		{"incorrect role", `{"role":"tool","content":"answer"}`, `"done":true,"done_reason":"stop"`, errs.ErrInvalid},
		{"refusal", `{}`, `"done":true,"done_reason":"refusal"`, port.ErrDeclined},
		{"truncated", `{"role":"assistant","content":"answer"}`, `"done":true,"done_reason":"length"`, errs.ErrUnavailable},
		{"stream", `{"role":"assistant","content":"answer"}`, `"done":false`, errs.ErrUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			raw := `{"message":` + tt.message + `,` + tt.completion + `,"prompt_eval_count":11,"eval_count":18}`
			got, u, err := ollamaResponse([]byte(raw))
			if !errors.Is(err, tt.want) || u != (budget.Usage{InputTokens: 11, OutputTokens: 18}) || (err == nil && got != "answer") || (err != nil && got != "") {
				t.Fatalf("response %q, usage %+v, err %v", got, u, err)
			}
		})
	}
}
