package audit_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

var sealAt = time.Date(2026, 11, 25, 14, 2, 11, 0, time.UTC)

func TestAnOperatorWithAReasonSeals(t *testing.T) {
	s, err := audit.NewSeal(audit.Operator("ada"), sealAt, audit.Approved, "Not expected in a database container.", "")
	if err != nil {
		t.Fatalf("NewSeal: %v", err)
	}
	want := audit.Seal{By: audit.Operator("ada"), At: sealAt, Verdict: audit.Approved,
		Reason: "Not expected in a database container.", Source: audit.Written}
	if s != want {
		t.Errorf("seal = %+v, want %+v", s, want)
	}
	if s, err := audit.NewSeal(audit.Operator("ada"), sealAt, audit.Rejected, "Known backup job.", ""); err != nil || s.Verdict != audit.Rejected {
		t.Errorf("a rejection = %+v, %v", s, err)
	}
}

func TestOnlyAnOperatorSeals(t *testing.T) {
	for _, by := range []audit.Actor{audit.Agent("claude"), audit.Ometsuke(), audit.Operator(""), audit.Operator("  "), {}, {Kind: "root", Name: "x"}} {
		if _, err := audit.NewSeal(by, sealAt, audit.Approved, "a reason", ""); !errors.Is(err, errs.ErrSealRequired) {
			t.Errorf("NewSeal by %+v = %v, want errs.ErrSealRequired", by, err)
		}
	}
}

func TestABlankReasonIsRefused(t *testing.T) {
	for _, reason := range []string{"", "  \n", "\t"} {
		if _, err := audit.NewSeal(audit.Operator("ada"), sealAt, audit.Approved, reason, "a draft"); !errors.Is(err, errs.ErrSealRequired) {
			t.Errorf("NewSeal(%q) = %v, want errs.ErrSealRequired", reason, err)
		}
	}
}

func TestASealOutOfShapeIsInvalid(t *testing.T) {
	op := audit.Operator("ada")
	for _, tc := range []struct {
		name string
		at   time.Time
		v    audit.Verdict
		why  string
	}{
		{"a reason of 2,001 characters", sealAt, audit.Approved, strings.Repeat("é", 2001)},
		{"the machine verdict", sealAt, audit.Machine, "a reason"},
		{"an unknown verdict", sealAt, "maybe", "a reason"},
		{"no verdict", sealAt, "", "a reason"},
		{"a zero time", time.Time{}, audit.Approved, "a reason"},
	} {
		_, err := audit.NewSeal(op, tc.at, tc.v, tc.why, "")
		if !errors.Is(err, errs.ErrInvalid) || errors.Is(err, errs.ErrSealRequired) {
			t.Errorf("%s: NewSeal = %v, want errs.ErrInvalid", tc.name, err)
		}
	}
	if _, err := audit.NewSeal(op, sealAt, audit.Approved, strings.Repeat("é", 2000), ""); err != nil {
		t.Errorf("a reason of 2,000 characters: %v", err)
	}
	if _, err := audit.NewSeal(op, sealAt, audit.Approved, "  "+strings.Repeat("a", 2000)+"\n", ""); err != nil {
		t.Errorf("2,000 characters between blanks: %v", err)
	}
}

func TestTheReasonIsKeptTrimmed(t *testing.T) {
	s, err := audit.NewSeal(audit.Operator("ada"), sealAt, audit.Approved, "  \tSeven clean days.\n", "")
	if err != nil || s.Reason != "Seven clean days." {
		t.Errorf("reason = %q, %v; want it trimmed", s.Reason, err)
	}
}

func TestTheProvenanceOfAReason(t *testing.T) {
	for _, tc := range []struct {
		reason, draft string
		want          audit.ReasonSource
	}{
		{"Known backup job.", "", audit.Written},
		{"Known backup job.", "  \n", audit.Written},
		{"Known backup job.", "Known backup job.", audit.DraftAccepted},
		{" Known backup job.\n", "Known backup job.", audit.DraftAccepted},
		{"Known backup job.", "\tKnown backup job.  ", audit.DraftAccepted},
		{"Known backup job, again.", "Known backup job.", audit.DraftEdited},
		{"known backup job.", "Known backup job.", audit.DraftEdited},
	} {
		s, err := audit.NewSeal(audit.Operator("ada"), sealAt, audit.Rejected, tc.reason, tc.draft)
		if err != nil || s.Source != tc.want {
			t.Errorf("reason %q, draft %q: source %q, %v; want %q", tc.reason, tc.draft, s.Source, err, tc.want)
		}
	}
}

func TestActors(t *testing.T) {
	if a := audit.Operator("ada"); a.Kind != audit.KindOperator || a.Name != "ada" {
		t.Errorf("Operator = %+v", a)
	}
	if a := audit.Agent("claude"); a.Kind != audit.KindAgent || a.Name != "claude" {
		t.Errorf("Agent = %+v", a)
	}
	if a := audit.Ometsuke(); a.Kind != audit.KindOmetsuke || a.Name != "Ometsuke" {
		t.Errorf("Ometsuke = %+v", a)
	}
	if string(audit.KindOperator) != "operator" || string(audit.KindAgent) != "agent" || string(audit.KindOmetsuke) != "ometsuke" {
		t.Error("the actor kinds are not the wire's words")
	}
}
