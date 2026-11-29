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
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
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
		before := d.Receipt
		d.Settle(false, epoch)
		if err := repo.UpdateReceipt(ctx, d.ID, before, d.Receipt); err != nil {
			return err
		}
		if err := repo.UpdateReceipt(ctx, d.ID, before, d.Receipt); !errors.Is(err, errs.ErrConflict) {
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
			{Channel: alert.Slack, State: alert.Disabled},
			{Channel: alert.PagerDuty, State: alert.Disabled},
			{Channel: alert.Syslog, State: alert.Disabled},
			{Channel: alert.OTLP, State: alert.Disabled},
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

func alertEmailHandoff(t *testing.T, u port.UnitOfWork) {
	a := alert.FromSignal(ledger.ThreatSignal{Kind: ledger.SignalTemporaryExec, At: epoch, Entries: []ledger.EntryID{"entry"}}, false)
	initial := alert.Receipt{Channel: alert.Email, State: alert.Pending, NextAttempt: epoch}
	a.Deliveries = []alert.Receipt{initial}
	held := initial.EmailHandoff("first")
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if err := r.Alerts().Add(ctx, a); err != nil {
			return err
		}
		return r.Alerts().UpdateReceipt(ctx, a.ID, initial, held)
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		repo := r.Alerts()
		if err := repo.DisableChannel(ctx, alert.Email); err != nil {
			return err
		}
		if _, err := repo.DueChannel(ctx, alert.Email, epoch.Add(24*time.Hour)); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("uncertain email was due: %v", err)
		}
		receipt, err := repo.EmailReceipt(ctx, a.ID)
		if err != nil || receipt.State != alert.Uncertain || receipt.Attempts != 1 || receipt.AttemptRevision != "first" || !receipt.NextAttempt.IsZero() {
			t.Fatalf("uncertain handoff changed: %+v, %v", receipt, err)
		}
		rows, err := repo.Newest(ctx, 1)
		if err != nil || len(rows) != 1 || rows[0].Deliveries[1] != receipt {
			t.Fatalf("public history lost the handoff: %+v, %v", rows, err)
		}
		if found, err := repo.HasUncertainEmail(ctx); !found || err != nil {
			t.Fatalf("handoff missing from overview flag: %v", err)
		}
		page, err := repo.UncertainEmails(ctx, "", 1)
		if err != nil || len(page) != 1 || page[0].Notification != a.Notification || len(page[0].Deliveries) != 1 || page[0].Deliveries[0] != receipt {
			t.Fatalf("handoff missing from queue: %+v, %v", page, err)
		}
		if page, err := repo.UncertainEmails(ctx, a.ID, 1); err != nil || len(page) != 0 {
			t.Fatalf("queue cursor included itself: %+v, %v", page, err)
		}
		retry := alert.Receipt{Channel: alert.Email, State: alert.Pending, Attempts: 1, NextAttempt: epoch}
		for _, stale := range []alert.Receipt{initial, {Channel: alert.Email, State: alert.Uncertain, Attempts: 2, AttemptRevision: "first"},
			{Channel: alert.Email, State: alert.Uncertain, Attempts: 1, AttemptRevision: "other"}} {
			if err := repo.UpdateReceipt(ctx, a.ID, stale, retry); !errors.Is(err, errs.ErrConflict) {
				t.Fatalf("stale receipt %+v replaced the handoff: %v", stale, err)
			}
		}
		return repo.UpdateReceipt(ctx, a.ID, held, retry)
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		due, err := r.Alerts().DueChannel(ctx, alert.Email, epoch)
		if err != nil || due.ID != a.ID || due.Attempts != 1 || due.AttemptRevision != "" {
			t.Fatalf("retry lost count or identity: %+v, %v", due, err)
		}
		if found, err := r.Alerts().HasUncertainEmail(ctx); err != nil || found {
			t.Fatalf("resolved handoff still flagged: %v", err)
		}
		if page, err := r.Alerts().UncertainEmails(ctx, "", 5); err != nil || len(page) != 0 {
			t.Fatalf("resolved handoff still listed: %+v, %v", page, err)
		}
		return nil
	})
}
