package llm

import (
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func object(properties map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
}

func outputSchema(answer bool) map[string]any {
	text := map[string]string{"type": "string"}
	refs := map[string]any{"type": "array", "items": map[string]string{"type": "integer"}}
	claim := object(map[string]any{"text": text, "refs": refs}, "text", "refs")
	properties := map[string]any{"claims": map[string]any{"type": "array", "items": claim}}
	if answer {
		return object(properties, "claims")
	}
	properties["title"], properties["reason"] = text, text
	return object(properties, "title", "claims", "reason")
}

func decode(text string, answer bool, evidence int, model string) (port.Draft, error) {
	invalid := errs.Invalid("The model returned an invalid answer", "The whole answer was discarded.")
	d := json.NewDecoder(strings.NewReader(text))
	d.DisallowUnknownFields()
	var claims []casework.Claim
	var title, reason string
	if answer {
		var v struct {
			Claims []casework.Claim `json:"claims"`
		}
		if d.Decode(&v) != nil {
			return port.Draft{}, invalid
		}
		claims = v.Claims
		title = "Answer"
	} else {
		var v struct {
			Title  *string          `json:"title"`
			Claims []casework.Claim `json:"claims"`
			Reason *string          `json:"reason"`
		}
		if d.Decode(&v) != nil || v.Title == nil || v.Reason == nil {
			return port.Draft{}, invalid
		}
		title, claims, reason = *v.Title, v.Claims, *v.Reason
	}
	if d.Decode(new(any)) != io.EOF {
		return port.Draft{}, invalid
	}
	for _, claim := range claims {
		if claim.Refs == nil {
			return port.Draft{}, invalid
		}
	}
	e, err := casework.NewExplanation(title, claims, evidence, model, time.Time{})
	if err != nil {
		return port.Draft{}, err
	}
	return port.Draft{Title: title, Claims: e.Claims, Reason: reason}, nil
}
