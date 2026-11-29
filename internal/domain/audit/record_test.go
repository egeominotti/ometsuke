package audit_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestSealedCopiesTheSeal(t *testing.T) {
	s, err := audit.NewSeal(audit.Operator("ada"), sealAt, audit.Approved, "Seven clean days in watch mode.", "Seven clean days in watch mode.")
	if err != nil {
		t.Fatal(err)
	}
	r := audit.Sealed(s, audit.ActPolicyEnforce, "tmp-binary-connect", "")
	want := audit.Record{
		At: sealAt, Actor: audit.Operator("ada"), Verdict: audit.Approved, Action: audit.ActPolicyEnforce,
		Subject: "tmp-binary-connect", Reason: "Seven clean days in watch mode.", Source: audit.DraftAccepted,
	}
	if r != want {
		t.Errorf("Sealed = %+v, want %+v", r, want)
	}
}

func TestByOmetsukeIsMachine(t *testing.T) {
	r := audit.ByOmetsuke(sealAt, audit.ActPolicyReload, "tmp-binary-connect", "5", "Kept copies were reloaded in watch mode")
	want := audit.Record{
		At: sealAt, Actor: audit.Ometsuke(), Verdict: audit.Machine, Action: audit.ActPolicyReload,
		Subject: "tmp-binary-connect", Detail: "5", Reason: "Kept copies were reloaded in watch mode", Source: audit.FromMachine,
	}
	if r != want {
		t.Errorf("ByOmetsuke = %+v, want %+v", r, want)
	}
	if err := r.Check(); err != nil {
		t.Errorf("ByOmetsuke Check = %v", err)
	}
}

func TestByAgentRecordsProposalsOnly(t *testing.T) {
	r := audit.ByAgent(sealAt, "claude", audit.ActAgentProposal, "watch-tmp", "policy-draft", "Monitor /tmp binary connect")
	if err := r.Check(); err != nil {
		t.Fatalf("ByAgent Check = %v", err)
	}
	if r.Actor != audit.Agent("claude") || r.Verdict != audit.Machine || r.Source != audit.FromAgent {
		t.Fatalf("unexpected record %+v", r)
	}
	for _, bad := range []audit.Record{
		audit.ByAgent(sealAt, " ", audit.ActAgentProposal, "p", "policy-draft", "reason"),
		audit.ByAgent(sealAt, "claude", audit.ActAgentProposal, "p", "policy-draft", " "),
		audit.ByAgent(sealAt, "claude", audit.ActPolicyLoad, "p", "", "reason"),
		audit.ByOmetsuke(sealAt, audit.ActAgentProposal, "p", "policy-draft", "reason"),
	} {
		if err := bad.Check(); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("expected ErrInvalid for %+v, got %v", bad, err)
		}
	}
	s, err := audit.NewSeal(audit.Operator("ada"), sealAt, audit.Approved, "Revise graph", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := audit.Sealed(s, audit.ActGraphEdit, "exec-in-container", "2").Check(); err != nil {
		t.Fatalf("ActGraphEdit sealed check = %v", err)
	}
}

func TestTheActionsAreTheWiresWords(t *testing.T) {
	got := []audit.Action{audit.ActConnect, audit.ActPolicyLoad, audit.ActPolicyEnforce, audit.ActPolicyWatch,
		audit.ActPolicyRefused, audit.ActPolicyReload, audit.ActPolicyReset, audit.ActCaseOpen, audit.ActCaseSeal}
	want := []string{"connect", "policy-load", "policy-enforce", "policy-watch", "policy-refused",
		"policy-reload", "policy-reset", "case-open", "case-seal"}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Errorf("action %d = %q, want %q", i, got[i], want[i])
		}
	}
	if string(audit.Machine) != "machine" || string(audit.FromMachine) != "machine" ||
		string(audit.Written) != "written" || string(audit.DraftAccepted) != "draft-accepted" || string(audit.DraftEdited) != "draft-edited" {
		t.Error("the verdicts or sources are not the wire's words")
	}
}

func TestCaseDetailRoundTrips(t *testing.T) {
	d := audit.CaseDetail("exec-in-container", 7)
	if g, r, ok := audit.ParseCaseDetail(d); !ok || g != "exec-in-container" || r != 7 {
		t.Errorf("ParseCaseDetail(%q) = %q, %d, %v", d, g, r, ok)
	}
	if g, r, ok := audit.ParseCaseDetail(audit.CaseDetail("a@b", 12)); !ok || g != "a@b" || r != 12 {
		t.Errorf("a graph name holding @ = %q, %d, %v", g, r, ok)
	}
	for _, bad := range []string{"", "exec", "exec@", "@7", "exec@x", "exec@-1"} {
		if _, _, ok := audit.ParseCaseDetail(bad); ok {
			t.Errorf("ParseCaseDetail(%q) is ok", bad)
		}
	}
}

