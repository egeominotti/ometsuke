package audits

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

var at = time.Date(2026, 11, 25, 14, 2, 11, 0, time.UTC)

func seal(t *testing.T, v audit.Verdict, reason, draft string) audit.Seal {
	t.Helper()
	s, err := audit.NewSeal(audit.Operator("ada"), at, v, reason, draft)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestEveryRowOfTheContract checks contract section 5, "Audit", word for
// word: what, target and reason of each action.
func TestEveryRowOfTheContract(t *testing.T) {
	long := strings.Repeat("é", 250)
	for _, tc := range []struct {
		name                 string
		r                    audit.Record
		what, target, reason string
	}{
		{"connect", audit.ByOmetsuke(at, audit.ActConnect, "unix:///var/run/tetragon/tetragon.sock", "", "Asked for by ada"),
			"Connected to Tetragon", "unix:///var/run/tetragon/tetragon.sock", "Asked for by ada"},
		{"failed email", audit.AlertEmailResolution(at, "ada", "original-alert", "failed", 2),
			"Closed failed email delivery after checking the relay", "original-alert", "Relay confirmed non-acceptance for email attempt 2."},
		{"load", audit.Sealed(seal(t, audit.Approved, "First load after schema check.", ""), audit.ActPolicyLoad, "shadow-write-guard", ""),
			"Loaded a policy in watch mode", "shadow-write-guard", "First load after schema check."},
		{"enforce", audit.Sealed(seal(t, audit.Approved, "Seven clean days in watch mode.", ""), audit.ActPolicyEnforce, "tmp-binary-connect", ""),
			"Switched a policy to enforce", "tmp-binary-connect", "Seven clean days in watch mode."},
		{"watch", audit.Sealed(seal(t, audit.Approved, "Too many false positives.", ""), audit.ActPolicyWatch, "tmp-binary-connect", ""),
			"Returned a policy to watching", "tmp-binary-connect", "Too many false positives."},
		{"refused enforce", audit.ByOmetsuke(at, audit.ActPolicyRefused, "p", audit.RefusedEnforce, "sensor not found"),
			"Tetragon refused the switch to enforce", "p", "sensor not found"},
		{"refused load", audit.ByOmetsuke(at, audit.ActPolicyRefused, "p", audit.RefusedLoad, long),
			"Tetragon refused to load the policy", "p", long[:400]},
		{"refused watch", audit.ByOmetsuke(at, audit.ActPolicyRefused, "p", audit.RefusedWatch, "no"),
			"Tetragon refused the return to watching", "p", "no"},
		{"refused reload", audit.ByOmetsuke(at, audit.ActPolicyRefused, "p", audit.RefusedReload, "no"),
			"Tetragon refused to load the policy again", "p", "no"},
		{"reload of 5", audit.ByOmetsuke(at, audit.ActPolicyReload, "tmp-binary-connect", "5", "Kept copies were reloaded in watch mode"),
			"Loaded 5 policies again after Tetragon restarted", "tmp-binary-connect and 4 more", "Kept copies were reloaded in watch mode"},
		{"reload of 1", audit.ByOmetsuke(at, audit.ActPolicyReload, "tmp-binary-connect", "1", "Kept copies were reloaded in watch mode"),
			"Loaded 1 policy again after Tetragon restarted", "tmp-binary-connect", "Kept copies were reloaded in watch mode"},
		{"reload of 1,001", audit.ByOmetsuke(at, audit.ActPolicyReload, "a", "1001", "Kept copies were reloaded in watch mode"),
			"Loaded 1,001 policies again after Tetragon restarted", "a and 1,000 more", "Kept copies were reloaded in watch mode"},
		{"reset after a restart", audit.ByOmetsuke(at, audit.ActPolicyReset, "p", audit.ResetOnRestart, "Enforcing again needs a new seal"),
			"Returned a policy to watching after Tetragon restarted", "p", "Enforcing again needs a new seal"},
		{"reset without a detail", audit.ByOmetsuke(at, audit.ActPolicyReset, "p", "", "Enforcing again needs a new seal"),
			"Returned a policy to watching after Tetragon restarted", "p", "Enforcing again needs a new seal"},
		{"reset on load", audit.ByOmetsuke(at, audit.ActPolicyReset, "p", audit.ResetOnLoad, "It came up enforcing; Ometsuke returned it to watching"),
			"Returned a policy to watching as it loaded", "p", "It came up enforcing; Ometsuke returned it to watching"},
		{"case open", audit.ByOmetsuke(at, audit.ActCaseOpen, "142", audit.CaseDetail("exec-in-container", 7), "Route confidence 0.94"),
			"Opened case 0142", "graph exec-in-container, revision 7", "Route confidence 0.94"},
		{"case open, a long ID", audit.ByOmetsuke(at, audit.ActCaseOpen, "12345", "odd", "Uncertain: the judge was not sure"),
			"Opened case 12345", "odd", "Uncertain: the judge was not sure"},
		{"approved", audit.Sealed(seal(t, audit.Approved, "Not expected in a database container.", ""), audit.ActCaseSeal, "payments-db 71e0c3aa90f2", "Isolate payments-db"),
			"Approved: Isolate payments-db", "payments-db 71e0c3aa90f2", "Not expected in a database container."},
		{"rejected", audit.Sealed(seal(t, audit.Rejected, "Known backup job.", ""), audit.ActCaseSeal, "pid 44817, /usr/bin/rsync", "Kill pid 44817"),
			"Rejected: Kill pid 44817", "pid 44817, /usr/bin/rsync", "Known backup job."},
		{"an action this build does not know", audit.ByOmetsuke(at, "policy-edit", "p", "d", "why"),
			"policy-edit", "p", "why"},
	} {
		got := rowOf(tc.r)
		if got.What != tc.what || got.Target != tc.target || got.Reason != tc.reason {
			t.Errorf("%s: %q / %q / %q, want %q / %q / %q", tc.name, got.What, got.Target, got.Reason, tc.what, tc.target, tc.reason)
		}
	}
}

func TestTheFourByPhrasings(t *testing.T) {
	for _, tc := range []struct {
		r    audit.Record
		want string
	}{
		{audit.ByOmetsuke(at, audit.ActConnect, "unix:///s", "", "Asked for by ada"), "Ometsuke"},
		{audit.Sealed(seal(t, audit.Approved, "Mine.", ""), audit.ActPolicyLoad, "p", ""), "ada"},
		{audit.Sealed(seal(t, audit.Approved, "The draft.", " The draft."), audit.ActCaseSeal, "c", "Isolate c"), "ada, accepting Ometsuke's draft"},
		{audit.Sealed(seal(t, audit.Approved, "The draft, mended.", "The draft."), audit.ActCaseSeal, "c", "Isolate c"), "ada, editing Ometsuke's draft"},
	} {
		if got := rowOf(tc.r).By; got != tc.want {
			t.Errorf("by of %+v = %q, want %q", tc.r, got, tc.want)
		}
	}
}

func TestARowCarriesTheRecordsFacts(t *testing.T) {
	r := audit.Sealed(seal(t, audit.Rejected, "Known.", "Known."), audit.ActCaseSeal, "c", "Kill pid 1")
	r.ID = 42
	got := rowOf(r)
	if got.ID != 42 || !got.At.Equal(at) || got.Verdict != "rejected" || got.Source != "draft-accepted" {
		t.Errorf("row = %+v", got)
	}
	if m := rowOf(audit.ByOmetsuke(at, audit.ActConnect, "s", "", "x")); m.Verdict != "machine" || m.Source != "machine" {
		t.Errorf("machine row = %+v", m)
	}
}

// TestASubjectIsPassedThroughUnchanged: event text is data, and the console
// prints it through printable(); the server neither strips nor escapes it.
func TestASubjectIsPassedThroughUnchanged(t *testing.T) {
	hostile := "a\x1b[31m\nb‮<img src=x>"
	for _, r := range []audit.Record{
		audit.ByOmetsuke(at, audit.ActConnect, hostile, "", hostile),
		audit.ByOmetsuke(at, audit.ActPolicyRefused, hostile, audit.RefusedLoad, hostile),
		audit.ByOmetsuke(at, audit.ActPolicyReset, hostile, audit.ResetOnRestart, hostile),
	} {
		if got := rowOf(r); got.Target != hostile || got.Reason != hostile {
			t.Errorf("%s: target %q, reason %q; want both unchanged", r.Action, got.Target, got.Reason)
		}
	}
	if got := rowOf(audit.ByOmetsuke(at, audit.ActPolicyReload, hostile, "2", "x")).Target; got != hostile+" and 1 more" {
		t.Errorf("reload target = %q", got)
	}
}
