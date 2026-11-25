package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// This file is in package httpapi so a test can shorten pingInterval.

func streamServer(t *testing.T) (*httptest.Server, *apptest.Subscription) {
	t.Helper()
	sub := apptest.NewSubscription()
	srv := httptest.NewServer(New(Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: sub}, Log: slog.New(slog.DiscardHandler), Token: streamToken}))
	t.Cleanup(srv.Close)
	return srv, sub
}

// streamToken is the mutation token of streamServer: a POST that passes the
// guard reaches the stream's handler.
const streamToken = "STREAMTOKEN"

// openStream starts GET /api/v1/stream and checks the response headers. It
// returns once the handler has flushed them, so the handler is subscribed.
func openStream(t *testing.T, ctx context.Context, srv *httptest.Server) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v1/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if resp.StatusCode != http.StatusOK ||
		resp.Header.Get("Content-Type") != "text/event-stream" ||
		resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("stream response: status %d, headers %v", resp.StatusCode, resp.Header)
	}
	return resp
}

type event struct {
	name string
	data []string
}

// nextEvent reads the next event, skipping comments.
func nextEvent(t *testing.T, r *bufio.Reader) event {
	t.Helper()
	var ev event
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("read stream after %+v: %v", ev, err)
		}
		line = strings.TrimSuffix(line, "\n")
		switch {
		case line == "" && ev.name != "":
			return ev
		case strings.HasPrefix(line, "event: "):
			ev.name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			ev.data = append(ev.data, strings.TrimPrefix(line, "data: "))
		}
	}
}

func timeout(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestStreamKeepsArgumentsExact(t *testing.T) {
	srv, sub := streamServer(t)
	e := porttest.MakeEntry(t, porttest.Spec{
		Kind: ledger.KindKprobe, Exec: "exec-1", Binary: "/bin/sh", Hook: "security_file_open",
		At: time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC),
	})
	e.Args = []string{"a\nb", "\"q\"", "</script>"}
	sub.Send(e)

	ev := nextEvent(t, bufio.NewReader(openStream(t, timeout(t), srv).Body))
	if ev.name != "entry" || len(ev.data) != 1 {
		t.Fatalf("event = %+v, want one entry with exactly one data line", ev)
	}
	want, err := json.Marshal(apitypes.FromEntry(e))
	if err != nil {
		t.Fatal(err)
	}
	if ev.data[0] != string(want) {
		t.Fatalf("data = %s, want %s", ev.data[0], want)
	}
	var got apitypes.Entry
	if err := json.Unmarshal([]byte(ev.data[0]), &got); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Args, e.Args) {
		t.Fatalf("args = %q, want %q", got.Args, e.Args)
	}
}

func TestStreamSendsResetWhenDropped(t *testing.T) {
	srv, sub := streamServer(t)
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "exec-1", Binary: "/bin/sh",
		At: time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)})
	sub.Send(e)
	sub.Drop()

	body, err := io.ReadAll(openStream(t, timeout(t), srv).Body)
	if err != nil {
		t.Fatalf("the response did not end: %v", err)
	}
	s := string(body)
	entryAt, resetAt := strings.Index(s, "event: entry\n"), strings.Index(s, "event: reset\ndata: {}\n\n")
	if entryAt < 0 || resetAt < entryAt || !strings.HasSuffix(s, "event: reset\ndata: {}\n\n") {
		t.Fatalf("body = %q, want the entry, then a reset that ends it", s)
	}
	if !sub.Closed() {
		t.Fatal("the subscription was not closed")
	}
}

func TestStreamAnswersOnlyGet(t *testing.T) {
	srv, sub := streamServer(t)
	for _, method := range []string{http.MethodHead, http.MethodPost} {
		req, err := http.NewRequestWithContext(timeout(t), method, srv.URL+"/api/v1/stream", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", srv.URL)
		req.Header.Set(TokenHeader, streamToken)
		req.Header.Set("Content-Type", "application/json")
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("%s stream: %v", method, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != http.MethodGet {
			t.Errorf("%s stream = %d, Allow %q; want 405, Allow GET", method, resp.StatusCode, resp.Header.Get("Allow"))
		}
	}
	if sub.Closed() {
		t.Error("a request that is not GET subscribed to the feed")
	}
}

func TestStreamEndsWhenTheServerShutsDown(t *testing.T) {
	sub := apptest.NewSubscription()
	shutdown := make(chan struct{})
	srv := httptest.NewServer(New(Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: sub}, Shutdown: shutdown, Log: slog.New(slog.DiscardHandler)}))
	t.Cleanup(srv.Close)
	resp := openStream(t, timeout(t), srv)
	close(shutdown)
	if _, err := io.ReadAll(resp.Body); err != nil {
		t.Fatalf("the stream did not end on shutdown: %v", err)
	}
	if !sub.Closed() {
		t.Error("the subscription was not closed")
	}
}

func TestStreamClosesSubscriptionOnDisconnect(t *testing.T) {
	srv, sub := streamServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	resp := openStream(t, ctx, srv)
	cancel()
	resp.Body.Close()

	deadline := time.Now().Add(time.Second)
	for !sub.Closed() {
		if time.Now().After(deadline) {
			t.Fatal("the subscription was not closed within 1s of the disconnect")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// shortPings sets pingInterval to d for the test. Call it before starting the
// server, so the server is closed before the interval is restored.
func shortPings(t *testing.T, d time.Duration) {
	t.Helper()
	old := pingInterval
	pingInterval = d
	t.Cleanup(func() { pingInterval = old })
}

// pings reads until n pings arrived.
func pings(t *testing.T, r *bufio.Reader, n int) {
	t.Helper()
	for seen := 0; seen < n; {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("stream ended after %d of %d pings: %v", seen, n, err)
		}
		if line == ": ping\n" {
			seen++
		}
	}
}

func TestStreamSendsPings(t *testing.T) {
	shortPings(t, 10*time.Millisecond)
	srv, _ := streamServer(t)
	pings(t, bufio.NewReader(openStream(t, timeout(t), srv).Body), 1)
}

func TestStreamOutlivesServerWriteTimeout(t *testing.T) {
	shortPings(t, 30*time.Millisecond)
	sub := apptest.NewSubscription()
	srv := httptest.NewUnstartedServer(New(Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: sub}, Log: slog.New(slog.DiscardHandler)}))
	srv.Config.WriteTimeout = 10 * time.Millisecond // shorter than one ping interval
	srv.Start()
	t.Cleanup(srv.Close)

	pings(t, bufio.NewReader(openStream(t, timeout(t), srv).Body), 4)
}

// A proxy may hold the response headers until the first body bytes; the
// stream writes a comment at once, so they arrive long before the first ping.
func TestStreamSendsFirstBytesAtOnce(t *testing.T) {
	shortPings(t, time.Hour)
	srv, _ := streamServer(t)
	body := openStream(t, timeout(t), srv).Body
	got := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(body).ReadString('\n')
		got <- line
	}()
	select {
	case line := <-got:
		if line != ": open\n" {
			t.Fatalf("first line %q, want %q", line, ": open\n")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no bytes before the first ping")
	}
}