func TestCheckRefusesAnIncompleteRecord(t *testing.T) {
	good := audit.ByOmetsuke(sealAt, audit.ActConnect, "unix:///s", "", "Asked for by ada")
	if err := good.Check(); err != nil {
		t.Fatalf("Check of ByOmetsuke = %v", err)
	}
	for name, change := range map[string]func(*audit.Record){
		"before the nanosecond range":          func(r *audit.Record) { r.At = time.Date(1600, 1, 1, 0, 0, 0, 0, time.UTC) },
		"after the nanosecond range":           func(r *audit.Record) { r.At = time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC) },
		"no time":                              func(r *audit.Record) { r.At = time.Time{} },
		"no actor":                             func(r *audit.Record) { r.Actor = audit.Actor{} },
		"no name":                              func(r *audit.Record) { r.Actor.Name = "" },
		"no verdict":                           func(r *audit.Record) { r.Verdict = "" },
		"no action":                            func(r *audit.Record) { r.Action = "" },
		"no source":                            func(r *audit.Record) { r.Source = "" },
		"an agent's machine act":               func(r *audit.Record) { r.Actor = audit.Agent("claude") },
		"a machine act by a person":            func(r *audit.Record) { r.Actor = audit.Operator("ada") },
		"a machine act with a person's source": func(r *audit.Record) { r.Source = audit.Written },
		"an unknown verdict":                   func(r *audit.Record) { r.Verdict = "maybe" },
	} {
		r := good
		change(&r)
		if err := r.Check(); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("%s: Check = %v, want errs.ErrInvalid", name, err)
		}
	}
}

func TestCheckRefusesASealThatIsNotAnOperators(t *testing.T) {
	s, err := audit.NewSeal(audit.Operator("ada"), sealAt, audit.Approved, "Seven clean days.", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := audit.Sealed(s, audit.ActPolicyEnforce, "p", "").Check(); err != nil {
		t.Fatalf("Check of a seal = %v", err)
	}
	for name, forged := range map[string]audit.Seal{
		"an agent's":       {By: audit.Agent("claude"), At: sealAt, Verdict: audit.Approved, Reason: "x", Source: audit.Written},
		"Ometsuke's":       {By: audit.Ometsuke(), At: sealAt, Verdict: audit.Approved, Reason: "x", Source: audit.Written},
		"without why":      {By: audit.Operator("ada"), At: sealAt, Verdict: audit.Rejected, Reason: " ", Source: audit.Written},
		"blank name":       {By: audit.Operator(" "), At: sealAt, Verdict: audit.Approved, Reason: "x", Source: audit.Written},
		"oversized reason": {By: audit.Operator("ada"), At: sealAt, Verdict: audit.Approved, Reason: strings.Repeat("é", 2001), Source: audit.Written},
		"untrimmed reason": {By: audit.Operator("ada"), At: sealAt, Verdict: audit.Approved, Reason: " x ", Source: audit.Written},
		"unknown source":   {By: audit.Operator("ada"), At: sealAt, Verdict: audit.Approved, Reason: "x", Source: "unknown"},
		"by machine":       {By: audit.Operator("ada"), At: sealAt, Verdict: audit.Approved, Reason: "x", Source: audit.FromMachine},
		"the zero seal":    {},
	} {
		if err := audit.Sealed(forged, audit.ActPolicyEnforce, "p", "").Check(); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("%s: Check = %v, want errs.ErrInvalid", name, err)
		}
	}
}

func TestOnlyTheSpecifiedVerdictsCanRecordAnAction(t *testing.T) {
	for _, tc := range []struct {
		action                      audit.Action
		approved, rejected, machine bool
	}{
		{audit.ActConnect, false, false, true},
		{audit.ActPolicyLoad, true, false, false},
		{audit.ActPolicyEnforce, true, false, false},
		{audit.ActPolicyWatch, true, false, false},
		{audit.ActPolicyRefused, false, false, true},
		{audit.ActPolicyReload, false, false, true},
		{audit.ActPolicyReset, false, false, true},
		{audit.ActCaseOpen, false, false, true},
		{audit.ActCaseSeal, true, true, false},
		{"unknown", false, false, false},
	} {
		for v, valid := range map[audit.Verdict]bool{audit.Approved: tc.approved, audit.Rejected: tc.rejected, audit.Machine: tc.machine} {
			r := audit.ByOmetsuke(sealAt, tc.action, "subject", "", "a reason")
			if v != audit.Machine {
				s, err := audit.NewSeal(audit.Operator("ada"), sealAt, v, "a reason", "")
				if err != nil {
					t.Fatal(err)
				}
				r = audit.Sealed(s, tc.action, "subject", "")
			}
			err := r.Check()
			if valid && err != nil || !valid && !errors.Is(err, errs.ErrInvalid) {
				t.Errorf("Check of %s/%s = %v, valid %v", tc.action, v, err, valid)
			}
		}
	}
}
