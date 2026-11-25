package porttest

import (
	"context"
	"fmt"
	"slices"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type processRepo repos

func (r processRepo) Upsert(_ context.Context, ps []ledger.Process) error {
	if r.readOnly {
		return errReadOnly
	}
	for _, p := range ps {
		if old, ok := r.d.processes[p.ExecID]; ok {
			p = old.Merge(p)
		}
		r.d.processes[p.ExecID] = p
	}
	return nil
}

func (r processRepo) Get(_ context.Context, id ledger.ExecID) (ledger.Process, error) {
	p, ok := r.d.processes[id]
	if !ok {
		return ledger.Process{}, fmt.Errorf("process %q: %w", id, errs.ErrNotFound)
	}
	return p, nil
}

func (r processRepo) ByContainer(_ context.Context, id ledger.ContainerID, limit int) ([]ledger.Process, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("processes limit %d: %w", limit, errs.ErrInvalid)
	}
	var out []ledger.Process
	for _, p := range r.d.processes {
		if p.Container == id {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b ledger.Process) int {
		if c := b.Started.Compare(a.Started); c != 0 {
			return c
		}
		return slices.Compare([]byte(b.ExecID), []byte(a.ExecID))
	})
	return out[:min(limit, len(out))], nil
}
