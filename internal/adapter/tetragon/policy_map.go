package tetragon

import (
	api "github.com/cilium/tetragon/api/v1/tetragon"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

var policyStates = map[api.TracingPolicyState]policy.State{
	api.TracingPolicyState_TP_STATE_ENABLED:           policy.Enabled,
	api.TracingPolicyState_TP_STATE_DISABLED:          policy.Disabled,
	api.TracingPolicyState_TP_STATE_LOAD_ERROR:        policy.LoadError,
	api.TracingPolicyState_TP_STATE_ERROR:             policy.Error,
	api.TracingPolicyState_TP_STATE_LOADING:           policy.Loading,
	api.TracingPolicyState_TP_STATE_UNLOADING:         policy.Unloading,
	api.TracingPolicyState_TP_STATE_SKIPPED:           policy.Skipped,
	api.TracingPolicyState_TP_STATE_PARTIALLY_ENABLED: policy.PartlyEnabled,
}
var policyModes = map[api.TracingPolicyMode]policy.Mode{
	api.TracingPolicyMode_TP_MODE_ENFORCE:      policy.Enforce,
	api.TracingPolicyMode_TP_MODE_MONITOR:      policy.Watch,
	api.TracingPolicyMode_TP_MODE_MONITOR_ONLY: policy.WatchOnly,
}
var hookStates = map[api.HookState]policy.HookState{
	api.HookState_STATUS_LOADED:                 policy.HookLoaded,
	api.HookState_STATUS_DIGEST_REJECTED:        policy.HookDigestRejected,
	api.HookState_STATUS_CALL_NOT_FOUND:         policy.HookNotFound,
	api.HookState_STATUS_PARTIAL_CALL_NOT_FOUND: policy.HookPartlyNotFound,
}

func policyStatus(p *api.TracingPolicyStatus) policy.Status {
	state := policyStates[p.GetState()]
	if state == "" {
		state = policy.Unknown
	}
	mode := policyModes[p.GetMode()]
	if mode == "" {
		mode = policy.Mode(policy.Unknown)
	}
	out := policy.Status{ID: p.GetId(), Name: p.GetName(), Namespace: p.GetNamespace(), Domain: p.GetDomain(), Error: p.GetError(), State: state, Mode: mode, MemoryBytes: p.GetKernelMemoryBytes()}
	for _, h := range p.GetHookStatuses() {
		state := hookStates[h.GetState()]
		if state == "" {
			state = policy.HookUnknown
		}
		out.Hooks = append(out.Hooks, policy.Hook{Section: h.GetSection(), Description: h.GetHookDescription(), Index: h.GetHookIdx(), State: state})
	}
	c := p.GetStats().GetActionCounters()
	out.Counters = policy.Counters{Post: c.GetPost(), Signal: c.GetSignal(), Override: c.GetOverride(), NotifyEnforcer: c.GetNotifyEnforcer(), Set: c.GetSet(), NoPost: c.GetNopost(),
		MonitorSignal: c.GetMonitorSignal(), MonitorOverride: c.GetMonitorOverride(), MonitorNotifyEnforcer: c.GetMonitorNotifyEnforcer(), MonitorSet: c.GetMonitorSet()}
	return out
}
