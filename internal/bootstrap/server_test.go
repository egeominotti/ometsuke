package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// slowViewer holds Entries until release is closed or its context ends, so
// a test can keep a request in flight.
type slowViewer struct {
	apptest.Viewer
	entered, release chan struct{}
}

func (v *slowViewer) Entries(ctx context.Context, _ ledger.Query) (ledger.Page, error) {
	close(v.entered)
	select {
	case <-v.release:
		return ledger.Page{}, nil
	case <-ctx.Done():
		return ledger.Page{}, ctx.Err()
	}
}

// within fails the test unless c delivers within d.
func within[T any](t *testing.T, c <-chan T, d time.Duration, what string) T {
	t.Helper()
	select {
	case v := <-c:
		return v
	case <-time.After(d):
		t.Fatalf("%s did not happen within %v", what, d)
		var zero T
		return zero
	}
}

// superviseUntilCancel runs supervise with ingest, cancels it, and returns
// what supervise returned.
func superviseUntilCancel(t *testing.T, ingest func(context.Context) error) error {
	t.Helper()
	srv := newServer(func(<-chan struct{}) http.Handler { return http.NotFoundHandler() })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- supervise(ctx, srv, listen(t), ingest, func() {}, discard) }()
	cancel()
	return within(t, done, 5*time.Second, "supervise returning")
}

func TestSuperviseReturnsAnIngestFailure(t *testing.T) {
	boom := errors.New("read recording: device gone")
	srv := newServer(func(<-chan struct{}) http.Handler { return http.NotFoundHandler() })
	done := make(chan error, 1)
	go func() {
		done <- supervise(context.Background(), srv, listen(t), func(context.Context) error {
			return fmt.Errorf("ingest: read events: %w", boom)
		}, func() {}, discard)
	}()
	err := within(t, done, 5*time.Second, "supervise returning")
	if !errors.Is(err, boom) || strings.Count(err.Error(), "ingest:") != 1 {
		t.Fatalf("supervise = %v, want the ingest error once", err)
	}
}

func TestSuperviseKeepsAnIngestErrorFromShutdown(t *testing.T) {
	boom := errors.New("final flush failed")
	err := superviseUntilCancel(t, func(ctx context.Context) error {
		<-ctx.Done()
		return fmt.Errorf("ingest: store batch: %w", boom)
	})
	if !errors.Is(err, boom) || strings.Count(err.Error(), "ingest:") != 1 {
		t.Fatalf("supervise = %v, want the ingest error once", err)
	}
}

func TestSuperviseDropsTheCancellationOfIngest(t *testing.T) {
	err := superviseUntilCancel(t, func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
	if err != nil {
		t.Fatalf("supervise = %v, want nil", err)
	}
}

func TestShutdownEndsStreamsAndLetsRequestsFinish(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	v := &slowViewer{entered: make(chan struct{}), release: make(chan struct{})}
	srv := newServer(func(shutdown <-chan struct{}) http.Handler {
		return httpapi.New(httpapi.Deps{Viewer: v, Feed: live.NewHub(1), Shutdown: shutdown, Log: log})
	})
	ln := listen(t)
	serveC := make(chan error, 1)
	go func() { serveC <- srv.Serve(ln) }()
	base := "http://" + ln.Addr().String()

	stream, err := http.Get(base + "/api/v1/stream")
	if err != nil || stream.StatusCode != http.StatusOK {
		t.Fatalf("open stream: %v, %v", stream, err)
	}
	defer stream.Body.Close()
	streamEnded := make(chan error, 1)
	go func() { _, err := io.ReadAll(stream.Body); streamEnded <- err }()

	type result struct {
		status int
		body   string
		err    error
	}
	slow := make(chan result, 1)
	go func() {
		resp, err := http.Get(base + "/api/v1/entries")
		if err != nil {
			slow <- result{err: err}
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		slow <- result{status: resp.StatusCode, body: string(body), err: err}
	}()
	within(t, v.entered, 5*time.Second, "the slow request reaching the viewer")

	stopped := make(chan struct{})
	go func() { shutdown(srv, serveC, log); close(stopped) }()

	if err := within(t, streamEnded, time.Second, "the stream ending"); err != nil {
		t.Errorf("the stream ended with %v, want a clean end", err)
	}
	close(v.release)
	r := within(t, slow, 5*time.Second, "the slow request finishing")
	if want := `{"entries":[],"next":null}` + "\n"; r.err != nil || r.status != http.StatusOK || r.body != want {
		t.Errorf("slow request = %d %q, %v; want 200 %q", r.status, r.body, r.err, want)
	}
	within(t, stopped, 5*time.Second, "the shutdown")
}
