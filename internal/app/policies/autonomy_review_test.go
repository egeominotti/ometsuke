package policies_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/defense"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func TestMatchedTargetNeverEnforcesWithoutAnExactCurrentHumanSeal(t *testing.T) {
	for _, cause := range []string{"approved", "stale", "other scope", "other target", "mistyped", "blank", "replaced monitor", "reset", "expired"} {
		t.Run(cause, func(t *testing.T) {
			r := auto(t)
			v := r.selectProgram(t)
			before := v.Revision
			r.fake.SetCounters(v.MonitorPolicy, policy.Counters{MonitorOverride: 2})
			for range 3 {
				if err := r.controller.Check(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			v = r.state(t)
			if v.State != "review" || v.Targets[0].State != "review" || v.EnforcementPolicy != "" || r.calls != 1 {
				t.Fatalf("the worker did not stop at human review: %+v, calls %d", v, r.calls)
			}
			rows, _ := r.agent.Policies(t.Context())
			if slices.ContainsFunc(rows, func(s policy.Status) bool { return s.Mode == policy.Enforce }) {
				t.Fatal("model alone enforced at the kernel")
			}
			q := policies.AutonomyChange{Action: "approve", Revision: v.Revision, Scope: scope, ConfirmScope: scope, Target: v.Target, ConfirmTarget: v.Target, Reason: "I approve rejecting socket connections for this exact executable."}
			want := errs.ErrConflict
			switch cause {
			case "approved":
				want = nil
			case "stale":
				q.Revision = before
			case "other scope":
				q.Scope = scope + "/deeper"
				q.ConfirmScope = q.Scope
			case "other target":
				q.Target = scope + "/other"
				q.ConfirmTarget = q.Target
			case "mistyped":
				q.ConfirmTarget += "x"
				want = errs.ErrInvalid
			case "blank":
				q.Reason = ""
				want = errs.ErrSealRequired
			case "replaced monitor":
				if err := r.agent.DeletePolicy(t.Context(), v.MonitorPolicy); err != nil {
					t.Fatal(err)
				}
				text, _ := defense.SocketPolicy(v.MonitorPolicy, v.Target, false)
				if err := r.agent.AddPolicy(t.Context(), text); err != nil {
					t.Fatal(err)
				}
				r.fake.SetCounters(v.MonitorPolicy, policy.Counters{MonitorOverride: 100})
			case "expired":
				r.clock = r.clock.Add(11 * time.Minute)
			case "reset":
				r.fake.SetCounters(v.MonitorPolicy, policy.Counters{})
			}
			if cause == "expired" || cause == "reset" || cause == "replaced monitor" {
				preview := r.state(t)
				if preview.Targets[0].State == "review" || preview.Revision != v.Revision {
					t.Fatal("invalid review displayed or read-only inspection changed its revision")
				}
			}
			next, err := r.controller.Change(t.Context(), q)
			if !errors.Is(err, want) {
				t.Fatalf("approval error %v, wanted %v", err, want)
			}
			rows, _ = r.agent.Policies(t.Context())
			acting := slices.ContainsFunc(rows, func(s policy.Status) bool { return s.Mode == policy.Enforce })
			if acting != (cause == "approved") || r.calls != 1 {
				t.Fatal("improper kernel mutation or a repeated model call")
			}
			if cause == "approved" {
				if next.State != "enforcing" {
					t.Fatal(next)
				}
				if !slices.ContainsFunc(r.records(t), func(a audit.Record) bool {
					return a.Actor == audit.Operator("Ada") && a.Verdict == audit.Approved && a.Subject == q.Target && a.Reason == q.Reason
				}) {
					t.Fatal("exact target operator seal missing")
				}
				if _, err := r.controller.Change(t.Context(), q); !errors.Is(err, errs.ErrConflict) {
					t.Fatal("duplicate approval accepted")
				}
			}
		})
	}
}
