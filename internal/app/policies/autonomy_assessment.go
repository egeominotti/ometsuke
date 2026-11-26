package policies

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Retry only operational failures. Each retry requires both its backoff and
// another withheld intervention on the same monitor, billed through the same meter.
func (a *Autonomy) assessmentHold(ctx context.Context, d *delegation, t *delegatedTarget, reply assist.AutonomousAssessment, err error) error {
	var cause string
	retry := true
	switch {
	case errors.Is(err, port.ErrDeclined):
		cause, retry = "The provider declined the assessment.", false
	case errors.Is(err, port.ErrInvalidResponse) || reply.Disposition == "invalid":
		cause, retry = "The assessment format or its required citations were invalid.", false
	case errors.Is(err, errs.ErrBudgetExhausted):
		cause = "The model budget was exhausted."
	case errors.Is(err, context.Canceled):
		cause = "The assessment was interrupted."
	case errors.Is(err, context.DeadlineExceeded):
		cause = "The assessment reached its timeout."
	case errors.Is(err, errs.ErrNotConfigured):
		cause = "The assessment provider is not configured."
	case err != nil:
		cause = "The assessment provider was unavailable."
	default:
		cause, retry = "The reviewer found the supplied evidence insufficient.", false
	}
	if retry && t.Attempts < 3 {
		delay := 5 * time.Second
		if t.Attempts > 1 {
			delay = 20 * time.Second
		}
		t.NextAttempt = a.s.clock().Add(delay)
		t.State = "proving"
		t.Detail = fmt.Sprintf("%s Attempt %d of 3. Another fresh withheld override is required after a %s backoff.", cause, t.Attempts, delay)
		return a.note(ctx, d, audit.ActAutonomyAssess, t.Target, t.Detail)
	}
	t.Terminal = true
	if retry {
		cause += " The three-attempt limit was reached."
	}
	return a.hold(ctx, d, t, cause+" This delegation will not submit another assessment for this executable.")
}
