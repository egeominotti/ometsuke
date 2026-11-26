package bootstrap

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestAlongsideStopsTheSideWithTheMain(t *testing.T) {
	stopped := make(chan struct{})
	side := func(ctx context.Context) error {
		<-ctx.Done()
		close(stopped)
		return ctx.Err()
	}
	boom := errors.New("boom")
	run := alongside(func(context.Context) error { return boom }, side, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := run(context.Background()); !errors.Is(err, boom) {
		t.Fatalf("run = %v, want main's error", err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("the side still ran after main returned")
	}
}

func TestAlongsideKeepsTheMainWhenTheSideFails(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	main := func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
	side := func(context.Context) error { cancel(); return errors.New("sampler broke") }
	if err := alongside(main, side, slog.New(slog.NewTextHandler(io.Discard, nil)))(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("run = %v, want main's own end", err)
	}
}

func TestWireHealthRefusesAMetricsURLOffLoopback(t *testing.T) {
	if _, err := wireHealth(Config{TetragonMetrics: "http://10.0.0.1:2112/metrics"}, nil, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil); err == nil {
		t.Fatal("wireHealth accepted a metrics URL off loopback")
	}
}

func TestEachConnectionWakesTheHealthSampler(t *testing.T) {
	fake := tetragontest.Start(t, tetragontest.Options{Recording: labRecording})
	src, err := openSource(Config{Tetragon: fake.Addr(), Docker: "off"}, discard)
	if err != nil {
		t.Fatal(err)
	}
	woke := make(chan struct{}, 4)
	w := src.wire(porttest.NewStore(), live.NewHub(16), discard, func(context.Context, port.Agent) { woke <- struct{}{} })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.run(ctx) }()
	select {
	case <-woke:
		if st := w.agent.State(); st.State != "connected" {
			t.Errorf("woken while %s, want connected", st.State)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no wake within 5 s of connecting")
	}
	cancel()
	<-done
}
