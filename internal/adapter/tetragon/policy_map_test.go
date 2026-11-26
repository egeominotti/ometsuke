package tetragon

import (
	api "github.com/cilium/tetragon/api/v1/tetragon"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"testing"
)

func TestPolicyMap(t *testing.T) {
	for n, want := range []policy.State{policy.Unknown, policy.Enabled, policy.Disabled, policy.LoadError, policy.Error, policy.Loading, policy.Unloading, policy.Skipped, policy.PartlyEnabled, policy.Unknown} {
		if got := policyStatus(&api.TracingPolicyStatus{State: api.TracingPolicyState(n)}).State; got != want {
			t.Errorf("state %d = %q, want %q", n, got, want)
		}
	}
	for n, want := range []policy.Mode{"unknown", policy.Enforce, policy.Watch, policy.WatchOnly, "unknown"} {
		if got := policyStatus(&api.TracingPolicyStatus{Mode: api.TracingPolicyMode(n)}).Mode; got != want {
			t.Errorf("mode %d = %q, want %q", n, got, want)
		}
	}
	for n, want := range []policy.HookState{policy.HookUnknown, policy.HookLoaded, policy.HookDigestRejected, policy.HookNotFound, policy.HookPartlyNotFound, policy.HookUnknown} {
		p := policyStatus(&api.TracingPolicyStatus{HookStatuses: []*api.HookStatus{{Section: "kprobes", HookDescription: "example", HookIdx: 3, State: api.HookState(n)}}})
		if len(p.Hooks) != 1 || p.Hooks[0] != (policy.Hook{Section: "kprobes", Description: "example", Index: 3, State: want}) {
			t.Errorf("hook %d = %+v", n, p.Hooks)
		}
	}
	p := policyStatus(&api.TracingPolicyStatus{Id: 91, Name: "example", Namespace: "ns", Domain: "k8s", Error: "missing", KernelMemoryBytes: 381,
		Stats: &api.TracingPolicyStats{ActionCounters: &api.TracingPolicyActionCounters{Post: 1, Signal: 2, MonitorSignal: 3, Override: 4, MonitorOverride: 5, NotifyEnforcer: 6, MonitorNotifyEnforcer: 7, Set: 8, MonitorSet: 9, Nopost: 10}}})
	if p.ID != 91 || p.Name != "example" || p.Namespace != "ns" || p.Domain != "k8s" || p.Error != "missing" || p.MemoryBytes != 381 || p.Counters != (policy.Counters{Post: 1, Signal: 2, MonitorSignal: 3, Override: 4, MonitorOverride: 5, NotifyEnforcer: 6, MonitorNotifyEnforcer: 7, Set: 8, MonitorSet: 9, NoPost: 10}) {
		t.Errorf("status = %+v", p)
	}
}
