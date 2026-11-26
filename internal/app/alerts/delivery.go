package alerts

import (
	"context"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Run drains immediately at startup and remains active when a replay ends.
func (s *Service) Run(ctx context.Context) {
	for ctx.Err() == nil {
		did, err := s.deliver(ctx)
		if err != nil && ctx.Err() == nil {
			s.log.Error("alert delivery worker", "err", err)
		}
		if err == nil && did {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// deliver sends outside any transaction. A single instance owns the data
// directory, and the lock also protects against concurrent workers inside it.
func (s *Service) deliver(ctx context.Context) (bool, error) {
	s.delivery.Lock()
	defer s.delivery.Unlock()
	var a alert.Record
	var destination string
	err := s.store.Read(ctx, func(r port.Repos) error {
		var err error
		a, err = r.Alerts().Due(ctx, s.now())
		if err != nil {
			return err
		}
		destination, err = setting(ctx, r, webhookKey)
		return err
	})
	if errors.Is(err, errs.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	delivered := s.sink.Send(ctx, destination, a.Notification) == nil
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	a.Settle(delivered, s.now())
	err = s.store.Do(ctx, func(r port.Repos) error { return r.Alerts().Settle(ctx, a) })
	return true, err
}
