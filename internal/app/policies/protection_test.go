package policies_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func armProfile(t *testing.T, f *rig) policies.ProtectionView {
	t.Helper()
	v, err := f.service.Protection(t.Context())
	if err != nil || v.State != "manual" || len(v.Candidates) != 1 {
		t.Fatalf("available profiles %+v: %v", v, err)
	}
	choice := v.Candidates[0]
	input := policies.ProtectionChange{Revision: v.Revision, Mode: "automatic", PolicyName: choice.Name, ConfirmName: choice.Name, Reason: "Review the next withheld intervention.", Binding: choice.Binding}
	out, err := f.service.ChangeProtection(t.Context(), input)
	if err != nil || out.State != "armed" || out.Operator != "ada" {
		t.Fatalf("arm = %+v, %v", out, err)
	}
	if _, err := f.service.ChangeProtection(t.Context(), input); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("stale arm: %v", err)
	}
	return out
}

func TestProtectionProposesOnceForNewWithheldEvidenceAndLeavesTheKernelWatching(t *testing.T) {
	f := newRig(t, "")
	f.load(t)
	f.fake.SetCounters(policyName, policy.Counters{MonitorSignal: 2})
	armProfile(t, f)
	check := func(want string) {
		t.Helper()
		if err := f.service.CheckProtection(t.Context()); err != nil {
			t.Fatal(err)
		}
		v, err := f.service.Protection(t.Context())
		if err != nil || v.State != want {
			t.Fatalf("profile %+v, %v", v, err)
		}
		p, err := f.service.Get(t.Context(), policyName)
		if err != nil || p.Status.Mode != policy.Watch || p.Copy.Enforce != nil {
			t.Fatalf("kernel changed in automatic monitoring: %v", err)
		}
	}
	check("armed")
	f.fake.SetCounters(policyName, policy.Counters{MonitorSignal: 2, Post: 42})
	check("armed")
	f.fake.SetCounters(policyName, policy.Counters{MonitorSignal: 3, Post: 42})
	check("review")
	check("review")
	records := f.records(t)
	if len(records) != 3 || records[1].Action != audit.ActProtectionArm || records[2].Action != audit.ActProtectionTrigger || records[2].Verdict != audit.Machine {
		t.Fatalf("unexpected actions: %+v", records)
	}
	v, _ := f.service.Protection(t.Context())
	v, err := f.service.ChangeProtection(t.Context(), policies.ProtectionChange{Revision: v.Revision, Mode: "manual", PolicyName: policyName, ConfirmName: policyName, Reason: "Reviewed the observation."})
	if err != nil || v.State != "manual" {
		t.Fatalf("disarm returned %+v, %v", v, err)
	}
}
func TestProtectionPausesOnChangedConnectionLoadOrCounterReset(t *testing.T) {
	for _, cause := range []string{"connection", "load", "counter"} {
		t.Run(cause, func(t *testing.T) {
			f := newRig(t, "")
			f.load(t)
			f.fake.SetCounters(policyName, policy.Counters{MonitorOverride: 7})
			armProfile(t, f)
			switch cause {
			case "connection":
				f.conn.Since = f.conn.Since.Add(time.Second)
			case "load":
				if err := f.agent.DeletePolicy(t.Context(), policyName); err != nil {
					t.Fatal(err)
				}
				if err := f.agent.AddPolicy(t.Context(), watchText); err != nil {
					t.Fatal(err)
				}
			case "counter":
				f.fake.SetCounters(policyName, policy.Counters{MonitorSignal: 9})
			}
			if err := f.service.CheckProtection(t.Context()); err != nil {
				t.Fatal(err)
			}
			got, err := f.service.Protection(t.Context())
			if err != nil || got.State != "paused" {
				t.Fatalf("stale load still armed: %+v %v", got, err)
			}
		})
	}
}
func TestProtectionRefusesStaleLoadEvenBeforeArming(t *testing.T) {
	f := newRig(t, "")
	f.load(t)
	v, err := f.service.Protection(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	f.conn.State = health.ConnReplay
	_, err = f.service.ChangeProtection(t.Context(), policies.ProtectionChange{Mode: "automatic", Revision: v.Revision, PolicyName: policyName, ConfirmName: policyName, Reason: "Reviewed.", Binding: v.Candidates[0].Binding})
	if err == nil {
		t.Fatal("armed a replay or replaced agent")
	}
}

func TestProtectionRecoversAStoredProfileWithoutBindingItToANewSession(t *testing.T) {
	f := newRig(t, "")
	f.load(t)
	armProfile(t, f)
	restarted := policies.New(func() (port.Agent, error) { return f.agent, nil }, f.schema, f.store, time.Now, policies.Options{
		Operator: "ada", Connection: func() health.Connection { return f.conn },
	}, nil)
	f.fake.SetCounters(policyName, policy.Counters{MonitorSignal: 18})
	if err := restarted.CheckProtection(t.Context()); err != nil {
		t.Fatal(err)
	}
	v, err := restarted.Protection(t.Context())
	if err != nil || v.State != "paused" || v.PolicyName != policyName || v.Operator != "ada" || v.Reason == "" {
		t.Fatalf("restart returned %+v %v", v, err)
	}
	v, err = restarted.ChangeProtection(t.Context(), policies.ProtectionChange{Revision: v.Revision, Mode: "manual", PolicyName: policyName, ConfirmName: policyName, Reason: "Retire the obsolete profile."})
	if err != nil || v.State != "manual" || len(v.Candidates) != 0 {
		t.Fatalf("restart trusted the previous load: %+v %v", v, err)
	}
}

func TestHumanReviewCannotApproveAnotherLoadOrAnExpiredProposal(t *testing.T) {
	for _, step := range []string{"preview", "confirm", "worker", "matching confirmation"} {
		t.Run(step, func(t *testing.T) {
			f := newRig(t, "")
			f.load(t)
			armProfile(t, f)
			f.fake.SetCounters(policyName, policy.Counters{MonitorSignal: 1})
			if err := f.service.CheckProtection(t.Context()); err != nil {
				t.Fatal(err)
			}
			p, err := f.service.Protection(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.service.ReviewPreview(t.Context(), policyName, p.Revision); err != nil {
				t.Fatal(err)
			}
			if err := f.service.EnforceReview(t.Context(), policyName, "Operator review.", policyName, "expired"); !errors.Is(err, errs.ErrConflict) {
				t.Fatalf("expired revision: %v", err)
			}
			if step == "matching confirmation" {
				if err := f.service.EnforceReview(t.Context(), policyName, "Operator approved this exact load.", policyName, p.Revision); err != nil {
					t.Fatal(err)
				}
				row, err := f.service.Get(t.Context(), policyName)
				if err != nil || row.Status.Mode != policy.Enforce {
					t.Fatalf("confirmed change: %v", err)
				}
				v, err := f.service.Protection(t.Context())
				if err != nil || v.State != "manual" {
					t.Fatalf("review not closed: %v", err)
				}
				return
			}
			if err := f.agent.DeletePolicy(t.Context(), policyName); err != nil {
				t.Fatal(err)
			}
			f.load(t) // A completely proven replacement under the same name.
			switch step {
			case "preview":
				_, err = f.service.ReviewPreview(t.Context(), policyName, p.Revision)
				state, readErr := f.service.ProtectionState(t.Context())
				if readErr != nil || state != "review" {
					t.Fatal("reading a stale preview mutated the profile")
				}
				if checkErr := f.service.CheckProtection(t.Context()); checkErr != nil {
					t.Fatal(checkErr)
				}
			case "confirm":
				err = f.service.EnforceReview(t.Context(), policyName, "Operator review.", policyName, p.Revision)
			case "worker":
				if err := f.service.CheckProtection(t.Context()); err != nil {
					t.Fatal(err)
				}
				_, err = f.service.ReviewPreview(t.Context(), policyName, p.Revision)
			}
			if !errors.Is(err, errs.ErrConflict) {
				t.Fatalf("old review targeted replacement: %v", err)
			}
			row, err := f.service.Get(t.Context(), policyName)
			if err != nil || row.Status.Mode != policy.Watch {
				t.Fatalf("replacement mode changed: %v", err)
			}
			v, err := f.service.Protection(t.Context())
			if err != nil || v.State != "paused" {
				t.Fatalf("expected stale review to pause: %v", err)
			}
		})
	}
}
