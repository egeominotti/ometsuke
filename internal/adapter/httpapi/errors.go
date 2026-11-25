package httpapi

import (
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
// unexpected. It is the error handler of the generated strict server.
func (s *server) writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, p := problemFor(err)
	if status == http.StatusInternalServerError {
		s.log.ErrorContext(r.Context(), "request failed",
			"method", r.Method, "path", r.URL.Path, "err", err)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(p); err != nil {
		s.log.DebugContext(r.Context(), "write problem", "path", r.URL.Path, "err", err)
	}
}

// badRequest answers a request the generated code could not bind, such as a
// limit that is not a number, as an invalid request.
func (s *server) badRequest(w http.ResponseWriter, r *http.Request, err error) {
	s.writeError(w, r, fmt.Errorf("%w: %w", err, errs.ErrInvalid))
}
