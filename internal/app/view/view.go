// Package view answers the ledger's read questions: a page of entries, one
// entry with its process, container and lineage, a container's process tree,
// the containers seen and the density of entries over time.
package view

import (
	"context"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Service reads the ledger. It is safe for concurrent use when its
// UnitOfWork is.
type Service struct {
	uow port.UnitOfWork
	now func() time.Time
}

// New returns a Service that reads through uow, with UnitOfWork.Read only.
func New(uow port.UnitOfWork) *Service {
	return &Service{uow: uow, now: time.Now}
}

// Entries returns the page of entries q selects, after normalizing q. A
// container filter names a stored container with ledger.MatchContainer; one
// that names none selects nothing.
func (s *Service) Entries(ctx context.Context, q ledger.Query) (ledger.Page, error) {
	q, err := q.Normalized()
	if err != nil {
		return ledger.Page{}, err
	}
	var page ledger.Page
	err = s.uow.Read(ctx, func(r port.Repos) error {
		if q.Container != "" {
			id, err := resolveContainer(ctx, r, q.Container)
			if errors.Is(err, errs.ErrNotFound) {
				return nil // a filter that matches nothing
			}
			if err != nil {
				return err
			}
			q.Container = id
		}
		var err error
		page, err = r.Entries().List(ctx, q)
		return err
	})
	return page, err
}

// Entry returns the entry with its process, container and lineage, all read
// in one read-only unit of work. A process or container the ledger never stored is
// rebuilt from what the entry itself says.
func (s *Service) Entry(ctx context.Context, id ledger.EntryID) (ledger.Detail, error) {
	var d ledger.Detail
	err := s.uow.Read(ctx, func(r port.Repos) error {
		e, err := r.Entries().Get(ctx, id)
		if err != nil {
			return err
		}
		d = ledger.Detail{Entry: e}
		if d.Process, err = process(ctx, r, e); err != nil {
			return err
		}
		if d.Container, err = container(ctx, r, e.Process.Container); err != nil {
			return err
		}
		d.Lineage, err = lineage(ctx, r, d.Process)
		return err
	})
	return d, err
}

// Tree returns the process forest of a container, cut to the
// ledger.TreeLimit most recently started processes. It reads one more than
// the limit to know whether it cut any. The ID names a stored container with
// ledger.MatchContainer: one that names none is errs.ErrNotFound, and a
// malformed or ambiguous one errs.ErrInvalid.
func (s *Service) Tree(ctx context.Context, id ledger.ContainerID) (ledger.Tree, error) {
	var ps []ledger.Process
	err := s.uow.Read(ctx, func(r port.Repos) error {
		stored, err := resolveContainer(ctx, r, id)
		if err != nil {
			return err
		}
		ps, err = r.Processes().ByContainer(ctx, stored, ledger.TreeLimit+1)
		return err
	})
	if err != nil {
		return ledger.Tree{}, err
	}
	truncated := len(ps) > ledger.TreeLimit
	if truncated {
		ps = ps[:ledger.TreeLimit] // newest first, so the oldest goes
	}
	return ledger.Tree{Roots: ledger.Forest(ps), Truncated: truncated}, nil
}

// resolveContainer finds the stored container ID that asked names, among
// the few stored IDs the repository matches by prefix.
func resolveContainer(ctx context.Context, r port.Repos, asked ledger.ContainerID) (ledger.ContainerID, error) {
	ref, err := ledger.ParseContainerRef(string(asked))
	if err != nil {
		return "", err
	}
	candidates, err := r.Containers().Match(ctx, ref, ledger.ContainerMatchLimit)
	if err != nil {
		return "", err
	}
	return ledger.MatchContainer(string(ref), candidates)
}

func process(ctx context.Context, r port.Repos, e ledger.Entry) (ledger.Process, error) {
	p, err := r.Processes().Get(ctx, e.Process.ExecID)
	switch {
	case err == nil:
		return p, nil
	case errors.Is(err, errs.ErrNotFound):
		return ledger.Process{ProcessRef: e.Process}, nil
	default:
		return ledger.Process{}, err
	}
}

func container(ctx context.Context, r port.Repos, id ledger.ContainerID) (ledger.Container, error) {
	if id == "" {
		return ledger.Container{}, nil
	}
	c, err := r.Containers().Get(ctx, id)
	switch {
	case err == nil:
		return c, nil
	case errors.Is(err, errs.ErrNotFound):
		return ledger.Container{ID: id}, nil
	default:
		return ledger.Container{}, err
	}
}

// lineage walks the stored ancestors of p. A missing ancestor ends the walk;
// any other read error fails it.
func lineage(ctx context.Context, r port.Repos, p ledger.Process) ([]ledger.Process, error) {
	var failure error
	get := func(id ledger.ExecID) (ledger.Process, bool) {
		parent, err := r.Processes().Get(ctx, id)
		if err != nil {
			if !errors.Is(err, errs.ErrNotFound) {
				failure = err
			}
			return ledger.Process{}, false
		}
		return parent, true
	}
	out := ledger.Lineage(p, get, ledger.LineageLimit)
	return out, failure
}
