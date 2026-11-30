package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/adapter/replay"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/app/port"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// AgentConfig configures the remote fleet node agent (`ometsuke agent`).
type AgentConfig struct {
	HubURL             string
	Token              string
	CredentialsPath    string
	HubCAPath          string
	InsecureAllowHTTP  bool
	NodeID             domainfleet.NodeID
	Hostname           string
	Cluster            string
	Tetragon           string
	Docker             string
	CRI                string
	Replay             string
	Filter             string
	AllowRemoteActions bool
	Heartbeat          time.Duration
	RotateInterval     time.Duration
	DeadManTimeout     time.Duration
}

// EnrollAgent runs one-time Post-Quantum enrollment (`ometsuke agent enroll`).
func EnrollAgent(ctx context.Context, cfg fleetagent.EnrollConfig) (fleetagent.CredentialsFile, error) {
	return fleetagent.Enroll(ctx, cfg)
}

type agentTransport interface {
	SendHeartbeat(ctx context.Context, tetragonVer, kernelVer string, caps []string, loss uint64) error
	FetchDesiredPolicies(ctx context.Context) ([]domainfleet.DesiredPolicy, error)
	SendForensics(ctx context.Context, sweep forensics.HostSweepReport, hardeningScore int) error
}

// RunAgent connects a Linux host to an Ometsuke hub over Post-Quantum TLS 1.3
// (or legacy shared-token mode), forwarding events, heartbeats, DFIR posture,
// policy reconciliations, and serving outbound Reverse Live RPC inspection.
func RunAgent(ctx context.Context, cfg AgentConfig, log *slog.Logger) error {
	if log == nil {
		log = slog.Default()
	}
	if cfg.Heartbeat <= 0 {
		cfg.Heartbeat = 20 * time.Second
	}
	if cfg.RotateInterval <= 0 {
		cfg.RotateInterval = 12 * time.Hour
	}

	var (
		pqClient     *fleetagent.PQClient
		legacyClient *fleetagent.Client
		transport    agentTransport
	)

	if cfg.CredentialsPath != "" {
		cf, id, err := fleetagent.LoadCredentials(cfg.CredentialsPath)
		if err != nil {
			return fmt.Errorf("load agent credentials: %w", err)
		}
		if cfg.HubURL == "" {
			cfg.HubURL = cf.HubURL
		}
		if cfg.NodeID == "" {
			cfg.NodeID = cf.NodeID
		}
		if cfg.Hostname == "" {
			cfg.Hostname = cf.Hostname
		}
		if cfg.Cluster == "" {
			cfg.Cluster = cf.Cluster
		}
		if cf.AllowRemoteActions {
			cfg.AllowRemoteActions = true
		}
		pqClient, err = fleetagent.NewPQClient(fleetagent.PQClientConfig{
			HubURL:            cfg.HubURL,
			NodeID:            cfg.NodeID,
			Hostname:          cfg.Hostname,
			Cluster:           cfg.Cluster,
			Labels:            cf.Labels,
			Token:             cf.NodeToken,
			Identity:          id,
			HubPub:            cf.HubPublic,
			CredentialsPath:   cfg.CredentialsPath,
			HubCAPath:         cfg.HubCAPath,
			InsecureAllowHTTP: cfg.InsecureAllowHTTP,
			Log:               log,
		})
		if err != nil {
			return err
		}
		transport = pqClient
		log.Info("post-quantum agent initialized", "node_id", cfg.NodeID, "suite", cf.CryptoSuite, "hpke", cf.HPKESuite)
	} else {
		var err error
		legacyClient, err = fleetagent.New(fleetagent.Config{
			HubURL: cfg.HubURL, Token: cfg.Token, NodeID: cfg.NodeID,
			Hostname: cfg.Hostname, Cluster: cfg.Cluster, Log: log,
		})
		if err != nil {
			return err
		}
		transport = legacyClient
	}

	var liveAgent port.Agent
	var src port.EventSource
	switch {
	case cfg.Tetragon != "":
		a, err := (tetragon.Dialer{Filter: cfg.Filter, Log: log}).Dial(ctx, cfg.Tetragon)
		if err != nil {
			log.Warn("tetragon not connected at startup; continuing with host forensics/RPC", "err", err)
		} else {
			defer a.Close()
			liveAgent = a
			src = a
		}
	case cfg.Replay != "":
		r, err := replay.Open(cfg.Replay, replay.Options{Logger: log})
		if err != nil {
			return fmt.Errorf("open replay: %w", err)
		}
		src = r
	}

	ring := newRecentRing(500)
	hostKernel := hostinfo.ReadKernelLive().KernelRelease
	deadman := appfleet.NewDeadManSwitch(cfg.DeadManTimeout, 3)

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
		if err := transport.SendHeartbeat(ctx, ver, hostKernel, caps, 0); err != nil {
			log.Warn("fleet heartbeat failed", "err", err)
			rollbackDeadManPolicies(ctx, liveAgent, deadman, deadman.HeartbeatFailed(time.Now().UTC()), log)
			return
		}
		deadman.HeartbeatOK(time.Now().UTC())
		reconcileFleetPolicies(ctx, transport, liveAgent, deadman, log)
	}

	sendForensics := func() {
		now := time.Now().UTC()
		posture := hostinfo.ReadPosture()
		sweep := forensics.BuildSweepReport(now, hostinfo.RunForensicsSweep(nil), 0)
		if err := transport.SendForensics(ctx, sweep, posture.Score); err != nil {
			log.Warn("fleet forensics push failed", "err", err)
		}
	}

	sendHeartbeat()
	go sendForensics()

	if pqClient != nil {
		go runAgentRPCLoop(ctx, pqClient, liveAgent, ring, cfg, log)
	}

	errC := make(chan error, 1)
	if src != nil {
		go func() { errC <- forwardEventStream(ctx, src, pqClient, legacyClient, ring, log) }()
	}

	hbTick := time.NewTicker(cfg.Heartbeat)
	defer hbTick.Stop()
	dfirTick := time.NewTicker(10 * time.Minute)
	defer dfirTick.Stop()
	rotTick := time.NewTicker(cfg.RotateInterval)
	defer rotTick.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errC:
			if err != nil && ctx.Err() == nil {
				log.Warn("fleet event stream stopped", "err", err)
			}
			errC = nil
		case <-hbTick.C:
			sendHeartbeat()
		case <-dfirTick.C:
			sendForensics()
		case <-rotTick.C:
			if pqClient != nil {
				if err := pqClient.Rotate(ctx); err != nil {
					log.Warn("post-quantum key rotation failed", "err", err)
				} else {
					log.Info("rotated post-quantum agent identity", "node_id", cfg.NodeID)
				}
			}
		}
	}
}

func forwardEventStream(ctx context.Context, src port.EventSource, pq *fleetagent.PQClient, legacy *fleetagent.Client, ring *recentRing, log *slog.Logger) error {
	const batchLimit = 50
	batch := make([]ledger.Entry, 0, batchLimit)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		ring.add(batch)
		var err error
		if pq != nil {
			err = pq.ForwardEntries(ctx, batch, nil)
		} else if legacy != nil {
			err = legacy.ForwardEntries(ctx, batch)
		}
		if err != nil {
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
