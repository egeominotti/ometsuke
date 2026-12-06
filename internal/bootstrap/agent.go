package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/adapter/replay"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/app/port"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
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

	pqClient, legacyClient, transport, err := initAgentTransport(&cfg, log)
	if err != nil {
		return err
	}

	var (
		agentMu   sync.RWMutex
		liveAgent port.Agent
		wg        sync.WaitGroup
	)
	getLive := func() port.Agent {
		agentMu.RLock()
		defer agentMu.RUnlock()
		return liveAgent
	}
	setLive := func(a port.Agent) {
		agentMu.Lock()
		prev := liveAgent
		liveAgent = a
		agentMu.Unlock()
		if prev != nil {
			_ = prev.Close()
		}
	}
	defer func() {
		wg.Wait()
		setLive(nil)
	}()

	ring := newRecentRing(500)
	hostKernel := hostinfo.ReadKernelLive().KernelRelease
	deadman := appfleet.NewDeadManSwitch(cfg.DeadManTimeout, 3)
	loadedHashes := make(map[string]string)

	switch {
	case cfg.Tetragon != "":
		wg.Go(func() {
			runTetragonReconnectLoop(ctx, cfg, setLive, pqClient, legacyClient, ring, log)
		})
	case cfg.Replay != "":
		r, err := replay.Open(cfg.Replay, replay.Options{Logger: log})
		if err != nil {
			return fmt.Errorf("open replay: %w", err)
		}
		wg.Go(func() {
			if err := forwardEventStream(ctx, r, pqClient, legacyClient, ring, log); err != nil && ctx.Err() == nil {
				log.Warn("fleet replay stream stopped", "err", err)
			}
		})
	}

	var (
		dfirRunning      atomic.Bool
		dfirPushed       atomic.Bool
		reconcileRunning atomic.Bool
	)
	triggerReconcile := func(live port.Agent) {
		if live == nil || !reconcileRunning.CompareAndSwap(false, true) {
			return
		}
		wg.Go(func() {
			defer reconcileRunning.Store(false)
			reconcileFleetPolicies(ctx, transport, live, deadman, loadedHashes, log)
		})
	}
	triggerForensics := func() {
		if !dfirRunning.CompareAndSwap(false, true) {
			return
		}
		wg.Go(func() {
			defer dfirRunning.Store(false)
			now := time.Now().UTC()
			posture := hostinfo.ReadPosture()
			sweep := forensics.BuildSweepReport(now, hostinfo.RunForensicsSweep(nil), 0)
			if err := transport.SendForensics(ctx, sweep, posture.Score); err != nil {
				log.Warn("fleet forensics push failed", "err", err)
				return
			}
			dfirPushed.Store(true)
		})
	}

	sendHeartbeat := func() {
		live := getLive()
		var ver string
		var caps []string
		var loss uint64
		if live != nil {
			if info, err := live.Info(ctx); err == nil {
				ver = info.Version
				for _, p := range info.Probes {
					if p.Enabled != nil && *p.Enabled {
						caps = append(caps, p.Name)
					}
				}
			}
			st := live.Stream()
			loss = st.RateLimited + st.Refused
		}
		if err := transport.SendHeartbeat(ctx, ver, hostKernel, caps, loss); err != nil {
			log.Warn("fleet heartbeat failed", "err", err)
			rollbackDeadManPolicies(ctx, live, deadman, deadman.HeartbeatFailed(time.Now().UTC()), log)
			return
		}
		deadman.HeartbeatOK(time.Now().UTC())
		if !dfirPushed.Load() {
			triggerForensics()
		}
		triggerReconcile(live)
	}

	sendHeartbeat()

	if pqClient != nil {
		wg.Go(func() {
			runAgentRPCLoop(ctx, pqClient, getLive, ring, cfg, log)
		})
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
		case <-hbTick.C:
			sendHeartbeat()
		case <-dfirTick.C:
			triggerForensics()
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

func initAgentTransport(cfg *AgentConfig, log *slog.Logger) (*fleetagent.PQClient, *fleetagent.Client, agentTransport, error) {
	if cfg.CredentialsPath != "" {
		cf, id, err := fleetagent.LoadCredentials(cfg.CredentialsPath)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("load agent credentials: %w", err)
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
		pqClient, err := fleetagent.NewPQClient(fleetagent.PQClientConfig{
			HubURL: cfg.HubURL, NodeID: cfg.NodeID, Hostname: cfg.Hostname, Cluster: cfg.Cluster,
			Labels: cf.Labels, Token: cf.NodeToken, Identity: id, HubPub: cf.HubPublic,
			CredentialsPath: cfg.CredentialsPath, HubCAPath: cfg.HubCAPath,
			InsecureAllowHTTP: cfg.InsecureAllowHTTP, Log: log,
		})
		if err != nil {
			return nil, nil, nil, err
		}
		log.Info("post-quantum agent initialized", "node_id", cfg.NodeID, "suite", cf.CryptoSuite, "hpke", cf.HPKESuite)
		return pqClient, nil, pqClient, nil
	}
	legacyClient, err := fleetagent.New(fleetagent.Config{
		HubURL: cfg.HubURL, Token: cfg.Token, NodeID: cfg.NodeID, Hostname: cfg.Hostname,
		Cluster: cfg.Cluster, HubCAPath: cfg.HubCAPath, InsecureAllowHTTP: cfg.InsecureAllowHTTP, Log: log,
	})
	if err != nil {
		return nil, nil, nil, err
	}
	return nil, legacyClient, legacyClient, nil
}
