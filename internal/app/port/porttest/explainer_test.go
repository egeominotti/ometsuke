package porttest

import (
	"context"
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func TestExplainer(t *testing.T) {
	RunExplainerContract(t, func(_ *testing.T, mode string) port.Explainer {
		e := Explainer{}
		if mode != "ready" {
			e.DraftFunc = func(context.Context, port.Brief) (port.Draft, budget.Usage, error) {
				err := errors.New("invalid answer")
				if mode == "refusal" {
					err = port.ErrDeclined
				}
				return port.Draft{}, budget.Usage{OutputTokens: 3}, err
			}
		}
		return e
	})
}
