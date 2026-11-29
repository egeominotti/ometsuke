package port

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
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
	Inputs() PredicateInputs
}

// PredicateInputs identifies the stored facts referenced by a compiled predicate
// in addition to the entering event and process.
type PredicateInputs struct {
	Container bool
	Entries   bool
}

// Judge is a decision model: it puts a probability on a yes/no proposition
// about a document. The document is a disclosure.Document's text, the only
// form in which event text leaves the host. It is safe for concurrent use.
type Judge interface {
	// Name is "jev" or "liquid": the name a graph's pin gives.
	Name() string
	// Judge asks one yes/no proposition about the document. model is the
	// pin's version, sent as it is. The judgment is judged and pinned to
	// Name and model; an answer as another model is an error and no
	// judgment. Usage is what the call is billed, estimated when the judge
	// did not say, and set on an error when the judge answered all the
	// same. A document too long for the judge is errs.ErrInvalid; a judge
	// that refused the key, limited the rate or did not answer is
	// errs.ErrUnavailable, worded; a key that is not set is
	// errs.ErrNotConfigured.
	Judge(ctx context.Context, model, proposition, document string) (decision.Judgment, budget.Usage, error)
	// Offers says whether the judge lists the model; a judge that cannot
	// say answers true.
	Offers(ctx context.Context, model string) (bool, error)
}

// GraphCodec parses and formats decision graph YAML files.
type GraphCodec interface {
	Parse(name string, data []byte) (decision.Graph, error)
	Format(g decision.Graph) (string, error)
}

// GraphWriter persists a validated decision graph YAML revision atomically.
type GraphWriter interface {
	Write(name, yamlText string) error
}

// ContainerChanges reads a container's overlay filesystem diff against its base
// OCI image (e.g. Docker GET /containers/{id}/changes). Known is false when the
// container runtime is unavailable or in replay mode. Note: overlay diffs report
// files added or modified in the container layer, not bind mounts or tmpfs.
type ContainerChanges interface {
	AddedFiles(ctx context.Context, id ledger.ContainerID) (paths []string, known bool, err error)
}
