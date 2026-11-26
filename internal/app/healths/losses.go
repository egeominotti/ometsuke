package healths

import (
	"context"
	"maps"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// losses returns the losses by stage and in all for the connection that
// opened at from. Expired samples of that connection count alongside the
// individual samples still in the store.
func (s *Service) losses(ctx context.Context, from time.Time) (map[health.Stage]lossOf, lossOf, error) {
	s.lossMu.RLock()
	defer s.lossMu.RUnlock()
	var totals []health.LossTotal
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		totals, err = r.Loss().Totals(ctx, from, time.Time{})
		return err
	})
	if err != nil {
		return nil, lossOf{}, err
	}
	by := make(map[health.Stage]lossOf, len(totals))
	if from.Equal(s.oldSince) {
		maps.Copy(by, s.oldLosses)
	}
	for _, t := range totals {
		by[t.Stage] = by[t.Stage].add(t.Lost, t.Last)
	}
	var all lossOf
	for _, l := range by {
		all = all.add(l.lost, l.at)
	}
	return by, all, nil
}

// prune removes expired samples once an hour and remembers the totals of
// those that still belong to this connection. Readers see either the old
// samples or their contribution to the lifetime totals.
func (s *Service) prune(ctx context.Context, since, now time.Time) {
	s.lossMu.Lock()
	defer s.lossMu.Unlock()
	if !s.pruned.IsZero() && now.Sub(s.pruned) < pruneEvery {
		return
	}
	s.pruned = now
	before := now.Add(-Retention)
	var totals []health.LossTotal
	var n int
	err := s.uow.Do(ctx, func(r port.Repos) (err error) {
		losses := r.Loss()
		if before.After(since) {
			totals, err = losses.Totals(ctx, since, before)
			if err != nil {
				return err
			}
		}
		n, err = losses.Prune(ctx, before)
		return err
	})
	if err != nil {
		s.log.Warn("health: could not prune the losses", "err", err)
		return
	}
	if s.oldLosses == nil || !since.Equal(s.oldSince) {
		s.oldSince = since
		s.oldLosses = make(map[health.Stage]lossOf)
	}
	for _, t := range totals {
		s.oldLosses[t.Stage] = s.oldLosses[t.Stage].add(t.Lost, t.Last)
	}
	if n > 0 {
		s.log.Info("health: pruned old losses", "removed", n, "older than", Retention)
	}
}

func (l lossOf) add(n uint64, at time.Time) lossOf {
	l.lost = health.AddLossCounts(l.lost, n)
	if at.After(l.at) {
		l.at = at
	}
	return l
}
