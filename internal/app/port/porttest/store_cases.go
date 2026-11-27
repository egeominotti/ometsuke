package porttest

import (
	"cmp"
	"context"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"iter"
	"slices"
	"time"
)

type caseRepo repos

func cloneCase(c casework.Case) casework.Case {
	c.Evidence = slices.Clone(c.Evidence)
	c.Route.Hops = slices.Clone(c.Route.Hops)
	for i, h := range c.Route.Hops {
		if h.Judgment != nil {
			v := *h.Judgment
			c.Route.Hops[i].Judgment = &v
		}
	}
	if c.Seal != nil {
		v := *c.Seal
		c.Seal = &v
	}
	return c
}

func (r caseRepo) Add(ctx context.Context, c casework.Case) (int, error) {
	if r.readOnly {
		return 0, errReadOnly
	}
	if c.State == casework.Waiting {
		if _, err := r.WaitingFor(ctx, c.Graph, c.Propose, c.Container); err == nil {
			return 0, errs.ErrConflict
		}
	}
	c.ID = len(r.d.cases) + 1
	r.d.cases[c.ID] = cloneCase(c)
	return c.ID, nil
}
func (r caseRepo) Put(_ context.Context, c casework.Case) error {
	if r.readOnly {
		return errReadOnly
	}
	if _, ok := r.d.cases[c.ID]; !ok {
		return errs.ErrNotFound
	}
	r.d.cases[c.ID] = cloneCase(c)
	return nil
}
func (r caseRepo) Get(_ context.Context, id int) (casework.Case, error) {
	v, ok := r.d.cases[id]
	if !ok {
		return casework.Case{}, errs.ErrNotFound
	}
	return cloneCase(v), nil
}
func (r caseRepo) find(test func(casework.Case) bool, sealed bool) []casework.Case {
	var result []casework.Case
	for _, c := range r.d.cases {
		if test(c) {
			result = append(result, cloneCase(c))
		}
	}
	slices.SortFunc(result, func(a, b casework.Case) int {
		at, bt := a.OpenedAt, b.OpenedAt
		if sealed {
			at, bt = a.Seal.At, b.Seal.At
		}
		return cmp.Or(bt.Compare(at), cmp.Compare(b.ID, a.ID))
	})
	return result
}
func (r caseRepo) WaitingCount(_ context.Context) (int, error) {
	var count int
	for _, c := range r.d.cases {
		if c.State == casework.Waiting {
			count++
		}
	}
	return count, nil
}
func (r caseRepo) Waiting(_ context.Context, limit int) ([]casework.Case, error) {
	cs := r.find(func(c casework.Case) bool { return c.State == casework.Waiting }, false)
	if limit > 0 && limit < len(cs) {
		cs = cs[:limit]
	}
	return cs, nil
}
func (r caseRepo) Sealed(_ context.Context, since time.Time) ([]casework.Case, error) {
	return r.find(func(c casework.Case) bool {
		return c.State == casework.Sealed && c.Seal != nil && !c.Seal.At.Before(since)
	}, true), nil
}
func (r caseRepo) WaitingFor(_ context.Context, g, p string, id ledger.ContainerID) (casework.Case, error) {
	for _, c := range r.d.cases {
		if c.State == casework.Waiting && c.Graph == g && c.Propose == p && c.Container == id {
			return cloneCase(c), nil
		}
	}
	return casework.Case{}, errs.ErrNotFound
}
func (r caseRepo) WithEvidence(_ context.Context, id ledger.EntryID) (casework.Case, error) {
	cs := r.find(func(c casework.Case) bool { return slices.Contains(c.Evidence, id) }, false)
	if len(cs) == 0 {
		return casework.Case{}, errs.ErrNotFound
	}
	return cs[0], nil
}

func (r caseRepo) NewestIDWithProcessEvidence(_ context.Context, process ledger.ExecID) (int, error) {
	cs := r.find(func(c casework.Case) bool {
		return slices.ContainsFunc(c.Evidence, func(id ledger.EntryID) bool {
			e, ok := r.d.entries[id]
			return ok && e.Process.ExecID == process
		})
	}, false)
	if len(cs) == 0 {
		return 0, errs.ErrNotFound
	}
	return cs[0].ID, nil
}

func (r caseRepo) GraphRoutes(ctx context.Context, graph string, revision int) iter.Seq2[port.CaseRoute, error] {
	return func(yield func(port.CaseRoute, error) bool) {
		cases := r.find(func(c casework.Case) bool { return c.Graph == graph && c.Revision == revision }, false)
		for _, c := range cases {
			if err := ctx.Err(); err != nil {
				yield(port.CaseRoute{}, err)
				return
			}
			if !yield(port.CaseRoute{ID: c.ID, Propose: c.Propose, Route: c.Route}, nil) {
				return
			}
		}
	}
}
