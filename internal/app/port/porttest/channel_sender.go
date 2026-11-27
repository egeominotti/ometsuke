package porttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type ChannelSender struct{ Errors map[alert.Channel]error }

func (s *ChannelSender) Send(ctx context.Context, d alert.Destination, _ alert.Notification, beforeHandoff func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := d.Validate(); err != nil {
		return err
	}
	if d.Channel != alert.Email && d.Channel != alert.Telegram {
		return errors.New("unsupported notification channel")
	}
	if d.Channel == alert.Email {
		if beforeHandoff == nil {
			return errors.New("email delivery requires a durable handoff")
		}
		if err := beforeHandoff(ctx); err != nil {
			return err
		}
	}
	return s.Errors[d.Channel]
}

func RunChannelSenderContract(t *testing.T, s port.ChannelSender, d alert.Destination) {
	t.Helper()
	n := alert.Notification{ID: "test-id", Kind: ledger.SignalTemporaryExec, ObservedAt: time.Unix(1, 0).UTC()}
	calls := 0
	mark := func(context.Context) error { calls++; return nil }
	if err := s.Send(t.Context(), d, n, mark); err != nil {
		t.Fatal(err)
	}
	if (d.Channel == alert.Email && calls != 1) || (d.Channel == alert.Telegram && calls != 0) {
		t.Fatalf("%s requested %d email handoffs", d.Channel, calls)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := s.Send(ctx, d, n, mark); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	for _, refused := range []alert.Destination{{Channel: alert.Webhook, WebhookURL: "https://example.test"}, {Channel: d.Channel}} {
		if err := s.Send(t.Context(), refused, n, mark); err == nil {
			t.Fatalf("accepted invalid %s destination", refused.Channel)
		}
	}
}
