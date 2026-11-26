package policy

import "slices"

type Standing string
type Refusal string
type ProofKind string
type ProofStep struct {
	Kind ProofKind
	Done bool
}

func (p Policy) Standing() Standing {
	s := p.Status
	switch {
	case s == nil:
		if p.Copy == nil || p.Copy.LoadedAt.IsZero() {
			return "unproven"
		}
		return "not loaded"
	case s.State == LoadError || s.State == Error:
		return "not loaded"
	case s.State == PartlyEnabled || missingHook(s.Hooks):
		return "partly attached"
	case s.State == Enabled && s.Mode == Enforce:
		return "enforcing"
	case s.State == Enabled:
		return "watching"
	default:
		return Standing(s.State)
	}
}

func missingHook(hooks []Hook) bool {
	return slices.ContainsFunc(hooks, func(h Hook) bool { return h.State != HookLoaded })
}

type evidence struct{ schema, loaded, hooks, matched, sealed bool }

func (p Policy) evidence() evidence {
	c, s := p.Copy, p.Status
	var e evidence
	e.schema = c != nil && !c.CheckedAt.IsZero() && len(c.Problems) == 0
	if s != nil {
		e.loaded = c != nil && !c.LoadedAt.IsZero() && (s.State == Enabled || s.State == PartlyEnabled) && s.Error == ""
		e.hooks = s.State == Enabled && len(s.Hooks) > 0 && !missingHook(s.Hooks)
		e.matched = s.Counters.Post > 0 || s.Counters.HeldBack() > 0
		e.sealed = s.Mode == Enforce && c != nil && c.Enforce != nil
	}
	return e
}

func (p Policy) Proof() []ProofStep {
	e := p.evidence()
	return []ProofStep{{"schema", e.schema}, {"loaded", e.loaded}, {"hooks", e.hooks}, {"matched", e.matched}, {"sealed", e.sealed}}
}

func (p Policy) CanEnforce() (bool, Refusal) {
	e := p.evidence()
	switch {
	case p.Copy == nil:
		return false, "no-copy"
	case !p.Copy.Spec.Enforces() || (p.Status != nil && p.Status.Mode == WatchOnly):
		return false, "no-actions"
	case !e.schema || !e.loaded:
		return false, "not-loaded"
	case !e.hooks:
		return false, "hooks-missing"
	case p.Status.Mode != Watch:
		return false, "not-watching"
	default:
		return true, ""
	}
}
