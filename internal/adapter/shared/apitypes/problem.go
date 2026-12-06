package apitypes

import (
	"errors"
	"net/http"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// ProblemFor is the only place an error becomes a status, following the
// table of contract section 1. An error that carries its own words
// (errs.NotConfigured, errs.Unavailable, errs.Conflict, errs.Invalid) sends them; invalid
// requests and missing items say why; anything else is reported without
// detail or code, so internal errors never reach the client.
func ProblemFor(err error) (int, Problem) {
	switch {
	case errors.Is(err, errs.ErrSealRequired):
		return withDetail(http.StatusBadRequest, ProblemCodeSealRequired, "A seal needs a reason", err)
	case errors.Is(err, errs.ErrInvalid):
		if _, _, ok := errs.Words(err); ok {
			return worded(http.StatusBadRequest, ProblemCodeInvalid, "Invalid request", err)
		}
		return withDetail(http.StatusBadRequest, ProblemCodeInvalid, "Invalid request", err)
	case errors.Is(err, errs.ErrNotFound):
		if _, _, ok := errs.Words(err); ok {
			return worded(http.StatusNotFound, ProblemCodeNotFound, "Not found", err)
		}
		return withDetail(http.StatusNotFound, ProblemCodeNotFound, "Not found", err)
	case errors.Is(err, errs.ErrBudgetExhausted):
		return worded(http.StatusConflict, ProblemCodeBudgetExhausted, "Today's budget is spent", nil)
	case errors.Is(err, errs.ErrConflict):
		return worded(http.StatusConflict, ProblemCodeConflict, "Conflict", err)
	case errors.Is(err, errs.ErrUnavailable):
		return worded(http.StatusBadGateway, ProblemCodeUnavailable, "A dependency did not answer", err)
	case errors.Is(err, errs.ErrNotConfigured):
		return worded(http.StatusServiceUnavailable, ProblemCodeNotConfigured, "Not configured", err)
	}
	return http.StatusInternalServerError, Problem{
		Status: http.StatusInternalServerError,
		Title:  "Unavailable",
	}
}

// withDetail is the problem of status and code with err's text as detail.
func withDetail(status int, code ProblemCode, title string, err error) (int, Problem) {
	detail := err.Error()
	return status, Problem{Status: status, Code: &code, Title: title, Detail: &detail}
}

// worded is the problem of status and code in the words err carries, or
// titled fallback with no detail when it carries none.
func worded(status int, code ProblemCode, fallback string, err error) (int, Problem) {
	p := Problem{Status: status, Code: &code, Title: fallback}
	if title, detail, ok := errs.Words(err); ok {
		p.Title = title
		if detail != "" {
			p.Detail = &detail
		}
	}
	return status, p
}
