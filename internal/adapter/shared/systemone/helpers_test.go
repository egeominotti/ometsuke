package systemone_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/systemone"
)

const (
	// key has characters that URL encoding and JSON escaping change.
	key   = "sk-test/0123+4567=89abcdef"
	model = "jev-1.14.0"
	good  = `{"model":"jev-1.14.0","answers":{"q":{"type":"noul","noul":0.94}},"usage":{"input_tokens":812,"output_tokens":0}}`
)

// reply is one answer of the test service.
type reply struct {
	status int
	body   string
	header map[string]string
}

// clock is a fake clock: sleep moves it on at once and records the wait.
type clock struct {
	mu    sync.Mutex
	t     time.Time
	waits []time.Duration
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
	c.waits = append(c.waits, d)
	return nil
}

func (c *clock) slept() (n int, total time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, w := range c.waits {
		total += w
	}
	return len(c.waits), total
}

// fixture is a client on a test service, its request count and its clock.
type fixture struct {
	c   systemone.Client
	n   *atomic.Int32
	clk *clock
}

// serve answers each request with the next of replies, repeating the last.
func serve(t *testing.T, replies ...reply) fixture {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		rp := replies[min(int(n.Add(1))-1, len(replies)-1)]
		for k, v := range rp.header {
			w.Header().Set(k, v)
		}
		w.WriteHeader(rp.status)
		_, _ = io.WriteString(w, rp.body)
	}))
	t.Cleanup(srv.Close)
	c, clk := client(srv.URL + "/v1/systemone")
	// Closing a parallel httptest server also clears the default transport's pool.
	c.HTTP = srv.Client()
	c.HTTP.CheckRedirect = systemone.RefuseRedirects
	return fixture{c, &n, clk}
}

func client(url string) (systemone.Client, *clock) {
	clk := &clock{t: time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)}
	c := systemone.Client{URL: url, Key: func() string { return key }, KeyName: "TYPESAFE_API_KEY"}
	return systemone.WithClock(c, clk.now, clk.sleep), clk
}

func (f fixture) ask() (systemone.Answer, error) {
	return f.c.Ask(context.Background(), model, "the state", "is it so?")
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
