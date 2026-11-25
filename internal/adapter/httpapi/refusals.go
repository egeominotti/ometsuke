package httpapi

import (
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// refusals keeps the guard's log to one line per problem code per second,
// so that a page or a program hammering the port cannot flood it; each
// line counts the refusals of its code that were not logged since the
// last one.
type refusals struct {
	mu   sync.Mutex
	now  func() time.Time
	last map[apitypes.ProblemCode]time.Time
	held map[apitypes.ProblemCode]int
}

func newRefusals(now func() time.Time) *refusals {
	return &refusals{now: now, last: map[apitypes.ProblemCode]time.Time{}, held: map[apitypes.ProblemCode]int{}}
}

// note records one refusal of code. It reports whether to log it and, if
// so, how many refusals of code were held back since its last line.
func (r *refusals) note(code apitypes.ProblemCode) (log bool, held int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	if last, ok := r.last[code]; ok && now.Sub(last) < time.Second {
		r.held[code]++
		return false, 0
	}
	held = r.held[code]
	r.last[code], r.held[code] = now, 0
	return true, held
}
