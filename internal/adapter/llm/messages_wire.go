package llm

import (
	"encoding/json"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

// Explicit Anthropic-compatible endpoints use only standard Messages fields.
// The implicit Anthropic configuration retains its existing SDK and beta options.
func messagesRequest(in wireInput) (string, any, error) {
	body := map[string]any{"model": in.Model, "system": in.System, "messages": []message{{"user", in.User}}, "max_tokens": port.ModelMaxOutputTokens}
	if in.Format == "schema" {
		body["output_config"] = map[string]any{"format": map[string]any{"type": "json_schema", "schema": in.Schema}}
	}
	return "/v1/messages", body, nil
}

func messagesResponse(raw []byte) (string, budget.Usage, error) {
	var r struct {
		Stop    string `json:"stop_reason"`
		Content []struct{ Type, Text string }
		Usage   struct {
			Input      int32 `json:"input_tokens"`
			Output     int32 `json:"output_tokens"`
			CacheRead  int32 `json:"cache_read_input_tokens"`
			CacheWrite int32 `json:"cache_creation_input_tokens"`
		}
	}
	if err := json.Unmarshal(raw, &r); err != nil || r.Usage.Input < 0 || r.Usage.Output < 0 || r.Usage.CacheRead < 0 || r.Usage.CacheWrite < 0 {
		return "", budget.Usage{}, badReply()
	}
	u := budget.Usage{InputTokens: int64(r.Usage.Input) + int64(r.Usage.CacheRead) + int64(r.Usage.CacheWrite), OutputTokens: int64(r.Usage.Output)}
	if r.Stop == "refusal" {
		return "", u, port.ErrDeclined
	}
	if r.Stop != "end_turn" {
		return "", u, incomplete()
	}
	var text strings.Builder
	for _, block := range r.Content {
		switch block.Type {
		case "text":
			text.WriteString(block.Text)
		case "thinking", "redacted_thinking":
		default:
			return "", u, badReply()
		}
	}
	if text.Len() == 0 {
		return "", u, badReply()
	}
	return text.String(), u, nil
}
