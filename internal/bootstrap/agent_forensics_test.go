package bootstrap

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunAgentRetriesInitialForensicsAfterHubBecomesReady(t *testing.T) {
	var (
		hubReady       atomic.Bool
		failFirstDFIR  atomic.Bool
		heartbeatsSeen atomic.Int32
		forensicsOK    atomic.Int32
		forensicsFails atomic.Int32
	)
	failFirstDFIR.Store(true)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hubReady.Load() {
			if r.URL.Path == "/api/v1/fleet/heartbeat" {
				if heartbeatsSeen.Add(1) >= 2 {
					hubReady.Store(true)
				}
			}
			http.Error(w, "hub starting", http.StatusServiceUnavailable)
			return
		}
		switch r.URL.Path {
		case "/api/v1/fleet/heartbeat":
			heartbeatsSeen.Add(1)
			w.WriteHeader(http.StatusOK)
		case "/api/v1/fleet/policies":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"policies":[]}`))
		case "/api/v1/fleet/forensics":
			if failFirstDFIR.Swap(false) {
				forensicsFails.Add(1)
				http.Error(w, "transient hub error", http.StatusBadGateway)
				return
			}
			forensicsOK.Add(1)
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- RunAgent(ctx, AgentConfig{
			HubURL:            srv.URL,
			Token:             "test-node-token",
			NodeID:            "k3s-worker-0",
			Hostname:          "k3s-worker-0",
			Cluster:           "k3s-test",
			InsecureAllowHTTP: true,
			Heartbeat:         25 * time.Millisecond,
		}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()

	deadline := time.Now().Add(4 * time.Second)
	for forensicsOK.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if forensicsOK.Load() == 0 {
		cancel()
		<-done
		t.Fatalf("expected initial forensics push to retry once hub became ready (heartbeats=%d, dfir_fails=%d, dfir_ok=%d)",
			heartbeatsSeen.Load(), forensicsFails.Load(), forensicsOK.Load())
	}

	// Let several more heartbeats run and verify forensics is not spammed after succeeding.
	time.Sleep(120 * time.Millisecond)
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("RunAgent returned error: %v", err)
	}
	if got := forensicsOK.Load(); got != 1 {
		t.Fatalf("expected exactly 1 initial forensics push after hub became ready, got %d", got)
	}
}
