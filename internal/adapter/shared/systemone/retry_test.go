package systemone_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/systemone"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestAskRetriesOnlyWhatIsWorthIt(t *testing.T) {
	t.Parallel()
	for status, want := range map[int]int{408: 3, 409: 3, 429: 3, 500: 3, 501: 3, 502: 3, 503: 3, 504: 3, 599: 3,
		400: 1, 401: 1, 403: 1, 404: 1, 422: 1} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			t.Parallel()
			f := serve(t, reply{status, "", nil})
			if _, err := f.ask(); err == nil || int(f.n.Load()) != want {
				t.Errorf("%d: %v after %d requests; want an error after %d", status, err, f.n.Load(), want)
			}
			if n, _ := f.clk.slept(); n != want-1 {
				t.Errorf("%d: waited %d times; want %d", status, n, want-1)
			}
		})
	}
}

func TestAskRetriesThenAnswers(t *testing.T) {
	t.Parallel()
	f := serve(t, reply{500, "", nil}, reply{503, "", nil}, reply{200, good, nil})
	if _, err := f.ask(); err != nil || f.n.Load() != 3 {
		t.Errorf("500, 503, 200: %v after %d requests; want an answer after 3", err, f.n.Load())
	}
	if n, total := f.clk.slept(); n != 2 || total < 1500*time.Millisecond || total >= 1875*time.Millisecond {
		t.Errorf("waited %d times, %v in all; want 0.5s and 1s with up to a quarter of jitter", n, total)
	}
}

func TestAskRateLimited(t *testing.T) {
	t.Parallel()
	f := serve(t, reply{429, "", nil})
	_, err := f.ask()
	if title, _, _ := errs.Words(err); !errors.Is(err, errs.ErrUnavailable) || title != "The judge is rate limiting" || f.n.Load() != 3 {
		t.Errorf("429s: %v after %d requests; want the rate-limit error after 3", err, f.n.Load())
	}
}

func TestAskHonoursRetryAfter(t *testing.T) {
	t.Parallel()
	f := serve(t, reply{429, "", map[string]string{"Retry-After": "4"}}, reply{200, good, nil})
	if _, err := f.ask(); err != nil || f.n.Load() != 2 {
		t.Errorf("Retry-After 4: %v after %d requests; want an answer after 2", err, f.n.Load())
	}
	if _, total := f.clk.slept(); total != 4*time.Second {
		t.Errorf("Retry-After 4: waited %v; want 4s", total)
	}
}

func TestAskHonoursRetryAfterWithAnIncomplete429Body(t *testing.T) {
	t.Parallel()
	f := serve(t,
		reply{429, "busy", map[string]string{"Content-Length": "64", "Retry-After": "4"}},
		reply{200, good, nil},
	)
	ans, err := f.ask()
	if err != nil || ans.Probability != 0.94 || f.n.Load() != 2 {
		t.Fatalf("incomplete 429 then 200: %+v, %v after %d requests", ans, err, f.n.Load())
	}
	if n, total := f.clk.slept(); n != 1 || total != 4*time.Second {
		t.Errorf("waited %d times for %v; want one 4s Retry-After", n, total)
	}
}

func TestAskDoesNotRetryAnIncomplete200Body(t *testing.T) {
	t.Parallel()
	f := serve(t, reply{200, good, map[string]string{"Content-Length": "512"}})
	ans, err := f.ask()
	if !errors.Is(err, errs.ErrUnavailable) || ans.Probability != 0 || f.n.Load() != 1 {
		t.Fatalf("incomplete 200: %+v, %v after %d requests", ans, err, f.n.Load())
	}
	if n, _ := f.clk.slept(); n != 0 {
		t.Errorf("waited %d times after an incomplete 200", n)
	}
}

func TestAskSkipsARetryWithTooLittleTimeLeft(t *testing.T) {
	t.Parallel()
	// 20s less 19s leaves 1s, under the 2s an attempt needs.
	f := serve(t, reply{429, "", map[string]string{"Retry-After": "19"}}, reply{200, good, nil})
	if _, err := f.ask(); !errors.Is(err, errs.ErrUnavailable) || f.n.Load() != 1 {
		t.Errorf("Retry-After 19: %v after %d requests; want the rate-limit error after 1", err, f.n.Load())
	}
	if n, _ := f.clk.slept(); n != 0 {
		t.Errorf("waited %d times; want none", n)
	}
	// 20s less 17s leaves 3s: one more attempt.
	f = serve(t, reply{429, "", map[string]string{"Retry-After": "17"}}, reply{200, good, nil})
	if _, err := f.ask(); err != nil || f.n.Load() != 2 {
		t.Errorf("Retry-After 17: %v after %d requests; want an answer after 2", err, f.n.Load())
	}
}

func TestAskStaysWithinTheDeadline(t *testing.T) {
	t.Parallel()
	f := serve(t, reply{503, "", map[string]string{"Retry-After": "12"}})
	if _, err := f.ask(); !errors.Is(err, errs.ErrUnavailable) || f.n.Load() != 2 {
		t.Errorf("Retry-After 12: %v after %d requests; want an error after 2", err, f.n.Load())
	}
	if _, total := f.clk.slept(); total > systemone.Deadline {
		t.Errorf("waited %v; want at most %v in all", total, systemone.Deadline)
	}
}

func TestAskRetriesADialFailure(t *testing.T) {
	t.Parallel()
	var dials atomic.Int32
	c, clk := client("http://127.0.0.1:9/v1/systemone")
	c.HTTP = &http.Client{Transport: &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		dials.Add(1)
		return nil, errors.New("connection refused")
	}}}
	_, err := c.Ask(context.Background(), model, "s", "q")
	if !errors.Is(err, errs.ErrUnavailable) || dials.Load() != 3 {
		t.Errorf("dial failures: %v after %d dials; want errs.ErrUnavailable after 3", err, dials.Load())
	}
	if n, _ := clk.slept(); n != 2 {
		t.Errorf("waited %d times; want 2", n)
	}
}
