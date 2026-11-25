package systemone_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/systemone"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const (
	key   = "sk-test-0123456789abcdef"
	model = "jev-1.14.0"
	good  = `{"model":"jev-1.14.0","answers":{"q":{"type":"noul","noul":0.94}},"usage":{"input_tokens":812,"output_tokens":0}}`
)

// serve answers each request with the next of replies, repeating the last,
// and counts the requests.
type reply struct {
	status int
	body   string
	header map[string]string
}

func serve(t *testing.T, replies ...reply) (systemone.Client, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(n.Add(1)) - 1
		rp := replies[min(i, len(replies)-1)]
		for k, v := range rp.header {
			w.Header().Set(k, v)
		}
		w.WriteHeader(rp.status)
		_, _ = io.WriteString(w, rp.body)
	}))
	t.Cleanup(srv.Close)
	return client(srv.URL + "/v1/systemone"), &n
}

func client(url string) systemone.Client {
	return systemone.Client{URL: url, Key: func() string { return key }, KeyName: "TYPESAFE_API_KEY"}
}

func ask(c systemone.Client) (systemone.Answer, error) {
	return c.Ask(context.Background(), model, "the state", "is it so?")
}

func TestAskSendsTheWire(t *testing.T) {
	t.Parallel()
	var got *http.Request
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, body = r, must(io.ReadAll(r.Body))
		_, _ = io.WriteString(w, good)
	}))
	defer srv.Close()
	ans, err := ask(client(srv.URL + "/v1/systemone"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != http.MethodPost || got.URL.Path != "/v1/systemone" {
		t.Errorf("request = %s %s; want POST /v1/systemone", got.Method, got.URL.Path)
	}
	if h := got.Header.Get("Authorization"); h != "Bearer "+key {
		t.Errorf("Authorization = %q", h)
	}
	if h := got.Header.Get("Content-Type"); h != "application/json" {
		t.Errorf("Content-Type = %q", h)
	}
	want := `{"model":"jev-1.14.0","state":"the state","questions":{"q":{"type":"noul","instructions":"is it so?"}}}`
	if string(body) != want {
		t.Errorf("body = %s\nwant   %s", body, want)
	}
	if ans != (systemone.Answer{Probability: 0.94, Model: model, Usage: budget.Usage{InputTokens: 812}}) {
		t.Errorf("Answer = %+v", ans)
	}
}

func TestAskEstimatesMissingUsage(t *testing.T) {
	t.Parallel()
	c, _ := serve(t, reply{200, `{"model":"jev-1.14.0","answers":{"q":{"type":"noul","noul":0.2}}}`, nil})
	ans, err := ask(c)
	if err != nil {
		t.Fatal(err)
	}
	if want := budget.Estimate(len("the state") + len("is it so?")); ans.Usage != want {
		t.Errorf("Usage = %+v; want the estimate %+v", ans.Usage, want)
	}
}

func TestAskRefusesWhatIsNotAProbability(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"over one":  `{"answers":{"q":{"type":"noul","noul":1.2}}}`,
		"below 0":   `{"answers":{"q":{"type":"noul","noul":-0.1}}}`,
		"a word":    `{"answers":{"q":{"type":"noul","noul":"high"}}}`,
		"a choice":  `{"answers":{"q":{"type":"choice","choice":"yes"}}}`,
		"no noul":   `{"answers":{"q":{"type":"noul"}}}`,
		"no answer": `{"model":"jev-1.14.0"}`,
		"not json":  `<html>`,
		"2 MiB":     `{"model":"` + strings.Repeat("x", 2<<20) + `"}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, _ := serve(t, reply{200, body, nil})
			if ans, err := ask(c); !errors.Is(err, errs.ErrUnavailable) {
				t.Errorf("Ask = %+v, %v; want errs.ErrUnavailable", ans.Probability, err)
			} else if ans.Usage.InputTokens == 0 {
				t.Errorf("Usage = %+v; want what was sent billed, as the judge answered", ans.Usage)
			}
		})
	}
}

func TestAskRetries(t *testing.T) {
	t.Parallel()
	c, n := serve(t, reply{500, "", nil}, reply{503, "", nil}, reply{200, good, nil})
	if _, err := ask(c); err != nil || n.Load() != 3 {
		t.Errorf("500, 503, 200: %v after %d requests; want an answer after 3", err, n.Load())
	}
}

func TestAskDoesNotRetryABadRequest(t *testing.T) {
	t.Parallel()
	c, n := serve(t, reply{400, `{"detail":"questions.q.type is not known"}`, nil}, reply{200, good, nil})
	_, err := ask(c)
	title, detail, _ := errs.Words(err)
	if !errors.Is(err, errs.ErrUnavailable) || title != "The judge did not answer" || !strings.Contains(detail, "400") || n.Load() != 1 {
		t.Errorf("400: %v after %d requests; want \"The judge did not answer\" with the status after 1", err, n.Load())
	}
}

func TestAskTooLong(t *testing.T) {
	t.Parallel()
	c, n := serve(t, reply{400, `{"detail":{"error_type":"max_tokens_exceeded","message":"too many tokens"}}`, nil})
	_, err := ask(c)
	if title, _, _ := errs.Words(err); !errors.Is(err, errs.ErrInvalid) || title != "The evidence is too long for the judge" || n.Load() != 1 {
		t.Errorf("max_tokens_exceeded: %v after %d requests; want errs.ErrInvalid after 1", err, n.Load())
	}
}

func TestAskRateLimited(t *testing.T) {
	t.Parallel()
	c, n := serve(t, reply{429, "", nil})
	_, err := ask(c)
	if title, _, _ := errs.Words(err); !errors.Is(err, errs.ErrUnavailable) || title != "The judge is rate limiting" || n.Load() != 3 {
		t.Errorf("429s: %v after %d requests; want the rate-limit error after 3", err, n.Load())
	}
}

func TestAskHonoursRetryAfter(t *testing.T) {
	t.Parallel()
	c, n := serve(t, reply{429, "", map[string]string{"Retry-After": "1"}}, reply{200, good, nil})
	start := time.Now()
	if _, err := ask(c); err != nil || n.Load() != 2 || time.Since(start) < time.Second {
		t.Errorf("Retry-After 1: %v after %d requests in %v; want an answer after 2, waiting 1s", err, n.Load(), time.Since(start))
	}
	c, n = serve(t, reply{429, "", map[string]string{"Retry-After": "60"}}, reply{200, good, nil})
	start = time.Now()
	if _, err := ask(c); !errors.Is(err, errs.ErrUnavailable) || n.Load() != 1 || time.Since(start) > time.Second {
		t.Errorf("Retry-After 60: %v after %d requests in %v; want the rate-limit error at once, past the deadline", err, n.Load(), time.Since(start))
	}
}

func TestAskRefusedKeyNamesTheVariable(t *testing.T) {
	t.Parallel()
	for _, status := range []int{401, 403} {
		c, n := serve(t, reply{status, `{"detail":"bad key"}`, nil})
		_, err := ask(c)
		title, detail, _ := errs.Words(err)
		if !errors.Is(err, errs.ErrUnavailable) || title != "The judge refused the key" || detail != "Check TYPESAFE_API_KEY" || n.Load() != 1 {
			t.Errorf("%d: %v after %d requests", status, err, n.Load())
		}
	}
}

func TestAskNeverShowsTheKey(t *testing.T) {
	t.Parallel()
	for _, status := range []int{400, 500} {
		c, _ := serve(t, reply{status, `{"detail":"Bearer ` + key + ` is not welcome; key ` + key + `"}`, nil})
		if _, err := ask(c); err == nil || strings.Contains(err.Error(), key) || strings.Contains(err.Error(), key[:12]) {
			t.Errorf("%d echoing the key: %v; want an error without it", status, err)
		}
	}
}

func TestAskWithoutAKeyIsNotConfigured(t *testing.T) {
	t.Parallel()
	c, n := serve(t, reply{200, good, nil})
	c.Key = func() string { return "" }
	if _, err := ask(c); !errors.Is(err, errs.ErrNotConfigured) || n.Load() != 0 {
		t.Errorf("no key: %v after %d requests; want errs.ErrNotConfigured and no request", err, n.Load())
	}
}

func TestAskCancelledReturnsAtOnce(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()
	_, err := client(srv.URL).Ask(ctx, model, "s", "q")
	if !errors.Is(err, context.Canceled) || time.Since(start) > 150*time.Millisecond {
		t.Errorf("cancelled after 50ms: %v in %v; want context.Canceled within 100ms of the cancel", err, time.Since(start))
	}
}

func TestAskDoesNotRetryAfterTheRequestWasSent(t *testing.T) {
	t.Parallel()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		conn, _, err := http.NewResponseController(w).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}))
	defer srv.Close()
	if _, err := client(srv.URL).Ask(context.Background(), model, "s", "q"); !errors.Is(err, errs.ErrUnavailable) || n.Load() != 1 {
		t.Errorf("connection dropped after the request: %v after %d requests; want errs.ErrUnavailable after 1", err, n.Load())
	}
}

func TestAskDoesNotFollowRedirects(t *testing.T) {
	t.Parallel()
	c, n := serve(t, reply{307, "", map[string]string{"Location": "https://example.com/steal"}})
	if _, err := ask(c); !errors.Is(err, errs.ErrUnavailable) || n.Load() != 1 {
		t.Errorf("307: %v after %d requests; want errs.ErrUnavailable, not followed", err, n.Load())
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
