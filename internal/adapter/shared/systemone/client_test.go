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

func TestAskSendsTheWire(t *testing.T) {
	t.Parallel()
	var got *http.Request
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, body = r, must(io.ReadAll(r.Body))
		_, _ = io.WriteString(w, good)
	}))
	defer srv.Close()
	c, _ := client(srv.URL + "/v1/systemone")
	ans, err := fixture{c: c}.ask()
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != http.MethodPost || got.URL.Path != "/v1/systemone" {
		t.Errorf("request = %s %s; want POST /v1/systemone", got.Method, got.URL.Path)
	}
	if h := got.Header.Get("Authorization"); h != "Bearer "+key {
		t.Errorf("Authorization is not the bearer key")
	}
	if h := got.Header.Get("Content-Type"); h != "application/json" {
		t.Errorf("Content-Type = %q", h)
	}
	want := `{"model":"jev-1.14.0","state":"the state","questions":{"q":{"type":"noul","instructions":"is it so?"}}}`
	if string(body) != want {
		t.Errorf("body = %s\nwant   %s", body, want)
	}
	if ans != (systemone.Answer{Probability: 0.94, Model: model, Usage: budget.Usage{InputTokens: 812, OutputObservation: budget.TokenCount{Source: "reported"}}}) {
		t.Errorf("Answer = %+v", ans)
	}
}

func TestAskEstimatesMissingUsage(t *testing.T) {
	t.Parallel()
	ans, err := serve(t, reply{200, `{"model":"jev-1.14.0","answers":{"q":{"type":"noul","noul":0.2}}}`, nil}).ask()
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
		"over one":       `{"answers":{"q":{"type":"noul","noul":1.2}}}`,
		"below 0":        `{"answers":{"q":{"type":"noul","noul":-0.1}}}`,
		"a word":         `{"answers":{"q":{"type":"noul","noul":"high"}}}`,
		"past float64":   `{"answers":{"q":{"type":"noul","noul":1e999}}}`,
		"a choice":       `{"answers":{"q":{"type":"choice","choice":"yes"}}}`,
		"no noul":        `{"answers":{"q":{"type":"noul"}}}`,
		"a null noul":    `{"answers":{"q":{"type":"noul","noul":null}}}`,
		"no answer":      `{"model":"jev-1.14.0"}`,
		"answers a word": `{"answers":"yes"}`,
		"a model number": `{"model":7,"answers":{"q":{"type":"noul","noul":0.5}}}`,
		"not json":       `<html>`,
		"2 MiB":          `{"model":"` + strings.Repeat("x", 2<<20) + `"}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if ans, err := serve(t, reply{200, body, nil}).ask(); !errors.Is(err, errs.ErrUnavailable) {
				t.Errorf("Ask = %+v, %v; want errs.ErrUnavailable", ans.Probability, err)
			} else if ans.Usage.InputTokens == 0 {
				t.Errorf("Usage = %+v; want what was sent billed, as the judge answered", ans.Usage)
			}
		})
	}
}

func TestAskKeepsTheBilledUsageOfAMalformedAnswer(t *testing.T) {
	t.Parallel()
	for _, noul := range []string{`"high"`, `1e999`, `2`} {
		body := `{"model":"jev-1.14.0","answers":{"q":{"type":"noul","noul":` + noul + `}},"usage":{"input_tokens":812,"output_tokens":3}}`
		ans, err := serve(t, reply{200, body, nil}).ask()
		if err == nil || ans.Usage != (budget.Usage{InputTokens: 812, OutputTokens: 3}) || ans.Model != model {
			t.Errorf("noul %s: %+v, %v; want an error with the usage 812/3 and the model kept", noul, ans, err)
		}
	}
}

func TestAskTooLong(t *testing.T) {
	t.Parallel()
	f := serve(t, reply{400, `{"detail":{"error_type":"max_tokens_exceeded","message":"too many tokens"}}`, nil})
	_, err := f.ask()
	if title, _, _ := errs.Words(err); !errors.Is(err, errs.ErrInvalid) || title != "The evidence is too long for the judge" || f.n.Load() != 1 {
		t.Errorf("max_tokens_exceeded: %v after %d requests; want errs.ErrInvalid after 1", err, f.n.Load())
	}
}

func TestAskRefusedKeyNamesTheVariable(t *testing.T) {
	t.Parallel()
	for _, status := range []int{401, 403} {
		f := serve(t, reply{status, `{"detail":"bad key"}`, nil})
		_, err := f.ask()
		title, detail, _ := errs.Words(err)
		if !errors.Is(err, errs.ErrUnavailable) || title != "The judge refused the key" || detail != "Check TYPESAFE_API_KEY" || f.n.Load() != 1 {
			t.Errorf("%d: %v after %d requests", status, err, f.n.Load())
		}
	}
}

func TestAskWithoutAKeyIsNotConfigured(t *testing.T) {
	t.Parallel()
	f := serve(t, reply{200, good, nil})
	f.c.Key = func() string { return "" }
	if _, err := f.ask(); !errors.Is(err, errs.ErrNotConfigured) || f.n.Load() != 0 {
		t.Errorf("no key: %v after %d requests; want errs.ErrNotConfigured and no request", err, f.n.Load())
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
	c := systemone.Client{URL: srv.URL, Key: func() string { return key }, KeyName: "TYPESAFE_API_KEY"}
	_, err := c.Ask(ctx, model, "s", "q")
	if !errors.Is(err, context.Canceled) || time.Since(start) > 150*time.Millisecond {
		t.Errorf("cancelled after 50ms: %v in %v; want context.Canceled within 100ms of the cancel", err, time.Since(start))
	}
}

func TestAskDoesNotRetryAfterTheRequestWasSent(t *testing.T) {
	t.Parallel()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
			_ = conn.Close()
		}
	}))
	defer srv.Close()
	c, _ := client(srv.URL)
	if _, err := c.Ask(context.Background(), model, "s", "q"); !errors.Is(err, errs.ErrUnavailable) || n.Load() != 1 {
		t.Errorf("connection dropped after the request: %v after %d requests; want errs.ErrUnavailable after 1", err, n.Load())
	}
}

func TestAskDoesNotFollowRedirects(t *testing.T) {
	t.Parallel()
	var followed atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		followed.Store(true)
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(target.Close)
	f := serve(t, reply{307, "", map[string]string{"Location": target.URL}})
	if _, err := f.ask(); !errors.Is(err, errs.ErrUnavailable) || f.n.Load() != 1 || followed.Load() {
		t.Errorf("307: %v after %d requests, redirect target contacted: %t", err, f.n.Load(), followed.Load())
	}
}
