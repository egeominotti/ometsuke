package assist

import (
	"context"
	"errors"

	"github.com/egeominotti/ometsuke/internal/app/alerts"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// Runtime supplies read-only context alongside the stored ledger.
type Runtime struct {
	Alerts          func(context.Context) (alerts.Overview, error)
	Autonomy        func(context.Context) (AutonomyStatus, error)
	Usage           func(context.Context, string, string) (budget.UsageReport, error)
	ProtectionState func(context.Context) (string, error)
	Providers       func() ProviderState
	Connection      func() health.ConnState
	Policy          func(context.Context, string) (policy.Policy, error)
	Graph           func(string) (decision.Graph, bool)
}

// AutonomyStatus deliberately excludes the delegated directory, executable
// names, operator identity and seal text from provider context.
type AutonomyStatus struct {
	State             string
	Targets, Capacity int
	Blocked           uint64
}

// ProviderState deliberately excludes credentials, configurable model names and endpoints.
type ProviderState struct {
	ModelEnabled, JevReady, LiquidReady bool
	Judge                               string
	BudgetMicros                        int64
}

func (s *Service) runtimeFacts(ctx context.Context, q *Request) ([]fact, error) {
	var facts []fact
	if q.Section == "alerts" && s.runtime.Alerts != nil {
		return s.alertFacts(ctx, q)
	}
	if (q.Section == "providers" || q.Section == "settings") && s.runtime.Providers != nil {
		v := s.runtime.Providers()
		enabled := "disabled"
		if v.ModelEnabled {
			enabled = "enabled"
		}
		facts = append(facts, reading("The configured language model is %s. The daily budget is USD %d.%02d.", enabled, v.BudgetMicros/1_000_000, (v.BudgetMicros%1_000_000)/10_000))
		switch v.Judge {
		case "jev", "liquid":
			ready := v.Judge == "jev" && v.JevReady || v.Judge == "liquid" && v.LiquidReady
			if ready {
				facts = append(facts, reading("The selected judge is %s and its credential is configured.", v.Judge))
			} else {
				facts = append(facts, reading("The selected judge is %s and its credential is missing.", v.Judge))
			}
		default:
			facts = append(facts, reading("No active judge is configured."))
		}
	}
	if (q.Section == "onboarding" || q.Section == "settings" || q.Section == "health") && s.runtime.Connection != nil {
		state := s.runtime.Connection()
		switch state {
		case health.ConnNone, health.ConnReplay, health.ConnConnected, health.ConnConnecting, health.ConnReconnecting:
			facts = append(facts, reading("The current Tetragon connection state is %s.", state))
		}
	}
	if q.Topic == "autonomy" && s.runtime.Autonomy != nil {
		v, err := s.runtime.Autonomy(ctx)
		if err != nil {
			return nil, err
		}
		switch v.State {
		case "off", "observing", "proving", "assessing", "review", "enforcing", "paused", "cleanup":
			facts = append(facts, reading("The autonomous investigation currently reports %s, with %d tracked executables and a capacity of %d.", v.State, v.Targets, v.Capacity))
		}
		facts = append(facts, reading("The most recent verified kernel readings reported %d blocked socket connections across the delegated targets.", v.Blocked))
	}
	if q.Topic == "model-usage" && s.runtime.Usage != nil {
		local, err := usageFacts(ctx, s.runtime.Usage, *q)
		return append(facts, local...), err
	}
	if q.Topic == "protection" && s.runtime.ProtectionState != nil {
		state, err := s.runtime.ProtectionState(ctx)
		if err != nil {
			return nil, err
		}
		switch state {
		case "manual", "armed", "review", "paused":
			facts = append(facts, reading("The local protection profile is in the %s state.", state))
		}
	}
	if q.PolicyName != "" {
		local, err := s.selectedPolicy(ctx, q.PolicyName)
		return append(facts, local...), err
	}
	return facts, nil
}

func (s *Service) selectedPolicy(ctx context.Context, name string) ([]fact, error) {
	if s.runtime.Policy != nil {
		p, err := s.runtime.Policy(ctx, name)
		if err == nil {
			return policyFacts(p), nil
		}
		if !errors.Is(err, errs.ErrNotConfigured) && !errors.Is(err, errs.ErrUnavailable) {
			return nil, err
		}
	}
	// Offline and replay can still describe a kept copy. Its saved approval
	// or last load cannot establish the agent's current mode.
	var copy policy.Copy
	if err := s.store.Read(ctx, func(r port.Repos) (err error) {
		copy, err = r.Policies().Get(ctx, name)
		return err
	}); err != nil {
		return nil, err
	}
	return append(policyFacts(policy.Policy{Copy: &copy}), reading("A current kernel status for this policy is unavailable.")), nil
}

func policyFacts(p policy.Policy) []fact {
	var facts []fact

	if p.Copy != nil {
		facts = append(facts, reading("A local policy copy is available. It declares %d hooks and has %d recorded validation problems.", len(p.Copy.Spec.Hooks), len(p.Copy.Problems)))
	}
	if st := p.Status; st != nil {
		switch st.State {
		case policy.Enabled, policy.Disabled, policy.LoadError, policy.Error, policy.Loading, policy.Unloading, policy.Skipped, policy.PartlyEnabled, policy.Unknown:
			facts = append(facts, reading("The observed state of the selected policy is %s.", st.State))
		}
		switch st.Mode {
		case policy.Watch, policy.Enforce, policy.WatchOnly:
			facts = append(facts, reading("The observed mode of the selected policy is %s.", st.Mode))
		}
	}
	return facts
}
