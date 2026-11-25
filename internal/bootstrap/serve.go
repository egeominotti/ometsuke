package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/replay"
	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/app/view"
)

const (
	// shutdownGrace is how long in-flight requests get to finish. It stays
	// well inside the 5 seconds a stop may take: net/http treats a connection
	// that was opened but never sent a request as busy for 5 seconds, which
	// would otherwise hold a graceful shutdown for that long.
	shutdownGrace     = 2 * time.Second
	readHeaderTimeout = 5 * time.Second
	// hubBuffer is how many entries each live viewer may fall behind before
	// it is reset. Ingest publishes a stored batch in one tight loop, so a
	// viewer that reads normally must hold several whole batches.
	hubBuffer = 4 * ingest.DefaultBatchSize
)

// Run listens on cfg.Listen and serves until ctx ends or a component fails.
func Run(ctx context.Context, cfg Config, log *slog.Logger) error {
	if err := ValidateListen(cfg.Listen); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	log.Info("listening", "addr", ln.Addr().String())
	return Serve(ctx, cfg, ln, log)
}

// Serve wires the adapters and use cases and serves the API on ln. It ingests
// the recording while serving; the server keeps serving after the recording
// ends. It returns nil once ctx ends and everything has stopped within 5
// seconds, or the error of the component that failed. The store is closed
// last, and ln is closed on every return.
func Serve(ctx context.Context, cfg Config, ln net.Listener, log *slog.Logger) (err error) {
	defer ln.Close()
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	store, err := sqlite.Open(filepath.Join(cfg.DataDir, "ometsuke.db"))
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer func() {
		if cerr := store.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close store: %w", cerr)
		}
	}()
	rec, err := replay.Open(cfg.Replay, replay.Options{Speed: cfg.ReplaySpeed, Logger: log})
	if err != nil {
		return fmt.Errorf("open replay: %w", err)
	}

	hub := live.NewHub(hubBuffer)
	ingestor := ingest.New(rec, rec, store, hub, ingest.Config{}, log)
	handler := httpapi.New(view.New(store), hub, log)

	// Request contexts derive from baseCtx so that cancelling it ends the
	// live streams, which would otherwise hold a graceful shutdown open.
	baseCtx, endStreams := context.WithCancel(context.WithoutCancel(ctx))
	defer endStreams()
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		BaseContext:       func(net.Listener) context.Context { return baseCtx },
	}
	serveC := make(chan error, 1)
	go func() { serveC <- srv.Serve(ln) }()
	ingestCtx, stopIngest := context.WithCancel(ctx)
	defer stopIngest()
	ingestC := make(chan error, 1)
	go func() { ingestC <- ingestor.Run(ingestCtx) }()

	// Run until ctx ends or a component fails. A finished recording is not a
	// failure: the server keeps serving what was ingested.
	var failure error
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case serr := <-serveC:
			serveC = nil
			if !errors.Is(serr, http.ErrServerClosed) {
				failure = fmt.Errorf("serve: %w", serr)
			}
			break loop
		case ierr := <-ingestC:
			ingestC = nil
			if ierr == nil {
				log.Info("replay finished")
				continue
			}
			if ctx.Err() == nil {
				failure = fmt.Errorf("ingest: %w", ierr)
			}
			break loop
		}
	}

	// Shut down: end the streams, stop accepting, then stop ingest.
	endStreams()
	sctx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if serr := srv.Shutdown(sctx); serr != nil {
		log.Warn("graceful shutdown cut short", "err", serr)
		_ = srv.Close()
	}
	if serveC != nil {
		<-serveC
	}
	stopIngest()
	if ingestC != nil {
		if ierr := <-ingestC; ierr != nil && !errors.Is(ierr, context.Canceled) {
			failure = errors.Join(failure, fmt.Errorf("ingest: %w", ierr))
		}
	}
	return failure
}
