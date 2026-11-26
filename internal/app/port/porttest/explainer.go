package porttest

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
)

// Explainer uses the supplied functions for faults, delays and recorded calls.
// The zero value answers from the first numbered entry.
type Explainer struct {
	ModelName  string
	DraftFunc  func(context.Context, port.Brief) (port.Draft, budget.Usage, error)
	AnswerFunc func(context.Context, port.Brief, string) ([]casework.Claim, budget.Usage, error)
}

func (e Explainer) Protocol() string { return "test" }
func (e Explainer) Model() string {
	if e.ModelName != "" {
		return e.ModelName
	}
	return "test-model"
}
func (e Explainer) Explain(ctx context.Context, b port.Brief) (port.Draft, budget.Usage, error) {
	if err := ctx.Err(); err != nil {
		return port.Draft{}, budget.Usage{}, err
	}
	if e.DraftFunc != nil {
		return e.DraftFunc(ctx, b)
	}
	var refs []int
	if b.Evidence > 0 {
		refs = []int{1}
	}
	return port.Draft{Title: "Recorded activity", Claims: []casework.Claim{{Text: "The evidence was reviewed.", Refs: refs}}, Reason: "Review the recorded activity."}, budget.Usage{InputTokens: 5, OutputTokens: 3}, nil
}
func (e Explainer) Answer(ctx context.Context, b port.Brief, q string) ([]casework.Claim, budget.Usage, error) {
	if err := ctx.Err(); err != nil {
		return nil, budget.Usage{}, err
	}
	if e.AnswerFunc != nil {
		return e.AnswerFunc(ctx, b, q)
	}
	draft, u, err := e.Explain(ctx, b)
	return draft.Claims, u, err
}
