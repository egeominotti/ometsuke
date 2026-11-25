package porttest

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync/atomic"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// data is the whole state of the fake store.
type data struct {
	entries    map[ledger.EntryID]ledger.Entry
	processes  map[ledger.ExecID]ledger.Process
	containers map[ledger.ContainerID]ledger.Container
}

func (d data) clone() data {
	return data{
		entries:    maps.Clone(d.entries),
		processes:  maps.Clone(d.processes),
		containers: maps.Clone(d.containers),
	}
}

// store is an in-memory port.UnitOfWork. The committed state is never
// changed in place: a Do replaces it with a changed copy, so a Read can keep
// reading the state it started on without a lock. The copy costs time and
// memory in the size of the whole state on every Do, which is fine for the
// few hundred items a test holds and is why the fake is not a cache.
type store struct {
	writer    chan struct{} // holds a token while a Do runs: one Do at a time
	committed atomic.Pointer[data]
}

// NewStore returns an empty in-memory store. Do works on a copy of the state
// and keeps it only when the function succeeds, so a failed Do leaves nothing
// behind; Read reads the committed state of when it starts and refuses
// writes. Like a database transaction, both refuse to start on a context
// that has already ended, and a Do gives up when its context ends while it
// waits for the Do in progress.
func NewStore() port.UnitOfWork {
	s := &store{writer: make(chan struct{}, 1)}
	s.committed.Store(&data{
		entries:    map[ledger.EntryID]ledger.Entry{},
		processes:  map[ledger.ExecID]ledger.Process{},
		containers: map[ledger.ContainerID]ledger.Container{},
	})
	return s
}

func (s *store) Do(ctx context.Context, fn func(port.Repos) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case s.writer <- struct{}{}:
	case <-ctx.Done():
		return fmt.Errorf("wait for the Do in progress (a Do inside a Do waits for itself): %w", ctx.Err())
	}
	defer func() { <-s.writer }()
	work := s.committed.Load().clone()
	if err := fn(repos{d: &work}); err != nil {
		return err
	}
	s.committed.Store(&work)
	return nil
}

func (s *store) Read(ctx context.Context, fn func(port.Repos) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(repos{d: s.committed.Load(), readOnly: true})
}

// errReadOnly is the failure of a write inside Read.
var errReadOnly = errors.New("write inside a read-only unit of work")

type repos struct {
	d        *data
	readOnly bool
}

func (r repos) Entries() port.EntryRepository        { return entryRepo(r) }
func (r repos) Processes() port.ProcessRepository    { return processRepo(r) }
func (r repos) Containers() port.ContainerRepository { return containerRepo(r) }

type entryRepo repos

func (r entryRepo) Add(_ context.Context, e ledger.Entry) (bool, error) {
	if r.readOnly {
		return false, errReadOnly
	}
	if _, ok := r.d.entries[e.ID]; ok {
		return false, nil
	}
	r.d.entries[e.ID] = e
	return true, nil
}

func (r entryRepo) Get(_ context.Context, id ledger.EntryID) (ledger.Entry, error) {
	e, ok := r.d.entries[id]
	if !ok {
		return ledger.Entry{}, fmt.Errorf("entry %q: %w", id, errs.ErrNotFound)
	}
	return e, nil
}

// List expects a normalized query, as the port says, and refuses a limit
// below 1. It applies the domain rules: Query.Matches filters, newest first by
// (At, ID), and Next is set only when more entries follow the page.
func (r entryRepo) List(_ context.Context, q ledger.Query) (ledger.Page, error) {
	if q.Limit <= 0 {
		return ledger.Page{}, fmt.Errorf("list limit %d: %w", q.Limit, errs.ErrInvalid)
	}
	var matched []ledger.Entry
	for _, e := range r.d.entries {
		if q.Matches(e) {
			matched = append(matched, e)
		}
	}
	slices.SortFunc(matched, newestFirst)
	if len(matched) <= q.Limit {
		return ledger.Page{Entries: matched}, nil
	}
	page := matched[:q.Limit]
	next := page[len(page)-1].Cursor()
	return ledger.Page{Entries: page, Next: &next}, nil
}

// Density counts the stored entries inside w with ledger.DensityWindow.Index
// and ledger.Density.Add.
func (r entryRepo) Density(_ context.Context, w ledger.DensityWindow) (ledger.Density, error) {
	if w.Step <= 0 || w.Buckets <= 0 {
		return ledger.Density{}, fmt.Errorf("density window %+v: %w", w, errs.ErrInvalid)
	}
	d := ledger.NewDensity(w)
	for _, e := range r.d.entries {
		d.Add(e.At, e.Severity, 1)
	}
	return d, nil
}

func newestFirst(a, b ledger.Entry) int {
	if c := b.At.Compare(a.At); c != 0 {
		return c
	}
	switch {
	case a.ID < b.ID:
		return 1
	case a.ID > b.ID:
		return -1
	}
	return 0
}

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
