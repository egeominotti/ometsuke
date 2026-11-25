package metrics_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/metrics"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestTheDialerRefusesAPeerOffLoopback(t *testing.T) {
	for addr, ok := range map[string]bool{
		"127.0.0.1:2112": true, "127.8.9.1:2112": true, "[::1]:2112": true,
		"10.0.0.1:2112": false, "192.168.8.197:2112": false, "[2001:db8::1]:2112": false, "localhost:2112": false,
	} {
		if err := metrics.LoopbackOnly("tcp", addr, nil); (err == nil) != ok {
			t.Errorf("loopbackOnly(%s) = %v, want allowed %v", addr, err, ok)
		}
	}
}

// remoteConn is a connection that says it reached remote.
type remoteConn struct {
	net.Conn
	remote net.Addr
}

func (c remoteConn) RemoteAddr() net.Addr { return c.remote }

func TestAConnectionThatReachedAnotherHostIsDropped(t *testing.T) {
	// A hostile /etc/hosts can make localhost resolve off the host; the
	// meter checks where each connection went, whatever dialled it.
	var closed bool
	client := &http.Client{Transport: &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		a, b := net.Pipe()
		go func() { _ = b.Close() }()
		return remoteConn{Conn: closeHook{a, &closed}, remote: &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 2112}}, nil
	}}}
	m, err := metrics.New("http://localhost:2112/metrics", client)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Loss(context.Background()); !errors.Is(err, errs.ErrUnavailable) || !strings.Contains(err.Error(), "loopback") {
		t.Errorf("Loss through a connection off loopback = %v, want errs.ErrUnavailable naming loopback", err)
	}
	if !closed {
		t.Error("the connection off loopback was not closed")
	}
}

type closeHook struct {
	net.Conn
	closed *bool
}

func (c closeHook) Close() error { *c.closed = true; return c.Conn.Close() }

func TestAHugeSingleLineIsRefused(t *testing.T) {
	line := "tetragon_observer_ringbuf_events_lost_total{x=\"" + strings.Repeat("a", 5<<20) + "\"} 1\n"
	if _, err := read(t, serve(t, http.StatusOK, line)); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("Loss of one line over the cap = %v, want errs.ErrUnavailable", err)
	}
}

func TestATypeGivenTwiceIsRefused(t *testing.T) {
	body := "# TYPE tetragon_observer_ringbuf_events_lost_total counter\n" +
		"# TYPE tetragon_observer_ringbuf_events_lost_total counter\n" +
		"tetragon_observer_ringbuf_events_lost_total 3\n"
	if got, err := read(t, serve(t, http.StatusOK, body)); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("Loss with a TYPE given twice = %+v, %v, want errs.ErrUnavailable", got, err)
	}
}

func TestTheCapIsFourMiB(t *testing.T) {
	under := strings.Repeat("# filler line to stay under the cap\n", (4<<20)/37)
	if _, err := read(t, serve(t, http.StatusOK, under)); err != nil {
		t.Errorf("Loss of a body under 4 MiB = %v", err)
	}
	over := strings.Repeat("# filler line to pass the cap of 4 Mi\n", (4<<20)/38+2)
	if _, err := read(t, serve(t, http.StatusOK, over)); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("Loss of a body over 4 MiB = %v, want errs.ErrUnavailable", err)
	}
}
