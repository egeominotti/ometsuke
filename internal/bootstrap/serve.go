package bootstrap

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/replay"
	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/adapter/web"
	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/app/view"
)

const (
	// shutdownGrace is how long in-flight requests get to finish once the
	// server shuts down; what is still open then is closed. It is kept short
	// because net/http treats a connection that was opened but never sent a
	// request as busy for 5 seconds, which would hold a graceful shutdown for
	// that long.
	shutdownGrace     = 2 * time.Second
	readHeaderTimeout = 5 * time.Second
	// hubBuffer is how many entries each live viewer may fall behind before
	// it is reset. Ingest publishes a stored batch in one tight loop, so a
	// viewer that reads normally must hold several whole batches.
	hubBuffer = 4 * ingest.DefaultBatchSize
)

// Run listens on cfg.Listen and serves until ctx ends or a component fails.
// The console's one-time link is printed to link, the process's standard
// error.
func Run(ctx context.Context, cfg Config, log *slog.Logger, link io.Writer) error {
	if err := ValidateListen(cfg.Listen); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	return Serve(ctx, cfg, ln, log, link)
}

// Serve wires the adapters and use cases and serves the API and the console
// on ln, which must be bound to a loopback address. It opens the recording
// before it creates the data directory and the store, so a bad recording
// leaves nothing behind, and refuses a data directory another ometsuke
// holds. It logs "listening" only once it is about to serve. It ingests the
// recording while serving and keeps serving after the recording ends; ingest
// stops when ctx ends. Serve returns nil once ctx has ended and the server
// and ingest have stopped, or the error of the component that failed. The
// store is closed last, and ln is closed on every return. Once listening, it
// prints the console's link with this run's mutation token to link, once;
// a nil link prints nothing, and then nothing can be changed.
func Serve(ctx context.Context, cfg Config, ln net.Listener, log *slog.Logger, link io.Writer) (err error) {
	defer ln.Close()
	if err := boundToLoopback(ln.Addr()); err != nil {
		return err
	}
	if cfg.Replay == "" {
		// The live source and first run are wired by the agent supervisor;
		// until then a configuration without a recording cannot serve.
		return errors.New("this build reads only a recording: start Ometsuke with -replay")
	}
	rec, err := replay.Open(cfg.Replay, replay.Options{Speed: cfg.ReplaySpeed, Logger: log})
	if err != nil {
		return fmt.Errorf("open replay: %w", err)
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	unlock, err := lockDataDir(cfg.DataDir)
	if err != nil {
		return err
	}
	defer unlock()
	store, err := sqlite.Open(filepath.Join(cfg.DataDir, "ometsuke.db"), log)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer func() {
		if cerr := store.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close store: %w", cerr)
		}
	}()

	hub := live.NewHub(hubBuffer)
	ingestor := ingest.New(rec, rec, store, hub, ingest.Config{}, log)
	// The mutation token is new on every start and lives only in memory. It
	// is never in a page or an answer and never logged: the one-time link
	// printed below is its only way out, and the guard requires it.
	token := rand.Text()
	srv := newServer(func(shutdown <-chan struct{}) http.Handler {
		return httpapi.New(view.New(store), hub, shutdown, log, web.Handler(), token)
	})
	finished := func() {
		log.Info("replay finished", "stored", ingestor.Stored(), "skipped", rec.Skipped())
	}
	if link != nil {
		fmt.Fprintf(link, "Open the console: http://%s/#k=%s\n", ln.Addr(), token)
		log.Info("console link printed", "to", "standard error")
	}
	log.Info("listening", "addr", ln.Addr().String())
	return supervise(ctx, srv, ln, ingestor.Run, finished, log)
}

// boundToLoopback refuses a listener address that is not a loopback IP. The
// configured address was checked already, but a name such as localhost can
// resolve to anything.
func boundToLoopback(addr net.Addr) error {
	if tcp, ok := addr.(*net.TCPAddr); ok && tcp.IP.IsLoopback() {
		return nil
	}
	return fmt.Errorf("the listener is bound to %s, which is not loopback", addr)
}
