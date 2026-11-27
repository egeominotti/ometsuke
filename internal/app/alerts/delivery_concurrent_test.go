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

type stalledSink struct {
	started chan struct{}
	resume  chan struct{}
}

func (s stalledSink) Send(ctx context.Context, _ string, _ alert.Notification) error {
	close(s.started)
	select {
	case <-s.resume:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestCanceledEditReturnsDuringWebhookSend(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	sink := stalledSink{make(chan struct{}), make(chan struct{})}
	s := New(store, sink, "operator", slog.Default())
	if _, err := s.Configure(ctx, true, new("https://example.test/alert"), nil); err != nil {
		t.Fatal(err)
	}
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "synthetic", Binary: "/tmp/event", At: time.Now()})
	if err := store.Do(ctx, func(r port.Repos) error { return Observe(ctx, r, []ledger.Entry{e}, time.Now()) }); err != nil {
		t.Fatal(err)
	}
	sent := make(chan error, 1)
	go func() { _, err := s.deliver(ctx); sent <- err }()
	<-sink.started
	defer func() {
		close(sink.resume)
		if err := <-sent; err != nil {
			t.Error(err)
		}
	}()
	edit, cancel := context.WithTimeout(ctx, 25*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := s.Configure(edit, false, nil, nil); done <- err }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("edit returned %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("canceled edit still waits for the webhook receiver")
	}
	v, err := s.Overview(ctx)
	if err != nil || !v.Settings.Enabled {
		t.Fatalf("canceled edit changed the subscription: %v", err)
	}
}
