package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"
)

const serverIdleTimeout = 60 * time.Second

// newServer returns the HTTP server for the handler build makes. The channel
// build gets is closed when the server starts shutting down: the live streams
// watch it and end, since they would otherwise hold a graceful shutdown open,
// while every other request keeps its context and the grace to finish.
func newServer(build func(shutdown <-chan struct{}) http.Handler) *http.Server {
	shutdown := make(chan struct{})
	srv := &http.Server{Handler: build(shutdown), ReadHeaderTimeout: readHeaderTimeout, IdleTimeout: serverIdleTimeout}
	srv.RegisterOnShutdown(sync.OnceFunc(func() { close(shutdown) }))
	return srv
}

// shutdown stops srv gracefully: it stops accepting, gives the requests in
// flight up to shutdownGrace, closes what is left, and then waits for the
// Serve call that reports on serveC to return, unless serveC is nil.
func shutdown(srv *http.Server, serveC <-chan error, log *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Warn("graceful shutdown cut short", "err", err)
		_ = srv.Close()
	}
	if serveC != nil {
		<-serveC
	}
}

// supervise serves srv on ln and runs ingest until ctx ends or one of them
// fails; ingest ending without an error is no failure, and calls finished.
// It then shuts the server down and waits for ingest, which stops with ctx.
// It returns nil after ctx ended, or the failure. An ingest error is kept
// wherever it is read, also once ctx has ended, unless it is the
// cancellation itself; ingest errors carry their own "ingest:" prefix.
func supervise(ctx context.Context, srv *http.Server, ln net.Listener, ingest func(context.Context) error, finished func(), log *slog.Logger) error {
	serveC := make(chan error, 1)
	go func() { serveC <- srv.Serve(ln) }()
	ingestCtx, stopIngest := context.WithCancel(ctx)
	defer stopIngest()
	ingestC := make(chan error, 1)
	go func() { ingestC <- ingest(ingestCtx) }()

	var failure error
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case err := <-serveC:
			serveC = nil
			if !errors.Is(err, http.ErrServerClosed) {
				failure = fmt.Errorf("serve: %w", err)
			}
			break loop
		case err := <-ingestC:
			ingestC = nil
			if err == nil {
				finished()
				continue
			}
			failure = ingestFailure(err)
			break loop
		}
	}

	shutdown(srv, serveC, log)
	stopIngest()
	if ingestC != nil {
		failure = errors.Join(failure, ingestFailure(<-ingestC))
	}
	return failure
}

// ingestFailure is err, or nil when ingest only stopped because it was
// cancelled.
func ingestFailure(err error) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
