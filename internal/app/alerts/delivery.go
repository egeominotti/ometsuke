package alerts

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Run drains each channel independently, including after replay ends.
func (s *Service) Run(ctx context.Context) {
	var workers sync.WaitGroup
	for _, channel := range alert.Channels() {
		if channel != alert.Webhook && s.sender == nil {
			continue
		}
		workers.Go(func() { s.runChannel(ctx, channel) })
	}
	workers.Wait()
}

func (s *Service) runChannel(ctx context.Context, c alert.Channel) {
	lock := s.locks[c]
	for ctx.Err() == nil {
		// Capture the switch before reading its value. A concurrent commit
		// then either appears in the read or wakes this generation of waiters.
		if err := lock.Acquire(ctx); err != nil {
			return
		}
		changed := lock.changed
		lock.Release()
		var enabled bool
		err := s.store.Read(ctx, func(r port.Repos) error {
			value, err := setting(ctx, r, channelEnabledKey(c))
			enabled = value == "true"
			return err
		})
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			s.log.Error("read alert delivery switch", "channel", c, "err", err)
			waitForChannel(ctx, changed, time.After(time.Second))
			continue
		}
		if !enabled {
			waitForChannel(ctx, changed, nil)
			continue
		}
		s.drainChannel(ctx, c, changed)
	}
}

// A pending delivery may come from any ingestion transaction. Poll the outbox
// only while subscribed, including when awaiting a scheduled retry.
func (s *Service) drainChannel(ctx context.Context, c alert.Channel, changed <-chan struct{}) {
	for ctx.Err() == nil {
		did, err := s.deliverChannel(ctx, c)
		if err != nil && ctx.Err() == nil {
			s.log.Error("alert delivery worker", "channel", c, "err", err)
		}
		if err == nil && did {
			continue
		}
		if !waitForChannel(ctx, changed, time.After(time.Second)) {
			return
		}
	}
}

func waitForChannel(ctx context.Context, changed <-chan struct{}, tick <-chan time.Time) bool {
	select {
	case <-ctx.Done():
		return false
	case <-changed:
		return false
	case <-tick:
		return true
	}
}

func (s *Service) deliver(ctx context.Context) (bool, error) {
	return s.deliverChannel(ctx, alert.Webhook)
}

// Each channel serializes sends with changes to its destination. A slow
// receiver holds no database transaction and cannot delay another channel.
func (s *Service) deliverChannel(ctx context.Context, c alert.Channel) (bool, error) {
	lock := s.locks[c]
	if err := lock.Acquire(ctx); err != nil {
		return false, err
	}
	defer lock.Release()
	var d alert.Delivery
	var dest alert.Destination
	err := s.store.Read(ctx, func(r port.Repos) error {
		if c == alert.Webhook {
			a, err := r.Alerts().Due(ctx, s.now())
			if err != nil {
				return err
			}
			d = alert.Delivery{Notification: a.Notification, Channel: c, DeliveryStatus: a.DeliveryStatus}
			dest.Channel = c
			dest.WebhookURL, err = setting(ctx, r, webhookKey)
			return err
		}
		var err error
		d, err = r.Alerts().DueChannel(ctx, c, s.now())
		if err != nil {
			return err
		}
		config, err := readChannel(ctx, r, c)
		dest = config.dest
		return err
	})
	if errors.Is(err, errs.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if c == alert.Webhook {
		err = s.sink.Send(ctx, dest.WebhookURL, d.Notification)
	} else {
		err = s.sender.Send(ctx, dest, d.Notification)
	}
	delivered := err == nil
	if !delivered && ctx.Err() != nil {
		return false, ctx.Err()
	}
	d.Settle(delivered, s.now())
	err = s.settle(ctx, d)
	if err != nil && delivered && ctx.Err() != nil {
		// The receiver acknowledged the message. Persist that receipt before shutdown.
		finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		err = s.settle(finish, d)
	}
	return true, err
}

func (s *Service) settle(ctx context.Context, d alert.Delivery) error {
	return s.store.Do(ctx, func(r port.Repos) error {
		if d.Channel == alert.Webhook {
			return r.Alerts().Settle(ctx, alert.Record{Notification: d.Notification, DeliveryStatus: d.DeliveryStatus})
		}
		return r.Alerts().SettleChannel(ctx, d)
	})
}
