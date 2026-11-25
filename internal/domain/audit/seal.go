package audit

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// MaxReason is the longest reason a seal keeps, in characters.
const MaxReason = 2000

// Verdict is what was decided.
type Verdict string

// The verdicts. Only a person approves or rejects; Machine marks what
// Ometsuke did by itself.
const (
	Approved Verdict = "approved"
	Rejected Verdict = "rejected"
	Machine  Verdict = "machine"
)

// ReasonSource is where a reason came from (README, decision 10).
type ReasonSource string

// The sources of a reason.
const (
	// Written: Ometsuke offered no draft; the operator wrote the reason.
	Written ReasonSource = "written"
	// DraftAccepted: the operator sent Ometsuke's draft back unchanged.
	DraftAccepted ReasonSource = "draft-accepted"
	// DraftEdited: the operator changed Ometsuke's draft.
	DraftEdited ReasonSource = "draft-edited"
	// FromMachine: Ometsuke gave the reason for its own act.
	FromMachine ReasonSource = "machine"
)

// Seal is a person's decision: who, when, what and why. NewSeal is the only
// way to one.
type Seal struct {
	By      Actor
	At      time.Time
	Verdict Verdict
	Reason  string
	Source  ReasonSource
}

// NewSeal is the only way to a Seal. It refuses, with errs.ErrSealRequired,
// an actor that is not an operator with a name and a reason that is blank;
// with errs.ErrInvalid a verdict other than approved or rejected, a zero
// time, and a reason over MaxReason characters. draft is what Ometsuke
// offered the operator, "" when it offered nothing: the reason equal to it,
// both trimmed, is DraftAccepted, any other is DraftEdited, and without a
// draft it is Written. The reason is kept trimmed.
func NewSeal(by Actor, at time.Time, v Verdict, reason, draft string) (Seal, error) {
	if by.Kind != KindOperator || strings.TrimSpace(by.Name) == "" {
		return Seal{}, fmt.Errorf("%w: only an operator can seal, not %s %q", errs.ErrSealRequired, by.Kind, by.Name)
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Seal{}, fmt.Errorf("%w: write why you seal it", errs.ErrSealRequired)
	}
	if v != Approved && v != Rejected {
		return Seal{}, errs.Invalid("A seal approves or rejects", fmt.Sprintf("The verdict %q is neither approved nor rejected.", v))
	}
	if at.IsZero() {
		return Seal{}, errs.Invalid("A seal needs its time", "The seal was given no time.")
	}
	if n := utf8.RuneCountInString(reason); n > MaxReason {
		return Seal{}, errs.Invalid("The reason is too long", fmt.Sprintf("A reason holds at most %d characters; this one has %d.", MaxReason, n))
	}
	return Seal{By: by, At: at, Verdict: v, Reason: reason, Source: source(reason, strings.TrimSpace(draft))}, nil
}

// source is where reason came from, given the draft Ometsuke offered; both
// are trimmed.
func source(reason, draft string) ReasonSource {
	switch draft {
	case "":
		return Written
	case reason:
		return DraftAccepted
	}
	return DraftEdited
}
