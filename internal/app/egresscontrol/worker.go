package egresscontrol

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/alerts"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const heartbeatInterval = 10 * time.Second
const maxPollGap = 15 * time.Second

type sample struct {
	start    time.Time
	at       time.Time
	attempts []egress.Attempt
	lost     uint64
	gap      bool
}

func (s *Service) Run(ctx context.Context) {
	if !s.live() {
		return
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var lastErr string
	var lastLog time.Time
	for ctx.Err() == nil {
		if err := s.poll(ctx); err != nil && ctx.Err() == nil {
			msg := err.Error()
			if msg != lastErr || time.Since(lastLog) >= time.Minute {
				slog.Error("workload egress worker", "err", err)
				lastErr = msg
				lastLog = time.Now()
			}
		} else {
			lastErr = ""
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) poll(ctx context.Context) error {
	var targets []egress.Target
	err := s.store.Read(ctx, func(r port.Repos) error { var err error; targets, err = r.Egress().Watched(ctx); return err })
	if err != nil {
		return err
	}
	var result error
	for _, t := range targets {
		if err := s.gate.Acquire(ctx); err != nil {
			return err
		}
		result = errors.Join(result, s.pollTarget(ctx, t))
		s.gate.Release()
	}
	return result
}

func (s *Service) pollTarget(ctx context.Context, t egress.Target) error {
	id := t.Key + "\x00" + t.Generation
	if previous, ok := s.undelivered[id]; ok {
		if err := s.keep(ctx, t, previous); err != nil {
			return err
		}
		s.heartbeat[id] = previous.at
		delete(s.undelivered, id)
	}
	var p egress.Profile
	var op egress.Operation
	err := s.store.Read(ctx, func(r port.Repos) error {
		var err error
		p, err = r.Egress().Profile(ctx, t)
		if err != nil || p.Pending == "" {
			return err
		}
		op, err = r.Egress().Operation(ctx, p.Pending)
		return err
	})
	if err != nil {
		return err
	}
	if p.Pending == "" && p.ObservedSince == nil {
		return nil
	}
	current, resolveErr := s.targets.Resolve(ctx, t.Key)
	now := s.now().UTC()
	if errors.Is(resolveErr, errs.ErrNotFound) || resolveErr == nil && (current.Generation != t.Generation || t.Enforceable && !current.Enforceable) {
		if err := s.kernel.Retire(ctx, t); err != nil {
			return err
		}
		if p.Pending != "" {
			if err := s.settle(ctx, t, op, egress.Status{Mode: "inactive"}); err != nil {
				return err
			}
			p.Pending = ""
		}
		if err := s.store.Do(ctx, func(r port.Repos) error {
			p.Archived = true
			if err := r.Egress().Save(ctx, p); err != nil {
				return err
			}
			_, err := r.Audit().Append(ctx, audit.ByOmetsuke(now, audit.ActEgressResult, t.Key, "retire generation="+t.Generation, "The runtime identity or enforcement eligibility changed. Its draft and evidence remain available."))
			return err
		}); err != nil {
			return err
		}
		delete(s.heartbeat, id)
		return nil
	}
	if resolveErr != nil {
		return errors.Join(resolveErr, s.keep(ctx, t, sample{at: now, gap: true}))
	}
	read := s.kernel.Status
	if p.Pending != "" {
		read = s.kernel.Reconcile
	}
	status, err := read(ctx, current)
	if err == nil && p.Pending != "" {
		if err := s.settle(ctx, t, op, status); err != nil {
			return err
		}
	}
	last := s.heartbeat[id]
	batch := sample{at: now, gap: last.IsZero() || err != nil || egress.Coverage(status) != "complete"}
	if p.ObservedSince != nil {
		batch.start = *p.ObservedSince
	}
	if err == nil && status.Mode != "inactive" {
		batch.attempts, batch.lost, err = s.kernel.Drain(ctx, current)
		if err != nil {
			batch.gap = true
		}
	}
	consumed := len(batch.attempts) > 0 || batch.lost > 0
	if err := ctx.Err(); err != nil && !consumed {
		return err
	}
	if !batch.gap && !consumed && now.Sub(last) < heartbeatInterval {
		return nil
	}
	saveErr := s.keep(ctx, t, batch)
	if saveErr != nil && consumed && ctx.Err() != nil {
		// A canceled transaction rolled back. Give the consumed sample a final write at shutdown.
		finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		saveErr = s.keep(finish, t, batch)
		cancel()
	}
	if saveErr != nil {
		s.undelivered[id] = batch
		return errors.Join(err, saveErr)
	}
	s.heartbeat[id] = batch.at
	return err
}

func (s *Service) keep(ctx context.Context, t egress.Target, batch sample) error {
	return s.store.Do(ctx, func(r port.Repos) error {
		repo := r.Egress()
		h, err := repo.History(ctx, t)
		if err != nil {
			return err
		}
		from := h.LastPoll
		if from.IsZero() {
			from = batch.start
		}
		if batch.gap || batch.lost > 0 || !from.IsZero() && batch.at.Sub(from) > maxPollGap {
			h.AddGap(from, batch.at, batch.lost)
		}
		// Keep a heartbeat even during quiet periods to expose interrupted sampling after restart.
		h.LastPoll = batch.at
		h.Append(batch.attempts, batch.at)
		if err := repo.SaveHistory(ctx, t, h); err != nil {
			return err
		}
		return alerts.RecordEgress(ctx, r, t, batch.attempts, batch.at)
	})
}
