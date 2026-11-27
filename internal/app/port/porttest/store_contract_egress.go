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

func egressRoundTrip(t *testing.T, u port.UnitOfWork) {
	ctx := t.Context()
	target := egress.Target{Key: "systemd:backup.service", Generation: "one", Inode: 42}
	profile := egress.Profile{Target: target, Pending: "op"}
	op := egress.Operation{ID: "op", Outcome: "pending", Fingerprint: "signature", Command: egress.Command{Action: "observe"}}
	attempt := egress.Attempt{Address: "192.0.2.1", Port: 443, Count: 2, At: epoch, Verdict: "outside", Revision: "rev"}
	h := egress.History{Attempts: []egress.Attempt{attempt}, Gaps: []egress.Gap{{From: epoch.Add(-time.Second), Until: epoch, Lost: 3}}}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		e := r.Egress()
		if err := e.Save(ctx, profile); err != nil {
			return err
		}
		if err := e.SaveOperation(ctx, op); err != nil {
			return err
		}
		if err := e.SaveHistory(ctx, target, h); err != nil {
			return err
		}
		a, ok := alert.FromEgress(target, attempt, true, epoch)
		if !ok {
			t.Fatal("alert missing")
		}
		return r.Alerts().Add(ctx, a)
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		other := alert.Record{ID: "other", Kind: ledger.SignalTemporaryExec, ObservedAt: epoch.Add(time.Millisecond), State: alert.Disabled}
		if err := r.Alerts().Add(ctx, other); err != nil {
			return err
		}
		a, err := r.Alerts().Due(ctx, epoch)
		if err != nil {
			return err
		}
		a.Settle(true, epoch)
		if err := r.Alerts().Settle(ctx, a); err != nil {
			return err
		}
		attempt.At = epoch.Add(time.Second)
		attempt.Verdict = "denied"
		b, _ := alert.FromEgress(target, attempt, true, epoch)
		return r.Alerts().Add(ctx, b)
	})
	if err := u.Read(ctx, func(r port.Repos) error {
		b, err := r.Egress().Watched(ctx)
		if err != nil || len(b) != 1 || b[0] != target {
			t.Fatalf("watched %#v %v", b, err)
		}
		o, err := r.Egress().Operation(ctx, "op")
		if err != nil || o.Fingerprint != "signature" || o.Command.Action != "observe" {
			t.Fatal(o, err)
		}
		got, err := r.Egress().History(ctx, target)
		if err != nil || len(got.Attempts) != 1 || len(got.Gaps) != 1 || got.Gaps[0].Lost != 3 {
			t.Fatal(got, err)
		}
		records, err := r.Alerts().Newest(ctx, 1)
		if err != nil || len(records) != 1 || records[0].Egress == nil || records[0].Egress.Count != 4 || !records[0].Egress.Last.Equal(attempt.At) || records[0].State != alert.Delivered || records[0].Attempts != 1 {
			t.Fatalf("alerts %#v %v", records, err)
		}
		if !records[0].ObservedAt.Equal(epoch) || ledger.SignalTitle(records[0].Kind) != "Outside-policy TCP destination with a recorded refusal" {
			t.Fatalf("mixed verdicts: %v, %v", records[0].ObservedAt, ledger.SignalTitle(records[0].Kind))
		}
		if _, err := r.Alerts().Due(ctx, attempt.At); !errors.Is(err, errs.ErrNotFound) {
			t.Fatal(err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		profile.Archived = true
		return r.Egress().Save(ctx, profile)
	})
	if err := u.Read(ctx, func(r port.Repos) error {
		all, err := r.Egress().Targets(ctx, 5)
		if err != nil || len(all) != 1 {
			t.Fatalf("archived %#v %v", all, err)
		}
		active, err := r.Egress().Watched(ctx)
		if err != nil || len(active) != 0 {
			t.Fatalf("still active %#v %v", active, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
