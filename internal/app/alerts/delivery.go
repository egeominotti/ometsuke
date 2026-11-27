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
	for ctx.Err() == nil {
		did, err := s.deliverChannel(ctx, c)
		if err != nil && ctx.Err() == nil {
			s.log.Error("alert delivery worker", "channel", c, "err", err)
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

func (s *Service) deliver(ctx context.Context) (bool, error) {
	return s.deliverChannel(ctx, alert.Webhook)
}

// Each channel serializes sends with changes to its destination. A slow
// receiver holds no database transaction and cannot delay another channel.
func (s *Service) deliverChannel(ctx context.Context, c alert.Channel) (bool, error) {
	lock := s.locks[c]
	lock.Lock()
	defer lock.Unlock()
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
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	d.Settle(err == nil, s.now())
	err = s.store.Do(ctx, func(r port.Repos) error {
		if c == alert.Webhook {
			return r.Alerts().Settle(ctx, alert.Record{Notification: d.Notification, DeliveryStatus: d.DeliveryStatus})
		}
		return r.Alerts().SettleChannel(ctx, d)
	})
	return true, err
}
