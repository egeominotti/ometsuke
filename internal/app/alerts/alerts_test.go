package alerts

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestRestartRetriesOnceAndKeepsReceipt(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	sink := &porttest.AlertSink{Err: errors.New("unavailable")}
	now := time.Now()
	service := New(store, sink, "Test operator", slog.Default())
	service.now = func() time.Time { return now }
	url := "https://example.test/secret-route?key=private"
	settings, err := service.Configure(ctx, true, &url, nil)
	if err != nil || settings.DestinationHost != "example.test" {
		t.Fatalf("settings %+v %v", settings, err)
	}
	start := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "one", Binary: "/tmp/private", At: now})
	ingest := func(entries ...ledger.Entry) {
		t.Helper()
		err := store.Do(ctx, func(r port.Repos) error {
			if err := porttest.AddEntries(ctx, r.Entries(), entries...); err != nil {
				return err
			}
			return Observe(ctx, r, entries, now)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	ingest(start, start)
	if did, err := service.deliver(ctx); !did || err != nil {
		t.Fatalf("attempt: %v %v", did, err)
	}
	if did, err := service.deliver(ctx); did || err != nil {
		t.Fatalf("backoff: %v %v", did, err)
	}
	sink.Err = nil
	service = New(store, sink, "Test operator", slog.Default())
	now = now.Add(24 * time.Hour)
	service.now = func() time.Time { return now }
	if did, err := service.deliver(ctx); !did || err != nil {
		t.Fatalf("retry: %v %v", did, err)
	}
	if did, err := service.deliver(ctx); did || err != nil {
		t.Fatalf("receipt ignored: %v %v", did, err)
	}
	v, err := service.Overview(ctx)
	if err != nil || len(v.Alerts) != 1 || v.Alerts[0].State != alert.Delivered || v.Alerts[0].Attempts != 2 {
		t.Fatalf("receipt %+v %v", v, err)
	}
	net := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindKprobe, Hook: "tcp_connect", Exec: "one", Binary: "/tmp/private", At: now})
	ingest(net)
	if _, err := service.Configure(ctx, false, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Configure(ctx, true, nil, nil); err != nil {
		t.Fatal(err)
	}
	if did, err := service.deliver(ctx); did || err != nil {
		t.Fatalf("sent old backlog: %v %v", did, err)
	}
	v, err = service.Overview(ctx)
	if err != nil || len(v.Alerts) != 2 || v.Alerts[0].Kind != ledger.SignalTemporaryTCP || v.Alerts[0].State != alert.Disabled || len(v.Alerts[0].EvidenceIDs) != 2 {
		t.Fatalf("correlation: %+v %v", v, err)
	}
}

func TestEnabledRequiresUsableDestination(t *testing.T) {
	s := New(porttest.NewStore(), &porttest.AlertSink{}, "Test operator", slog.Default())
	for _, url := range []string{"", "http://example.test", "http://localhost/send", "https://me:password@example.test", "https://example.test/#secret"} {
		if _, err := s.Configure(context.Background(), true, &url, nil); err == nil {
			t.Fatalf("accepted %q", url)
		}
	}
}

func TestCorrelationIndependentOfBatchAndArrivalOrder(t *testing.T) {
	now := time.Now()
	start := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "proc", Binary: "/tmp/work", At: now})
	net := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindKprobe, Exec: "proc", Binary: "/tmp/work", Hook: "tcp_connect", At: now.Add(time.Second)})
	for _, batches := range [][][]ledger.Entry{{{start, net}}, {{net, start}}, {{start}, {net}}, {{net}, {start}}} {
		ctx := t.Context()
		store := porttest.NewStore()
		for _, batch := range batches {
			if err := store.Do(ctx, func(r port.Repos) error {
				if err := porttest.AddEntries(ctx, r.Entries(), batch...); err != nil {
					return err
				}
				return Observe(ctx, r, batch, now)
			}); err != nil {
				t.Fatal(err)
			}
		}
		view, err := New(store, &porttest.AlertSink{}, "Test operator", slog.Default()).Overview(ctx)
		if err != nil || len(view.Alerts) != 2 || view.Alerts[0].Kind != ledger.SignalTemporaryTCP || view.Alerts[1].Kind != ledger.SignalTemporaryExec || view.Alerts[0].State != alert.Disabled {
			t.Fatalf("expected one recorded start and one correlation, got %+v, %v", view, err)
		}
	}
}
