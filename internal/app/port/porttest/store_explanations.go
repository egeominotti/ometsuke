package porttest

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type explanationRepo repos
type caseExplanation struct {
	state string
	value casework.Explanation
}
type explanationData struct {
	cases   map[int]caseExplanation
	answers map[int][]port.AnswerRow
	entries map[ledger.EntryID]casework.Explanation
}

func newExplanationData() explanationData {
	return explanationData{map[int]caseExplanation{}, map[int][]port.AnswerRow{}, map[ledger.EntryID]casework.Explanation{}}
}
func (d explanationData) clone() explanationData {
	return explanationData{maps.Clone(d.cases), maps.Clone(d.answers), maps.Clone(d.entries)}
}

func cloneClaims(cs []casework.Claim) []casework.Claim {
	copied := slices.Clone(cs)
	for i := range copied {
		copied[i].Refs = slices.Clone(copied[i].Refs)
	}
	return copied
}
func (r explanationRepo) PutCase(_ context.Context, id int, state string, e casework.Explanation) error {
	if r.readOnly {
		return errReadOnly
	}
	if _, ok := r.d.cases[id]; !ok {
		return errs.ErrNotFound
	}
	switch state {
	case "ready", "writing", "declined", "failed":
	default:
		return errs.ErrInvalid
	}
	e.Claims = cloneClaims(e.Claims)
	r.d.explanations.cases[id] = caseExplanation{state, e}
	return nil
}
func (r explanationRepo) Case(_ context.Context, id int) (string, casework.Explanation, error) {
	rec, ok := r.d.explanations.cases[id]
	if !ok {
		return "", casework.Explanation{}, errs.ErrNotFound
	}
	rec.value.Claims = cloneClaims(rec.value.Claims)
	return rec.state, rec.value, nil
}
func (r explanationRepo) Writing(_ context.Context, after, limit int) ([]int, error) {
	var ids []int
	for id := max(0, after) + 1; id > 0 && id <= len(r.d.cases) && len(ids) < limit; id++ {
		if r.d.explanations.cases[id].state == "writing" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
func (r explanationRepo) AddAnswer(_ context.Context, id int, q string, claims []casework.Claim, at time.Time) error {
	if r.readOnly {
		return errReadOnly
	}
	if _, ok := r.d.cases[id]; !ok {
		return errs.ErrNotFound
	}
	r.d.explanations.answers[id] = append(slices.Clip(r.d.explanations.answers[id]), port.AnswerRow{Question: q, Claims: cloneClaims(claims), At: at})
	return nil
}
func (r explanationRepo) Answers(_ context.Context, id int) ([]port.AnswerRow, error) {
	out := slices.Clone(r.d.explanations.answers[id])
	for i := range out {
		out[i].Claims = cloneClaims(out[i].Claims)
	}
	slices.SortStableFunc(out, func(a, b port.AnswerRow) int { return a.At.Compare(b.At) })
	return out, nil
}
func (r explanationRepo) PutEntry(_ context.Context, id ledger.EntryID, e casework.Explanation) error {
	if r.readOnly {
		return errReadOnly
	}
	e.Claims = cloneClaims(e.Claims)
	r.d.explanations.entries[id] = e
	return nil
}
func (r explanationRepo) Entry(_ context.Context, id ledger.EntryID) (casework.Explanation, error) {
	e, ok := r.d.explanations.entries[id]
	if !ok {
		return e, errs.ErrNotFound
	}
	e.Claims = cloneClaims(e.Claims)
	return e, nil
}
