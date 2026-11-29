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
	// FromAgent: an MCP agent submitted a non-enforcing proposal.
	FromAgent ReasonSource = "agent"
	// FromSettings is the operator's explicit save in the provider form.
	FromSettings ReasonSource = "settings"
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
	reason = strings.TrimSpace(reason)
	s := Seal{By: by, At: at, Verdict: v, Reason: reason, Source: source(reason, strings.TrimSpace(draft))}
	if err := s.Check(); err != nil {
		return Seal{}, err
	}
	return s, nil
}

// Check validates a seal when it crosses a boundary with exported fields.
// The constructor derives the provenance from the operator's draft.
func (s Seal) Check() error {
	if s.By.Kind != KindOperator || strings.TrimSpace(s.By.Name) == "" {
		return fmt.Errorf("%w: only an operator can seal, not %s %q", errs.ErrSealRequired, s.By.Kind, s.By.Name)
	}
	trimmed := strings.TrimSpace(s.Reason)
	if trimmed == "" {
		return fmt.Errorf("%w: write why you seal it", errs.ErrSealRequired)
	}
	if s.Verdict != Approved && s.Verdict != Rejected {
		return errs.Invalid("A seal approves or rejects", fmt.Sprintf("The verdict %q is neither approved nor rejected.", s.Verdict))
	}
	if s.At.IsZero() {
		return errs.Invalid("A seal needs its time", "The seal was given no time.")
	}
	if err := checkTime(s.At); err != nil {
		return err
	}
	if n := utf8.RuneCountInString(s.Reason); n > MaxReason {
		return errs.Invalid("The reason is too long", fmt.Sprintf("A reason holds at most %d characters; this one has %d.", MaxReason, n))
	}
	if s.Reason != trimmed {
		return fmt.Errorf("%w: the seal's reason has surrounding whitespace", errs.ErrInvalid)
	}
	switch s.Source {
	case Written, DraftAccepted, DraftEdited:
		return nil
	default:
		return fmt.Errorf("%w: the seal needs an operator's reason source", errs.ErrInvalid)
	}
}

// Audit timestamps are stored as signed Unix nanoseconds.
func checkTime(at time.Time) error {
	if !at.Equal(time.Unix(0, at.UnixNano())) {
		return fmt.Errorf("%w: the audit time is outside the Unix nanosecond range", errs.ErrInvalid)
	}
	return nil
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
