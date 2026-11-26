package bootstrap

import (
	"github.com/egeominotti/ometsuke/graphs"
	"github.com/egeominotti/ometsuke/internal/adapter/cel"
	"github.com/egeominotti/ometsuke/internal/adapter/graphfile"
	"github.com/egeominotti/ometsuke/internal/adapter/judge/jev"
	"github.com/egeominotti/ometsuke/internal/adapter/judge/liquid"
	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/adapter/screen"
	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"log/slog"
	"time"
)

type decisionServices struct {
	evaluation *decide.Service
	cases      *cases.Service
	graphs     []decision.Graph
	meter      *spend.Meter
	configured bool
}

func wireDecide(cfg Config, store port.UnitOfWork, log *slog.Logger) (decisionServices, error) {
	engine, err := cel.New()
	if err != nil {
		return decisionServices{}, err
	}
	gs, err := graphfile.Load(graphs.FS, cfg.GraphsDir, engine)
	if err != nil {
		return decisionServices{}, err
	}
	judges := map[string]port.Judge{}
	// A graph pin and the operator's selected provider must agree before a
	// credential can be used or any evidence sent to a service.
	var j port.Judge
	switch cfg.Judge {
	case jev.Name:
		if cfg.TypesafeKey.Set() {
			j, err = jev.New(cfg.TypesafeURL, "TYPESAFE_API_KEY", cfg.TypesafeKey.Reveal)
		}
	case liquid.Name:
		if cfg.LiquidKey.Set() {
			j, err = liquid.New(cfg.LiquidURL, "LIQUID_API_KEY", cfg.LiquidKey.Reveal)
		}
	}
	if err != nil {
		return decisionServices{}, err
	}
	if j != nil {
		judges[j.Name()] = j
	}
	meter := spend.NewMeter(store, budget.Micros(cfg.BudgetMicros), time.Now)
	prices := spend.DefaultPrices()
	sc := screen.New()
	var ex port.Explainer
	if m := cfg.LLM; m.enabled() {
		if m.legacy {
			ex = llm.New(m.Key.Reveal, m.BaseURL, m.Model, log)
		} else {
			ex = llm.NewEndpoint(m.Provider, m.BaseURL, m.Model, m.Key.Reveal, m.Format)
		}
	}
	cs := cases.New(store, time.Now, cfg.Operator, log, cases.Options{Explainer: ex, Screener: sc, Meter: meter, Prices: prices})
	eval, err := decide.New(gs, engine, judges, sc, meter, prices, store, time.Now, decide.Options{
		WhenBudgetOut: cfg.WhenBudgetOut, CaseOpened: cs.CaseOpened, PrepareCase: cs.PrepareCase,
	}, log)
	return decisionServices{evaluation: eval, cases: cs, graphs: gs, meter: meter, configured: j != nil || ex != nil}, err
}

type decisionPublisher struct{ live, eval port.Publisher }

func (p decisionPublisher) Publish(e ledger.Entry) { p.live.Publish(e); p.eval.Publish(e) }
