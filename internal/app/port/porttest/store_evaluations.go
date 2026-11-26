package porttest

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"time"
)

type evaluationRepo repos
type evaluationKey struct {
	entry ledger.EntryID
	graph string
}

func (r evaluationRepo) Exists(_ context.Context, id ledger.EntryID, g string) (bool, error) {
	_, ok := r.d.evals[evaluationKey{id, g}]
	return ok, nil
}
func (r evaluationRepo) Record(ctx context.Context, v port.Evaluation, js []port.JudgmentRow) error {
	if r.readOnly {
		return errReadOnly
	}
	if ok, _ := r.Exists(ctx, v.Entry, v.Graph); ok {
		return errs.ErrConflict
	}
	r.d.evals[evaluationKey{v.Entry, v.Graph}] = v
	r.d.judgments = append(r.d.judgments, js...)
	return nil
}
func (r evaluationRepo) Dropped(_ context.Context, date string, n int) error {
	if r.readOnly {
		return errReadOnly
	}
	if n < 0 {
		return errs.ErrInvalid
	}
	if err := budget.CheckDate(date); err != nil {
		return err
	}
	r.d.drops[date] += n
	return nil
}
func (r evaluationRepo) Counts(_ context.Context, since time.Time) (reached, closed, person, dropped int, err error) {
	for _, v := range r.d.evals {
		if v.At.Before(since) {
			continue
		}
		reached++
		switch v.Outcome {
		case "closed":
			closed++
		case "case":
			person++
		}
	}
	for d, n := range r.d.drops {
		if d >= budget.DateOf(since) {
			dropped += n
		}
	}
	return
}
func (r evaluationRepo) Answers(_ context.Context, g, step string, since time.Time) (no, uncertain, yes int, err error) {
	for _, v := range r.d.judgments {
		if v.Graph != g || v.Step != step || v.At.Before(since) {
			continue
		}
		switch v.Answer {
		case decision.Yes:
			yes++
		case decision.Uncertain:
			uncertain++
		case decision.No:
			no++
		}
	}
	return
}
