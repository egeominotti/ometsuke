package llm

import (
	"encoding/json"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func ollamaRequest(in wireInput) (string, any, error) {
	body := map[string]any{
		"model":    in.Model,
		"messages": []map[string]string{{"role": "system", "content": in.System}, {"role": "user", "content": in.User}},
		"stream":   false,
		"options":  map[string]int{"num_predict": port.ModelMaxOutputTokens},
	}
	switch in.Format {
	case "schema":
		body["format"] = in.Schema
	case "json":
		body["format"] = "json"
	}
	return "/api/chat", body, nil
}

func ollamaResponse(raw []byte) (string, budget.Usage, error) {
	var res struct {
		Message struct {
			Role, Content string
			ToolCalls     []json.RawMessage `json:"tool_calls"`
			Images        []json.RawMessage
		}
		Done            bool
		DoneReason      string `json:"done_reason"`
		PromptEvalCount int64  `json:"prompt_eval_count"`
		EvalCount       int64  `json:"eval_count"`
		Error           json.RawMessage
	}
	var u budget.Usage
	if json.Unmarshal(raw, &res) != nil || res.PromptEvalCount < 0 || res.EvalCount < 0 {
		return "", u, badReply()
	}
	u = budget.Usage{InputTokens: res.PromptEvalCount, OutputTokens: res.EvalCount}
	if len(res.Error) > 0 {
		return "", u, badReply()
	}
	if res.DoneReason == "refusal" || res.DoneReason == "content_filter" {
		return "", u, port.ErrDeclined
	}
	// Ollama marks the completion reason optional. done must still be true.
	if !res.Done || (res.DoneReason != "" && res.DoneReason != "stop") {
		return "", u, incomplete()
	}
	m := res.Message
	if m.Role != "assistant" || len(m.ToolCalls) > 0 || len(m.Images) > 0 || strings.TrimSpace(m.Content) == "" {
		return "", u, badReply()
	}
	return m.Content, u, nil
}
