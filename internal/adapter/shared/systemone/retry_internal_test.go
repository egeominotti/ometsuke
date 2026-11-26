package systemone

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestJudgeDeadlineReachesTelemetry(t *testing.T) {
	expired, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	err := failed(t.Context(), expired, context.DeadlineExceeded)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("native provider timeout lost its cause: %v", err)
	}
}

func TestBackoffHasJitterWithinAQuarter(t *testing.T) {
	for attempt, base := range map[int]time.Duration{1: 500 * time.Millisecond, 2: time.Second, 3: 2 * time.Second, 9: 2 * time.Second} {
		for range 100 {
			if d := backoff(attempt, 0); d < base || d >= base+base/4 {
				t.Fatalf("backoff(%d) = %v; want from %v to under %v", attempt, d, base, base+base/4)
			}
		}
	}
	if d := backoff(1, 3*time.Second); d != 3*time.Second {
		t.Errorf("backoff with Retry-After 3s = %v; want 3s", d)
	}
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	for h, want := range map[string]time.Duration{
		"":            0,
		"2":           2 * time.Second,
		" 7 ":         7 * time.Second,
		"0":           0,
		"-4":          0,
		"soon":        0,
		"99999999999": time.Hour,
		now.Add(5 * time.Second).Format(http.TimeFormat):  5 * time.Second,
		now.Add(-5 * time.Second).Format(http.TimeFormat): 0,
	} {
		if got := retryAfter(h, now); got != want {
			t.Errorf("retryAfter(%q) = %v; want %v", h, got, want)
		}
	}
}

func TestRetryable(t *testing.T) {
	for status, want := range map[int]bool{408: true, 409: true, 429: true, 500: true, 503: true, 599: true,
		400: false, 401: false, 403: false, 404: false, 422: false, 307: false, 600: false} {
		if got := retryable(status); got != want {
			t.Errorf("retryable(%d) = %v; want %v", status, got, want)
		}
	}
}

func TestQuotable(t *testing.T) {
	const key = "sk-Test/0123+4567=89abcdef"
	for m, want := range map[string]bool{
		"jev-1.13.0": true, "d1.2-ultra": true, "d1-ultra-20261015": true,
		"": false, "Jev-1.13.0": false, "jev 1.13.0": false, "jev\n": false, "jev-1.13.0\u202e": false,
		strings.Repeat("a", 49): false,
		"sk-test":               false, // shares "sk-tes" with the key, in any case
		"x4567=89ab":            false,
		"abcdef-1":              false,
	} {
		if got := quotable(m, key); got != want {
			t.Errorf("quotable(%q) = %v; want %v", m, got, want)
		}
	}
}
