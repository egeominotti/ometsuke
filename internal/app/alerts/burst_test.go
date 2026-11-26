package alerts

import (
	"log/slog"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestNewObservationsCannotStarveDueRetries(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	// A replay can report a historical observation while a retry is waiting.
	epoch := time.Unix(1, 0)
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "fresh", Binary: "/tmp/client", At: epoch})
	retry := alert.Record{ID: "due-retry", Kind: ledger.SignalTemporaryExec, ObservedAt: epoch, State: alert.Pending, Attempts: 1, NextAttempt: epoch.Add(time.Second)}
	err := store.Do(ctx, func(r port.Repos) error {
		if err := r.Settings().Put(ctx, enabledKey, "true"); err != nil {
			return err
		}
		if err := r.Alerts().Add(ctx, retry); err != nil {
			return err
		}
		return Observe(ctx, r, []ledger.Entry{e}, time.Now())
	})
	if err != nil {
		t.Fatal(err)
	}
	err = store.Read(ctx, func(r port.Repos) error {
		next, err := r.Alerts().Due(ctx, time.Now())
		if err == nil && next.ID != retry.ID {
			t.Error("new alerts jumped in front of due retries")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRotationOnlyDeliversNewObservations(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	service := New(store, &porttest.AlertSink{}, "operator", slog.Default())
	oldURL, newURL := "https://example.test/old-private-path", "https://example.test/new-private-path"
	if _, err := service.Configure(ctx, true, &oldURL, nil); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	observe := func(exec ledger.ExecID, at time.Time) {
		t.Helper()
		entry := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: exec, Binary: "/tmp/synthetic", At: at})
		if err := store.Do(ctx, func(r port.Repos) error { return Observe(ctx, r, []ledger.Entry{entry}, now) }); err != nil {
			t.Fatal(err)
		}
	}
	observe("first", now)
	if _, err := service.Configure(ctx, true, &newURL, nil); err != nil {
		t.Fatal(err)
	}
	observe("second", now.Add(time.Second))
	if sent, err := service.deliver(ctx); !sent || err != nil {
		t.Fatalf("new observation: %v, %v", sent, err)
	}
	if sent, err := service.deliver(ctx); sent || err != nil {
		t.Fatalf("unexpected send after rotation: %v, %v", sent, err)
	}
	out, err := service.Overview(ctx)
	if err != nil || len(out.Alerts) != 2 || out.Alerts[0].State != alert.Delivered || out.Alerts[1].State != alert.Disabled || out.Alerts[1].Attempts != 0 {
		t.Fatalf("rotation: %+v %v", out.Alerts, err)
	}
}
