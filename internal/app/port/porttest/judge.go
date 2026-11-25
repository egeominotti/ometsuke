package porttest

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// JudgeWindowChars is the most characters of proposition and document
// together that the fake judge, and the test service of the judges'
// contract, accept: 32k tokens at budget.Estimate's three characters a
// token.
const JudgeWindowChars = 96_000

// JudgeCall is one call the fake judge received.
type JudgeCall struct{ Model, Proposition, Document string }

// Judge is the fake port.Judge. It answers every proposition with the
// probability its function gives, 0.5 without one, as the model asked
// unless told to answer as another, and bills budget.Estimate of what it
// was sent. It is safe for concurrent use.
type Judge struct {
	name, keyName string

	mu          sync.Mutex
	probability func(proposition, document string) float64
	answerAs    string
	refuseKey   bool
	fail        error
	models      []string
	calls       []JudgeCall
}

var _ port.Judge = (*Judge)(nil)

// NewJudge returns a fake judge called name whose key comes from keyName.
func NewJudge(name, keyName string) *Judge { return &Judge{name: name, keyName: keyName} }

// SetProbability makes f answer each proposition.
func (j *Judge) SetProbability(f func(proposition, document string) float64) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.probability = f
}

// AnswerAs makes the judge answer as model whatever model it is asked;
// "" restores answering as the model asked.
func (j *Judge) AnswerAs(model string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.answerAs = model
}

// RefuseKey makes the judge refuse its key, as a service does a wrong one.
func (j *Judge) RefuseKey() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.refuseKey = true
}

// Fail makes every later call return err, such as an errs.Unavailable of
// a rate limit; nil restores answering.
func (j *Judge) Fail(err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.fail = err
}

// Offer makes the judge list only models; with none it offers every model.
func (j *Judge) Offer(models ...string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.models = slices.Clone(models)
}

// Calls returns the calls received, in order.
func (j *Judge) Calls() []JudgeCall {
	j.mu.Lock()
	defer j.mu.Unlock()
	return slices.Clone(j.calls)
}

// Name returns the judge's name.
func (j *Judge) Name() string { return j.name }

// Judge answers as described on Judge.
func (j *Judge) Judge(ctx context.Context, model, proposition, document string) (decision.Judgment, budget.Usage, error) {
	if err := ctx.Err(); err != nil {
		return decision.Judgment{}, budget.Usage{}, err
	}
	if strings.TrimSpace(model) == "" || strings.TrimSpace(proposition) == "" {
		return decision.Judgment{}, budget.Usage{}, errs.Invalid("The judge needs a model and a proposition", "Pin an exact model and ask a proposition")
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.calls = append(j.calls, JudgeCall{model, proposition, document})
	switch {
	case j.refuseKey:
		return decision.Judgment{}, budget.Usage{}, errs.Unavailable("The judge refused the key", "Check "+j.keyName)
	case j.fail != nil:
		return decision.Judgment{}, budget.Usage{}, j.fail
	case len(proposition)+len(document) > JudgeWindowChars:
		return decision.Judgment{}, budget.Usage{}, errs.Invalid("The evidence is too long for the judge", "Send fewer entries or shorter values")
	}
	usage := budget.Estimate(len(document) + len(proposition))
	if j.answerAs != "" && j.answerAs != model {
		return decision.Judgment{}, usage, errs.Unavailable("The judge answered as another model",
			fmt.Sprintf("asked %s, answered as %s", model, j.answerAs))
	}
	p := 0.5
	if j.probability != nil {
		p = min(max(j.probability(proposition, document), 0), 1)
	}
	return decision.Judgment{Judged: true, Probability: p, Pin: decision.JudgePin{Name: j.name, Version: model}}, usage, nil
}

// Offers reports whether model is among the offered models, or true when
// none was named.
func (j *Judge) Offers(ctx context.Context, model string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.models == nil || slices.Contains(j.models, model), nil
}
