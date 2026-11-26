package tetragontest

import (
	api "github.com/cilium/tetragon/api/v1/tetragon"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func wireStatus(p policy.Status) *api.TracingPolicyStatus {
	s := &api.TracingPolicyStatus{Id: p.ID, Name: p.Name, Namespace: p.Namespace, Domain: p.Domain, Error: p.Error, KernelMemoryBytes: p.MemoryBytes, State: api.TracingPolicyState_TP_STATE_ENABLED}
	if p.State == policy.PartlyEnabled {
		s.State = api.TracingPolicyState_TP_STATE_PARTIALLY_ENABLED
	}
	switch p.Mode {
	case policy.Enforce:
		s.Mode = api.TracingPolicyMode_TP_MODE_ENFORCE
	case policy.Watch:
		s.Mode = api.TracingPolicyMode_TP_MODE_MONITOR
	case policy.WatchOnly:
		s.Mode = api.TracingPolicyMode_TP_MODE_MONITOR_ONLY
	}
	for _, hook := range p.Hooks {
		s.HookStatuses = append(s.HookStatuses, &api.HookStatus{Section: hook.Section, HookIdx: hook.Index, HookDescription: hook.Description, State: wireHookStates[hook.State]})
	}
	c := p.Counters
	s.Stats = &api.TracingPolicyStats{ActionCounters: &api.TracingPolicyActionCounters{
		Post: c.Post, Nopost: c.NoPost, Signal: c.Signal, MonitorSignal: c.MonitorSignal, Override: c.Override, MonitorOverride: c.MonitorOverride,
		NotifyEnforcer: c.NotifyEnforcer, MonitorNotifyEnforcer: c.MonitorNotifyEnforcer, Set: c.Set, MonitorSet: c.MonitorSet,
	}}
	return s
}

var wireHookStates = map[policy.HookState]api.HookState{
	policy.HookLoaded:         api.HookState_STATUS_LOADED,
	policy.HookNotFound:       api.HookState_STATUS_CALL_NOT_FOUND,
	policy.HookPartlyNotFound: api.HookState_STATUS_PARTIAL_CALL_NOT_FOUND,
	policy.HookDigestRejected: api.HookState_STATUS_DIGEST_REJECTED,
}
