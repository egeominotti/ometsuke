package bootstrap

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/alerts"
	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func wireAssistant(store port.UnitOfWork, providers *providerStore, events wired, decisions decisionServices, policyService *policies.Service, delegated *policies.Autonomy, alertService *alerts.Service) *assist.Service {
	return assist.NewLive(store, decisions.cases, time.Now, assist.Runtime{
		ProtectionState: policyService.ProtectionState,
		Alerts:          alertService.Overview,
		Autonomy: func(ctx context.Context) (assist.AutonomyStatus, error) {
			v, err := delegated.View(ctx)
			out := assist.AutonomyStatus{State: v.State, Capacity: v.Capacity, Targets: len(v.Targets)}
			for _, t := range v.Targets {
				out.Blocked += t.Blocked
			}
			return out, err
		},
		Usage: decisions.meter.ModelUsage,
		Graph: func(name string) (decision.Graph, bool) {
			var selected decision.Graph
			found := false
			for _, g := range decisions.graphs {
				if name == g.Name() {
					return g, true
				}
				if name == "" && (!found || g.Name() < selected.Name()) {
					selected, found = g, true
				}
			}
			return selected, found
		},
		Policy:     policyService.Get,
		Connection: func() health.ConnState { return events.agent.State().State },
		Providers: func() assist.ProviderState {
			c := providers.config()
			return assist.ProviderState{ModelEnabled: c.LLM.enabled(), Judge: c.Judge, JevReady: c.TypesafeKey.Set(), LiquidReady: c.LiquidKey.Set(), BudgetMicros: c.BudgetMicros}
		},
	})
}
