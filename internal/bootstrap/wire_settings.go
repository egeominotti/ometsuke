package bootstrap

import "github.com/egeominotti/ometsuke/internal/app/settings"

func factsOf(cfg Config) settings.Facts {
	m := cfg.LLM
	return settings.Facts{
		Listen: cfg.Listen, Operator: cfg.Operator, ConfigFile: cfg.ConfigFile, DataDir: cfg.DataDir,
		PoliciesDir: cfg.PoliciesDir, GraphsDir: cfg.GraphsDir,
		Socket: cfg.Tetragon, SocketFromFlag: cfg.Tetragon != "", Replaying: cfg.Replay != "",
		Docker: cfg.Docker, MetricsURL: cfg.TetragonMetrics, ActiveJudge: cfg.Judge,
		JevURL: cfg.TypesafeURL, JevKeyFrom: cfg.TypesafeKey.Source(), LiquidURL: cfg.LiquidURL, LiquidKeyFrom: cfg.LiquidKey.Source(),
		ModelProvider: m.Provider, ModelURL: m.BaseURL, Model: m.Model, ModelFormat: m.Format,
		ModelKeyFrom: m.Key.Source(), ModelEnabled: m.enabled(),
		WhenBudgetOut: cfg.WhenBudgetOut, MCP: cfg.MCP,
	}
}

func wireSettings(providers *providerStore, addr string, events wired, decisions decisionServices) *settings.Service {
	facts := func() settings.Facts {
		f := factsOf(providers.config())
		f.Listen = addr
		f.DockerAvailable = events.dockerAvailable
		return f
	}
	return settings.NewLive(facts, events.agent.State, decisions.meter.Today, decisions.evaluation.Graphs)
}
