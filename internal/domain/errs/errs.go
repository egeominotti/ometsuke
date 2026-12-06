// Package errs holds the sentinel errors shared across the domain, and the
// errors that carry the words a person reads about them.
package errs

import "errors"

var (
	// ErrNotFound reports that a requested item does not exist.
	ErrNotFound = errors.New("not found")
	// ErrInvalid reports that a value failed validation.
	ErrInvalid = errors.New("invalid")
	// ErrConflict reports a request that the current state refuses, such as
	// sealing a case twice.
	ErrConflict = errors.New("conflict")
	// ErrSealRequired reports an act that needs a seal, an operator and a
	// reason, and was asked for without one.
	ErrSealRequired = errors.New("seal required")
	// ErrBudgetExhausted reports that today's budget for the judge and the
	// model is spent.
	ErrBudgetExhausted = errors.New("budget exhausted")
	// ErrNotConfigured reports an area whose source is not configured: a
	// state, not a failure.
	ErrNotConfigured = errors.New("not configured")
	// ErrUnavailable reports that a dependency, such as Tetragon, failed.
	ErrUnavailable = errors.New("unavailable")
)

// worded is an error of a kind that carries the sentence a person reads: a
// heading, and what is wrong or what to do.
type worded struct {
	kind          error
	title, detail string
}

func (e *worded) Error() string {
	if e.detail == "" {
		return e.title
	}
	return e.title + ": " + e.detail
}

// Is makes errors.Is match the error's kind.
func (e *worded) Is(target error) bool { return target == e.kind }

// NotConfigured is an ErrNotConfigured that carries the heading and what to
// set (contract section 2).
func NotConfigured(title, detail string) error {
	return &worded{kind: ErrNotConfigured, title: title, detail: detail}
}

// Unavailable is an ErrUnavailable that carries the dependency's sentence
// and what is wrong.
func Unavailable(title, detail string) error {
	return &worded{kind: ErrUnavailable, title: title, detail: detail}
}

// Conflict is an ErrConflict that carries its own sentence and why.
func Conflict(title, detail string) error {
	return &worded{kind: ErrConflict, title: title, detail: detail}
}

// Invalid is an ErrInvalid that carries its own sentence and what a valid
// value looks like.
func Invalid(title, detail string) error {
	return &worded{kind: ErrInvalid, title: title, detail: detail}
}

// NotFound is an ErrNotFound that carries its own heading and detail.
func NotFound(title, detail string) error {
	return &worded{kind: ErrNotFound, title: title, detail: detail}
}

// Words returns the title and detail of an error built by NotConfigured,
// Unavailable, Conflict, Invalid or NotFound, also when it is wrapped.
func Words(err error) (title, detail string, ok bool) {
	if w, found := errors.AsType[*worded](err); found {
		return w.title, w.detail, true
	}
	return "", "", false
}
