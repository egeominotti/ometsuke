package metrics_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/metrics"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// serve answers every request with status and body.
func serve(t *testing.T, status int, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/metrics"
}

func read(t *testing.T, url string) (health.Loss, error) {
	t.Helper()
	m, err := metrics.New(url, nil)
	if err != nil {
		t.Fatalf("New(%s): %v", url, err)
	}
	return m.Loss(context.Background())
}

func TestTheLabCaptureParses(t *testing.T) {
	capture, err := os.ReadFile("testdata/metrics-v1.8.0.txt")
	if err != nil {
		t.Fatal(err)
	}
	got, err := read(t, serve(t, http.StatusOK, string(capture)))
	if err != nil {
		t.Fatalf("Loss: %v", err)
	}
	want := health.Loss{
		Readings: []health.Reading{
			{Stage: health.StageRingBuffer, Passed: 202},
			{Stage: health.StageAgentQueue, Passed: 202},
			{Stage: health.StageProcessData},
			{Stage: health.StageStream},
		},
		Cache: health.Cache{Size: 288, Capacity: 65536},
	}
	if got.Cache != want.Cache || len(got.Readings) != 4 {
		t.Fatalf("Loss = %+v, want %+v", got, want)
	}
	for i := range want.Readings {
		if got.Readings[i] != want.Readings[i] {
			t.Errorf("reading %d = %+v, want %+v", i, got.Readings[i], want.Readings[i])
		}
	}
}

func TestEveryLossCounterIsSummed(t *testing.T) {
	body := strings.Join([]string{
		"# TYPE tetragon_observer_ringbuf_events_lost_total counter",
		"tetragon_observer_ringbuf_events_lost_total 3",
		"# TYPE tetragon_bpf_missed_events_total counter",
		`tetragon_bpf_missed_events_total{error="E2BIG",opcode="5",opstr="exec"} 2`,
		`tetragon_bpf_missed_events_total{error="EBUSY",opcode="7",opstr="exit"} 1`,
		"tetragon_observer_ringbuf_queue_events_lost_total 4",
		"tetragon_events_missing_process_info_total 12",
		"tetragon_notify_overflowed_events_total 5",
		"tetragon_process_cache_evictions_total 9",
		"",
	}, "\n")
	got, err := read(t, serve(t, http.StatusOK, body))
	if err != nil {
		t.Fatal(err)
	}
	for stage, want := range map[health.Stage]health.Reading{
		health.StageRingBuffer:  {Stage: health.StageRingBuffer, Lost: 6},
		health.StageAgentQueue:  {Stage: health.StageAgentQueue, Lost: 4},
		health.StageProcessData: {Stage: health.StageProcessData, Passed: 12},
		health.StageStream:      {Stage: health.StageStream, Lost: 5},
	} {
		if r, _ := got.Reading(stage); r != want {
			t.Errorf("%s = %+v, want %+v", stage, r, want)
		}
	}
	if got.Cache.Evictions != 9 {
		t.Errorf("Evictions = %d, want 9", got.Cache.Evictions)
	}
}

func TestAnEmptyBodyIsFourStagesOfZero(t *testing.T) {
	got, err := read(t, serve(t, http.StatusOK, ""))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Readings) != 4 {
		t.Fatalf("Readings = %+v, want the four metered stages", got.Readings)
	}
	for i, st := range health.MeteredStages() {
		if got.Readings[i] != (health.Reading{Stage: st}) {
			t.Errorf("reading %d = %+v, want %s at zero", i, got.Readings[i], st)
		}
	}
}

func TestAFailingScrapeIsAnError(t *testing.T) {
	for name, url := range map[string]string{
		"500":        serve(t, http.StatusInternalServerError, "tetragon_observer_ringbuf_events_lost_total 3\n"),
		"not metric": serve(t, http.StatusOK, "<html><body>not here</body></html>\n"),
		"bad value":  serve(t, http.StatusOK, "tetragon_observer_ringbuf_events_lost_total many\n"),
	} {
		if got, err := read(t, url); !errors.Is(err, errs.ErrUnavailable) {
			t.Errorf("%s: Loss = %+v, %v, want errs.ErrUnavailable", name, got, err)
		}
	}
}

