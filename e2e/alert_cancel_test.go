package e2e

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestAlertDisablingCancelsPendingRetryAcrossRestart(t *testing.T) {
	localDecisionEnv(t)
	var healthy atomic.Bool
	attempted := make(chan string, 8)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if healthy.Load() {
			w.WriteHeader(http.StatusNoContent)
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		select {
		case attempted <- r.Header.Get("Idempotency-Key"):
		default:
			t.Error("unexpected extra requests")
		}
	}))
	t.Cleanup(hook.Close)
	data := t.TempDir()
	p := replayAlert(t, data, nil, "2026-01-02T12:00:00Z", "/usr/bin/true")
	configure := func(settings map[string]any) {
		t.Helper()
		if code, _ := putJSON(t, p, alertsPath+"/settings", settings, true); code != 200 {
			t.Fatalf("save webhook: HTTP %d", code)
		}
	}
	restart := func(stamp string) {
		t.Helper()
		if err := p.stop(5 * time.Second); err != nil {
			t.Fatal(err)
		}
		p = replayAlert(t, data, nil, stamp, "/tmp/synthetic-alert")
	}
	configure(map[string]any{"enabled": true, "webhook_url": hook.URL})
	restart("2026-01-02T12:00:01Z")
	var interrupted string
	select {
	case interrupted = <-attempted:
	case <-time.After(10 * time.Second):
		t.Fatal("missing webhook attempt")
	}
	configure(map[string]any{"enabled": false})
	disabled := waitWireAlert(t, p, "disabled")
	if disabled.ID != interrupted || disabled.Attempts < 1 {
		t.Fatal("cancelled retry did not keep the failed attempt")
	}
	healthy.Store(true)
	configure(map[string]any{"enabled": true})
	restart("2026-01-02T12:01:01Z")
	sent := waitWireAlert(t, p, "delivered")
	if sent.ID == interrupted || sent.Attempts != 1 {
		t.Fatal("previous retry was resurrected or a new alert lost")
	}
	retained := waitWireAlert(t, p, "disabled")
	if retained.ID != interrupted || retained.Attempts != disabled.Attempts {
		t.Fatal("restart changed the cancelled delivery")
	}
	if status := p.instruments(); status.Tetragon == nil || status.Tetragon.Text == "" {
		t.Fatal("replay status unavailable after cancellation")
	}
}
