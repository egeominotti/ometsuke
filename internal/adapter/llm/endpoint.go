package llm

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type endpoint struct {
	protocol, baseURL, model, format string
	key                              func() string
}

// NewEndpoint uses only the credential supplied for this configured API base.
// Format is schema, json or prompt. Every format validates the same local contract.
func NewEndpoint(protocol, baseURL, model string, key func() string, format string) port.Explainer {
	if format == "" {
		format = "schema"
	}
	return &endpoint{protocol: protocol, baseURL: baseURL, model: model, format: format, key: key}
}
func (e *endpoint) Protocol() string { return e.protocol }
func (e *endpoint) Model() string    { return e.model }
func (e *endpoint) Explain(ctx context.Context, b port.Brief) (port.Draft, budget.Usage, error) {
	return e.call(ctx, b, "", false)
}
func (e *endpoint) Answer(ctx context.Context, b port.Brief, q string) ([]casework.Claim, budget.Usage, error) {
	d, u, err := e.call(ctx, b, screenQuestion(q), true)
	return d.Claims, u, err
}

type wireInput struct {
	Model, System, User, Format string
	Schema                      map[string]any
}
type wire struct {
	request  func(wireInput) (string, any, error)
	response func([]byte) (string, budget.Usage, error)
}

var protocols = map[string]wire{
	"openai-chat":      {chatRequest, chatResponse},
	"openai-responses": {responsesRequest, responsesResponse},
	"anthropic":        {messagesRequest, messagesResponse},
	"gemini":           {geminiRequest, geminiResponse},
	"ollama":           {ollamaRequest, ollamaResponse},
}

func screenQuestion(q string) string {
	q, _ = disclosure.Redact(q)
	chars := []rune(q)
	return string(chars[:min(len(chars), 500)])
}

func userPrompt(b port.Brief, question string, answer bool) string {
	parts := append([]string{b.Proposal}, b.Route...)
	parts = append(parts, b.Document)
	if answer {
		parts = append(parts, "Operator question: "+question)
	}
	return strings.Join(parts, "\n")
}

func (e *endpoint) call(ctx context.Context, b port.Brief, q string, answer bool) (port.Draft, budget.Usage, error) {
	var empty port.Draft
	var usage budget.Usage
	if err := ctx.Err(); err != nil {
		return empty, usage, err
	}
	w, ok := protocols[e.protocol]
	if !ok {
		return empty, usage, errs.Invalid("Unknown language model protocol", "Choose a supported protocol.")
	}
	if strings.TrimSpace(e.model) == "" {
		return empty, usage, errs.Invalid("A model name is required", "Configure a model for this endpoint.")
	}
	kind := outputFor(b.Operation, answer)
	in := wireInput{Model: e.model, User: userPrompt(b, q, answer), System: kind.systemPrompt() + " Return one JSON object without Markdown.", Format: e.format, Schema: kind.schema()}
	switch e.format {
	case "schema":
	case "json", "prompt":
		schema, _ := json.Marshal(in.Schema) // built from fixed primitive values
		in.System += " Match this JSON Schema: " + string(schema)
	default:
		return empty, usage, errs.Invalid("Unknown language model output format", "Choose schema, json or prompt.")
	}
	path, body, err := w.request(in)
	if err != nil {
		return empty, usage, err
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	raw, err := e.post(ctx, path, body)
	if err != nil {
		return empty, usage, err
	}
	text, usage, err := w.response(raw)
	if usage.InputTokens == 0 && usage.OutputTokens == 0 {
		// A compatible endpoint may omit usage. Retain a conservative allowance
		// for the requested generation, including unreported reasoning tokens.
		input, output := usage.Counts()
		usage = budget.Estimate(len(in.System) + len(in.User))
		if input.Source == "reported" {
			usage.InputObservation = input
		}
		usage.OutputObservation = output
		if output.Source == "unknown" && text != "" {
			usage.OutputObservation = budget.TokenCount{Value: budget.Estimate(len(text)).InputTokens, Source: "estimated"}
		}
		usage.OutputTokens = port.ModelMaxOutputTokens
	}
	if err != nil {
		return empty, usage, err
	}
	d, err := kind.decode(text, b.Evidence, e.model)
	return d, usage, err
}

func badReply() error {
	return errs.Invalid("The model returned an invalid answer", "The whole answer was discarded.")
}
func incomplete() error {
	return errors.Join(port.ErrInvalidResponse, errs.Unavailable("The model did not complete its answer", "The whole answer was discarded."))
}
