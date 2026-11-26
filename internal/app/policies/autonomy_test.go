package policies_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// templateSchema is a local test parser for the two fixed template shapes.
type templateSchema struct{ port.PolicySchema }

func (templateSchema) Parse(text string) (policy.Spec, []policy.Problem) {
	s := policy.Spec{Text: text}
	for line := range strings.SplitSeq(text, "\n") {
		if v, ok := strings.CutPrefix(line, "  name: "); ok {
			s.Name = v
		}
	}
	switch {
	case strings.Contains(text, "call: tcp_connect"):
		s.Hooks = []policy.HookDecl{{Call: "tcp_connect", Section: "kprobes"}}
	case strings.Contains(text, "call: security_socket_connect"):
		s.Hooks = []policy.HookDecl{{Call: "security_socket_connect", Section: "kprobes"}}
		s.Actions = []string{"Override"}
		if strings.Contains(text, "value: enforce") {
			s.DeclaredMode = policy.Enforce
		}
	default:
		return s, []policy.Problem{{Message: "unexpected template"}}
	}
	return s, nil
}

const scope = "/tmp/autonomy-test"

type autoRig struct {
	*rig
	controller *policies.Autonomy
	feed       *policies.AutonomyFeed
	clock      time.Time
	calls      int
}

func auto(t *testing.T) *autoRig {
	r := &autoRig{rig: newRig(t, ""), feed: new(policies.AutonomyFeed), clock: time.Now().UTC()}
	schema := templateSchema{}
	r.fake.SetPolicySchema(schema)
	r.service = policies.New(func() (port.Agent, error) { return r.agent, nil }, schema, r.store, func() time.Time { return r.clock },
		policies.Options{Operator: "Ada", Connection: func() health.Connection { return r.conn }}, nil)
	r.controller = policies.NewAutonomy(r.service, r.feed, func(context.Context) (assist.AutonomousAssessment, error) {
		r.calls++
		return assist.AutonomousAssessment{Approved: true, Model: "local-model"}, nil
	})
	return r
}
func (r *autoRig) state(t *testing.T) policies.AutonomyView {
	t.Helper()
	v, err := r.controller.View(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func (r *autoRig) change(t *testing.T, v policies.AutonomyView, action string) policies.AutonomyView {
	t.Helper()
	next, err := r.controller.Change(t.Context(), policies.AutonomyChange{Revision: v.Revision, Action: action, Scope: scope, ConfirmScope: scope, Reason: "The scoped programs must not connect."})
	if err != nil {
		t.Fatal(err)
	}
	return next
}
func (r *autoRig) check(t *testing.T) policies.AutonomyView {
	t.Helper()
	if err := r.controller.Check(t.Context()); err != nil {
		t.Fatal(err)
	}
	return r.state(t)
}

// The test harness can supply the explicit per-target operator approval. There
// is no automatic approval constructor, option or environment in the binary.
func (r *autoRig) approve(t *testing.T, v policies.AutonomyView, index int) policies.AutonomyView {
	t.Helper()
	q := approvalFor(v, index)
	next, err := r.controller.Change(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	return next
}
func approvalFor(v policies.AutonomyView, index int) policies.AutonomyChange {
	path := v.Targets[index].Target
	return policies.AutonomyChange{Action: "approve", Revision: v.Revision, Scope: v.Scope, ConfirmScope: v.Scope, Target: path, ConfirmTarget: path, Reason: "The test operator approves socket rejection for this exact executable."}
}
func (r *autoRig) event(t *testing.T, name, observer string, kind ledger.Kind) {
	t.Helper()
	r.clock = r.clock.Add(time.Millisecond)
	r.feed.Publish(porttest.MakeEntry(t, porttest.Spec{At: r.clock, Exec: ledger.ExecID(name), Binary: scope + "/" + name, Kind: kind, Hook: "tcp_connect", Policy: observer}))
}
func TestDelegatedDirectoryContinuouslyFindsProgramsAndAppliesTheirSeparateSeals(t *testing.T) {
	r := auto(t)
	initial := r.state(t)
	if initial.State != "off" || initial.Capacity < 2 {
		t.Fatal(initial)
	}
	active := r.change(t, initial, "arm")
	if active.State != "observing" || active.ObserverPolicy == "" {
		t.Fatal(active)
	}
	if _, err := r.controller.Change(t.Context(), policies.AutonomyChange{Revision: initial.Revision, Action: "disarm", Scope: scope, ConfirmScope: scope, Reason: "stale"}); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("stale change: %v", err)
	}
	r.event(t, "first", "", ledger.KindExec)
	r.event(t, "first", "other-observer", ledger.KindKprobe)
	if len(r.check(t).Targets) != 0 {
		t.Fatal("other policy selected a binary")
	}
	for i, name := range []string{"first", "second"} {
		r.event(t, name, "", ledger.KindExec)
		r.event(t, name, active.ObserverPolicy, ledger.KindKprobe)
		v := r.check(t)
		if len(v.Targets) != i+1 || v.Targets[i].State != "proving" || r.calls != i {
			t.Fatalf("attempt %d initial: %+v, calls %d", i, v, r.calls)
		}
		r.fake.SetCounters(v.Targets[i].MonitorPolicy, policy.Counters{MonitorOverride: 1})
		v = r.approve(t, r.check(t), i)
		if len(v.Targets) != i+1 || v.Targets[i].State != "enforcing" || v.Targets[i].EnforcementPolicy == v.Targets[i].MonitorPolicy || r.calls != i+1 {
			t.Fatalf("attempt %d approved: %+v, calls %d", i, v, r.calls)
		}
		r.fake.SetCounters(v.Targets[i].EnforcementPolicy, policy.Counters{Override: 2})
		v = r.check(t)
		if v.Targets[i].Blocked != 2 {
			t.Fatal("missing observed override count")
		}
	}
	v := r.change(t, r.state(t), "disarm")
	rows, err := r.agent.Policies(t.Context())
	if v.State != "off" || len(rows) != 0 || err != nil {
		t.Fatalf("cleanup %+v, rows %+v, %v", v, rows, err)
	}
}
