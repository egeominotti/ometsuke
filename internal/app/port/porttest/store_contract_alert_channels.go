package porttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func alertChannelReceipts(t *testing.T, u port.UnitOfWork) {
	ctx := t.Context()
	target := egress.Target{Key: "systemd:sync", Generation: "generation"}
	attempt := egress.Attempt{Verdict: "outside", Revision: "rules", At: epoch, Address: "192.0.2.1", Port: 443, Count: 1}
	record, _ := alert.FromEgress(target, attempt, true, epoch)
	record.Deliveries = []alert.Receipt{{Channel: alert.Email, State: alert.Pending, NextAttempt: epoch}}
	do(t, u, func(ctx context.Context, r port.Repos) error { return r.Alerts().Add(ctx, record) })
	// A replay with new subscriptions cannot add a receipt to this alert.
	attempt.Count = 3
	again, _ := alert.FromEgress(target, attempt, true, epoch)
	again.Deliveries = []alert.Receipt{{Channel: alert.Telegram, State: alert.Pending, NextAttempt: epoch}}
	do(t, u, func(ctx context.Context, r port.Repos) error { return r.Alerts().Add(ctx, again) })
	do(t, u, func(ctx context.Context, r port.Repos) error {
		repo := r.Alerts()
		if _, err := repo.DueChannel(ctx, alert.Telegram, epoch); !errors.Is(err, errs.ErrNotFound) {
			t.Fatal("added a retroactive delivery", err)
		}
		d, err := repo.DueChannel(ctx, alert.Email, epoch)
		if err != nil {
			return err
		}
		if d.Notification != record.Notification || d.Attempts != 0 {
			t.Fatalf("first email delivery: %+v", d)
		}
		d.Settle(false, epoch)
		if err := repo.SettleChannel(ctx, d); err != nil {
			return err
		}
		if err := repo.SettleChannel(ctx, d); !errors.Is(err, errs.ErrConflict) {
			t.Fatal("accepted a stale settlement", err)
		}
		return nil
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		repo := r.Alerts()
		if _, err := repo.DueChannel(ctx, alert.Email, epoch); !errors.Is(err, errs.ErrNotFound) {
			t.Fatal("retry due before backoff", err)
		}
		d, err := repo.DueChannel(ctx, alert.Email, epoch.Add(time.Second))
		if err != nil || d.ID != record.ID || d.Attempts != 1 {
			t.Fatalf("lost retry %+v %v", d, err)
		}
		return repo.DisableChannel(ctx, alert.Email)
	})
	if err := u.Read(ctx, func(r port.Repos) error {
		repo := r.Alerts()
		if _, err := repo.Due(ctx, epoch); err != nil {
			t.Fatal("canceled webhook with email", err)
		}
		rows, err := repo.Newest(ctx, 1)
		if err != nil {
			return err
		}
		if len(rows) != 1 || rows[0].Egress.Count != 4 {
			t.Fatal("lost egress evidence")
		}
		want := []alert.Receipt{
			{Channel: alert.Webhook, State: alert.Pending, NextAttempt: epoch},
			{Channel: alert.Email, State: alert.Disabled, Attempts: 1},
			{Channel: alert.Telegram, State: alert.Disabled},
		}
		got := rows[0].Deliveries
		if len(got) != len(want) {
			t.Fatalf("receipts %+v", got)
		}
		for i, w := range want {
			if got[i].Channel != w.Channel || got[i].State != w.State || got[i].Attempts != w.Attempts || !got[i].NextAttempt.Equal(w.NextAttempt) {
				t.Fatalf("receipt %d: got %+v, want %+v", i, got[i], w)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
