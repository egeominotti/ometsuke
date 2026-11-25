package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// problemFor is the only place an error becomes a status. Invalid requests
// and missing items say why; anything else is reported without detail, so
// internal errors never reach the client.
func problemFor(err error) (int, apitypes.Problem) {
	switch {
	case errors.Is(err, errs.ErrInvalid):
		return withDetail(http.StatusBadRequest, "Invalid request", err)
	case errors.Is(err, errs.ErrNotFound):
		return withDetail(http.StatusNotFound, "Not found", err)
	}
	return http.StatusInternalServerError, apitypes.Problem{
		Status: http.StatusInternalServerError,
		Title:  "Unavailable",
	}
}

func withDetail(status int, title string, err error) (int, apitypes.Problem) {
	detail := err.Error()
	return status, apitypes.Problem{Status: status, Title: title, Detail: &detail}
}

// writeError answers with the problem for err, logging err when it is
// unexpected. It is the error handler of the generated strict server. A
// response that has already started gets nothing more written. A request
// the client cancelled is logged at debug, not as a failure, but still gets
// its problem: a client that only half-closed the connection is still
// reading, and must never see an empty success.
func (s *server) writeError(w http.ResponseWriter, r *http.Request, err error) {
	if responseStarted(w) {
		s.log.DebugContext(r.Context(), "response cut short",
			"method", r.Method, "path", r.URL.Path, "err", err)
		return
	}
	status, p := problemFor(err)
	switch {
	case errors.Is(err, context.Canceled) && r.Context().Err() != nil:
		s.log.DebugContext(r.Context(), "request cancelled by the client",
			"method", r.Method, "path", r.URL.Path, "err", err)
	case status == http.StatusInternalServerError:
		s.log.ErrorContext(r.Context(), "request failed",
			"method", r.Method, "path", r.URL.Path, "err", err)
	}
	s.writeProblem(w, r, p)
}

// writeProblem sends p as an application/problem+json document.
func (s *server) writeProblem(w http.ResponseWriter, r *http.Request, p apitypes.Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	if err := json.NewEncoder(w).Encode(p); err != nil {
		s.log.DebugContext(r.Context(), "write problem", "path", r.URL.Path, "err", err)
	}
}

// badRequest answers a request the generated code could not bind, such as a
// limit that is not a number, as an invalid request.
func (s *server) badRequest(w http.ResponseWriter, r *http.Request, err error) {
	s.writeError(w, r, fmt.Errorf("%w: %w", err, errs.ErrInvalid))
}

// startWriter records whether the response has started, so an error that
// comes after it never writes a second response into the first.
type startWriter struct {
	http.ResponseWriter
	started bool
}

func (w *startWriter) WriteHeader(status int) {
	w.started = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *startWriter) Write(b []byte) (int, error) {
	w.started = true
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (w *startWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// trackStart is the middleware of every contract operation: it hands the
// operation a startWriter.
func trackStart(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(&startWriter{ResponseWriter: w}, r)
	})
}

// responseStarted reports whether a status or body was already sent on w.
func responseStarted(w http.ResponseWriter) bool {
	sw, ok := w.(*startWriter)
	return ok && sw.started
}
