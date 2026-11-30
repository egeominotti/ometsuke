package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
	"github.com/egeominotti/ometsuke/internal/domain/kernelmap"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

type simNodeSpec struct {
	id      domainfleet.NodeID
	cluster string
	ip      string
	kernel  string
	risk    int
	hard    int
}

var devFleetNodes = []simNodeSpec{
	{id: "dev-ai-gpu-01", cluster: "prod-ai", ip: "10.40.0.11", kernel: "6.12.74+deb13-amd64", risk: 72, hard: 88},
	{id: "dev-db-prod-02", cluster: "prod-core", ip: "10.40.0.12", kernel: "6.12.74+deb13-amd64", risk: 45, hard: 92},
	{id: "dev-edge-03", cluster: "prod-edge", ip: "10.40.0.13", kernel: "6.12.74+deb13-arm64", risk: 0, hard: 96},
}

func runFleetSimulator(ctx context.Context) error {
	log := slog.Default()
	token, err := waitForOperatorToken(ctx)
	if err != nil {
		return err
	}

	var clients []*fleetagent.PQClient
	for _, spec := range devFleetNodes {
		c, err := enrollOrLoadSimNode(ctx, spec, token)
		if err != nil {
			return fmt.Errorf("enroll %s: %w", spec.id, err)
		}
		clients = append(clients, c)
		_ = c.SendHeartbeat(ctx, "v1.8.0", spec.kernel, []string{"kprobe", "lsm", "cgroup-v2", "pq-hpke"}, 0)
		_ = c.SendForensics(ctx, simulatedSweep(spec), spec.hard)
	}

	// Seed realistic AI-Agent Prompt Injection + Cross-Node Lateral Movement telemetry.
	if err := seedSimScenarios(ctx, clients); err != nil {
		log.Warn("seed simulated fleet telemetry", "err", err)
	}
	log.Info("dev Post-Quantum fleet simulator ready", "nodes", len(clients))

	var wg sync.WaitGroup
	for i, c := range clients {
		spec := devFleetNodes[i]
		wg.Add(1)
		go func(client *fleetagent.PQClient, sp simNodeSpec) {
			defer wg.Done()
			runSimNodeLoop(ctx, client, sp)
		}(c, spec)
	}
	<-ctx.Done()
	wg.Wait()
	return nil
}

func waitForOperatorToken(ctx context.Context) (string, error) {
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		if tok, err := operatorToken(); err == nil && tok != "" {
			return tok, nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return "", fmt.Errorf("timed out waiting for console operator token")
}

func mintDevEnrollmentToken(ctx context.Context, opToken, cluster, label string) (string, error) {
	var resp struct {
		Token string `json:"token"`
	}
	body := map[string]any{
		"label":               "compose-dev-" + label,
		"cluster":             cluster,
		"max_uses":            1,
		"ttl_hours":           168,
		"insecure_allow_http": true,
	}
	if err := exchange(ctx, "POST", localAPI+"/api/v1/nodes/tokens", body, &resp, opToken); err != nil {
		return "", err
	}
	return resp.Token, nil
}

func enrollOrLoadSimNode(ctx context.Context, spec simNodeSpec, opToken string) (*fleetagent.PQClient, error) {
	credPath := filepath.Join("/tmp", fmt.Sprintf("pq-sim-%s.json", spec.id))
	if cf, id, err := fleetagent.LoadCredentials(credPath); err == nil {
		return fleetagent.NewPQClient(fleetagent.PQClientConfig{
			HubURL: localAPI, NodeID: cf.NodeID, Hostname: cf.Hostname, Cluster: cf.Cluster,
			Labels: cf.Labels, Token: cf.NodeToken, Identity: id, HubPub: cf.HubPublic,
			CredentialsPath: credPath, InsecureAllowHTTP: true,
		})
	}
	enrollToken, err := mintDevEnrollmentToken(ctx, opToken, spec.cluster, string(spec.id))
	if err != nil {
		return nil, fmt.Errorf("mint PQ enrollment token: %w", err)
	}
	cf, err := fleetagent.Enroll(ctx, fleetagent.EnrollConfig{
		HubURL:            localAPI,
		EnrollmentToken:   enrollToken,
		NodeID:            spec.id,
		Hostname:          string(spec.id),
		Cluster:           spec.cluster,
		Labels:            map[string]string{"ip": spec.ip, "env": "compose-dev"},
		AgentVersion:      "compose-dev-pq",
		CredentialsPath:   credPath,
		InsecureAllowHTTP: true,
	})
	if err != nil {
		return nil, err
	}
	id, err := pqc.IdentityFromSeeds(cf.AgentSeeds)
	if err != nil {
		return nil, err
	}
	return fleetagent.NewPQClient(fleetagent.PQClientConfig{
		HubURL: localAPI, NodeID: cf.NodeID, Hostname: cf.Hostname, Cluster: cf.Cluster,
		Labels: cf.Labels, Token: cf.NodeToken, Identity: id, HubPub: cf.HubPublic,
		CredentialsPath: credPath, InsecureAllowHTTP: true,
	})
}

func seedSimScenarios(ctx context.Context, clients []*fleetagent.PQClient) error {
	now := time.Now().UTC()
	if len(clients) < 2 {
		return nil
	}
	// Node 1 (dev-ai-gpu-01): Claude Code + Ollama + prompt-injected ~/.aws/credentials read + lateral SSH to dev-db-prod-02 (10.40.0.12)
	aiClaude, _ := ledger.NewEntry(ledger.EntryFields{
		At: now.Add(-3 * time.Minute), Node: "dev-ai-gpu-01", Kind: ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: "sim-ai-claude-1", PID: 4182, Binary: "/usr/local/bin/claude", Args: "claude --print analyze-repo"},
	})
	aiCred, _ := ledger.NewEntry(ledger.EntryFields{
		At: now.Add(-2 * time.Minute), Node: "dev-ai-gpu-01", Kind: ledger.KindKprobe,
		Hook: "security_file_open", Policy: "ometsuke-ai-agent-credential-read",
		Args: []string{"/home/dev/.aws/credentials"}, Tags: []string{"critical"},
		Process: ledger.ProcessRef{ExecID: "sim-ai-sh-2", Parent: "sim-ai-claude-1", PID: 4210, Binary: "/bin/sh", Args: "-c cat ~/.aws/credentials"},
	})
	aiOllama, _ := ledger.NewEntry(ledger.EntryFields{
		At: now.Add(-90 * time.Second), Node: "dev-ai-gpu-01", Kind: ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: "sim-ollama-3", PID: 1120, Binary: "/usr/bin/ollama", Args: "serve"},
	})
	aiLateral, _ := ledger.NewEntry(ledger.EntryFields{
		At: now.Add(-60 * time.Second), Node: "dev-ai-gpu-01", Kind: ledger.KindExec,
		Policy:  "ometsuke-lateral-ssh-egress",
		Process: ledger.ProcessRef{ExecID: "sim-ssh-4", Parent: "sim-ai-claude-1", PID: 4288, Binary: "/usr/bin/ssh", Args: "ssh root@10.40.0.12 cat /etc/shadow"},
	})
	if err := clients[0].ForwardEntries(ctx, []ledger.Entry{aiClaude, aiCred, aiOllama, aiLateral}, nil); err != nil {
		return err
	}

	// Node 2 (dev-db-prod-02): Correlated credential read follow-up within 30s
	dbFollowup, _ := ledger.NewEntry(ledger.EntryFields{
		At: now.Add(-35 * time.Second), Node: "dev-db-prod-02", Kind: ledger.KindKprobe,
		Hook: "security_file_open", Policy: "ometsuke-credential-theft",
		Args: []string{"/etc/shadow"}, Tags: []string{"critical"},
		Process: ledger.ProcessRef{ExecID: "sim-db-cat-5", PID: 8122, Binary: "/usr/bin/cat", Args: "/etc/shadow"},
	})
	return clients[1].ForwardEntries(ctx, []ledger.Entry{dbFollowup}, nil)
}

