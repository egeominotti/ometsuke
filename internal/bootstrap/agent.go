package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	"github.com/egeominotti/ometsuke/internal/adapter/replay"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/app/port"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// AgentConfig configures the remote fleet node agent (`ometsuke agent`).
type AgentConfig struct {
	HubURL    string
	Token     string
	NodeID    domainfleet.NodeID
	Hostname  string
	Cluster   string
	Tetragon  string
	Replay    string
	Filter    string
	Heartbeat time.Duration
}

// RunAgent connects a Linux host to an Ometsuke hub, forwarding Tetragon (or replay)
// events in batches, sending heartbeats and reconciling hub-managed watch policies.
func RunAgent(ctx context.Context, cfg AgentConfig, log *slog.Logger) error {
	if log == nil {
		log = slog.Default()
	}
	if cfg.Heartbeat <= 0 {
		cfg.Heartbeat = 30 * time.Second
	}
	client, err := fleetagent.New(fleetagent.Config{
		HubURL:   cfg.HubURL,
		Token:    cfg.Token,
		NodeID:   cfg.NodeID,
		Hostname: cfg.Hostname,
		Cluster:  cfg.Cluster,
		Log:      log,
	})
	if err != nil {
		return err
	}

	var liveAgent port.Agent
	var src port.EventSource
	switch {
	case cfg.Tetragon != "":
		a, err := (tetragon.Dialer{Filter: cfg.Filter, Log: log}).Dial(ctx, cfg.Tetragon)
		if err != nil {
			return fmt.Errorf("connect tetragon: %w", err)
		}
		defer a.Close()
		liveAgent = a
		src = a
	case cfg.Replay != "":
		r, err := replay.Open(cfg.Replay, replay.Options{Logger: log})
		if err != nil {
			return fmt.Errorf("open replay: %w", err)
		}
		src = r
	}

	sendHeartbeat := func() {
		var ver string
		var caps []string
		if liveAgent != nil {
			if info, err := liveAgent.Info(ctx); err == nil {
				ver = info.Version
				for _, p := range info.Probes {
					if p.Enabled != nil && *p.Enabled {
						caps = append(caps, p.Name)
					}
				}
			}
		}
		if err := client.SendHeartbeat(ctx, ver, "", caps, 0); err != nil {
			log.Warn("fleet heartbeat failed", "err", err)
		}
		reconcileFleetPolicies(ctx, client, liveAgent, log)
	}

	sendHeartbeat()

	errC := make(chan error, 1)
	if src != nil {
		go func() { errC <- forwardEventStream(ctx, src, client, log) }()
	}

	tick := time.NewTicker(cfg.Heartbeat)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errC:
			if err != nil && ctx.Err() == nil {
				log.Warn("fleet event stream stopped", "err", err)
			}
			errC = nil
		case <-tick.C:
			sendHeartbeat()
		}
	}
}

func forwardEventStream(ctx context.Context, src port.EventSource, client *fleetagent.Client, log *slog.Logger) error {
	const batchLimit = 50
	batch := make([]ledger.Entry, 0, batchLimit)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := client.ForwardEntries(ctx, batch); err != nil {
			log.Warn("fleet forward failed", "count", len(batch), "err", err)
		}
		batch = batch[:0]
	}
	for entry, err := range src.Events(ctx) {
		if err != nil {
			flush()
			return err
		}
		batch = append(batch, entry)
		if len(batch) >= batchLimit {
			flush()
		}
	}
	flush()
	return nil
}

func reconcileFleetPolicies(ctx context.Context, client *fleetagent.Client, live port.Agent, log *slog.Logger) {
	desired, err := client.FetchDesiredPolicies(ctx)
	if err != nil {
		log.Warn("fleet policy fetch failed", "err", err)
		return
	}
	if live == nil || len(desired) == 0 {
		return
	}
	existing, err := live.Policies(ctx)
	if err != nil {
		log.Warn("list local tetragon policies failed", "err", err)
		return
	}
	loaded := make(map[string]bool, len(existing))
	for _, st := range existing {
		loaded[st.Name] = true
	}
	for _, p := range desired {
		if loaded[p.Name] {
			continue
		}
		// Always load absent policies in monitor mode first.
		if err := live.AddPolicy(ctx, p.YAML); err != nil {
			log.Warn("fleet policy load failed", "policy", p.Name, "err", err)
			continue
		}
		log.Info("fleet policy loaded", "policy", p.Name, "mode", "monitor")
	}
}
