// Package errs holds the sentinel errors shared across the domain.
package errs

import "errors"

var (
	// ErrNotFound reports that a requested item does not exist.
	ErrNotFound = errors.New("not found")
	// ErrInvalid reports that a value failed validation.
	ErrInvalid = errors.New("invalid")
)