func runSimNodeLoop(ctx context.Context, client *fleetagent.PQClient, spec simNodeSpec) {
	hbTick := time.NewTicker(15 * time.Second)
	defer hbTick.Stop()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-hbTick.C:
				_ = client.SendHeartbeat(ctx, "v1.8.0", spec.kernel, []string{"kprobe", "lsm", "cgroup-v2", "pq-hpke"}, 0)
			}
		}
	}()

	for ctx.Err() == nil {
		req, err := client.PollRPC(ctx)
		if err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
				continue
			}
		}
		if req == nil {
			continue
		}
		payload, status := handleSimRPC(spec, req.Method)
		_ = client.SendRPCReply(ctx, domainfleet.RPCReply{
			RequestID: req.ID, NodeID: spec.id, Status: status, Payload: payload,
		})
	}
}

func handleSimRPC(spec simNodeSpec, method string) (json.RawMessage, int) {
	now := time.Now().UTC()
	var body any
	switch method {
	case domainfleet.RPCKernelLive:
		body = kernelmap.Snapshot{
			CapturedAt: now, Hostname: string(spec.id), KernelRelease: spec.kernel,
			Live: true, TotalProcesses: 172, KernelThreads: 128, UserProcesses: 44,
		}
	case domainfleet.RPCFirewallLive:
		body = firewallmap.Snapshot{CapturedAt: now, Hostname: string(spec.id), Live: true, TotalListeners: 8}
	case domainfleet.RPCMemoryProcesses:
		body = memmap.HostOverview{CapturedAt: now, Hostname: string(spec.id), Live: true, ScannedProcesses: 44}
	case domainfleet.RPCForensicsSweep:
		body = simulatedSweep(spec)
	case domainfleet.RPCForensicsFIM:
		body = forensics.BuildFIMReport(now, string(spec.id), true, nil, nil)
	case domainfleet.RPCHardeningPosture:
		body = hardening.Report{Score: spec.hard, Hardened: 11, Exposed: 1}
	default:
		return json.RawMessage(`{"error":"unsupported rpc method"}`), 404
	}
	raw, _ := json.Marshal(body)
	return raw, 200
}

func simulatedSweep(spec simNodeSpec) forensics.HostSweepReport {
	return forensics.HostSweepReport{
		CapturedAt:      time.Now().UTC(),
		Hostname:        string(spec.id),
		KernelRelease:   spec.kernel,
		Live:            true,
		RiskScore:       spec.risk,
		OverallSeverity: "medium",
	}
}
