// Package httpapi serves the ledger over HTTP: the operations of
// api/openapi.yaml through the generated strict server, and the live stream
// of new entries as server-sent events. Every path outside /api goes to the
// console handler it is given, behind the same Host check and with the same
// security headers.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// server implements the generated strict server interface and the stream.
type server struct {
	viewer   app.Viewer
	feed     app.Feed
	shutdown <-chan struct{}
	log      *slog.Logger
	// token is this run's mutation token, which guarded requires.
	token string
	// refusals limits the guard's log lines.
	refusals *refusals
}

var _ apitypes.StrictServerInterface = (*server)(nil)

// New returns the HTTP API: the contract's operations and GET /api/v1/stream
// on one mux, and console, which answers every path outside /api; a nil
// console serves the API only. Both are behind one check that the request
// names a loopback host, and every response carries the security headers.
// Open streams end when shutdown is closed, which only the stream watches,
// so the server's other requests keep their grace; a nil shutdown never
// fires. A nil log means slog.Default(). A request that changes something
// passes guarded, which requires token, the per-run token the console's
// page carries; with an empty token no such request is accepted.
func New(v app.Viewer, f app.Feed, shutdown <-chan struct{}, log *slog.Logger, console http.Handler, token string) http.Handler {
	if log == nil {
		log = slog.Default()
	}
	s := &server{viewer: v, feed: f, shutdown: shutdown, log: log, token: token, refusals: newRefusals(time.Now)}
	mux := http.NewServeMux()
	strict := apitypes.NewStrictHandlerWithOptions(s, nil, apitypes.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  s.badRequest,
		ResponseErrorHandlerFunc: s.writeError,
	})
	apitypes.HandlerWithOptions(strict, apitypes.StdHTTPServerOptions{
		BaseRouter:       mux,
		Middlewares:      []apitypes.MiddlewareFunc{trackStart},
		ErrorHandlerFunc: s.badRequest,
	})
	// Without a method in the pattern, so that the handler, not the mux's
	// GET-also-matches-HEAD rule, decides: only GET subscribes.
	mux.HandleFunc("/api/v1/stream", s.stream)
	return secured(s.loopbackOnly(s.guarded(routed(mux, console))))
}

// ListEntries answers listEntries. Errors go to the strict server's error
// handler, writeError.
func (s *server) ListEntries(ctx context.Context, req apitypes.ListEntriesRequestObject) (apitypes.ListEntriesResponseObject, error) {
	q, err := apitypes.ToQuery(req.Params)
	if err != nil {
		return nil, err
	}
	page, err := s.viewer.Entries(ctx, q)
	if err != nil {
		return nil, err
	}
	return apitypes.ListEntries200JSONResponse(apitypes.FromPage(page)), nil
}

// GetEntry answers getEntry.
func (s *server) GetEntry(ctx context.Context, req apitypes.GetEntryRequestObject) (apitypes.GetEntryResponseObject, error) {
	d, err := s.viewer.Entry(ctx, ledger.EntryID(req.ID))
	if err != nil {
		return nil, err
	}
	return apitypes.GetEntry200JSONResponse(apitypes.FromDetail(d)), nil
}

// GetContainerTree answers getContainerTree.
func (s *server) GetContainerTree(ctx context.Context, req apitypes.GetContainerTreeRequestObject) (apitypes.GetContainerTreeResponseObject, error) {
	tree, err := s.viewer.Tree(ctx, ledger.ContainerID(req.ID))
	if err != nil {
		return nil, err
	}
	return apitypes.GetContainerTree200JSONResponse(apitypes.FromTree(tree)), nil
}
