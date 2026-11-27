package alerts

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
)

// A batch reads the subscriptions once, inside the transaction used to record
// alerts. It reads only the switches, so ingestion never needs a credential.
type subscriptions struct {
	webhook bool
	others  []alert.Channel
}

func loadSubscriptions(ctx context.Context, r port.Repos) (*subscriptions, error) {
	var s subscriptions
	for _, c := range alert.Channels() {
		v, err := setting(ctx, r, channelEnabledKey(c))
		if err != nil {
			return nil, err
		}
		if v != "true" {
			continue
		}
		if c == alert.Webhook {
			s.webhook = true
		} else {
			s.others = append(s.others, c)
		}
	}
	return &s, nil
}

func (s *subscriptions) add(ctx context.Context, repo port.AlertRepository, record alert.Record, receivedAt time.Time) error {
	if record.State == alert.Pending {
		record.NextAttempt = receivedAt
	}
	for _, c := range s.others {
		record.Deliveries = append(record.Deliveries, alert.Receipt{Channel: c, State: alert.Pending, NextAttempt: receivedAt})
	}
	return repo.Add(ctx, record)
}
