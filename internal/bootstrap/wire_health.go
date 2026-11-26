package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/adapter/metrics"
	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/app/port"
)

// wireHealth builds Health over the agent's connection, the store and the
// ledger: Tetragon's metrics when -tetragon-metrics names them, and this
// system's kernel.
func wireHealth(cfg Config, agents healths.Agents, store port.UnitOfWork, led healths.Ledger, enforcing func(context.Context) (string, bool), log *slog.Logger, desk func(context.Context) (string, int, bool)) (*healths.Service, error) {
	o := healths.Options{Enforcing: enforcing, Desk: desk, MetricsURL: cfg.TetragonMetrics, Host: hostinfo.Probe{}, Log: log}
	if cfg.TetragonMetrics != "" {
		m, err := metrics.New(cfg.TetragonMetrics, nil)
		if err != nil {
			return nil, fmt.Errorf("-tetragon-metrics: %w", err)
		}
		o.Meter = m
	} else if cfg.Replay == "" {
		log.Info("loss inside Tetragon is not measured", "why", "-tetragon-metrics is not set")
	}
	return healths.New(agents, store, led, o), nil
}

// alongside runs side beside main, and stops side and waits for it when
// main returns, with main's error. side's own error is only logged: it is
// a sampler, whose failure must not stop the ledger.
func alongside(main, side func(context.Context) error, log *slog.Logger) func(context.Context) error {
	return func(ctx context.Context) error {
		sctx, stop := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			if err := side(sctx); err != nil && sctx.Err() == nil {
				log.Warn("health sampler stopped", "err", err)
			}
		}()
		err := main(ctx)
		stop()
		<-done
		return err
	}
}
