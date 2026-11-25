package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// problemFor is the only place an error becomes a status, following the
// table of contract section 1. An error that carries its own words
// (errs.NotConfigured, errs.Unavailable, errs.Conflict, errs.Invalid) sends them; invalid
// requests and missing items say why; anything else is reported without
// detail or code, so internal errors never reach the client.
func problemFor(err error) (int, apitypes.Problem) {
	switch {
	case errors.Is(err, errs.ErrSealRequired):
		return withDetail(http.StatusBadRequest, apitypes.ProblemCodeSealRequired, "A seal needs a reason", err)
	case errors.Is(err, errs.ErrInvalid):
		if _, _, ok := errs.Words(err); ok {
			return worded(http.StatusBadRequest, apitypes.ProblemCodeInvalid, "Invalid request", err)
		}
		return withDetail(http.StatusBadRequest, apitypes.ProblemCodeInvalid, "Invalid request", err)
	case errors.Is(err, errs.ErrNotFound):
		return withDetail(http.StatusNotFound, apitypes.ProblemCodeNotFound, "Not found", err)
	case errors.Is(err, errs.ErrBudgetExhausted):
		return worded(http.StatusConflict, apitypes.ProblemCodeBudgetExhausted, "Today's budget is spent", nil)
	case errors.Is(err, errs.ErrConflict):
		return worded(http.StatusConflict, apitypes.ProblemCodeConflict, "Conflict", err)
	case errors.Is(err, errs.ErrUnavailable):
		return worded(http.StatusBadGateway, apitypes.ProblemCodeUnavailable, "A dependency did not answer", err)
	case errors.Is(err, errs.ErrNotConfigured):
		return worded(http.StatusServiceUnavailable, apitypes.ProblemCodeNotConfigured, "Not configured", err)
	}
	return http.StatusInternalServerError, apitypes.Problem{
		Status: http.StatusInternalServerError,
		Title:  "Unavailable",
	}
}

// withDetail is the problem of status and code with err's text as detail.
func withDetail(status int, code apitypes.ProblemCode, title string, err error) (int, apitypes.Problem) {
	detail := err.Error()
	return status, apitypes.Problem{Status: status, Code: &code, Title: title, Detail: &detail}
}

// worded is the problem of status and code in the words err carries, or
// titled fallback with no detail when it carries none.
func worded(status int, code apitypes.ProblemCode, fallback string, err error) (int, apitypes.Problem) {
	p := apitypes.Problem{Status: status, Code: &code, Title: fallback}
	if title, detail, ok := errs.Words(err); ok {
		p.Title = title
		if detail != "" {
			p.Detail = &detail
		}
	}
	return status, p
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
// limit that is not a number, as an invalid request. A body encoding/json
// could not decode is answered in words, as exactBody answers one.
func (s *server) badRequest(w http.ResponseWriter, r *http.Request, err error) {
	_, syntax := errors.AsType[*json.SyntaxError](err)
	typeErr, typed := errors.AsType[*json.UnmarshalTypeError](err)
	switch {
	case syntax || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) || typed && typeErr.Field == "":
		s.writeError(w, r, errs.Invalid(invalidTitle, "The body must be one JSON object."))
	case typed:
		s.writeError(w, r, errs.Invalid(invalidTitle, wrongProperty))
	default:
		s.writeError(w, r, fmt.Errorf("%w: %w", err, errs.ErrInvalid))
	}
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
