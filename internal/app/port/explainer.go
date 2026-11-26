package port

import (
	"context"
	"errors"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
)

// Brief carries the graph's proposal and a screened, numbered evidence document.
type Brief struct {
	Proposal string
	Route    []string
	Document string
	Evidence int
}

type Draft struct {
	Title  string
	Claims []casework.Claim
	Reason string
}

var ErrDeclined = errors.New("the model declined")

// ModelMaxOutputTokens caps an explanation or answer and its reservation.
const ModelMaxOutputTokens = 8192

type Explainer interface {
	Model() string
	Explain(ctx context.Context, b Brief) (Draft, budget.Usage, error)
	Answer(ctx context.Context, b Brief, question string) ([]casework.Claim, budget.Usage, error)
}
