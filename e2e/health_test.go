package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// wireHealth is the part of GET /api/v1/health the test reads.
type wireHealth struct {
	Stages []struct {
		Stage string
		Load  string
		Lost  struct {
			Count int
			At    *string
		}
		Tone string
	}
	Kernel struct{ Line string }
	Agent  struct{ Version, Socket string }
}

// wireStatus is the part of GET /api/v1/status the test reads.
type wireStatus struct {
	Tetragon *struct{ Text, Tone string }
	Lost     *struct{ Text, Tone string }
}

// fakeMetrics serves the lab's capture of Tetragon's metrics, with the ring
// buffer's lost counter raised by what raise adds; scrapes counts the GETs.
type fakeMetrics struct {
	url     string
	lost    atomic.Uint64
	scrapes atomic.Int32
}

func startMetrics(t *testing.T) *fakeMetrics {
	t.Helper()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	capture, err := os.ReadFile(filepath.Join(root, "internal", "adapter", "metrics", "testdata", "metrics-v1.8.0.txt"))
	if err != nil {
		t.Fatal(err)
	}
	const line = "tetragon_observer_ringbuf_events_lost_total 0\n"
	if !strings.Contains(string(capture), line) {
		t.Fatalf("the capture has no %q", line)
	}
	m := &fakeMetrics{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		m.scrapes.Add(1)
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		io.WriteString(w, strings.Replace(string(capture), line, fmt.Sprintf("tetragon_observer_ringbuf_events_lost_total %d\n", m.lost.Load()), 1))
	}))
	t.Cleanup(srv.Close)
	m.url = srv.URL + "/metrics"
	return m
}

// health reads GET /api/v1/health.
func (p *proc) health() wireHealth {
	p.t.Helper()
	var h wireHealth
	p.getJSON("/api/v1/health", &h)
	return h
}

// instruments reads GET /api/v1/status.
func (p *proc) instruments() wireStatus {
	p.t.Helper()
	var s wireStatus
	p.getJSON("/api/v1/status", &s)
	return s
}

func TestHealthCountsALossOnItsStage(t *testing.T) {
	fake := fakeTetragon(t)
	metrics := startMetrics(t)
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", filepath.Join(t.TempDir(), "data"), "-tetragon", fake.Addr(), "-tetragon-metrics", metrics.url)
	p.base = "http://" + addr
	p.waitReady()
	p.waitAgent("connected")
	// The sampler reads the meter at once on a new connection: that read is
	// its baseline, and only a rise after it is Ometsuke's to report.
	deadline := time.Now().Add(5 * time.Second)
	for metrics.scrapes.Load() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the sampler did not read the metrics within 5 s of connecting")
		}
		time.Sleep(20 * time.Millisecond)
	}
	h := p.health()
	var names []string
	for _, s := range h.Stages {
		names = append(names, s.Stage)
	}
	if want := "Kernel ring buffer|Agent queue|Missing process data|Stream to Ometsuke|Ometsuke ledger"; strings.Join(names, "|") != want {
		t.Fatalf("stages = %v, want %s", names, want)
	}
	if h.Stages[0].Load != "202 received" || h.Stages[0].Lost.Count != 0 || h.Stages[0].Lost.At != nil {
		t.Errorf("ring buffer = %+v, want the capture's 202 received and nothing lost", h.Stages[0])
	}
	if h.Agent.Socket != fake.Addr() || !strings.HasPrefix(h.Agent.Version, "Tetragon ") {
		t.Errorf("agent = %+v", h.Agent)
	}
	if s := p.instruments(); s.Tetragon == nil || !strings.HasSuffix(s.Tetragon.Text, "connected") || s.Lost == nil || s.Lost.Text != "0" {
		t.Errorf("status = %+v / %+v, want connected and 0 lost", s.Tetragon, s.Lost)
	}

	metrics.lost.Add(3)
	deadline = time.Now().Add(35 * time.Second) // two samples of the 15 s sampler
	for {
		if s := p.instruments(); s.Lost != nil && s.Lost.Text == "3" && s.Lost.Tone == "warning" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the top bar did not count 3 lost within 35 s: %+v", p.instruments().Lost)
		}
		time.Sleep(250 * time.Millisecond)
	}
	ring := p.health().Stages[0]
	if ring.Lost.Count != 3 || ring.Lost.At == nil || ring.Tone != "warning" {
		t.Errorf("ring buffer = %+v, want 3 lost with a time", ring)
	}
}

func TestHealthWhileReplayingIsNotConfigured(t *testing.T) {
	p := start(t, "")
	resp, err := client.Get(p.base + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var problem struct{ Code, Title string }
	_ = json.NewDecoder(resp.Body).Decode(&problem)
	if resp.StatusCode != http.StatusServiceUnavailable || problem.Code != "not_configured" || problem.Title != "This instance replays a recording" {
		t.Errorf("getHealth while replaying = %d %+v", resp.StatusCode, problem)
	}
	if s := p.instruments(); s.Tetragon == nil || s.Tetragon.Text != "replaying a recording" || s.Lost != nil {
		t.Errorf("status while replaying = %+v / %+v", s.Tetragon, s.Lost)
	}
}
