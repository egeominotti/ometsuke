package port

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
)

// Screener looks for words addressed to a model in a text taken from an
// event, before the text reaches a judge or the model. It only flags: the
// text is sent all the same, fenced as data, and the flag goes with it.
// It is safe for concurrent use.
type Screener interface {
	Screen(text string) disclosure.Screening
}

// ExpressionEngine compiles the expressions of a decision graph: the
// condition to enter it and the expression of each read and check step.
// Expressions are written by the operator; the facts they are evaluated on
// come from events, so they are data. It is safe for concurrent use.
type ExpressionEngine interface {
	// Compile refuses, with errs.ErrInvalid, an expression it cannot hold:
	// too long, malformed, ill-typed or not answering yes or no.
	Compile(expr string) (Predicate, error)
}

// Predicate is a compiled expression. Eval answers it on f, within bounds
// of time and work; a result that is not a bool, a key the facts lack and
// a bound reached are errors, never false. It is safe for concurrent use.
type Predicate interface {
	Eval(ctx context.Context, f decision.Facts) (bool, error)
}
