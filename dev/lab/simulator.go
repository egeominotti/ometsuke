package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
)

const recording = "testdata/recordings/checkout-attack.jsonl"

type emission struct {
	ObservedAt time.Time `json:"observed_at"`
	ID         string    `json:"alert_id"`
}

func writeJSON(w io.Writer, v any) error { return json.NewEncoder(w).Encode(v) }

func simulate(parent context.Context) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	if err := prepareSimulatorSockets(socketDir); err != nil {
		return err
	}
	fake, err := tetragontest.Serve(ctx, socketDir+"tetragon.sock", tetragontest.Options{Recording: recording, PolicySchema: policyschema.New()})
	if err != nil {
		return err
	}
	defer fake.Stop()
	mux := http.NewServeMux()
	inbox := new(devInbox)
	if err := startReceivers(ctx, mux, inbox); err != nil {
		return err
	}
	registerS3WORMReceiver(mux)
	metrics, err := os.ReadFile("metrics.txt")
	if err != nil {
		return err
	}
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = w.Write(metrics)
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /inbox", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = writeJSON(w, inbox.snapshot())
	})
	mux.HandleFunc("POST /emit", func(w http.ResponseWriter, r *http.Request) {
		if err := connected(r.Context()); err != nil {
			http.Error(w, "waiting for the console to subscribe", 503)
			return
		}
		now := time.Now().UTC()
		// A synthetic record only. The path is never executed.
		exec := base64.StdEncoding.EncodeToString([]byte(rand.Text()))
		fake.Send(fmt.Sprintf(`{"node_name":"compose-lab","time":%q,"process_exec":{"process":{"exec_id":%q,"pid":4242,"binary":"/tmp/ometsuke-dev-event"}}}`, now.Format(time.RFC3339Nano), exec))
		event, err := awaitRecorded(r.Context(), now)
		if err != nil {
			http.Error(w, "the console did not acknowledge the synthetic event", http.StatusServiceUnavailable)
			return
		}
		replyJSON(w, event)
	})
	docker, err := fakeDocker()
	if err != nil {
		return err
	}
	type listener struct {
		network, addr string
		handler       http.Handler
	}
	finished := make(chan error, 3)
	var group sync.WaitGroup
	defer func() { cancel(); group.Wait() }()
	for _, l := range []listener{{"tcp", mockAddr, mux}, {"unix", socketDir + "docker.sock", docker}} {
		ln, err := net.Listen(l.network, l.addr)
		if err != nil {
			return err
		}
		srv := &http.Server{Handler: l.handler, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, MaxHeaderBytes: 8192}
		group.Go(func() { <-ctx.Done(); _ = srv.Close() })
		group.Go(func() { finished <- srv.Serve(ln) })
	}
	group.Go(func() { finished <- serveGateway(ctx, linkPath) })
	select {
	case <-ctx.Done():
		return nil
	case err := <-finished:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func prepareSimulatorSockets(dir string) error {
	for _, name := range []string{"tetragon.sock", "docker.sock"} {
		if err := removeStaleSocket(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

func fakeDocker() (http.Handler, error) {
	data, err := os.ReadFile(recording + ".containers.json")
	if err != nil {
		return nil, err
	}
	var containers map[string]struct{ Name, Image string }
	if err := json.Unmarshal(data, &containers); err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /containers/{id}/json", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		c, ok := containers[id]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = writeJSON(w, map[string]any{"Id": id, "Name": "/" + c.Name, "Config": map[string]string{"Image": c.Image}})
	})
	return mux, nil
}
