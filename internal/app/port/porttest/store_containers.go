package porttest

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type containerRepo repos

func (r containerRepo) Put(_ context.Context, c ledger.Container) error {
	if r.readOnly {
		return errReadOnly
	}
	r.d.containers[c.ID] = c
	return nil
}

func (r containerRepo) Get(_ context.Context, id ledger.ContainerID) (ledger.Container, error) {
	c, ok := r.d.containers[id]
	if !ok {
		return ledger.Container{}, fmt.Errorf("container %q: %w", id, errs.ErrNotFound)
	}
	return c, nil
}

// List returns the containers named by a stored container or a process,
// named ones first by name, then the unnamed by ID.
func (r containerRepo) List(_ context.Context) ([]ledger.Container, error) {
	found := map[ledger.ContainerID]ledger.Container{}
	for _, p := range r.d.processes {
		if p.Container != "" {
			found[p.Container] = ledger.Container{ID: p.Container}
		}
	}
	for id, c := range r.d.containers {
		if id != "" {
			found[id] = c
		}
	}
	out := slices.Collect(maps.Values(found))
	slices.SortFunc(out, func(a, b ledger.Container) int {
		if (a.Name == "") != (b.Name == "") {
			if a.Name == "" {
				return 1
			}
			return -1
		}
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return out, nil
}

// Match applies ledger.NamesContainer to every container ID of the stored
// entries, processes and containers. Like the port, it refuses a limit
// below 1 and a reference that ledger.ParseContainerRef did not return.
func (r containerRepo) Match(_ context.Context, ref ledger.ContainerID, limit int) ([]ledger.ContainerID, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("container match limit %d: %w", limit, errs.ErrInvalid)
	}
	if err := ledger.CheckContainerRef(ref); err != nil {
		return nil, fmt.Errorf("container match: %w", err)
	}
	found := map[ledger.ContainerID]bool{}
	add := func(id ledger.ContainerID) {
		if id != "" && ledger.NamesContainer(ref, id) {
			found[id] = true
		}
	}
	for _, e := range r.d.entries {
		add(e.Process.Container)
	}
	for _, p := range r.d.processes {
		add(p.Container)
	}
	for id := range r.d.containers {
		add(id)
	}
	out := slices.Sorted(maps.Keys(found))
	return out[:min(limit, len(out))], nil
}
