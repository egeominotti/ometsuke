package llm

import (
	"encoding/json"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func strictSchema(in wireInput) map[string]any {
	return map[string]any{"name": "ometsuke_evidence", "schema": in.Schema, "strict": true}
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func chatRequest(in wireInput) (string, any, error) {
	body := map[string]any{"model": in.Model, "messages": []message{{"system", in.System}, {"user", in.User}}, "max_completion_tokens": port.ModelMaxOutputTokens}
	switch in.Format {
	case "schema":
		body["response_format"] = map[string]any{"type": "json_schema", "json_schema": strictSchema(in)}
	case "json":
		body["response_format"] = map[string]string{"type": "json_object"}
	}
	return "/chat/completions", body, nil
}

func responsesRequest(in wireInput) (string, any, error) {
	body := map[string]any{"model": in.Model, "instructions": in.System, "input": in.User, "max_output_tokens": port.ModelMaxOutputTokens, "store": false}
	switch in.Format {
	case "schema":
		f := strictSchema(in)
		f["type"] = "json_schema"
		body["text"] = map[string]any{"format": f}
	case "json":
		body["text"] = map[string]any{"format": map[string]string{"type": "json_object"}}
	}
	return "/responses", body, nil
}

func chatResponse(raw []byte) (string, budget.Usage, error) {
	var r struct {
		Choices []struct {
			Finish  string `json:"finish_reason"`
			Message struct {
				Role, Content, Refusal string
				ToolCalls              []json.RawMessage `json:"tool_calls"`
				FunctionCall           *json.RawMessage  `json:"function_call"`
			}
		}
		Usage struct {
			Input  int64 `json:"prompt_tokens"`
			Output int64 `json:"completion_tokens"`
		}
	}
	if err := json.Unmarshal(raw, &r); err != nil || r.Usage.Input < 0 || r.Usage.Output < 0 {
		return "", budget.Usage{}, badReply()
	}
	u := budget.Usage{InputTokens: r.Usage.Input, OutputTokens: r.Usage.Output}
	if len(r.Choices) != 1 {
		return "", u, badReply()
	}
	c := r.Choices[0]
	if c.Finish == "content_filter" || c.Message.Refusal != "" {
		return "", u, port.ErrDeclined
	}
	if c.Finish != "stop" {
		return "", u, incomplete()
	}
	if c.Message.Role != "assistant" || c.Message.Content == "" || len(c.Message.ToolCalls) > 0 || c.Message.FunctionCall != nil {
		return "", u, badReply()
	}
	return c.Message.Content, u, nil
}

func responsesResponse(raw []byte) (string, budget.Usage, error) {
	var r struct {
		Status     string
		Incomplete struct{ Reason string } `json:"incomplete_details"`
		Output     []struct {
			Type, Role, Status string
			Content            []struct{ Type, Text string }
		}
		Usage struct {
			Input  int64 `json:"input_tokens"`
			Output int64 `json:"output_tokens"`
		}
	}
	if err := json.Unmarshal(raw, &r); err != nil || r.Usage.Input < 0 || r.Usage.Output < 0 {
		return "", budget.Usage{}, badReply()
	}
	u := budget.Usage{InputTokens: r.Usage.Input, OutputTokens: r.Usage.Output}
	if r.Incomplete.Reason == "content_filter" {
		return "", u, port.ErrDeclined
	}
	if r.Status != "completed" {
		return "", u, incomplete()
	}
	var text strings.Builder
	for _, o := range r.Output {
		if o.Type == "reasoning" {
			continue
		}
		if o.Type != "message" || o.Role != "assistant" {
			return "", u, badReply()
		}
		if o.Status != "" && o.Status != "completed" {
			return "", u, incomplete()
		}
		for _, part := range o.Content {
			switch part.Type {
			case "refusal":
				return "", u, port.ErrDeclined
			case "output_text":
				text.WriteString(part.Text)
			default:
				return "", u, badReply()
			}
		}
	}
	if text.Len() == 0 {
		return "", u, badReply()
	}
	return text.String(), u, nil
}
