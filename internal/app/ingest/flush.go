package ingest

import (
	"context"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/alerts"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// flush stores the batch in one unit of work, then publishes, in order, the
// entries it stored for the first time; an entry the ledger already held is
// not announced again. An empty batch does nothing.
func (s *Service) flush(ctx context.Context, batch []ledger.Entry) error {
	if len(batch) == 0 {
		return nil
	}
	found, unknown := s.settle(ctx, batch)
	fresh := make([]ledger.Entry, 0, len(batch))
	err := s.uow.Do(ctx, func(r port.Repos) error {
		fresh = fresh[:0]
		for _, e := range batch {
			inserted, err := r.Entries().Add(ctx, e)
			if err != nil {
				return err
			}
			if inserted {
				fresh = append(fresh, e)
			}
		}
		if err := r.Processes().Upsert(ctx, ledger.ProcessUpdates(batch)); err != nil {
			return err
		}
		for _, c := range found {
			if err := r.Containers().Put(ctx, c); err != nil {
				return err
			}
		}
		return alerts.Observe(ctx, r, fresh, time.Now())
	})
	if err != nil {
		return storeFailed(err)
	}
	for _, c := range found {
		s.markSettled(c.ID)
	}
	for _, id := range unknown {
		s.markSettled(id)
	}
	s.stored.Add(int64(len(fresh)))
	for _, e := range fresh {
		s.pub.Publish(e)
	}
	return nil
}

func (s *Service) markSettled(id ledger.ContainerID) {
	if _, ok := s.settled[id]; ok {
		return
	}
	if len(s.settled) >= maxSettledContainers {
		clear(s.settled)
	}
	s.settled[id] = struct{}{}
}

// settle looks up each container of the batch that is not settled yet. It
// returns the descriptions to store and the IDs the directory does not know.
// An unknown ID is not stored, so it never overwrites a description an
// earlier lookup found; readers show it by ID alone. A failed lookup leaves
// the container unsettled so a later batch tries again. It runs outside the
// unit of work.
func (s *Service) settle(ctx context.Context, batch []ledger.Entry) (found []ledger.Container, unknown []ledger.ContainerID) {
	var seen map[ledger.ContainerID]struct{}
	for _, e := range batch {
		id := e.Process.Container
		if id == "" {
			continue
		}
		if _, ok := s.settled[id]; ok {
			continue
		}
		if seen == nil {
			seen = make(map[ledger.ContainerID]struct{})
		} else if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		c, err := s.dir.Lookup(ctx, id)
		switch {
		case err == nil:
			found = append(found, c)
		case errors.Is(err, errs.ErrNotFound):
			unknown = append(unknown, id)
		default:
			s.warnLookup(id, err)
		}
	}
	return found, unknown
}

// warnLookup logs a failed lookup unless one was logged less than a minute
// ago, and counts the failures it held back: a directory that keeps failing
// fails on every batch.
func (s *Service) warnLookup(id ledger.ContainerID, err error) {
	now := s.now()
	if !s.warned.IsZero() && now.Sub(s.warned) < lookupWarnEvery {
		s.held++
		return
	}
	s.log.Warn("container lookup failed", "container", string(id), "err", err, "suppressed", s.held)
	s.warned, s.held = now, 0
}
