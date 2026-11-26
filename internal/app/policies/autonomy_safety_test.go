package policies_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/domain/defense"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func (r *autoRig) selectProgram(t *testing.T) policies.AutonomyView {
	t.Helper()
	v := r.change(t, r.state(t), "arm")
	r.event(t, "one", "", ledger.KindExec)
	r.event(t, "one", v.ObserverPolicy, ledger.KindKprobe)
	return r.check(t)
}
func TestDelegationRevocationAndChangedProofInvalidateAnInFlightApproval(t *testing.T) {
	for _, cause := range []string{"revoke", "replace-monitor", "replace-observer", "counter-reset", "session", "decline", "unavailable"} {
		t.Run(cause, func(t *testing.T) {
			r := auto(t)
			started, release := make(chan struct{}), make(chan struct{})
			r.controller = policies.NewAutonomy(r.service, r.feed, func(context.Context) (assist.AutonomousAssessment, error) {
				close(started)
				<-release
				if cause == "unavailable" {
					return assist.AutonomousAssessment{}, errors.New("temporarily unavailable")
				}
				return assist.AutonomousAssessment{Approved: cause != "decline", Model: "local-model"}, nil
			})
			v := r.selectProgram(t)
			name := v.Targets[0].MonitorPolicy
			r.fake.SetCounters(name, policy.Counters{MonitorOverride: 4})
			done := make(chan error, 1)
			go func() { done <- r.controller.Check(t.Context()) }()
			<-started
			switch cause {
			case "revoke":
				r.change(t, r.state(t), "disarm")
			case "session":
				r.conn.Since = r.conn.Since.Add(time.Minute)
			case "counter-reset":
				r.fake.SetCounters(name, policy.Counters{})
			case "replace-monitor", "replace-observer":
				text, _ := defense.SocketPolicy(name, scope+"/one", false)
				if cause == "replace-observer" {
					name = v.ObserverPolicy
					text, _ = defense.Observer(name, scope)
				}
				if err := r.agent.DeletePolicy(t.Context(), name); err != nil {
					t.Fatal(err)
				}
				if err := r.agent.AddPolicy(t.Context(), text); err != nil {
					t.Fatal(err)
				}
			}
			close(release)
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			rows, err := r.agent.Policies(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if slices.ContainsFunc(rows, func(p policy.Status) bool { return p.Mode == policy.Enforce }) {
				t.Fatalf("applied a stale or unapproved assessment: %+v", rows)
			}
			if cause == "replace-monitor" {
				v = r.change(t, r.state(t), "disarm")
				rows, _ = r.agent.Policies(t.Context())
				if v.State != "cleanup" || len(rows) != 1 || rows[0].Name != name {
					t.Fatalf("cleanup did not isolate the replacement: %+v %v", v, rows)
				}
			}
		})
	}
}
func TestDelegationShowsCurrentCountersAndNeverResumesAfterChangingSession(t *testing.T) {
	r := auto(t)
	v := r.selectProgram(t)
	r.fake.SetCounters(v.MonitorPolicy, policy.Counters{MonitorOverride: 1})
	v = r.approve(t, r.check(t), 0)
	for _, n := range []uint64{1, 5, 19} {
		r.fake.SetCounters(v.EnforcementPolicy, policy.Counters{Override: n})
		v = r.state(t)
		if v.Blocked != n || v.Targets[0].Blocked != n {
			t.Fatalf("live read wanted %d, got %+v", n, v)
		}
	}
	r.conn.Since = r.conn.Since.Add(time.Minute)
	v = r.check(t)
	if v.State != "paused" || v.Targets[0].State != "paused" {
		t.Fatalf("reported old session as enforcing: %+v", v)
	}
	v = r.change(t, v, "disarm")
	if v.State != "cleanup" || v.EnforcementPolicy == "" {
		t.Fatalf("cleanup claimed uncertain ownership: %+v", v)
	}
}
func TestDelegationRequiresMatchingScopeReasonAndFreshUnambiguousEvidence(t *testing.T) {
	r := auto(t)
	for _, q := range []policies.AutonomyChange{
		{Revision: "initial", Action: "arm", Scope: "/usr", ConfirmScope: "/usr", Reason: "not temporary"},
		{Revision: "initial", Action: "arm", Scope: scope, ConfirmScope: scope + "/other", Reason: "different"},
		{Revision: "initial", Action: "arm", Scope: scope, ConfirmScope: scope, Reason: " "},
	} {
		_, err := r.controller.Change(t.Context(), q)
		if !(errors.Is(err, errs.ErrSealRequired) || errors.Is(err, errs.ErrInvalid)) {
			t.Fatalf("invalid form %v", err)
		}
	}
	r.event(t, "early", "", ledger.KindExec)
	v := r.change(t, r.state(t), "arm")
	r.event(t, "early", v.ObserverPolicy, ledger.KindKprobe)
	r.event(t, "separate", "", ledger.KindExec)
	r.event(t, "other", v.ObserverPolicy, ledger.KindKprobe)
	if len(r.check(t).Targets) > 0 {
		t.Fatal("previous or different execution admitted")
	}
}
func TestDelegationReleasesStaleUnmatchedMonitorSlots(t *testing.T) {
	r := auto(t)
	v := r.selectProgram(t)
	watch := v.MonitorPolicy
	r.clock = r.clock.Add(31 * time.Minute)
	v = r.check(t)
	rows, _ := r.agent.Policies(t.Context())
	if len(v.Targets) != 0 || slices.ContainsFunc(rows, func(p policy.Status) bool { return p.Name == watch }) {
		t.Fatalf("stale monitor retained: %+v", v)
	}
	v = r.check(t)
	if len(v.Targets) != 0 {
		t.Fatal("expired evidence selected again")
	}
	r.event(t, "new", "", ledger.KindExec)
	r.event(t, "new", v.ObserverPolicy, ledger.KindKprobe)
	v = r.check(t)
	if len(v.Targets) != 1 || v.Target != scope+"/new" {
		t.Fatalf("new candidate starved: %+v", v)
	}
}

func TestTransientAssessmentNeedsNewProofAndBackoffWhileObservationIsFinal(t *testing.T) {
	for _, failure := range []string{"unavailable", "budget", "timeout", "observe"} {
		t.Run(failure, func(t *testing.T) {
			r := auto(t)
			calls := 0
			r.controller = policies.NewAutonomy(r.service, r.feed, func(context.Context) (assist.AutonomousAssessment, error) {
				calls++
				if calls == 1 {
					switch failure {
					case "budget":
						return assist.AutonomousAssessment{}, errs.ErrBudgetExhausted
					case "timeout":
						return assist.AutonomousAssessment{}, context.DeadlineExceeded
					case "observe":
						return assist.AutonomousAssessment{}, nil
					default:
						return assist.AutonomousAssessment{}, errs.ErrUnavailable
					}
				}
				return assist.AutonomousAssessment{Approved: true, Model: "checked"}, nil
			})
			v := r.selectProgram(t)
			monitor := v.MonitorPolicy
			r.fake.SetCounters(monitor, policy.Counters{MonitorOverride: 1})
			v = r.check(t)
			if failure == "observe" {
				r.fake.SetCounters(monitor, policy.Counters{MonitorOverride: 3})
				r.clock = r.clock.Add(time.Minute)
				v = r.check(t)
				if calls != 1 || v.Targets[0].State != "paused" {
					t.Fatalf("a declined answer was retried: %+v", v)
				}
				return
			}
			if v.Targets[0].State != "proving" || !strings.Contains(strings.ToLower(v.Targets[0].Detail), failure) {
				t.Fatalf("missing safe %s diagnostic %+v", failure, v)
			}
			r.fake.SetCounters(monitor, policy.Counters{MonitorOverride: 2})
			r.check(t)
			if calls != 1 {
				t.Fatal("retried before backoff")
			}
			r.clock = r.clock.Add(10 * time.Second)
			r.fake.SetCounters(monitor, policy.Counters{MonitorOverride: 1})
			r.check(t)
			if calls != 1 {
				t.Fatal("retried without fresh proof")
			}
			r.fake.SetCounters(monitor, policy.Counters{MonitorOverride: 3})
			v = r.check(t)
			if calls != 2 || v.State != "review" {
				t.Fatalf("fresh proof after delay failed: %+v", v)
			}
		})
	}
}
func TestDisarmCleansAllOtherOwnedLoadsWhenOneEnforcementWasReplaced(t *testing.T) {
	r := auto(t)
	v := r.selectProgram(t)
	r.fake.SetCounters(v.MonitorPolicy, policy.Counters{MonitorOverride: 1})
	v = r.approve(t, r.check(t), 0)
	r.event(t, "two", "", ledger.KindExec)
	r.event(t, "two", v.ObserverPolicy, ledger.KindKprobe)
	v = r.check(t)
	r.fake.SetCounters(v.Targets[1].MonitorPolicy, policy.Counters{MonitorOverride: 1})
	v = r.approve(t, r.check(t), 1)
	name := v.Targets[0].EnforcementPolicy
	replacement, _ := defense.Observer(name, scope)
	if err := r.agent.DeletePolicy(t.Context(), name); err != nil {
		t.Fatal(err)
	}
	if err := r.agent.AddPolicy(t.Context(), replacement); err != nil {
		t.Fatal(err)
	}
	v = r.change(t, v, "disarm")
	rows, err := r.agent.Policies(t.Context())
	if err != nil || len(rows) != 1 || rows[0].Name != name || v.State != "cleanup" || v.ObserverPolicy != "" || v.Targets[1].EnforcementPolicy != "" {
		t.Fatalf("partial cleanup: %+v %v", v, rows)
	}
	if err := r.agent.DeletePolicy(t.Context(), name); err != nil {
		t.Fatal(err)
	}
	if v = r.change(t, v, "disarm"); v.State != "off" {
		t.Fatal("verified absence did not complete recovery")
	}
}
