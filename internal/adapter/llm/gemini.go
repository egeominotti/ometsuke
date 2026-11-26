package llm

import (
	"encoding/json"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func geminiRequest(in wireInput) (string, any, error) {
	// The native API accepts an ID or its models/ resource name. Keep the
	// configured base and the fixed generateContent operation outside that ID.
	id := strings.TrimPrefix(in.Model, "models/")
	if id == "" || id == "." || id == ".." || !utf8.ValidString(id) || strings.TrimSpace(id) != id || strings.ContainsAny(id, "/\\%?#:") || strings.IndexFunc(id, unicode.IsControl) != -1 {
		return "", nil, errs.Invalid("The Gemini model name is invalid", "Use a single model ID, optionally prefixed with models/.")
	}
	cfg := map[string]any{"maxOutputTokens": port.ModelMaxOutputTokens}
	switch in.Format {
	case "schema":
		cfg["responseMimeType"] = "application/json"
		cfg["responseJsonSchema"] = in.Schema
	case "json":
		cfg["responseMimeType"] = "application/json"
	}
	body := map[string]any{
		"systemInstruction": map[string]any{"parts": []any{map[string]string{"text": in.System}}},
		"contents":          []any{map[string]any{"role": "user", "parts": []any{map[string]string{"text": in.User}}}},
		"generationConfig":  cfg,
	}
	return "/models/" + url.PathEscape(id) + ":generateContent", body, nil
}

type geminiCandidate struct {
	FinishReason string
	Content      struct {
		Role  string
		Parts []map[string]json.RawMessage
	}
}

func geminiResponse(raw []byte) (string, budget.Usage, error) {
	var res struct {
		Candidates     []geminiCandidate
		PromptFeedback struct{ BlockReason string }
		UsageMetadata  struct{ PromptTokenCount, CandidatesTokenCount, ThoughtsTokenCount int32 }
		Error          json.RawMessage
	}
	var u budget.Usage
	if json.Unmarshal(raw, &res) != nil {
		return "", u, badReply()
	}
	m := res.UsageMetadata
	if m.PromptTokenCount < 0 || m.CandidatesTokenCount < 0 || m.ThoughtsTokenCount < 0 {
		return "", u, badReply()
	}
	u.InputTokens = int64(m.PromptTokenCount)
	u.OutputTokens = int64(m.CandidatesTokenCount) + int64(m.ThoughtsTokenCount)
	if len(res.Error) > 0 {
		return "", u, badReply()
	}
	if reason := res.PromptFeedback.BlockReason; reason != "" && reason != "BLOCK_REASON_UNSPECIFIED" {
		return "", u, port.ErrDeclined
	}
	if len(res.Candidates) != 1 {
		return "", u, badReply()
	}
	c := res.Candidates[0]
	switch c.FinishReason {
	case "SAFETY", "RECITATION", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII", "IMAGE_SAFETY", "IMAGE_PROHIBITED_CONTENT", "IMAGE_RECITATION", "MODEL_ARMOR":
		return "", u, port.ErrDeclined
	case "STOP":
	default:
		return "", u, incomplete()
	}
	if c.Content.Role != "" && c.Content.Role != "model" {
		return "", u, badReply()
	}
	var output strings.Builder
	for _, p := range c.Content.Parts {
		// Part is a union. Accept only text and its metadata, even when a
		// mixed reply also contains a valid-looking structured answer.
		for k := range p {
			switch k {
			case "text", "thought", "thoughtSignature", "partMetadata":
			default:
				return "", u, badReply()
			}
		}
		var text *string
		if json.Unmarshal(p["text"], &text) != nil || text == nil {
			return "", u, badReply()
		}
		var thought bool
		if field, ok := p["thought"]; ok && json.Unmarshal(field, &thought) != nil {
			return "", u, badReply()
		}
		if !thought {
			output.WriteString(*text)
		}
	}
	if strings.TrimSpace(output.String()) == "" {
		return "", u, badReply()
	}
	return output.String(), u, nil
}
