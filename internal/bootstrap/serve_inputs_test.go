package bootstrap

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// lockedBuffer is a log destination the test can read while Serve writes.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

var discard = slog.New(slog.DiscardHandler)

// otherAddr is a loopback listener that reports a different address.
type otherAddr struct {
	net.Listener
	addr net.Addr
}

func (l otherAddr) Addr() net.Addr { return l.addr }

func TestServeRefusesAListenerNotOnLoopback(t *testing.T) {
	data := filepath.Join(t.TempDir(), "data")
	ln := otherAddr{Listener: listen(t), addr: &net.TCPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 7070}}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := Serve(ctx, Config{DataDir: data, Replay: fixture}, ln, discard)
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("Serve = %v, want an error naming loopback", err)
	}
	if _, err := os.Stat(data); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the data directory was created: %v", err)
	}
}

func TestRunWithAMissingReplayCreatesNothing(t *testing.T) {
	var logs lockedBuffer
	data := filepath.Join(t.TempDir(), "data")
	cfg := Config{Listen: "127.0.0.1:0", DataDir: data, Replay: filepath.Join(t.TempDir(), "missing.jsonl")}
	err := Run(context.Background(), cfg, slog.New(slog.NewTextHandler(&logs, nil)))
	if err == nil || !strings.Contains(err.Error(), "open replay") {
		t.Fatalf("Run = %v, want an open replay error", err)
	}
	if _, err := os.Stat(data); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the data directory was created: %v", err)
	}
	if strings.Contains(logs.String(), "listening") {
		t.Errorf("logged listening for a run that never served: %s", logs.String())
	}
}

func TestServeReturnsTheIngestError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cfg := Config{DataDir: filepath.Join(t.TempDir(), "data"), Replay: t.TempDir()}
	err := Serve(ctx, cfg, listen(t), discard)
	if err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Fatalf("Serve = %v, want the read error of the replay", err)
	}
	if strings.Contains(err.Error(), "ingest: ingest:") {
		t.Errorf("error %q repeats its prefix", err)
	}
}

func TestServeLogsWhatTheReplayStoredAndSkipped(t *testing.T) {
	var logs lockedBuffer
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	cfg := Config{DataDir: filepath.Join(t.TempDir(), "data"), Replay: fixture}
	go func() { done <- Serve(ctx, cfg, listen(t), slog.New(slog.NewTextHandler(&logs, nil))) }()
	defer func() { cancel(); <-done }()

	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(logs.String(), "replay finished") {
		if time.Now().After(deadline) {
			t.Fatalf("no replay finished within 5 s: %s", logs.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(logs.String(), `msg="replay finished" stored=11 skipped=0`) {
		t.Errorf("replay finished without the counts: %s", logs.String())
	}
}
