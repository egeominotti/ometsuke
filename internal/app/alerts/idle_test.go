package alerts

import (
	"context"
	"log/slog"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type observedReads struct {
	port.UnitOfWork
	reads atomic.Int64
}

func (s *observedReads) Read(ctx context.Context, fn func(port.Repos) error) error {
	s.reads.Add(1)
	return s.UnitOfWork.Read(ctx, fn)
}

func TestDisabledWorkersSleepAndWakeForNewAlerts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		store := &observedReads{UnitOfWork: porttest.NewStore()}
		s := New(store, &porttest.AlertSink{}, "operator", slog.Default())
		s.SetChannelSender(&porttest.ChannelSender{})
		go s.Run(ctx)
		synctest.Wait()
		idle := func() {
			t.Helper()
			before := store.reads.Load()
			time.Sleep(10 * time.Second)
			synctest.Wait()
			if extra := store.reads.Load() - before; extra != 0 {
				t.Fatalf("disabled workers performed %d extra read transactions in 10 seconds", extra)
			}
		}
		idle()
		if _, err := s.ConfigureChannel(ctx, alert.Telegram, ChannelUpdate{Enabled: true, BotToken: new("123456:synthetic"), ChatID: new("-1234")}); err != nil {
			t.Fatal(err)
		}
		entry := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "synthetic", Binary: "/tmp/client", At: time.Now()})
		if err := store.Do(ctx, func(r port.Repos) error { return Observe(ctx, r, []ledger.Entry{entry}, time.Now()) }); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		view, err := s.Overview(ctx)
		if err != nil || len(view.Alerts) != 1 {
			t.Fatalf("missing alert: %v", err)
		}
		receipts := view.Alerts[0].Deliveries
		if len(receipts) != len(alert.Channels()) || receipts[2].Channel != alert.Telegram || receipts[2].State != alert.Delivered || receipts[2].Attempts != 1 {
			t.Fatalf("missed first delivery after enabling: %+v", receipts)
		}
		if _, err := s.ConfigureChannel(ctx, alert.Telegram, ChannelUpdate{}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		idle()
	})
}
