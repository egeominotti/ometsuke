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
	judges, ex, err := providerClients(cfg, log)
	if err != nil {
		return decisionServices{}, err
	}
	meter := spend.NewMeter(store, budget.Micros(cfg.BudgetMicros), time.Now)
	prices := spend.DefaultPrices()
	sc := screen.New()
	cs := cases.New(store, time.Now, cfg.Operator, log, cases.Options{Explainer: ex, Screener: sc, Meter: meter, Prices: prices})
	eval, err := decide.New(gs, engine, judges, sc, meter, prices, store, time.Now, decide.Options{
		WhenBudgetOut: cfg.WhenBudgetOut, CaseOpened: cs.CaseOpened, PrepareCase: cs.PrepareCase,
	}, log)
	return decisionServices{evaluation: eval, cases: cs, graphs: gs, meter: meter, configured: len(judges) > 0 || ex != nil}, err
}

func providerClients(cfg Config, log *slog.Logger) (map[string]port.Judge, port.Explainer, error) {
	var err error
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
		return nil, nil, err
	}
	labels := modelLabels{secrets: []Secret{cfg.LLM.Key, cfg.TypesafeKey, cfg.LiquidKey}}
	if j != nil {
		judges[j.Name()] = labeledJudge{judgeClient: j, modelLabels: labels}
	}
	var ex port.Explainer
	if m := cfg.LLM; m.enabled() {
		if m.legacy {
			ex = llm.New(m.Key.Reveal, m.BaseURL, m.Model, log)
		} else {
			ex = llm.NewEndpoint(m.Provider, m.BaseURL, m.Model, m.Key.Reveal, m.Format)
		}
	}
	if ex != nil {
		ex = labeledExplainer{Explainer: ex, modelLabels: labels}
	}
	return judges, ex, nil
}

type decisionPublisher struct{ live, eval, scoped port.Publisher }

func (p decisionPublisher) Publish(e ledger.Entry) {
	p.live.Publish(e)
	p.eval.Publish(e)
	if p.scoped != nil {
		p.scoped.Publish(e)
	}
}

func (d decisionServices) providerChange(desk *cases.Desk, log *slog.Logger) func(Config, Config) (func(), error) {
	return func(old, cfg Config) (func(), error) {
		judges, model, err := providerClients(cfg, log)
		if err != nil {
			return nil, err
		}
		judgeChanged := old.Judge != cfg.Judge || old.WhenBudgetOut != cfg.WhenBudgetOut ||
			old.TypesafeURL != cfg.TypesafeURL || old.LiquidURL != cfg.LiquidURL ||
			old.TypesafeKey.Reveal() != cfg.TypesafeKey.Reveal() || old.LiquidKey.Reveal() != cfg.LiquidKey.Reveal()
		return func() {
			d.meter.SetCap(budget.Micros(cfg.BudgetMicros))
			if judgeChanged {
				d.evaluation.SetJudge(judges, cfg.WhenBudgetOut)
			}
			d.cases.SetExplainer(model)
			desk.SetConfigured(len(judges) > 0 || model != nil)
		}, nil
	}
}
