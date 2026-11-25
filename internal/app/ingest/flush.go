package ingest

import (
	"context"
	"errors"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// flush stores the batch in one unit of work, then publishes its entries in
// order. An empty batch does nothing.
func (s *Service) flush(ctx context.Context, batch []ledger.Entry) error {
	if len(batch) == 0 {
		return nil
	}
	found := s.settle(ctx, batch)
	err := s.uow.Do(ctx, func(r port.Repos) error {
		if err := r.Entries().Add(ctx, batch); err != nil {
			return err
		}
		if err := r.Processes().Upsert(ctx, ledger.ProcessUpdates(batch)); err != nil {
			return err
		}
		for _, c := range found {
			if err := r.Containers().Put(ctx, c); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("ingest: store batch: %w", err)
	}
	for _, c := range found {
		s.settled[c.ID] = struct{}{}
	}
	for _, e := range batch {
		s.pub.Publish(e)
	}
	return nil
}

// settle looks up each container of the batch that is not settled yet and
// returns the ones to store: the description when found, just the ID when the
// directory does not know it. A failed lookup leaves the container unsettled
// so a later batch tries again. It runs outside the unit of work.
func (s *Service) settle(ctx context.Context, batch []ledger.Entry) []ledger.Container {
	var found []ledger.Container
	seen := map[ledger.ContainerID]struct{}{}
	for _, e := range batch {
		id := e.Process.Container
		if _, ok := seen[id]; ok || id == "" {
			continue
		}
		seen[id] = struct{}{}
		if _, ok := s.settled[id]; ok {
			continue
		}
		c, err := s.dir.Lookup(ctx, id)
		switch {
		case err == nil:
			found = append(found, c)
		case errors.Is(err, errs.ErrNotFound):
			found = append(found, ledger.Container{ID: id})
		default:
			s.log.Warn("container lookup failed", "container", string(id), "err", err)
		}
	}
	return found
}
