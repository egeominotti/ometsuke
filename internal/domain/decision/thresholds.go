// Package decision holds the decision graph: the steps an entry is walked
// through, the thresholds that turn a judge's probability into an answer,
// and the route an entry took, with its confidence. The graph decides the
// route; the oracle only answers the questions it is asked.
package decision

import (
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Answer is what a step answered.
type Answer string

// The answers a step can give.
const (
	Yes       Answer = "yes"
	No        Answer = "no"
	Uncertain Answer = "uncertain"
)

// Thresholds turn a probability into an answer: at or under No it is no,
// at or over Yes it is yes, and between them uncertain.
type Thresholds struct{ No, Yes float64 }

// NewThresholds holds no and yes when 0 <= no < yes <= 1; anything else,
// NaN included, is errs.ErrInvalid.
func NewThresholds(no, yes float64) (Thresholds, error) {
	if err := checkThresholds(no, yes); err != nil {
		return Thresholds{}, fmt.Errorf("%w: %w", err, errs.ErrInvalid)
	}
	return Thresholds{No: no, Yes: yes}, nil
}

// checkThresholds says what is wrong with no and yes, if anything.
func checkThresholds(no, yes float64) error {
	// Written so that NaN, which fails every comparison, fails the test.
	if !(no >= 0 && no < yes && yes <= 1) {
		return fmt.Errorf("thresholds no %v and yes %v: want 0 <= no < yes <= 1", no, yes)
	}
	return nil
}

// Verdict is the answer for probability p. A NaN is uncertain.
func (t Thresholds) Verdict(p float64) Answer {
	switch {
	case p <= t.No:
		return No
	case p >= t.Yes:
		return Yes
	}
	return Uncertain
}
