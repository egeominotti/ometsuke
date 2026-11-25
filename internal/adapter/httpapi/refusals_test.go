package httpapi

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

func TestARefusalIsLoggedOncePerCodePerSecondWithACount(t *testing.T) {
	at := time.Date(2026, 11, 25, 14, 0, 0, 0, time.UTC)
	r := newRefusals(func() time.Time { return at })
	type step struct {
		after time.Duration
		code  apitypes.ProblemCode
		log   bool
		held  int
	}
	for i, s := range []step{
		{0, apitypes.ProblemCodeForbiddenOrigin, true, 0},
		{100 * time.Millisecond, apitypes.ProblemCodeForbiddenOrigin, false, 0},
		{100 * time.Millisecond, apitypes.ProblemCodeForbiddenOrigin, false, 0},
		{0, apitypes.ProblemCodeForbiddenToken, true, 0},
		{900 * time.Millisecond, apitypes.ProblemCodeForbiddenOrigin, true, 2},
		{0, apitypes.ProblemCodeForbiddenOrigin, false, 0},
		{5 * time.Second, apitypes.ProblemCodeForbiddenOrigin, true, 1},
	} {
		at = at.Add(s.after)
		log, held := r.note(s.code)
		if log != s.log || held != s.held {
			t.Errorf("step %d (%s): note = %v, %d; want %v, %d", i, s.code, log, held, s.log, s.held)
		}
	}
}