func TestATooLargeBodyIsAnError(t *testing.T) {
	big := strings.Repeat("# filler to pass the cap of what is read\n", 1<<19)
	if _, err := read(t, serve(t, http.StatusOK, big)); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("Loss of a body over the cap = %v, want errs.ErrUnavailable", err)
	}
}

func TestOnlyALoopbackHTTPURLIsAccepted(t *testing.T) {
	var dials atomic.Int32
	client := &http.Client{Transport: &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		dials.Add(1)
		return nil, errors.New("dialled")
	}}}
	for _, url := range []string{
		"http://10.0.0.1/metrics", "http://example.com:2112/metrics", "https://127.0.0.1:2112/metrics",
		"http://u:p@127.0.0.1:2112/metrics", "http://127.0.0.1:2112/metrics?x=1", "http://127.0.0.1:2112/metrics#f",
		"unix:///var/run/x", "", "http://:2112/metrics",
	} {
		if m, err := metrics.New(url, client); !errors.Is(err, errs.ErrInvalid) || m != nil {
			t.Errorf("New(%q) = %v, %v, want errs.ErrInvalid", url, m, err)
		}
	}
	for _, url := range []string{"http://127.0.0.1:2112/metrics", "http://localhost:2112/metrics", "http://[::1]:2112/metrics"} {
		if _, err := metrics.New(url, client); err != nil {
			t.Errorf("New(%q) = %v", url, err)
		}
	}
	if n := dials.Load(); n != 0 {
		t.Errorf("New dialled %d times", n)
	}
}

func TestARedirectIsNotFollowed(t *testing.T) {
	var reached atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Store(true) }))
	t.Cleanup(target.Close)
	from := httptest.NewServer(http.RedirectHandler(target.URL, http.StatusFound))
	t.Cleanup(from.Close)
	if _, err := read(t, from.URL+"/metrics"); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("Loss behind a redirect = %v, want errs.ErrUnavailable", err)
	}
	if reached.Load() {
		t.Error("the redirect was followed")
	}
}

// exposition writes what a meter under contract reports in Tetragon's
// names, leaving out every counter at zero, as Tetragon leaves out a
// labelled counter that never rose.
func exposition(l health.Loss) string {
	var b strings.Builder
	line := func(name string, v uint64) {
		if v != 0 {
			fmt.Fprintf(&b, "%s %d\n", name, v)
		}
	}
	r := func(st health.Stage) health.Reading { x, _ := l.Reading(st); return x }
	line("tetragon_observer_ringbuf_events_received_total", r(health.StageRingBuffer).Passed)
	line("tetragon_observer_ringbuf_events_lost_total", r(health.StageRingBuffer).Lost)
	line("tetragon_observer_ringbuf_queue_events_received_total", r(health.StageAgentQueue).Passed)
	line("tetragon_observer_ringbuf_queue_events_lost_total", r(health.StageAgentQueue).Lost)
	line("tetragon_events_missing_process_info_total", r(health.StageProcessData).Passed)
	line("tetragon_notify_overflowed_events_total", r(health.StageStream).Lost)
	line("tetragon_process_cache_size", l.Cache.Size)
	line("tetragon_process_cache_capacity", l.Cache.Capacity)
	line("tetragon_process_cache_evictions_total", l.Cache.Evictions)
	return b.String()
}

func TestTheMeterPassesTheContract(t *testing.T) {
	porttest.RunLossMeterContract(t, func(t *testing.T, s porttest.MeterState) port.LossMeter {
		status := http.StatusOK
		if s.Down {
			status = http.StatusServiceUnavailable
		}
		m, err := metrics.New(serve(t, status, exposition(s.Loss)), nil)
		if err != nil {
			t.Fatal(err)
		}
		return m
	})
}

func TestAHangingScrapeEndsWithItsContext(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	m, err := metrics.New(srv.URL+"/metrics", nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := m.Loss(ctx); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("Loss of a hanging server = %v, want errs.ErrUnavailable", err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("Loss took %v", d)
	}
}
