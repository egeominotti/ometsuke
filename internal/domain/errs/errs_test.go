package errs_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestWordedErrorsKeepTheirKindAndWords(t *testing.T) {
	for _, tc := range []struct {
		name string
		make func(title, detail string) error
		kind error
	}{
		{"NotConfigured", errs.NotConfigured, errs.ErrNotConfigured},
		{"Unavailable", errs.Unavailable, errs.ErrUnavailable},
		{"Conflict", errs.Conflict, errs.ErrConflict},
		{"Invalid", errs.Invalid, errs.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.make("a", "b")
			for _, e := range []error{err, fmt.Errorf("x: %w", err)} {
				if !errors.Is(e, tc.kind) {
					t.Errorf("errors.Is(%v, %v) = false", e, tc.kind)
				}
				title, detail, ok := errs.Words(e)
				if title != "a" || detail != "b" || !ok {
					t.Errorf("Words(%v) = %q, %q, %v; want \"a\", \"b\", true", e, title, detail, ok)
				}
			}
			for _, other := range []error{errs.ErrNotFound, errs.ErrInvalid, errs.ErrSealRequired, errs.ErrBudgetExhausted} {
				if other != tc.kind && errors.Is(err, other) {
					t.Errorf("errors.Is(%v, %v) = true", err, other)
				}
			}
		})
	}
}

func TestWordsOfAnErrorWithoutWords(t *testing.T) {
	for _, err := range []error{errs.ErrNotFound, errs.ErrNotConfigured, fmt.Errorf("x: %w", errs.ErrConflict), nil} {
		if title, detail, ok := errs.Words(err); ok || title != "" || detail != "" {
			t.Errorf("Words(%v) = %q, %q, %v; want not ok", err, title, detail, ok)
		}
	}
}

func TestWordedErrorReadsAsItsWords(t *testing.T) {
	if got := errs.NotConfigured("Not connected to Tetragon", "Start it.").Error(); got != "Not connected to Tetragon: Start it." {
		t.Errorf("Error() = %q", got)
	}
	if got := errs.Unavailable("Tetragon did not answer", "").Error(); got != "Tetragon did not answer" {
		t.Errorf("Error() without a detail = %q", got)
	}
}

func TestSentinelsAreDistinct(t *testing.T) {
	all := []error{errs.ErrNotFound, errs.ErrInvalid, errs.ErrConflict, errs.ErrSealRequired,
		errs.ErrBudgetExhausted, errs.ErrNotConfigured, errs.ErrUnavailable}
	for i, a := range all {
		for j, b := range all {
			if i != j && errors.Is(a, b) {
				t.Errorf("errors.Is(%v, %v) = true", a, b)
			}
		}
	}
}
